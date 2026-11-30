package salary_component

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// Store menyimpan logika CRUD tabel ref.salary_*.
type Store struct {
	db *database.Pool
}

// NewStore membuat Store baru.
func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// shortcut: created_by/updated_by diisi uuid acak karena authorize.tbl_user masih pakai id integer;
// ganti dengan uuid user asli setelah tabel user dimigrasi.

func one[T any](rows pgx.Rows, err error) (T, error) {
	var zero T
	if err != nil {
		return zero, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[T])
}

const salaryComponentCols = `id, component_code, component_name, category_id, component_type,
	calculation_method, payment_nature, default_percentage, percentage_basis, formula_expression,
	calculation_config, scope_description, is_taxable, is_health_bpjs_base, is_labor_bpjs_base,
	is_prorata, is_system, is_active, slip_order, notes, effective_from, effective_to,
	created_at, updated_at`

type SalaryComponent struct {
	ID                string     `db:"id" json:"id"`
	ComponentCode     string     `db:"component_code" json:"component_code"`
	ComponentName     string     `db:"component_name" json:"component_name"`
	CategoryID        *string    `db:"category_id" json:"category_id"`
	ComponentType     string     `db:"component_type" json:"component_type"`
	CalculationMethod string     `db:"calculation_method" json:"calculation_method"`
	PaymentNature     string     `db:"payment_nature" json:"payment_nature"`
	DefaultPercentage *float64   `db:"default_percentage" json:"default_percentage"`
	PercentageBasis   *string    `db:"percentage_basis" json:"percentage_basis"`
	FormulaExpression *string    `db:"formula_expression" json:"formula_expression"`
	CalculationConfig any        `db:"calculation_config" json:"calculation_config"`
	ScopeDescription  *string    `db:"scope_description" json:"scope_description"`
	IsTaxable         bool       `db:"is_taxable" json:"is_taxable"`
	IsHealthBpjsBase  bool       `db:"is_health_bpjs_base" json:"is_health_bpjs_base"`
	IsLaborBpjsBase   bool       `db:"is_labor_bpjs_base" json:"is_labor_bpjs_base"`
	IsProrata         bool       `db:"is_prorata" json:"is_prorata"`
	IsSystem          bool       `db:"is_system" json:"is_system"`
	IsActive          bool       `db:"is_active" json:"is_active"`
	SlipOrder         int16      `db:"slip_order" json:"slip_order"`
	Notes             *string    `db:"notes" json:"notes"`
	EffectiveFrom     time.Time  `db:"effective_from" json:"effective_from"`
	EffectiveTo       *time.Time `db:"effective_to" json:"effective_to"`
	CreatedAt         time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at" json:"updated_at"`
}

// SalaryComponentInput dipakai untuk create (field wajib divalidasi) dan update (partial).
type SalaryComponentInput struct {
	ComponentCode     string          `json:"component_code"`
	ComponentName     string          `json:"component_name"`
	CategoryID        *string         `json:"category_id"`
	ComponentType     string          `json:"component_type"`
	CalculationMethod string          `json:"calculation_method"`
	PaymentNature     string          `json:"payment_nature"`
	DefaultPercentage *float64        `json:"default_percentage"`
	PercentageBasis   *string         `json:"percentage_basis"`
	FormulaExpression *string         `json:"formula_expression"`
	CalculationConfig json.RawMessage `json:"calculation_config"`
	ScopeDescription  *string         `json:"scope_description"`
	IsTaxable         *bool           `json:"is_taxable"`
	IsHealthBpjsBase  *bool           `json:"is_health_bpjs_base"`
	IsLaborBpjsBase   *bool           `json:"is_labor_bpjs_base"`
	IsProrata         *bool           `json:"is_prorata"`
	IsSystem          *bool           `json:"is_system"`
	IsActive          *bool           `json:"is_active"`
	SlipOrder         *int16          `json:"slip_order"`
	Notes             *string         `json:"notes"`
	EffectiveFrom     *string         `json:"effective_from"`
	EffectiveTo       *string         `json:"effective_to"`
}

