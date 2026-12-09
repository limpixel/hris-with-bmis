package payroll

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

var (
	// ErrNotFound means the payroll run does not exist.
	ErrNotFound = errors.New("payroll run not found")
	// ErrRunLocked means the run has already moved past calculation.
	ErrRunLocked = errors.New("payroll run is not editable")
	// ErrPeriodLocked means the payroll period is closed.
	ErrPeriodLocked = errors.New("payroll period is locked")
	// ErrNoEmployees means the run scope matched no active employee.
	ErrNoEmployees = errors.New("no employees in run scope")
	// ErrNoPayAssignment means an employee has no approved active pay setup.
	ErrNoPayAssignment = errors.New("employee has no approved active pay assignment")
	// ErrNoBPJSRate means the rate table has no row for the period.
	ErrNoBPJSRate = errors.New("no applicable BPJS rate")
)

// Store calculates and persists payroll runs.
type Store struct {
	db *database.Pool
}

// NewStore creates a Store.
func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

type runContext struct {
	ID            string
	PeriodID      string
	BatchCode     string
	Status        string
	ScopeType     string
	ScopeOfficeID string
	RunParameters string
	PeriodCode    string
	PeriodYear    int
	PeriodMonth   int
	PeriodStart   time.Time
	PeriodEnd     time.Time
	PeriodStatus  string
}

type employee struct {
	ID     string
	Number string
	Name   string
}

type payAssignment struct {
	ID         string
	BaseSalary float64
}

type attendanceSummary struct {
	Normal    int
	Effective int
}

type componentRow struct {
	SourceID          string
	ComponentID       string
	Code              string
	Name              string
	Type              string
	Amount            float64
	Percentage        float64
	CalculationMethod string
	IsTaxable         bool
	IsHealthBase      bool
	IsLaborBase       bool
	IsProrata         bool
	IsSystem          bool
	SlipOrder         int
	SourceSystem      string
}

type bankSnapshot struct {
	ID     string
	Masked string
}

// ItemSummary is one calculated employee in the API response.
type ItemSummary struct {
	ID              string  `json:"id"`
	EmployeeID      string  `json:"employee_id"`
	Code            string  `json:"employee_code"`
	Name            string  `json:"employee_name"`
	GrossPay        float64 `json:"gross_pay"`
	EmployeeBPJS    float64 `json:"employee_bpjs"`
	IncomeTax       float64 `json:"income_tax"`
	TotalDeductions float64 `json:"total_deductions"`
	NetPay          float64 `json:"net_pay"`
}

// Summary is the result of a calculation request.
type Summary struct {
	RunID           string        `json:"run_id"`
	Status          string        `json:"status"`
	EmployeeCount   int           `json:"employee_count"`
	TotalGrossPay   float64       `json:"total_gross_pay"`
	TotalDeductions float64       `json:"total_deductions"`
	TotalIncomeTax  float64       `json:"total_income_tax"`
	TotalNetPay     float64       `json:"total_net_pay"`
	Items           []ItemSummary `json:"items"`
}

