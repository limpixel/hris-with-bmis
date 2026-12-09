package secure

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/auth"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// Handler exposes the encrypted identifier and bank account endpoints.
type Handler struct {
	store  *Store
	cipher *Cipher
	logger *slog.Logger
}

// NewHandler creates a Handler. A nil cipher keeps every route disabled with
// 503 instead of silently storing plain text.
func NewHandler(db *database.Pool, cipher *Cipher, logger *slog.Logger) *Handler {
	return &Handler{store: NewStore(db), cipher: cipher, logger: logger}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func respondErr(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, ErrNotConfigured):
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
	case errors.Is(err, ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.Is(err, ErrNotEncrypted):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.As(err, &pgErr) && (pgErr.Code == "23502" || pgErr.Code == "23503" ||
		pgErr.Code == "23514" || pgErr.Code == "22P02" || pgErr.Code == "22007" || pgErr.Code == "22008"):
		http.Error(w, pgErr.Message, http.StatusBadRequest)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

type identifierRequest struct {
	PersonID         string `json:"person_id"`
	IdentifierTypeID string `json:"identifier_type_id"`
	IdentifierValue  string `json:"identifier_value"`
}

// SaveIdentifier godoc: POST /api/master/person-identifiers/secure
func (h *Handler) SaveIdentifier(w http.ResponseWriter, r *http.Request) {
	if h.cipher == nil {
		respondErr(w, ErrNotConfigured)
		return
	}
	var in identifierRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	in.PersonID = strings.TrimSpace(in.PersonID)
	in.IdentifierTypeID = strings.TrimSpace(in.IdentifierTypeID)
	value := strings.TrimSpace(in.IdentifierValue)
	normalized := Normalize(value)
	if in.PersonID == "" || in.IdentifierTypeID == "" || normalized == "" {
		http.Error(w, "person_id, identifier_type_id, and identifier_value are required", http.StatusBadRequest)
		return
	}

	ciphertext, err := h.cipher.Encrypt(value)
	if err != nil {
		respondErr(w, err)
		return
	}
	out, err := h.store.SaveIdentifier(r.Context(), in.PersonID, in.IdentifierTypeID,
		ciphertext, Last4(normalized), h.cipher.Fingerprint(normalized))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// RevealIdentifier godoc: GET /api/master/person-identifiers/{id}/reveal
func (h *Handler) RevealIdentifier(w http.ResponseWriter, r *http.Request) {
	if h.cipher == nil {
		respondErr(w, ErrNotConfigured)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	ciphertext, err := h.store.IdentifierCiphertext(r.Context(), id)
	if err != nil {
		respondErr(w, err)
		return
	}
	value, err := h.cipher.Decrypt(ciphertext)
	if err != nil {
		respondErr(w, err)
		return
	}
	h.audit(r, "person_identifiers", id)
	writeJSON(w, http.StatusOK, map[string]string{"identifier_value": value})
}

type bankAccountRequest struct {
	ID                string `json:"id"`
	EmployeeID        string `json:"employee_id"`
	BankID            string `json:"bank_id"`
	AccountNumber     string `json:"account_number"`
	AccountHolderName string `json:"account_holder_name"`
	IsPrimary         bool   `json:"is_primary"`
}

// SaveBankAccount godoc: POST /api/master/employee-bank-accounts/secure
func (h *Handler) SaveBankAccount(w http.ResponseWriter, r *http.Request) {
	if h.cipher == nil {
		respondErr(w, ErrNotConfigured)
		return
	}
	var in bankAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	in.ID = strings.TrimSpace(in.ID)
	in.EmployeeID = strings.TrimSpace(in.EmployeeID)
	in.BankID = strings.TrimSpace(in.BankID)
	in.AccountNumber = Normalize(in.AccountNumber)
	in.AccountHolderName = strings.TrimSpace(in.AccountHolderName)
	if in.EmployeeID == "" || in.AccountNumber == "" || in.AccountHolderName == "" {
		http.Error(w, "employee_id, account_number, and account_holder_name are required", http.StatusBadRequest)
		return
	}

	accountCipher, err := h.cipher.Encrypt(in.AccountNumber)
	if err != nil {
		respondErr(w, err)
		return
	}
	holderCipher, err := h.cipher.Encrypt(in.AccountHolderName)
	if err != nil {
		respondErr(w, err)
		return
	}
	out, err := h.store.SaveBankAccount(r.Context(), BankAccountInput{
		ID:            in.ID,
		EmployeeID:    in.EmployeeID,
		BankID:        in.BankID,
		AccountCipher: accountCipher,
		Last4:         Last4(in.AccountNumber),
		Fingerprint:   h.cipher.Fingerprint(in.AccountNumber),
		HolderCipher:  holderCipher,
		IsPrimary:     in.IsPrimary,
	})
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// RevealBankAccount godoc: GET /api/master/employee-bank-accounts/{id}/reveal
func (h *Handler) RevealBankAccount(w http.ResponseWriter, r *http.Request) {
	if h.cipher == nil {
		respondErr(w, ErrNotConfigured)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	accountCipher, holderCipher, err := h.store.BankAccountCiphertext(r.Context(), id)
	if err != nil {
		respondErr(w, err)
		return
	}
	account, err := h.cipher.Decrypt(accountCipher)
	if err != nil {
		respondErr(w, err)
		return
	}
	holder, err := h.cipher.Decrypt(holderCipher)
	if err != nil {
		respondErr(w, err)
		return
	}
	h.audit(r, "employee_bank_accounts", id)
	writeJSON(w, http.StatusOK, map[string]string{
		"account_number":      account,
		"account_holder_name": holder,
	})
}

// audit records who revealed a secret without logging the secret itself.
func (h *Handler) audit(r *http.Request, table, id string) {
	if h.logger == nil {
		return
	}
	userID, _ := auth.UserIDFromContext(r.Context())
	h.logger.InfoContext(r.Context(), "sensitive value revealed",
		"table", table, "record_id", id, "user_id", userID)
}