func (in SalaryComponentInput) args() []any {
	var cfg []byte
	if len(in.CalculationConfig) > 0 {
		cfg = []byte(in.CalculationConfig)
	}
	return []any{
		in.ComponentCode, in.ComponentName, in.CategoryID, in.ComponentType,
		in.CalculationMethod, in.PaymentNature, in.DefaultPercentage, in.PercentageBasis,
		in.FormulaExpression, cfg, in.ScopeDescription, in.IsTaxable, in.IsHealthBpjsBase,
		in.IsLaborBpjsBase, in.IsProrata, in.IsSystem, in.IsActive, in.SlipOrder, in.Notes,
		in.EffectiveFrom, in.EffectiveTo,
	}
}

func (s *Store) ListSalaryComponents(ctx context.Context, isActive *bool, categoryID string) ([]SalaryComponent, error) {
	q := `SELECT ` + salaryComponentCols + ` FROM ref.salary_components WHERE deleted_at IS NULL`
	args := []any{}
	if isActive != nil {
		args = append(args, *isActive)
		q += fmt.Sprintf(" AND is_active = $%d", len(args))
	}
	if categoryID != "" {
		args = append(args, categoryID)
		q += fmt.Sprintf(" AND category_id = $%d", len(args))
	}
	q += " ORDER BY component_code"

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[SalaryComponent])
}

func (s *Store) GetSalaryComponent(ctx context.Context, id string) (SalaryComponent, error) {
	return one[SalaryComponent](s.db.Pgx.Query(ctx,
		`SELECT `+salaryComponentCols+` FROM ref.salary_components WHERE id = $1 AND deleted_at IS NULL`, id))
}

func (s *Store) CreateSalaryComponent(ctx context.Context, in SalaryComponentInput) (SalaryComponent, error) {
	q := `INSERT INTO ref.salary_components (
		component_code, component_name, category_id, component_type, calculation_method,
		payment_nature, default_percentage, percentage_basis, formula_expression, calculation_config,
		scope_description, is_taxable, is_health_bpjs_base, is_labor_bpjs_base, is_prorata,
		is_system, is_active, slip_order, notes, effective_from, effective_to, created_by
	) VALUES (
		$1, $2, $3, $4, COALESCE(NULLIF($5, ''), 'FIXED_AMOUNT'),
		COALESCE(NULLIF($6, ''), 'FIXED'), $7, $8, $9, COALESCE($10::jsonb, '{}'::jsonb),
		$11, COALESCE($12, true), COALESCE($13, false), COALESCE($14, false), COALESCE($15, false),
		COALESCE($16, false), COALESCE($17, true), COALESCE($18, 100), $19, $20::date, $21::date,
		gen_random_uuid()
	) RETURNING ` + salaryComponentCols
	return one[SalaryComponent](s.db.Pgx.Query(ctx, q, in.args()...))
}