// CalculateRun calculates every employee in a draft run, replaces any previous
// draft result, and stores the new items and totals in one transaction.
func (s *Store) CalculateRun(ctx context.Context, runID string) (Summary, error) {
	tx, err := s.db.Pgx.Begin(ctx)
	if err != nil {
		return Summary{}, fmt.Errorf("begin payroll transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	run, err := s.loadRun(ctx, tx, runID)
	if err != nil {
		return Summary{}, err
	}
	if !editableRunStatus(run.Status) {
		return Summary{}, ErrRunLocked
	}
	if strings.EqualFold(run.PeriodStatus, "CLOSED") || strings.EqualFold(run.PeriodStatus, "LOCKED") {
		return Summary{}, ErrPeriodLocked
	}

	locked, err := s.hasDownstreamData(ctx, tx, run.ID)
	if err != nil {
		return Summary{}, err
	}
	if locked {
		return Summary{}, ErrRunLocked
	}

	employees, err := s.loadEmployees(ctx, tx, run)
	if err != nil {
		return Summary{}, err
	}
	if len(employees) == 0 {
		return Summary{}, ErrNoEmployees
	}

	if err := deleteRunItems(ctx, tx, run.ID); err != nil {
		return Summary{}, err
	}

	summary := Summary{RunID: run.ID, Status: "CALCULATED", Items: make([]ItemSummary, 0, len(employees))}
	for _, emp := range employees {
		item, err := s.calculateEmployee(ctx, tx, run, emp)
		if err != nil {
			return Summary{}, fmt.Errorf("employee %s: %w", emp.Number, err)
		}
		summary.Items = append(summary.Items, item)
		summary.TotalGrossPay += item.GrossPay
		summary.TotalDeductions += item.TotalDeductions
		summary.TotalIncomeTax += item.IncomeTax
		summary.TotalNetPay += item.NetPay
	}
	summary.EmployeeCount = len(summary.Items)
	summary.TotalGrossPay = Round2(summary.TotalGrossPay)
	summary.TotalDeductions = Round2(summary.TotalDeductions)
	summary.TotalIncomeTax = Round2(summary.TotalIncomeTax)
	summary.TotalNetPay = Round2(summary.TotalNetPay)

	if _, err := tx.Exec(ctx, `
		UPDATE payroll.payroll_runs
		SET status = 'CALCULATED',
		    processed_employee_count = $2,
		    total_gross_pay = $3,
		    total_deductions = $4,
		    total_income_tax = $5,
		    total_net_pay = $6,
		    current_step = 7,
		    pipeline_stage = 'COMPLETED',
		    started_at = COALESCE(started_at, now()),
		    completed_at = now(),
		    updated_at = now()
		WHERE id = $1::uuid`,
		run.ID, summary.EmployeeCount, summary.TotalGrossPay, summary.TotalDeductions,
		summary.TotalIncomeTax, summary.TotalNetPay); err != nil {
		return Summary{}, fmt.Errorf("update payroll run: %w", err)
	}

	details, err := json.Marshal(map[string]any{"employees": summary.EmployeeCount})
	if err != nil {
		return Summary{}, fmt.Errorf("marshal run log: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO payroll.payroll_run_logs
			(payroll_run_id, event_type, log_level, step, message, details)
		VALUES ($1::uuid, 'CALCULATED', 'INFO', 7, 'Payroll calculated', $2::jsonb)`,
		run.ID, string(details)); err != nil {
		return Summary{}, fmt.Errorf("write run log: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Summary{}, fmt.Errorf("commit payroll: %w", err)
	}
	return summary, nil
}

func editableRunStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "DRAFT", "CALCULATING":
		return true
	default:
		return false
	}
}

func (s *Store) loadRun(ctx context.Context, tx pgx.Tx, id string) (runContext, error) {
	var run runContext
	err := tx.QueryRow(ctx, `
		SELECT r.id::text, r.payroll_period_id::text, COALESCE(r.batch_code, ''), r.status,
		       r.scope_type, COALESCE(r.scope_office_id::text, ''),
		       COALESCE(r.run_parameters, '{}'::jsonb)::text,
		       p.period_code, p.year, p.month, p.period_start, p.period_end, p.status
		FROM payroll.payroll_runs r
		JOIN payroll.payroll_periods p ON p.id = r.payroll_period_id
		WHERE r.id = $1::uuid AND r.deleted_at IS NULL
		FOR UPDATE OF r`, id).
		Scan(&run.ID, &run.PeriodID, &run.BatchCode, &run.Status, &run.ScopeType,
			&run.ScopeOfficeID, &run.RunParameters, &run.PeriodCode, &run.PeriodYear,
			&run.PeriodMonth, &run.PeriodStart, &run.PeriodEnd, &run.PeriodStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return runContext{}, ErrNotFound
	}
	if err != nil {
		return runContext{}, fmt.Errorf("load payroll run: %w", err)
	}
	return run, nil
}

func (s *Store) hasDownstreamData(ctx context.Context, tx pgx.Tx, runID string) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM payroll.payslips ps
			JOIN payroll.payroll_items pi ON pi.id = ps.payroll_item_id
			WHERE pi.payroll_run_id = $1::uuid
		) OR EXISTS (
			SELECT 1
			FROM payroll.payment_transactions pt
			JOIN payroll.payroll_items pi ON pi.id = pt.payroll_item_id
			WHERE pi.payroll_run_id = $1::uuid
		)`, runID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check payroll downstream data: %w", err)
	}
	return exists, nil
}

func (s *Store) loadEmployees(ctx context.Context, tx pgx.Tx, run runContext) ([]employee, error) {
	query := `
		SELECT e.id::text, COALESCE(e.employee_number, ''), COALESCE(p.full_name, '')
		FROM master.employees e
		LEFT JOIN master.people p ON p.id = e.person_id
		WHERE e.start_date <= $2::date
		  AND (e.end_date IS NULL OR e.end_date >= $1::date)`
	args := []any{run.PeriodStart, run.PeriodEnd}

	switch strings.ToUpper(strings.TrimSpace(run.ScopeType)) {
	case "SELECTED_EMPLOYEES":
		var params struct {
			EmployeeIDs []string `json:"employee_ids"`
		}
		if run.RunParameters != "" {
			if err := json.Unmarshal([]byte(run.RunParameters), &params); err != nil {
				return nil, fmt.Errorf("decode run_parameters: %w", err)
			}
		}
		if len(params.EmployeeIDs) == 0 {
			return nil, ErrNoEmployees
		}
		args = append(args, params.EmployeeIDs)
		query += fmt.Sprintf(" AND e.id = ANY($%d::uuid[])", len(args))
	default:
		if run.ScopeOfficeID != "" {
			args = append(args, run.ScopeOfficeID)
			query += fmt.Sprintf(`
				AND EXISTS (
					SELECT 1 FROM master.employment_assignments ea
					WHERE ea.employee_id = e.id
					  AND ea.office_id = $%d::uuid
					  AND ea.valid_from <= $2::date
					  AND (ea.valid_to IS NULL OR ea.valid_to >= $1::date)
				)`, len(args))
		}
	}
	query += " ORDER BY e.employee_number, e.id"

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list payroll employees: %w", err)
	}
	defer rows.Close()
	var out []employee
	for rows.Next() {
		var e employee
		if err := rows.Scan(&e.ID, &e.Number, &e.Name); err != nil {
			return nil, fmt.Errorf("scan payroll employee: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func deleteRunItems(ctx context.Context, tx pgx.Tx, runID string) error {
	itemIDs := `SELECT id FROM payroll.payroll_items WHERE payroll_run_id = $1::uuid`
	lineIDs := `SELECT id FROM payroll.payroll_item_lines WHERE payroll_item_id IN (` + itemIDs + `)`
	statements := []string{
		`UPDATE payroll.employee_loan_installments SET payroll_item_line_id = NULL WHERE payroll_item_line_id IN (` + lineIDs + `)`,
		`DELETE FROM payroll.payroll_item_adjustments WHERE payroll_item_id IN (` + itemIDs + `)`,
		`DELETE FROM payroll.payroll_item_tax_details WHERE payroll_item_id IN (` + itemIDs + `)`,
		`DELETE FROM payroll.payroll_item_social_security_details WHERE payroll_item_id IN (` + itemIDs + `)`,
		`DELETE FROM payroll.payroll_item_lines WHERE payroll_item_id IN (` + itemIDs + `)`,
		`DELETE FROM payroll.payroll_items WHERE payroll_run_id = $1::uuid`,
	}
	for _, q := range statements {
		if _, err := tx.Exec(ctx, q, runID); err != nil {
			return fmt.Errorf("clear previous payroll items: %w", err)
		}
	}
	return nil
}

func (s *Store) calculateEmployee(ctx context.Context, tx pgx.Tx, run runContext, emp employee) (ItemSummary, error) {
	pay, err := s.loadPayAssignment(ctx, tx, emp.ID, run.PeriodStart, run.PeriodEnd)
	if err != nil {
		return ItemSummary{}, err
	}
	attendance, err := s.loadAttendance(ctx, tx, emp.ID, run.PeriodID)
	if err != nil {
		return ItemSummary{}, err
	}
	baseLine, err := s.loadBasicComponent(ctx, tx, run.PeriodEnd)
	if err != nil {
		return ItemSummary{}, err
	}
	fixed, deductions, err := s.loadFixedComponents(ctx, tx, emp.ID, run.PeriodStart, run.PeriodEnd, pay.BaseSalary)
	if err != nil {
		return ItemSummary{}, err
	}
	variable, variableDeductions, err := s.loadVariableComponents(ctx, tx, emp.ID, run.PeriodID)
	if err != nil {
		return ItemSummary{}, err
	}
	deductions = append(deductions, variableDeductions...)
	bpjs, err := s.loadBPJS(ctx, tx, emp.ID, run.PeriodStart, run.PeriodEnd)
	if err != nil {
		return ItemSummary{}, err
	}
	taxProfile, terRates, progressive, jobExpense, err := s.loadTax(ctx, tx, emp.ID, run)
	if err != nil {
		return ItemSummary{}, err
	}
	loan, err := s.loadLoanDeduction(ctx, tx, emp.ID, run.PeriodID, run.PeriodStart, run.PeriodEnd)
	if err != nil {
		return ItemSummary{}, err
	}

	result, err := Compute(CalcInput{
		BaseSalary:        pay.BaseSalary,
		BaseLine:          baseLine,
		NormalWorkdays:    attendance.Normal,
		EffectiveWorkdays: attendance.Effective,
		FixedEarnings:     fixed,
		VariableEarnings:  variable,
		Deductions:        deductions,
		BPJS:              bpjs,
		TaxProfile:        taxProfile,
		TERRates:          terRates,
		Progressive:       progressive,
		JobExpense:        jobExpense,
		LoanDeduction:     loan,
	})
	if err != nil {
		return ItemSummary{}, err
	}

	bank, err := s.loadBankSnapshot(ctx, tx, emp.ID)
	if err != nil {
		return ItemSummary{}, err
	}
	itemID, err := s.insertItem(ctx, tx, run, emp, bank, result)
	if err != nil {
		return ItemSummary{}, err
	}
	if err := s.insertLines(ctx, tx, itemID, result.Lines); err != nil {
		return ItemSummary{}, err
	}
	if err := s.insertBPJS(ctx, tx, itemID, result.BPJS); err != nil {
		return ItemSummary{}, err
	}
	if err := s.insertTax(ctx, tx, itemID, run, result.Tax); err != nil {
		return ItemSummary{}, err
	}

	return ItemSummary{
		ID:              itemID,
		EmployeeID:      emp.ID,
		Code:            emp.Number,
		Name:            emp.Name,
		GrossPay:        result.GrossPay,
		EmployeeBPJS:    result.EmployeeBPJS,
		IncomeTax:       result.IncomeTax,
		TotalDeductions: result.TotalDeductions,
		NetPay:          result.NetPay,
	}, nil
}

func (s *Store) loadPayAssignment(ctx context.Context, tx pgx.Tx, employeeID string, start, end time.Time) (payAssignment, error) {
	var out payAssignment
	err := tx.QueryRow(ctx, `
		SELECT id::text, COALESCE(base_salary, 0)::float8
		FROM payroll.employee_pay_assignments
		WHERE employee_id = $1::uuid
		  AND approval_status = 'APPROVED'
		  AND assignment_status = 'ACTIVE'
		  AND effective_from <= $3::date
		  AND (effective_to IS NULL OR effective_to >= $2::date)
		  AND deleted_at IS NULL
		ORDER BY effective_from DESC, id
		LIMIT 1`, employeeID, start, end).Scan(&out.ID, &out.BaseSalary)
	if errors.Is(err, pgx.ErrNoRows) {
		return payAssignment{}, ErrNoPayAssignment
	}
	if err != nil {
		return payAssignment{}, fmt.Errorf("load pay assignment: %w", err)
	}
	return out, nil
}

func (s *Store) loadAttendance(ctx context.Context, tx pgx.Tx, employeeID, periodID string) (attendanceSummary, error) {
	var out attendanceSummary
	err := tx.QueryRow(ctx, `
		SELECT normal_workdays, effective_workdays
		FROM payroll.attendance_summaries
		WHERE employee_id = $1::uuid AND payroll_period_id = $2::uuid AND deleted_at IS NULL
		ORDER BY id
		LIMIT 1`, employeeID, periodID).Scan(&out.Normal, &out.Effective)
	if errors.Is(err, pgx.ErrNoRows) {
		return attendanceSummary{}, nil
	}
	if err != nil {
		return attendanceSummary{}, fmt.Errorf("load attendance summary: %w", err)
	}
	return out, nil
}

func (s *Store) loadBasicComponent(ctx context.Context, tx pgx.Tx, effectiveOn time.Time) (*ComponentLine, error) {
	var line ComponentLine
	err := tx.QueryRow(ctx, `
		SELECT id::text, component_code, component_name, component_type,
		       is_taxable, is_health_bpjs_base, is_labor_bpjs_base, COALESCE(slip_order, 100)
		FROM ref.salary_components
		WHERE deleted_at IS NULL AND is_active AND is_system
		  AND UPPER(component_type) = 'EARNING'
		  AND (component_code ILIKE '%BASIC%' OR component_code ILIKE '%POKOK%'
		       OR component_name ILIKE '%gaji pokok%')
		  AND effective_from <= $1::date
		  AND (effective_to IS NULL OR effective_to >= $1::date)
		ORDER BY slip_order, component_code
		LIMIT 1`, effectiveOn).
		Scan(&line.ComponentID, &line.Code, &line.Name, &line.Type,
			&line.IsTaxable, &line.IsHealthBase, &line.IsLaborBase, &line.SlipOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load basic salary component: %w", err)
	}
	return &line, nil
}

func (s *Store) loadFixedComponents(ctx context.Context, tx pgx.Tx, employeeID string, start, end time.Time, baseSalary float64) ([]ComponentLine, []ComponentLine, error) {
	rows, err := tx.Query(ctx, `
		SELECT eca.id::text, sc.id::text, sc.component_code, sc.component_name, sc.component_type,
		       COALESCE(eca.amount, 0)::float8, COALESCE(eca.percentage, 0)::float8,
		       COALESCE(sc.calculation_method, 'FIXED_AMOUNT'),
		       sc.is_taxable, sc.is_health_bpjs_base, sc.is_labor_bpjs_base,
		       sc.is_prorata, sc.is_system, COALESCE(sc.slip_order, 100)
		FROM payroll.employee_component_assignments eca
		JOIN ref.salary_components sc ON sc.id = eca.salary_component_id
		WHERE eca.employee_id = $1::uuid AND eca.is_active
		  AND eca.effective_from <= $3::date
		  AND (eca.effective_to IS NULL OR eca.effective_to >= $2::date)
		  AND eca.deleted_at IS NULL AND sc.deleted_at IS NULL
		ORDER BY sc.slip_order, sc.component_code`, employeeID, start, end)
	if err != nil {
		return nil, nil, fmt.Errorf("list fixed components: %w", err)
	}
	defer rows.Close()

	var earnings, deductions []ComponentLine
	for rows.Next() {
		var row componentRow
		if err := rows.Scan(&row.SourceID, &row.ComponentID, &row.Code, &row.Name, &row.Type,
			&row.Amount, &row.Percentage, &row.CalculationMethod, &row.IsTaxable,
			&row.IsHealthBase, &row.IsLaborBase, &row.IsProrata, &row.IsSystem, &row.SlipOrder); err != nil {
			return nil, nil, fmt.Errorf("scan fixed component: %w", err)
		}
		line, ok := componentLine(row, baseSalary)
		if !ok {
			continue
		}
		if strings.EqualFold(row.Type, "DEDUCTION") {
			deductions = append(deductions, line)
		} else {
			earnings = append(earnings, line)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return earnings, deductions, nil
}

func (s *Store) loadVariableComponents(ctx context.Context, tx pgx.Tx, employeeID, periodID string) ([]ComponentLine, []ComponentLine, error) {
	rows, err := tx.Query(ctx, `
		SELECT eva.id::text, sc.id::text, sc.component_code, sc.component_name, sc.component_type,
		       eva.amount::float8, 0::float8, COALESCE(sc.calculation_method, 'FIXED_AMOUNT'),
		       sc.is_taxable, sc.is_health_bpjs_base, sc.is_labor_bpjs_base,
		       sc.is_prorata, sc.is_system, COALESCE(sc.slip_order, 100), eva.source_system
		FROM payroll.employee_variable_allowances eva
		JOIN ref.salary_components sc ON sc.id = eva.salary_component_id
		WHERE eva.employee_id = $1::uuid AND eva.payroll_period_id = $2::uuid
		  AND eva.approval_status = 'APPROVED'
		  AND eva.deleted_at IS NULL AND sc.deleted_at IS NULL
		ORDER BY sc.slip_order, sc.component_code`, employeeID, periodID)
	if err != nil {
		return nil, nil, fmt.Errorf("list variable components: %w", err)
	}
	defer rows.Close()

	var earnings, deductions []ComponentLine
	for rows.Next() {
		var row componentRow
		if err := rows.Scan(&row.SourceID, &row.ComponentID, &row.Code, &row.Name, &row.Type,
			&row.Amount, &row.Percentage, &row.CalculationMethod, &row.IsTaxable,
			&row.IsHealthBase, &row.IsLaborBase, &row.IsProrata, &row.IsSystem,
			&row.SlipOrder, &row.SourceSystem); err != nil {
			return nil, nil, fmt.Errorf("scan variable component: %w", err)
		}
		line, ok := componentLine(row, 0)
		if !ok {
			continue
		}
		line.SourceTable = "payroll.employee_variable_allowances"
		line.IsOvertime = strings.EqualFold(row.SourceSystem, "K1_OVERTIME")
		if strings.EqualFold(row.Type, "DEDUCTION") {
			deductions = append(deductions, line)
		} else {
			earnings = append(earnings, line)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return earnings, deductions, nil
}

func componentLine(row componentRow, baseSalary float64) (ComponentLine, bool) {
	componentType := strings.ToUpper(strings.TrimSpace(row.Type))
	if componentType != "EARNING" && componentType != "DEDUCTION" {
		return ComponentLine{}, false
	}
	if componentType == "DEDUCTION" && row.IsSystem {
		// BPJS, PPh 21, and loans have their own tables and summary fields.
		return ComponentLine{}, false
	}
	amount := Round2(row.Amount)
	if row.Percentage > 0 {
		amount = Round2(baseSalary * row.Percentage / 100)
	}
	return ComponentLine{
		ComponentID:  row.ComponentID,
		Code:         row.Code,
		Name:         row.Name,
		Type:         componentType,
		Amount:       amount,
		IsTaxable:    row.IsTaxable,
		IsHealthBase: row.IsHealthBase,
		IsLaborBase:  row.IsLaborBase,
		IsProrata:    row.IsProrata,
		IsSystem:     row.IsSystem,
		SlipOrder:    row.SlipOrder,
		SourceTable:  "payroll.employee_component_assignments",
		SourceID:     row.SourceID,
	}, true
}

func (s *Store) loadBPJS(ctx context.Context, tx pgx.Tx, employeeID string, start, end time.Time) ([]BPJSRate, error) {
	rows, err := tx.Query(ctx, `
		SELECT m.id::text, m.bpjs_kind, COALESCE(m.program_type_id::text, ''),
		       COALESCE(pt.program_code, '')
		FROM payroll.employee_bpjs_memberships m
		LEFT JOIN ref.bpjs_labor_program_type pt ON pt.id = m.program_type_id
		WHERE m.employee_id = $1::uuid AND m.is_active
		  AND m.effective_from <= $3::date
		  AND (m.effective_to IS NULL OR m.effective_to >= $2::date)
		  AND m.deleted_at IS NULL
		ORDER BY m.bpjs_kind, pt.program_code`, employeeID, start, end)
	if err != nil {
		return nil, fmt.Errorf("list BPJS memberships: %w", err)
	}
	defer rows.Close()

	type membership struct {
		ID            string
		Kind          string
		ProgramTypeID string
		ProgramCode   string
	}
	var memberships []membership
	for rows.Next() {
		var m membership
		if err := rows.Scan(&m.ID, &m.Kind, &m.ProgramTypeID, &m.ProgramCode); err != nil {
			return nil, fmt.Errorf("scan BPJS membership: %w", err)
		}
		memberships = append(memberships, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]BPJSRate, 0, len(memberships))
	for _, m := range memberships {
		kind := strings.ToUpper(strings.TrimSpace(m.Kind))
		switch kind {
		case "HEALTH", "KESEHATAN":
			kind = "HEALTH"
		case "LABOR", "TENAGA_KERJA", "TK":
			kind = "LABOR"
		default:
			continue
		}

		if kind == "HEALTH" {
			rate, err := s.loadHealthRate(ctx, tx, start, end)
			if err != nil {
				return nil, err
			}
			out = append(out, rate)
			continue
		}
		rate, err := s.loadLaborRate(ctx, tx, employeeID, m.ProgramTypeID, start, end)
		if err != nil {
			return nil, err
		}
		out = append(out, rate)
	}
	return out, nil
}

func (s *Store) loadHealthRate(ctx context.Context, tx pgx.Tx, start, end time.Time) (BPJSRate, error) {
	var out BPJSRate
	var cap float64
	err := tx.QueryRow(ctx, `
		SELECT id::text, employee_percentage::float8, company_percentage::float8,
		       COALESCE(salary_cap, 0)::float8
		FROM ref.bpjs_health_rates
		WHERE deleted_at IS NULL
		  AND effective_from <= $2::date
		  AND (effective_to IS NULL OR effective_to >= $1::date)
		ORDER BY effective_from DESC, id
		LIMIT 1`, start, end).
		Scan(&out.SourceID, &out.EmployeePct, &out.CompanyPct, &cap)
	if errors.Is(err, pgx.ErrNoRows) {
		return BPJSRate{}, fmt.Errorf("%w: HEALTH", ErrNoBPJSRate)
	}
	if err != nil {
		return BPJSRate{}, fmt.Errorf("load BPJS health rate: %w", err)
	}
	out.Kind = "HEALTH"
	out.SourceTable = "ref.bpjs_health_rates"
	if cap > 0 {
		out.SalaryCap = &cap
	}
	return out, nil
}

func (s *Store) loadLaborRate(ctx context.Context, tx pgx.Tx, employeeID, programTypeID string, start, end time.Time) (BPJSRate, error) {
	var out BPJSRate
	var cap float64
	var injuryTier bool
	err := tx.QueryRow(ctx, `
		SELECT id::text, employee_percentage::float8, company_percentage::float8,
		       COALESCE(salary_cap, 0)::float8, company_rate_from_injury_tier, program_type_id::text
		FROM ref.bpjs_labor_rates
		WHERE program_type_id = $1::uuid AND deleted_at IS NULL
		  AND effective_from <= $3::date
		  AND (effective_to IS NULL OR effective_to >= $2::date)
		ORDER BY effective_from DESC, id
		LIMIT 1`, programTypeID, start, end).
		Scan(&out.SourceID, &out.EmployeePct, &out.CompanyPct, &cap, &injuryTier, &out.ProgramTypeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return BPJSRate{}, fmt.Errorf("%w: LABOR %s", ErrNoBPJSRate, programTypeID)
	}
	if err != nil {
		return BPJSRate{}, fmt.Errorf("load BPJS labor rate: %w", err)
	}
	out.Kind = "LABOR"
	out.SourceTable = "ref.bpjs_labor_rates"
	if cap > 0 {
		out.SalaryCap = &cap
	}
	if injuryTier {
		if rate, ok, err := s.loadInjuryRate(ctx, tx, employeeID, start, end); err != nil {
			return BPJSRate{}, err
		} else if ok {
			out.CompanyPct = rate
		}
	}
	return out, nil
}

func (s *Store) loadInjuryRate(ctx context.Context, tx pgx.Tx, employeeID string, start, end time.Time) (float64, bool, error) {
	var officeID string
	err := tx.QueryRow(ctx, `
		SELECT office_id::text
		FROM master.employment_assignments
		WHERE employee_id = $1::uuid AND is_primary
		  AND valid_from <= $3::date
		  AND (valid_to IS NULL OR valid_to >= $2::date)
		ORDER BY valid_from DESC, id
		LIMIT 1`, employeeID, start, end).Scan(&officeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("load employee office: %w", err)
	}

	var rate float64
	err = tx.QueryRow(ctx, `
		SELECT wir.rate::float8
		FROM ref.work_injury_office_tiers wiot
		JOIN ref.work_injury_rates wir ON wir.tier = wiot.tier
		WHERE wiot.office_id = $1::uuid
		  AND wiot.deleted_at IS NULL AND wir.deleted_at IS NULL
		  AND wiot.effective_from <= $3::date
		  AND (wiot.effective_to IS NULL OR wiot.effective_to >= $2::date)
		  AND wir.effective_from <= $3::date
		  AND (wir.effective_to IS NULL OR wir.effective_to >= $2::date)
		ORDER BY wiot.effective_from DESC, wir.effective_from DESC
		LIMIT 1`, officeID, start, end).Scan(&rate)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("load work injury rate: %w", err)
	}
	return rate, true, nil
}

func (s *Store) loadTax(ctx context.Context, tx pgx.Tx, employeeID string, run runContext) (*TaxProfile, []TERRate, []TaxBracket, *JobExpense, error) {
	var profile TaxProfile
	err := tx.QueryRow(ctx, `
		SELECT tp.ptkp_category_id::text, COALESCE(pc.category_code, ''),
		       COALESCE(pc.ter_category::text, ''), pc.annual_ptkp_amount::float8
		FROM payroll.employee_tax_profiles tp
		JOIN ref.ptkp_categories pc ON pc.id = tp.ptkp_category_id
		WHERE tp.employee_id = $1::uuid AND tp.tax_year = $2
		  AND tp.deleted_at IS NULL AND pc.deleted_at IS NULL
		  AND pc.effective_from <= $4::date
		  AND (pc.effective_to IS NULL OR pc.effective_to >= $3::date)
		ORDER BY tp.determined_on DESC, tp.id
		LIMIT 1`, employeeID, run.PeriodYear, run.PeriodStart, run.PeriodEnd).
		Scan(&profile.PTKPID, &profile.Code, &profile.TERCategory, &profile.AnnualPTKP)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil, nil, ErrNoTaxProfile
	}
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("load tax profile: %w", err)
	}

	terRates, err := s.loadTERRates(ctx, tx, profile.TERCategory, run.PeriodStart, run.PeriodEnd)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	progressive, err := s.loadProgressiveRates(ctx, tx, run.PeriodStart, run.PeriodEnd)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	jobExpense, err := s.loadJobExpense(ctx, tx, run.PeriodStart, run.PeriodEnd)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return &profile, terRates, progressive, jobExpense, nil
}

func (s *Store) loadTERRates(ctx context.Context, tx pgx.Tx, category string, start, end time.Time) ([]TERRate, error) {
	if strings.TrimSpace(category) == "" {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `
		SELECT id::text, lower_bound::float8, COALESCE(upper_bound, 0)::float8,
		       (upper_bound IS NOT NULL), ter_rate::float8
		FROM ref.ter_rates
		WHERE deleted_at IS NULL AND rate_type = 'MONTHLY' AND ter_category = $1
		  AND effective_from <= $3::date
		  AND (effective_to IS NULL OR effective_to >= $2::date)
		ORDER BY lower_bound`, category, start, end)
	if err != nil {
		return nil, fmt.Errorf("load TER rates: %w", err)
	}
	defer rows.Close()
	var out []TERRate
	for rows.Next() {
		var r TERRate
		if err := rows.Scan(&r.ID, &r.Lower, &r.Upper, &r.HasUpper, &r.Rate); err != nil {
			return nil, fmt.Errorf("scan TER rate: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) loadProgressiveRates(ctx context.Context, tx pgx.Tx, start, end time.Time) ([]TaxBracket, error) {
	rows, err := tx.Query(ctx, `
		SELECT tax_layer, lower_bound::float8, COALESCE(upper_bound, 0)::float8,
		       (upper_bound IS NOT NULL), tax_rate::float8
		FROM ref.progressive_tax_rates
		WHERE deleted_at IS NULL
		  AND effective_from <= $2::date
		  AND (effective_to IS NULL OR effective_to >= $1::date)
		ORDER BY tax_layer, lower_bound`, start, end)
	if err != nil {
		return nil, fmt.Errorf("load progressive tax rates: %w", err)
	}
	defer rows.Close()
	var out []TaxBracket
	for rows.Next() {
		var b TaxBracket
		if err := rows.Scan(&b.Layer, &b.Lower, &b.Upper, &b.HasUpper, &b.Rate); err != nil {
			return nil, fmt.Errorf("scan progressive tax rate: %w", err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) loadJobExpense(ctx context.Context, tx pgx.Tx, start, end time.Time) (*JobExpense, error) {
	var out JobExpense
	err := tx.QueryRow(ctx, `
		SELECT rate_percentage::float8, annual_cap::float8
		FROM ref.job_expense_rates
		WHERE deleted_at IS NULL
		  AND effective_from <= $2::date
		  AND (effective_to IS NULL OR effective_to >= $1::date)
		ORDER BY effective_from DESC, id
		LIMIT 1`, start, end).Scan(&out.RatePct, &out.AnnualCap)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load job expense rate: %w", err)
	}
	return &out, nil
}

func (s *Store) loadLoanDeduction(ctx context.Context, tx pgx.Tx, employeeID, periodID string, start, end time.Time) (float64, error) {
	var total float64
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(eli.amount_due), 0)::float8
		FROM payroll.employee_loan_installments eli
		JOIN payroll.employee_loans el ON el.id = eli.employee_loan_id
		WHERE el.employee_id = $1::uuid
		  AND el.status IN ('APPROVED', 'ACTIVE')
		  AND el.deleted_at IS NULL
		  AND eli.deleted_at IS NULL
		  AND eli.status IN ('SCHEDULED', 'PENDING')
		  AND (eli.payroll_period_id = $2::uuid
		       OR (eli.payroll_period_id IS NULL AND eli.due_date BETWEEN $3::date AND $4::date))`,
		employeeID, periodID, start, end).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("load loan deduction: %w", err)
	}
	return Round2(total), nil
}

func (s *Store) loadBankSnapshot(ctx context.Context, tx pgx.Tx, employeeID string) (bankSnapshot, error) {
	var out bankSnapshot
	var last4 string
	err := tx.QueryRow(ctx, `
		SELECT id::text, COALESCE(account_number_last4, '')
		FROM master.employee_bank_accounts
		WHERE employee_id = $1::uuid AND COALESCE(is_primary, false)
		ORDER BY id
		LIMIT 1`, employeeID).Scan(&out.ID, &last4)
	if errors.Is(err, pgx.ErrNoRows) {
		return bankSnapshot{}, nil
	}
	if err != nil {
		return bankSnapshot{}, fmt.Errorf("load bank account: %w", err)
	}
	if last4 != "" {
		out.Masked = "****" + last4
	}
	return out, nil
}

func (s *Store) insertItem(ctx context.Context, tx pgx.Tx, run runContext, emp employee, bank bankSnapshot, result CalcResult) (string, error) {
	calendarDays := int(run.PeriodEnd.Sub(run.PeriodStart).Hours()/24) + 1
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO payroll.payroll_items (
			payroll_run_id, employee_id, employee_code_snapshot, employee_name_snapshot,
			bank_account_id, account_number_masked, normal_workdays, effective_workdays, calendar_days,
			base_salary, total_fixed_allowances, total_variable_allowances, total_overtime,
			gross_pay, employer_bpjs_premium, taxable_income, employee_bpjs_deduction,
			income_tax_amount, loan_deduction, other_deductions, total_deductions, net_pay,
			employer_cost, calculation_status, review_status, payment_status, created_by
		) VALUES (
			$1::uuid, $2::uuid, $3, $4, NULLIF($5, '')::uuid, NULLIF($6, ''),
			$7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23,
			'CALCULATED', 'REVIEW', 'PENDING', gen_random_uuid()
		) RETURNING id::text`,
		run.ID, emp.ID, emp.Number, emp.Name, bank.ID, bank.Masked,
		result.NormalWorkdays, result.EffectiveWorkdays, calendarDays,
		result.BaseSalary, result.TotalFixedAllowances, result.TotalVariableAllowances,
		result.TotalOvertime, result.GrossPay, result.EmployerBPJS, result.TaxableIncome,
		result.EmployeeBPJS, result.IncomeTax, result.LoanDeduction, result.OtherDeductions,
		result.TotalDeductions, result.NetPay, result.EmployerCost).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("insert payroll item: %w", err)
	}
	return id, nil
}

func (s *Store) insertLines(ctx context.Context, tx pgx.Tx, itemID string, lines []ResultLine) error {
	for _, line := range lines {
		if line.ComponentID == "" {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO payroll.payroll_item_lines
				(payroll_item_id, salary_component_id, component_code_snapshot, component_name_snapshot,
				 component_type_snapshot, quantity, rate, amount, is_prorata, source_table,
				 source_id, display_order)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, 1, $6, $6, $7, NULLIF($8, ''),
			        NULLIF($9, '')::uuid, $10)`,
			itemID, line.ComponentID, line.Code, line.Name, line.Type, line.Amount,
			line.IsProrata, line.SourceTable, line.SourceID, line.SlipOrder)
		if err != nil {
			return fmt.Errorf("insert payroll line %s: %w", line.Code, err)
		}
	}
	return nil
}

func (s *Store) insertBPJS(ctx context.Context, tx pgx.Tx, itemID string, details []BPJSResult) error {
	for _, d := range details {
		_, err := tx.Exec(ctx, `
			INSERT INTO payroll.payroll_item_social_security_details
				(payroll_item_id, bpjs_kind, program_type_id, program_code, contribution_base,
				 employee_percentage, company_percentage, employee_contribution, company_contribution,
				 rate_source_table, rate_source_id)
			VALUES ($1::uuid, $2, NULLIF($3, '')::uuid, NULLIF($4, ''), $5, $6, $7, $8, $9,
			        NULLIF($10, ''), NULLIF($11, '')::uuid)`,
			itemID, d.Kind, d.ProgramTypeID, d.ProgramCode, d.ContributionBase,
			d.EmployeePct, d.CompanyPct, d.EmployeeContribution, d.CompanyContribution,
			d.SourceTable, d.SourceID)
		if err != nil {
			return fmt.Errorf("insert BPJS %s: %w", d.Kind, err)
		}
	}
	return nil
}

func (s *Store) insertTax(ctx context.Context, tx pgx.Tx, itemID string, run runContext, tax *TaxResult) error {
	if tax == nil {
		return nil
	}
	details, err := json.Marshal(map[string]any{
		"method":                tax.Method,
		"annual_taxable_income": tax.AnnualTaxableIncome,
		"annual_tax":            tax.AnnualTax,
		"ptkp_code":             tax.PTKPCode,
		"ter_category":          tax.TERCategory,
	})
	if err != nil {
		return fmt.Errorf("marshal tax details: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO payroll.payroll_item_tax_details
			(payroll_item_id, tax_type, tax_year, tax_period, calculation_method,
			 ptkp_category_id, ptkp_code, ter_category, ter_rate_id, tax_rate,
			 taxable_income, tax_amount, calculation_details)
		VALUES ($1::uuid, 'PPH21', $2, $3, $4, NULLIF($5, '')::uuid, NULLIF($6, ''),
		        NULLIF($7, ''), NULLIF($8, '')::uuid, $9, $10, $11, $12::jsonb)`,
		itemID, run.PeriodYear, run.PeriodMonth, tax.Method, tax.PTKPID, tax.PTKPCode,
		tax.TERCategory, tax.TERRateID, tax.TERRate, tax.TaxableIncome, tax.TaxAmount,
		string(details))
	if err != nil {
		return fmt.Errorf("insert tax detail: %w", err)
	}
	return nil
}
