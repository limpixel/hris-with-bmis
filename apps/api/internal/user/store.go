package user

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// Store menyimpan logika CRUD untuk authorize.tbl_user.
type Store struct {
	db *database.Pool
}

// NewStore membuat Store baru.
func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// List daftar user dengan filter opsional.
func (s *Store) List(ctx context.Context, username string, status int) ([]database.tbl_user, error) {
	// Query sederhana - diproduction bisa ditambah pagination
	query := "SELECT * FROM authorize.tbl_user WHERE 1=1"
	params := []interface{}{}

	if username != "" {
		query += " AND username = $" + strconv.Itoa(len(params)+1)
		params = append(params, username)
	}
	if status != 0 {
		query += " AND status = $" + strconv.Itoa(len(params)+1)
		params = append(params, status)
	}

	rows, err := s.db.Pgx.Query(ctx, query, params...)
	if err != nil {
		s.db.Logger.ErrorContext(ctx, "query user list failed", "err", err)
		return nil, err
	}
	defer rows.Close()

	var users []database.tbl_user
	for rows.Next() {
		var u database.tbl_user
		err := rows.Scan(&u.IdUser, &u.Username, &u.Passwd, &u.Email, &u.Status, &u.IdUserGroup, &u.IdIdentitas, &u.DateAdded, &u.DateUpdated, &u.LastLoginIp, &u.LastLoginDate)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// GetByID ambil user berdasarkan id_user.
func (s *Store) GetByID(ctx context.Context, idUser int) (database.tbl_user, error) {
	var u database.tbl_user
	err := s.db.Pgx.QueryRow(ctx, "SELECT * FROM authorize.tbl_user WHERE id_user = $1", idUser).Scan(
		&u.IdUser, &u.Username, &u.Passwd, &u.Email, &u.Status, &u.IdUserGroup, &u.IdIdentitas, &u.DateAdded, &u.DateUpdated, &u.LastLoginIp, &u.LastLoginDate,
	)
	if err != nil {
		return u, err
	}
	return u, nil
}

// Create membuat user baru dengan hash MD5 password.
func (s *Store) Create(ctx context.Context, u *database.tbl_user) error {
	// Hash password dengan md5 sebelum simpan
	// (handler akan mengirimkan password sudah di-hash, atau kita hash di sini)
	// Untuk kasus ini asumsi password sudah dalam format MD64 di handler
	query := "INSERT INTO authorize.tbl_user (username, passwd, email, status, id_user_group, id_identitas, date_added, date_updated, last_login_ip, last_login_date) VALUES ($1, $2, $3, $4, $5, $6, now(), now(), '', '') RETURNING id_user"
	err := s.db.Pgx.QueryRow(ctx, query, u.Username, u.Passwd, u.Email, u.Status, u.IdUserGroup, u.IdIdentitas).Scan(&u.IdUser)
	if err != nil {
		log slog ctx "create user failed", "err", err
	}
	return err
}

// Update memperbarui data user.
func (s *Store) Update(ctx context.Context, u *database.tbl_user) error {
	query := "UPDATE authorize.tbl_user SET username = $1, passwd = $2, email = $3, status = $4, id_user_group = $5, id_identitas = $6, date_updated = now(), last_login_ip = $7, last_login_date = $8 WHERE id_user = $9"
	_, err := s.db.Pgx.Exec(ctx, query, u.Username, u.Passwd, u.Email, u.Status, u.IdUserGroup, u.IdIdentitas, u.LastLoginIp, u.LastLoginDate, u.IdUser)
	return err
}

// Delete menghapus user.
func (s *Store) Delete(ctx context.Context, idUser int) error {
	_, err := s.db.Pgx.Exec(ctx, "DELETE FROM authorize.tbl_user WHERE id_user = $1", idUser)
	return err
}