func (s *Store) UpdateSalaryComponent(ctx context.Context, id string, in SalaryComponentInput) (SalaryComponent, error) {
	q := `UPDATE ref.salary_components SET
		component_code = COALESCE(NULLIF($1, ''), component_code),
		component_name = COALESCE(NULLIF($2, ''), component_name),
		category_id = COALESCE($3, category_id),
		component_type = COALESCE(NULLIF($4, ''), component_type),
		calculation_method = COALESCE(NULLIF($5, ''), calculation_method),
		payment_nature = COALESCE(NULLIF($6, ''), payment_nature),
		default_percentage = COALESCE($7, default_percentage),
		percentage_basis = COALESCE($8, percentage_basis),
		formula_expression = COALESCE($9, formula_expression),
		calculation_config = COALESCE($10::jsonb, calculation_config),
		scope_description = COALESCE($11, scope_description),
		is_taxable = COALESCE($12, is_taxable),
		is_health_bpjs_base = COALESCE($13, is_health_bpjs_base),
		is_labor_bpjs_base = COALESCE($14, is_labor_bpjs_base),
		is_prorata = COALESCE($15, is_prorata),
		is_system = COALESCE($16, is_system),
		is_active = COALESCE($17, is_active),
		slip_order = COALESCE($18, slip_order),
		notes = COALESCE($19, notes),
		effective_from = COALESCE($20::date, effective_from),
		effective_to = COALESCE($21::date, effective_to),
		updated_at = now(), updated_by = gen_random_uuid()
	WHERE id = $22 AND deleted_at IS NULL RETURNING ` + salaryComponentCols
	return one[SalaryComponent](s.db.Pgx.Query(ctx, q, append(in.args(), id)...))
}

