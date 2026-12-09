package user_group

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

var errTargetMissing = errors.New("user group not found")

// tblUserGroup mirrors authorize.tbl_user_group columns.
type tblUserGroup struct {
	IdUserGroup    int64  `json:"id_user_group"`
	NamaGroup      string `json:"nama_group"`
	DeskripsiGroup string `json:"deskripsi_group"`
}

// Store menyimpan logika CRUD untuk authorize.tbl_user_group.
type Store struct {
	db *database.Pool
}

// NewStore membuat Store baru.
func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// List daftar user group.
func (s *Store) List(ctx context.Context) ([]tblUserGroup, error) {
	rows, err := s.db.Pgx.Query(ctx, `
		SELECT id_user_group, nama_group, deskripsi_group
		FROM authorize.tbl_user_group
		ORDER BY id_user_group`)
	if err != nil {
		return nil, fmt.Errorf("list user_group: %w", err)
	}
	defer rows.Close()

	var list []tblUserGroup
	for rows.Next() {
		var g tblUserGroup
		if err := rows.Scan(&g.IdUserGroup, &g.NamaGroup, &g.DeskripsiGroup); err != nil {
			return nil, fmt.Errorf("scan user_group: %w", err)
		}
		list = append(list, g)
	}
	return list, rows.Err()
}

// GetByID ambil user group berdasarkan id_user_group.
func (s *Store) GetByID(ctx context.Context, id int64) (tblUserGroup, error) {
	var g tblUserGroup
	err := s.db.Pgx.QueryRow(ctx, `
		SELECT id_user_group, nama_group, deskripsi_group
		FROM authorize.tbl_user_group
		WHERE id_user_group = $1`, id).
		Scan(&g.IdUserGroup, &g.NamaGroup, &g.DeskripsiGroup)
	if errors.Is(err, pgx.ErrNoRows) {
		return tblUserGroup{}, errTargetMissing
	}
	if err != nil {
		return tblUserGroup{}, fmt.Errorf("get user_group: %w", err)
	}
	return g, nil
}

// Create membuat user group baru.
func (s *Store) Create(ctx context.Context, in tblUserGroup) (tblUserGroup, error) {
	err := s.db.Pgx.QueryRow(ctx, `
		INSERT INTO authorize.tbl_user_group (nama_group, deskripsi_group)
		VALUES ($1, $2)
		RETURNING id_user_group, nama_group, deskripsi_group`,
		in.NamaGroup, in.DeskripsiGroup).
		Scan(&in.IdUserGroup, &in.NamaGroup, &in.DeskripsiGroup)
	if err != nil {
		return tblUserGroup{}, fmt.Errorf("create user_group: %w", err)
	}
	return in, nil
}

// Update memperbarui user group.
func (s *Store) Update(ctx context.Context, id int64, in tblUserGroup) (tblUserGroup, error) {
	err := s.db.Pgx.QueryRow(ctx, `
		UPDATE authorize.tbl_user_group
		SET nama_group = $2, deskripsi_group = $3
		WHERE id_user_group = $1
		RETURNING id_user_group, nama_group, deskripsi_group`,
		id, in.NamaGroup, in.DeskripsiGroup).
		Scan(&in.IdUserGroup, &in.NamaGroup, &in.DeskripsiGroup)
	if errors.Is(err, pgx.ErrNoRows) {
		return tblUserGroup{}, errTargetMissing
	}
	if err != nil {
		return tblUserGroup{}, fmt.Errorf("update user_group: %w", err)
	}
	return in, nil
}

// Delete menghapus user group.
func (s *Store) Delete(ctx context.Context, id int64) error {
	tag, err := s.db.Pgx.Exec(ctx, `DELETE FROM authorize.tbl_user_group WHERE id_user_group = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user_group: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errTargetMissing
	}
	return nil
}
