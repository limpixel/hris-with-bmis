package secure

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

var (
	// ErrNotFound is returned when the record does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrNotEncrypted is returned when a record predates the encryption
	// migration and still has no ciphertext.
	ErrNotEncrypted = errors.New("record has no encrypted value")
)

// Store persists encrypted identifiers and bank accounts.
type Store struct {
	db *database.Pool
}

// NewStore creates a Store.
func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// Identifier is the safe, masked representation returned to clients.
type Identifier struct {
	ID               string `json:"id"`
	PersonID         string `json:"person_id"`
	IdentifierTypeID string `json:"identifier_type_id"`
	Last4            string `json:"identifier_last4"`
}

// BankAccount is the safe, masked representation returned to clients.
type BankAccount struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	Last4      string `json:"account_number_last4"`
	IsPrimary  bool   `json:"is_primary"`
}

// SaveIdentifier inserts or updates the full identifier for a person and
// identifier type. Only one row per person/type is kept by this endpoint.
func (s *Store) SaveIdentifier(ctx context.Context, personID, typeID string, ciphertext []byte, last4 string, fingerprint []byte) (Identifier, error) {
	var id string
	err := s.db.Pgx.QueryRow(ctx, `
		SELECT id::text
		FROM master.person_identifiers
		WHERE person_id = $1::uuid AND identifier_type_id = $2::uuid
		ORDER BY id
		LIMIT 1`, personID, typeID).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		var out Identifier
		err = s.db.Pgx.QueryRow(ctx, `
			INSERT INTO master.person_identifiers
				(id, person_id, identifier_type_id, identifier_ciphertext, identifier_last4, identifier_fingerprint)
			VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3, $4, $5)
			RETURNING id::text, person_id::text, identifier_type_id::text, COALESCE(identifier_last4, '')`,
			personID, typeID, ciphertext, last4, fingerprint).
			Scan(&out.ID, &out.PersonID, &out.IdentifierTypeID, &out.Last4)
		if err != nil {
			return Identifier{}, fmt.Errorf("insert identifier: %w", err)
		}
		return out, nil
	}
	if err != nil {
		return Identifier{}, fmt.Errorf("find identifier: %w", err)
	}

	var out Identifier
	err = s.db.Pgx.QueryRow(ctx, `
		UPDATE master.person_identifiers
		SET identifier_ciphertext = $2, identifier_last4 = $3, identifier_fingerprint = $4
		WHERE id = $1::uuid
		RETURNING id::text, person_id::text, identifier_type_id::text, COALESCE(identifier_last4, '')`,
		id, ciphertext, last4, fingerprint).
		Scan(&out.ID, &out.PersonID, &out.IdentifierTypeID, &out.Last4)
	if err != nil {
		return Identifier{}, fmt.Errorf("update identifier: %w", err)
	}
	return out, nil
}

// IdentifierCiphertext returns the stored ciphertext for a record.
func (s *Store) IdentifierCiphertext(ctx context.Context, id string) ([]byte, error) {
	var ciphertext []byte
	err := s.db.Pgx.QueryRow(ctx, `
		SELECT identifier_ciphertext
		FROM master.person_identifiers
		WHERE id = $1::uuid`, id).Scan(&ciphertext)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read identifier: %w", err)
	}
	if len(ciphertext) == 0 {
		return nil, ErrNotEncrypted
	}
	return ciphertext, nil
}

// BankAccountInput carries the encrypted fields for a bank account save.
type BankAccountInput struct {
	ID            string
	EmployeeID    string
	BankID        string
	AccountCipher []byte
	Last4         string
	Fingerprint   []byte
	HolderCipher  []byte
	IsPrimary     bool
}

// SaveBankAccount inserts a new account or updates one by ID, then makes sure
// only one primary account remains for the employee.
func (s *Store) SaveBankAccount(ctx context.Context, in BankAccountInput) (BankAccount, error) {
	var out BankAccount
	var err error

	if in.ID == "" {
		err = s.db.Pgx.QueryRow(ctx, `
			INSERT INTO master.employee_bank_accounts
				(id, employee_id, bank_id, account_number_ciphertext, account_number_last4,
				 account_number_fingerprint, account_holder_name_ciphertext, is_primary)
			VALUES (gen_random_uuid(), $1::uuid, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7)
			RETURNING id::text, employee_id::text, COALESCE(account_number_last4, ''), COALESCE(is_primary, false)`,
			in.EmployeeID, in.BankID, in.AccountCipher, in.Last4, in.Fingerprint, in.HolderCipher, in.IsPrimary).
			Scan(&out.ID, &out.EmployeeID, &out.Last4, &out.IsPrimary)
	} else {
		err = s.db.Pgx.QueryRow(ctx, `
			UPDATE master.employee_bank_accounts
			SET bank_id = COALESCE(NULLIF($2, '')::uuid, bank_id),
			    account_number_ciphertext = $3,
			    account_number_last4 = $4,
			    account_number_fingerprint = $5,
			    account_holder_name_ciphertext = $6,
			    is_primary = $7
			WHERE id = $1::uuid AND employee_id = $8::uuid
			RETURNING id::text, employee_id::text, COALESCE(account_number_last4, ''), COALESCE(is_primary, false)`,
			in.ID, in.BankID, in.AccountCipher, in.Last4, in.Fingerprint, in.HolderCipher, in.IsPrimary, in.EmployeeID).
			Scan(&out.ID, &out.EmployeeID, &out.Last4, &out.IsPrimary)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return BankAccount{}, ErrNotFound
	}
	if err != nil {
		return BankAccount{}, fmt.Errorf("save bank account: %w", err)
	}

	if in.IsPrimary {
		if _, err := s.db.Pgx.Exec(ctx, `
			UPDATE master.employee_bank_accounts
			SET is_primary = false
			WHERE employee_id = $1::uuid AND id <> $2::uuid AND COALESCE(is_primary, false)`,
			in.EmployeeID, out.ID); err != nil {
			return BankAccount{}, fmt.Errorf("clear primary bank account: %w", err)
		}
	}
	return out, nil
}

// BankAccountCiphertext returns both encrypted bank account fields.
func (s *Store) BankAccountCiphertext(ctx context.Context, id string) (account []byte, holder []byte, err error) {
	err = s.db.Pgx.QueryRow(ctx, `
		SELECT account_number_ciphertext, account_holder_name_ciphertext
		FROM master.employee_bank_accounts
		WHERE id = $1::uuid`, id).Scan(&account, &holder)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read bank account: %w", err)
	}
	if len(account) == 0 || len(holder) == 0 {
		return nil, nil, ErrNotEncrypted
	}
	return account, holder, nil
}