func (s *Store) DeleteSalaryComponent(ctx context.Context, id string) error {
	tag, err := s.db.Pgx.Exec(ctx,
		`UPDATE ref.salary_components SET deleted_at = now(), deleted_by = gen_random_uuid() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

const salaryComponentCategoryCols = `id, category_code, category_name, notes, created_at, updated_at`

type SalaryComponentCategory struct {
	ID           string    `db:"id" json:"id"`
	CategoryCode string    `db:"category_code" json:"category_code"`
	CategoryName string    `db:"category_name" json:"category_name"`
	Notes        *string   `db:"notes" json:"notes"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type SalaryComponentCategoryInput struct {
	CategoryCode string  `json:"category_code"`
	CategoryName string  `json:"category_name"`
	Notes        *string `json:"notes"`
}

func (s *Store) ListSalaryComponentCategories(ctx context.Context) ([]SalaryComponentCategory, error) {
	rows, err := s.db.Pgx.Query(ctx,
		`SELECT `+salaryComponentCategoryCols+` FROM ref.salary_component_categories WHERE deleted_at IS NULL ORDER BY category_code`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[SalaryComponentCategory])
}

func (s *Store) GetSalaryComponentCategory(ctx context.Context, id string) (SalaryComponentCategory, error) {
	return one[SalaryComponentCategory](s.db.Pgx.Query(ctx,
		`SELECT `+salaryComponentCategoryCols+` FROM ref.salary_component_categories WHERE id = $1 AND deleted_at IS NULL`, id))
}

func (s *Store) CreateSalaryComponentCategory(ctx context.Context, in SalaryComponentCategoryInput) (SalaryComponentCategory, error) {
	q := `INSERT INTO ref.salary_component_categories (category_code, category_name, notes, created_by)
		VALUES ($1, $2, $3, gen_random_uuid()) RETURNING ` + salaryComponentCategoryCols
	return one[SalaryComponentCategory](s.db.Pgx.Query(ctx, q,
		in.CategoryCode, in.CategoryName, in.Notes))
}

func (s *Store) UpdateSalaryComponentCategory(ctx context.Context, id string, in SalaryComponentCategoryInput) (SalaryComponentCategory, error) {
	q := `UPDATE ref.salary_component_categories SET
		category_code = COALESCE(NULLIF($1, ''), category_code),
		category_name = COALESCE(NULLIF($2, ''), category_name),
		notes = COALESCE($3, notes),
		updated_at = now(), updated_by = gen_random_uuid()
	WHERE id = $4 AND deleted_at IS NULL RETURNING ` + salaryComponentCategoryCols
	return one[SalaryComponentCategory](s.db.Pgx.Query(ctx, q,
		in.CategoryCode, in.CategoryName, in.Notes, id))
}

func (s *Store) DeleteSalaryComponentCategory(ctx context.Context, id string) error {
	tag, err := s.db.Pgx.Exec(ctx,
		`UPDATE ref.salary_component_categories SET deleted_at = now(), deleted_by = gen_random_uuid() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

const salaryComponentRuleCols = `id, salary_component_id, rule_key, rule_value, notes,
	effective_from, effective_to, created_at, updated_at`

type SalaryComponentRule struct {
	ID                string     `db:"id" json:"id"`
	SalaryComponentID string     `db:"salary_component_id" json:"salary_component_id"`
	RuleKey           string     `db:"rule_key" json:"rule_key"`
	RuleValue         string     `db:"rule_value" json:"rule_value"`
	Notes             *string    `db:"notes" json:"notes"`
	EffectiveFrom     time.Time  `db:"effective_from" json:"effective_from"`
	EffectiveTo       *time.Time `db:"effective_to" json:"effective_to"`
	CreatedAt         time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at" json:"updated_at"`
}

type SalaryComponentRuleInput struct {
	SalaryComponentID string  `json:"salary_component_id"`
	RuleKey           string  `json:"rule_key"`
	RuleValue         string  `json:"rule_value"`
	Notes             *string `json:"notes"`
	EffectiveFrom     *string `json:"effective_from"`
	EffectiveTo       *string `json:"effective_to"`
}

func (s *Store) ListSalaryComponentRules(ctx context.Context, componentID string) ([]SalaryComponentRule, error) {
	q := `SELECT ` + salaryComponentRuleCols + ` FROM ref.salary_component_rules WHERE deleted_at IS NULL`
	args := []any{}
	if componentID != "" {
		args = append(args, componentID)
		q += " AND salary_component_id = $1"
	}
	q += " ORDER BY effective_from DESC, rule_key"

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[SalaryComponentRule])
}

func (s *Store) GetSalaryComponentRule(ctx context.Context, id string) (SalaryComponentRule, error) {
	return one[SalaryComponentRule](s.db.Pgx.Query(ctx,
		`SELECT `+salaryComponentRuleCols+` FROM ref.salary_component_rules WHERE id = $1 AND deleted_at IS NULL`, id))
}

func (s *Store) CreateSalaryComponentRule(ctx context.Context, in SalaryComponentRuleInput) (SalaryComponentRule, error) {
	q := `INSERT INTO ref.salary_component_rules
		(salary_component_id, rule_key, rule_value, notes, effective_from, effective_to, created_by)
		VALUES ($1, $2, $3, $4, $5::date, $6::date, gen_random_uuid()) RETURNING ` + salaryComponentRuleCols
	return one[SalaryComponentRule](s.db.Pgx.Query(ctx, q,
		in.SalaryComponentID, in.RuleKey, in.RuleValue, in.Notes, in.EffectiveFrom, in.EffectiveTo))
}

func (s *Store) UpdateSalaryComponentRule(ctx context.Context, id string, in SalaryComponentRuleInput) (SalaryComponentRule, error) {
	q := `UPDATE ref.salary_component_rules SET
		salary_component_id = COALESCE(NULLIF($1, '')::uuid, salary_component_id),
		rule_key = COALESCE(NULLIF($2, ''), rule_key),
		rule_value = COALESCE(NULLIF($3, ''), rule_value),
		notes = COALESCE($4, notes),
		effective_from = COALESCE($5::date, effective_from),
		effective_to = COALESCE($6::date, effective_to),
		updated_at = now(), updated_by = gen_random_uuid()
	WHERE id = $7 AND deleted_at IS NULL RETURNING ` + salaryComponentRuleCols
	return one[SalaryComponentRule](s.db.Pgx.Query(ctx, q,
		in.SalaryComponentID, in.RuleKey, in.RuleValue, in.Notes, in.EffectiveFrom, in.EffectiveTo, id))
}

func (s *Store) DeleteSalaryComponentRule(ctx context.Context, id string) error {
	tag, err := s.db.Pgx.Exec(ctx,
		`UPDATE ref.salary_component_rules SET deleted_at = now(), deleted_by = gen_random_uuid() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
