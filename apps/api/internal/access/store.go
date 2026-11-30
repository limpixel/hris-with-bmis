package access

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

var errTargetMissing = errors.New("role, user, or permission not found")

type Store struct {
	db *database.Pool
}

func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// --- roles & permissions (bentuk tabel sama: id, name, guard_name, timestamps) ---

type Named struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	GuardName string     `json:"guard_name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type NamedInput struct {
	Name      string `json:"name"`
	GuardName string `json:"guard_name"`
}

func (s *Store) ListNamed(ctx context.Context, table string) ([]Named, error) {
	rows, err := s.db.Pgx.Query(ctx,
		`SELECT id, name, guard_name, created_at, updated_at FROM authorize.`+table+` ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Named
	for rows.Next() {
		var n Named
		if err := rows.Scan(&n.ID, &n.Name, &n.GuardName, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Store) GetNamed(ctx context.Context, table string, id int64) (Named, error) {
	var n Named
	err := s.db.Pgx.QueryRow(ctx,
		`SELECT id, name, guard_name, created_at, updated_at FROM authorize.`+table+` WHERE id = $1`, id).
		Scan(&n.ID, &n.Name, &n.GuardName, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

func (s *Store) CreateNamed(ctx context.Context, table string, in NamedInput) (Named, error) {
	var n Named
	err := s.db.Pgx.QueryRow(ctx,
		`INSERT INTO authorize.`+table+` (name, guard_name, created_at, updated_at)
		 VALUES ($1, $2, now(), now())
		 RETURNING id, name, guard_name, created_at, updated_at`,
		in.Name, in.GuardName).
		Scan(&n.ID, &n.Name, &n.GuardName, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

func (s *Store) UpdateNamed(ctx context.Context, table string, id int64, in NamedInput) (Named, error) {
	var n Named
	err := s.db.Pgx.QueryRow(ctx,
		`UPDATE authorize.`+table+` SET
		   name = COALESCE(NULLIF($1, ''), name),
		   guard_name = COALESCE(NULLIF($2, ''), guard_name),
		   updated_at = now()
		 WHERE id = $3
		 RETURNING id, name, guard_name, created_at, updated_at`,
		in.Name, in.GuardName, id).
		Scan(&n.ID, &n.Name, &n.GuardName, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

func (s *Store) DeleteNamed(ctx context.Context, table string, id int64) error {
	tag, err := s.db.Pgx.Exec(ctx, `DELETE FROM authorize.`+table+` WHERE id = $1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// --- menus ---

type Menu struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Order         int32   `json:"order"`
	URI           string  `json:"uri"`
	ParentID      int32   `json:"parent_id"`
	ApplicationID int32   `json:"application_id"`
	Active        bool    `json:"active"`
	Permission    *string `json:"permission"`
	Icon          *string `json:"icon"`
}

type MenuInput struct {
	Name          string  `json:"name"`
	Order         *int32  `json:"order"`
	URI           string  `json:"uri"`
	ParentID      *int32  `json:"parent_id"`
	ApplicationID *int32  `json:"application_id"`
	Active        *bool   `json:"active"`
	Permission    *string `json:"permission"`
	Icon          *string `json:"icon"`
}

const menuCols = `id, name, "order", uri, parent_id, application_id, active, permission, icon`

func scanMenu(row pgx.Row) (Menu, error) {
	var m Menu
	err := row.Scan(&m.ID, &m.Name, &m.Order, &m.URI, &m.ParentID, &m.ApplicationID, &m.Active, &m.Permission, &m.Icon)
	return m, err
}

func (s *Store) ListMenus(ctx context.Context) ([]Menu, error) {
	rows, err := s.db.Pgx.Query(ctx, `SELECT `+menuCols+` FROM authorize.menus ORDER BY "order", id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Menu
	for rows.Next() {
		m, err := scanMenu(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMenu(ctx context.Context, id int64) (Menu, error) {
	return scanMenu(s.db.Pgx.QueryRow(ctx, `SELECT `+menuCols+` FROM authorize.menus WHERE id = $1`, id))
}

func (s *Store) CreateMenu(ctx context.Context, in MenuInput) (Menu, error) {
	return scanMenu(s.db.Pgx.QueryRow(ctx,
		`INSERT INTO authorize.menus (name, "order", uri, parent_id, application_id, active, permission, icon)
		 VALUES ($1, $2, $3, COALESCE($4, 0), COALESCE($5, 1), COALESCE($6, true), $7, $8)
		 RETURNING `+menuCols,
		in.Name, in.Order, in.URI, in.ParentID, in.ApplicationID, in.Active, in.Permission, in.Icon))
}

func (s *Store) UpdateMenu(ctx context.Context, id int64, in MenuInput) (Menu, error) {
	return scanMenu(s.db.Pgx.QueryRow(ctx,
		`UPDATE authorize.menus SET
		   name = COALESCE(NULLIF($1, ''), name),
		   "order" = COALESCE($2, "order"),
		   uri = COALESCE(NULLIF($3, ''), uri),
		   parent_id = COALESCE($4, parent_id),
		   application_id = COALESCE($5, application_id),
		   active = COALESCE($6, active),
		   permission = COALESCE($7, permission),
		   icon = COALESCE($8, icon)
		 WHERE id = $9
		 RETURNING `+menuCols,
		in.Name, in.Order, in.URI, in.ParentID, in.ApplicationID, in.Active, in.Permission, in.Icon, id))
}

func (s *Store) DeleteMenu(ctx context.Context, id int64) error {
	tag, err := s.db.Pgx.Exec(ctx, `DELETE FROM authorize.menus WHERE id = $1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// --- mapping ---

type UserRole struct {
	RoleID    int64  `json:"role_id"`
	RoleName  string `json:"role_name"`
	ModelType string `json:"model_type"`
	ModelID   int64  `json:"model_id"`
}

func (s *Store) ListUserRoles(ctx context.Context, userID int64) ([]UserRole, error) {
	rows, err := s.db.Pgx.Query(ctx,
		`SELECT r.id, r.name, mhr.model_type, mhr.model_id
		 FROM authorize.model_has_roles mhr
		 JOIN authorize.roles r ON r.id = mhr.role_id
		 WHERE mhr.model_id = $1 AND mhr.model_type = 'tbl_user'
		 ORDER BY r.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserRole
	for rows.Next() {
		var ur UserRole
		if err := rows.Scan(&ur.RoleID, &ur.RoleName, &ur.ModelType, &ur.ModelID); err != nil {
			return nil, err
		}
		out = append(out, ur)
	}
	return out, rows.Err()
}

func (s *Store) AssignUserRole(ctx context.Context, userID, roleID int64) error {
	tag, err := s.db.Pgx.Exec(ctx,
		`INSERT INTO authorize.model_has_roles (role_id, model_type, model_id)
		 SELECT $1::bigint, 'tbl_user', $2::bigint
		 WHERE EXISTS (SELECT 1 FROM authorize.roles WHERE id = $1::bigint)
		   AND EXISTS (SELECT 1 FROM authorize.tbl_user WHERE id_user = $2::bigint)`, roleID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errTargetMissing
	}
	return nil
}

func (s *Store) RemoveUserRole(ctx context.Context, userID, roleID int64) error {
	tag, err := s.db.Pgx.Exec(ctx,
		`DELETE FROM authorize.model_has_roles WHERE role_id = $1 AND model_id = $2 AND model_type = 'tbl_user'`,
		roleID, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

type RolePermission struct {
	PermissionID   int64  `json:"permission_id"`
	PermissionName string `json:"permission_name"`
	RoleID         int64  `json:"role_id"`
	RoleName       string `json:"role_name"`
}

func (s *Store) ListRolePermissions(ctx context.Context, roleID int64) ([]RolePermission, error) {
	rows, err := s.db.Pgx.Query(ctx,
		`SELECT p.id, p.name, r.id, r.name
		 FROM authorize.role_has_permissions rhp
		 JOIN authorize.permissions p ON p.id = rhp.permission_id
		 JOIN authorize.roles r ON r.id = rhp.role_id
		 WHERE rhp.role_id = $1
		 ORDER BY p.id`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RolePermission
	for rows.Next() {
		var rp RolePermission
		if err := rows.Scan(&rp.PermissionID, &rp.PermissionName, &rp.RoleID, &rp.RoleName); err != nil {
			return nil, err
		}
		out = append(out, rp)
	}
	return out, rows.Err()
}

func (s *Store) AssignRolePermission(ctx context.Context, roleID, permissionID int64) error {
	tag, err := s.db.Pgx.Exec(ctx,
		`INSERT INTO authorize.role_has_permissions (role_id, permission_id)
		 SELECT $1::bigint, $2::bigint
		 WHERE EXISTS (SELECT 1 FROM authorize.roles WHERE id = $1::bigint)
		   AND EXISTS (SELECT 1 FROM authorize.permissions WHERE id = $2::bigint)`, roleID, permissionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errTargetMissing
	}
	return nil
}

func (s *Store) RemoveRolePermission(ctx context.Context, roleID, permissionID int64) error {
	tag, err := s.db.Pgx.Exec(ctx,
		`DELETE FROM authorize.role_has_permissions WHERE role_id = $1 AND permission_id = $2`,
		roleID, permissionID)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
