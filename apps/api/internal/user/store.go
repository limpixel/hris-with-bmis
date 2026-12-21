package user

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// tblUser mirrors authorize.tbl_user columns.
type tblUser struct {
	IdUser        int64     `json:"id_user"`
	Username      string    `json:"username"`
	IdUserGroup   int64     `json:"id_user_group"`
	Passwd        string    `json:"passwd"`
	Email         *string   `json:"email"`
	Status        int       `json:"status"`
	IdIdentitas   string    `json:"id_identitas"`
	DateAdded     time.Time `json:"date_added"`
	DateUpdated   time.Time `json:"date_updated"`
	LastLoginIp   string    `json:"last_login_ip"`
	LastLoginDate time.Time `json:"last_login_date"`
}

// Store menyimpan logika CRUD untuk authorize.tbl_user.
type Store struct {
	db *database.Pool
}

// NewStore membuat Store baru.
func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// List daftar user dengan filter opsional.
func (s *Store) List(ctx context.Context, username, search string, status int, hasStatus bool) ([]tblUser, error) {
	query := "SELECT id_user, username, id_user_group, passwd, email, status, id_identitas, date_added, date_updated, last_login_ip, last_login_date FROM authorize.tbl_user WHERE 1=1"
	params := []any{}

	if username != "" {
		query += " AND username = $" + strconv.Itoa(len(params)+1)
		params = append(params, username)
	}
	if search != "" {
		query += " AND (username ILIKE $" + strconv.Itoa(len(params)+1) + " OR COALESCE(email, '') ILIKE $" + strconv.Itoa(len(params)+2) + ")"
		like := "%" + search + "%"
		params = append(params, like, like)
	}
	if hasStatus {
		query += " AND status = $" + strconv.Itoa(len(params)+1)
		params = append(params, status)
	}

	rows, err := s.db.Pgx.Query(ctx, query, params...)
	if err != nil {
		slog.ErrorContext(ctx, "query user list failed", "err", err)
		return nil, err
	}
	defer rows.Close()

	var users []tblUser
	for rows.Next() {
		var u tblUser
		err := rows.Scan(&u.IdUser, &u.Username, &u.IdUserGroup, &u.Passwd, &u.Email, &u.Status, &u.IdIdentitas, &u.DateAdded, &u.DateUpdated, &u.LastLoginIp, &u.LastLoginDate)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// GetByID ambil user berdasarkan id_user.
func (s *Store) GetByID(ctx context.Context, idUser int) (tblUser, error) {
	var u tblUser
	err := s.db.Pgx.QueryRow(ctx, "SELECT id_user, username, id_user_group, passwd, email, status, id_identitas, date_added, date_updated, last_login_ip, last_login_date FROM authorize.tbl_user WHERE id_user = $1", idUser).Scan(
		&u.IdUser, &u.Username, &u.IdUserGroup, &u.Passwd, &u.Email, &u.Status, &u.IdIdentitas, &u.DateAdded, &u.DateUpdated, &u.LastLoginIp, &u.LastLoginDate,
	)
	if err != nil {
		return u, err
	}
	return u, nil
}

// Create membuat user baru.
func (s *Store) Create(ctx context.Context, u *tblUser) error {
	query := "INSERT INTO authorize.tbl_user (username, passwd, email, status, id_user_group, id_identitas, date_added, date_updated, last_login_ip, last_login_date) VALUES ($1, $2, $3, $4, $5, $6, now(), now(), '', now()) RETURNING id_user"
	err := s.db.Pgx.QueryRow(ctx, query, u.Username, u.Passwd, u.Email, u.Status, u.IdUserGroup, u.IdIdentitas).Scan(&u.IdUser)
	if err != nil {
		slog.ErrorContext(ctx, "create user failed", "err", err)
	}
	return err
}

// Update memperbarui data user.
func (s *Store) Update(ctx context.Context, u *tblUser) error {
	query := "UPDATE authorize.tbl_user SET username = $1, passwd = $2, email = $3, status = $4, id_user_group = $5, id_identitas = $6, date_updated = now(), last_login_ip = $7, last_login_date = $8 WHERE id_user = $9"
	_, err := s.db.Pgx.Exec(ctx, query, u.Username, u.Passwd, u.Email, u.Status, u.IdUserGroup, u.IdIdentitas, u.LastLoginIp, u.LastLoginDate, u.IdUser)
	return err
}

// Delete menghapus user.
func (s *Store) Delete(ctx context.Context, idUser int) error {
	_, err := s.db.Pgx.Exec(ctx, "DELETE FROM authorize.tbl_user WHERE id_user = $1", idUser)
	return err
}
