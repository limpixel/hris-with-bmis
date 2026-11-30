package refdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

var (
	errNoFields = errors.New("no fields to update")
	errBadParam = errors.New("invalid parameter")
	errBadBody  = errors.New("invalid body")
)

type Store struct {
	db *database.Pool
}

func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// projection mengubah kolom jadi bentuk JSON-friendly: uuid/date/time/json jadi text,
// numeric jadi float8, timestamptz dibiarkan (pgx mengembalikan time.Time).
func (t Table) projection() string {
	parts := []string{"id::text AS id"}
	for _, f := range t.Fields {
		expr := f.Name
		switch f.Kind {
		case KUUID, KDate, KTime, KJSON:
			expr = f.Name + "::text"
		case KNum:
			expr = f.Name + "::float8"
		}
		parts = append(parts, expr+" AS "+f.Name)
	}
	if t.SoftDelete {
		parts = append(parts, "created_at", "updated_at")
	}
	return strings.Join(parts, ", ")
}

func (t Table) jsonColumns() map[string]bool {
	m := map[string]bool{}
	for _, f := range t.Fields {
		if f.Kind == KJSON {
			m[f.Name] = true
		}
	}
	return m
}

func scanRows(rows pgx.Rows, t Table) ([]map[string]any, error) {
	defer rows.Close()
	jsonCols := t.jsonColumns()
	fields := rows.FieldDescriptions()
	var out []map[string]any
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		m := make(map[string]any, len(vals))
		for i, fd := range fields {
			v := vals[i]
			if jsonCols[fd.Name] && v != nil {
				if s, ok := v.(string); ok {
					v = json.RawMessage(s)
				}
			}
			m[fd.Name] = v
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) List(ctx context.Context, t Table, filters map[string]string) ([]map[string]any, error) {
	q := "SELECT " + t.projection() + " FROM ref." + t.Name
	where := []string{}
	args := []any{}
	if t.SoftDelete {
		where = append(where, "deleted_at IS NULL")
	}
	for name, val := range filters {
		f, ok := t.field(name)
		if !ok {
			continue
		}
		v, err := parseFilter(f.Kind, val)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", errBadParam, name)
		}
		args = append(args, v)
		where = append(where, fmt.Sprintf("%s = $%d", name, len(args)))
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY id"

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, t)
}

func (s *Store) Get(ctx context.Context, t Table, id string) (map[string]any, error) {
	q := "SELECT " + t.projection() + " FROM ref." + t.Name + " WHERE id = $1"
	if t.SoftDelete {
		q += " AND deleted_at IS NULL"
	}
	rows, err := s.db.Pgx.Query(ctx, q, id)
	if err != nil {
		return nil, err
	}
	list, err := scanRows(rows, t)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, pgx.ErrNoRows
	}
	return list[0], nil
}

func (s *Store) Create(ctx context.Context, t Table, body map[string]json.RawMessage) (map[string]any, error) {
	cols := []string{"id"}
	vals := []string{"gen_random_uuid()"}
	args := []any{}
	for _, f := range t.Fields {
		raw, ok := body[f.Name]
		if !ok {
			continue
		}
		v, err := decodeValue(f.Kind, raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", errBadBody, f.Name, err)
		}
		args = append(args, v)
		cols = append(cols, f.Name)
		vals = append(vals, placeholder(f.Kind, len(args)))
	}
	if t.SoftDelete {
		cols = append(cols, "created_by")
		vals = append(vals, "gen_random_uuid()")
	}
	q := fmt.Sprintf("INSERT INTO ref.%s (%s) VALUES (%s) RETURNING %s",
		t.Name, strings.Join(cols, ", "), strings.Join(vals, ", "), t.projection())
	return s.one(ctx, t, q, args...)
}

func (s *Store) Update(ctx context.Context, t Table, id string, body map[string]json.RawMessage) (map[string]any, error) {
	sets := []string{}
	args := []any{}
	for _, f := range t.Fields {
		raw, ok := body[f.Name]
		if !ok {
			continue
		}
		v, err := decodeValue(f.Kind, raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", errBadBody, f.Name, err)
		}
		args = append(args, v)
		sets = append(sets, f.Name+" = "+placeholder(f.Kind, len(args)))
	}
	if len(sets) == 0 {
		return nil, errNoFields
	}
	if t.SoftDelete {
		sets = append(sets, "updated_at = now()", "updated_by = gen_random_uuid()")
	}
	args = append(args, id)
	q := fmt.Sprintf("UPDATE ref.%s SET %s WHERE id = $%d",
		t.Name, strings.Join(sets, ", "), len(args))
	if t.SoftDelete {
		q += " AND deleted_at IS NULL"
	}
	q += " RETURNING " + t.projection()
	return s.one(ctx, t, q, args...)
}

func (s *Store) Delete(ctx context.Context, t Table, id string) error {
	var q string
	if t.SoftDelete {
		q = "UPDATE ref." + t.Name + " SET deleted_at = now(), deleted_by = gen_random_uuid() WHERE id = $1 AND deleted_at IS NULL"
	} else {
		q = "DELETE FROM ref." + t.Name + " WHERE id = $1"
	}
	tag, err := s.db.Pgx.Exec(ctx, q, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) one(ctx context.Context, t Table, q string, args ...any) (map[string]any, error) {
	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	list, err := scanRows(rows, t)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, pgx.ErrNoRows
	}
	return list[0], nil
}

func placeholder(k Kind, n int) string {
	switch k {
	case KDate:
		return fmt.Sprintf("$%d::date", n)
	case KTime:
		return fmt.Sprintf("$%d::time", n)
	case KTimestamp:
		return fmt.Sprintf("$%d::timestamptz", n)
	case KJSON:
		return fmt.Sprintf("$%d::jsonb", n)
	default:
		return fmt.Sprintf("$%d", n)
	}
}

func decodeValue(k Kind, raw json.RawMessage) (any, error) {
	if string(raw) == "null" {
		return nil, nil
	}
	switch k {
	case KText, KUUID, KDate, KTime, KTimestamp:
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("expected string: %w", err)
		}
		return s, nil
	case KInt:
		var n int64
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, fmt.Errorf("expected integer: %w", err)
		}
		return n, nil
	case KNum:
		var n float64
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, fmt.Errorf("expected number: %w", err)
		}
		return n, nil
	case KBool:
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return nil, fmt.Errorf("expected boolean: %w", err)
		}
		return b, nil
	case KJSON:
		if !json.Valid(raw) {
			return nil, errors.New("invalid json")
		}
		return []byte(raw), nil
	}
	return nil, errors.New("unsupported kind")
}

func parseFilter(k Kind, val string) (any, error) {
	switch k {
	case KBool:
		return strconv.ParseBool(val)
	case KInt:
		return strconv.ParseInt(val, 10, 64)
	case KNum:
		return strconv.ParseFloat(val, 64)
	default:
		return val, nil
	}
}
