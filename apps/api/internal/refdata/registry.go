package refdata

// Kind menentukan cara decode input JSON dan cast SQL per kolom.
type Kind int

const (
	KText Kind = iota
	KInt
	KNum
	KBool
	KDate
	KTime
	KTimestamp
	KUUID
	KJSON
)

type Field struct {
	Name string
	Kind Kind
}

type Table struct {
	Schema     string
	Name       string
	Fields     []Field
	SoftDelete bool
	CreatedBy  bool
	UpdatedBy  bool
	UpdatedAt  bool
	EnumCasts  map[string]string
}

func (t Table) qualified() string {
	if t.Schema == "" {
		return "ref." + t.Name
	}
	return t.Schema + "." + t.Name
}

// Tables adalah daftar tabel ref yang dilayani generic CRUD.
// config_revisions sengaja tidak ada: itu audit log, bukan master data.
// salary_components tidak ada: sudah punya endpoint sendiri.
var Tables = []Table{
	{Name: "bpjs_health_rates", SoftDelete: true, Fields: []Field{
		{"employee_percentage", KNum}, {"company_percentage", KNum}, {"salary_cap", KNum},
		{"source", KText}, {"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "bpjs_labor_program_type", SoftDelete: true, Fields: []Field{
		{"program_code", KText}, {"program_name", KText}, {"is_mandatory", KBool}, {"notes", KText},
	}},
	{Name: "bpjs_labor_rates", SoftDelete: true, Fields: []Field{
		{"program_type_id", KUUID}, {"employee_percentage", KNum}, {"company_percentage", KNum},
		{"company_rate_from_injury_tier", KBool}, {"salary_cap", KNum}, {"source", KText},
		{"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "daily_rate_configs", SoftDelete: true, Fields: []Field{
		{"divisor_method", KText}, {"custom_divisor", KInt}, {"affected_components", KJSON},
		{"is_active", KBool}, {"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "grade_salary_matrix", SoftDelete: true, Fields: []Field{
		{"grade_id", KUUID}, {"min_service_years", KInt}, {"basic_salary", KNum},
		{"status", KText}, {"decree_number", KText}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "job_expense_rates", SoftDelete: true, Fields: []Field{
		{"rate_percentage", KNum}, {"monthly_cap", KNum}, {"annual_cap", KNum},
		{"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "job_levels", SoftDelete: true, Fields: []Field{
		{"level_code", KText}, {"level_name", KText}, {"level_order", KInt}, {"level_category", KText},
		{"authority_description", KText}, {"description", KText}, {"echelon_id", KUUID},
		{"min_grade_id", KUUID}, {"max_grade_id", KUUID}, {"is_active", KBool},
	}},
	{Name: "leave_payroll_rules", SoftDelete: true, Fields: []Field{
		{"leave_type_id", KUUID}, {"base_salary_effect", KText}, {"attendance_allowance_effect", KText},
		{"paid_days_limit", KInt}, {"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "monthly_component_configs", SoftDelete: true, Fields: []Field{
		{"salary_component_id", KUUID}, {"schedule_type", KText}, {"run_month", KInt}, {"run_year", KInt},
		{"recipient_filter", KJSON}, {"filter_description", KText}, {"execution_mode", KText},
		{"default_amount", KNum}, {"is_enabled", KBool}, {"notes", KText},
	}},
	{Name: "office_job_levels", SoftDelete: true, Fields: []Field{
		{"office_id", KUUID}, {"job_level_id", KUUID}, {"grade_from_id", KUUID}, {"grade_to_id", KUUID},
		{"position_range", KText}, {"status", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "office_level_component_amounts", SoftDelete: true, Fields: []Field{
		{"office_job_level_id", KUUID}, {"salary_component_id", KUUID}, {"grade_id", KUUID},
		{"min_service_years", KInt}, {"amount", KNum}, {"percentage", KNum}, {"calculation_basis", KText},
		{"status", KText}, {"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "pay_grades", SoftDelete: true, Fields: []Field{
		{"grade_code", KText}, {"grade_name", KText}, {"grade_order", KInt}, {"civil_service_rank_id", KUUID},
		{"description", KText}, {"auto_promote", KBool}, {"next_grade_id", KUUID},
		{"min_years_for_promotion", KInt}, {"is_active", KBool}, {"notes", KText},
	}},
	{Name: "pay_scheme_employment_types", SoftDelete: true, Fields: []Field{
		{"pay_scheme_id", KUUID}, {"employment_type_id", KUUID}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "pay_schemes", SoftDelete: true, Fields: []Field{
		{"scheme_code", KText}, {"scheme_name", KText}, {"pay_frequency", KText}, {"currency_code", KText},
		{"description", KText}, {"is_active", KBool}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "payroll_auto_controls", SoftDelete: true, Fields: []Field{
		{"auto_date_execute", KInt}, {"execution_time", KTime}, {"timezone", KText},
		{"run_filter", KJSON}, {"filter_description", KText}, {"is_active", KBool},
		{"last_run_at", KTimestamp}, {"next_run_at", KTimestamp}, {"notes", KText},
	}},
	{Name: "position_job_levels", SoftDelete: true, Fields: []Field{
		{"position_id", KUUID}, {"job_level_id", KUUID}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "progressive_tax_rates", SoftDelete: true, Fields: []Field{
		{"tax_layer", KInt}, {"lower_bound", KNum}, {"upper_bound", KNum}, {"tax_rate", KNum},
		{"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "ptkp_categories", SoftDelete: true, Fields: []Field{
		{"category_code", KText}, {"category_name", KText}, {"ptkp_status", KText},
		{"dependent_count", KInt}, {"ter_category", KText}, {"annual_ptkp_amount", KNum},
		{"source", KText}, {"notes", KText}, {"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "ref_holidays", SoftDelete: false, Fields: []Field{
		{"holiday_date", KDate}, {"holiday_name", KText}, {"is_joint_leave", KBool},
	}},
	{Name: "salary_component_eligibilities", SoftDelete: true, Fields: []Field{
		{"salary_component_id", KUUID}, {"worker_category", KText}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "ter_rates", SoftDelete: true, Fields: []Field{
		{"rate_type", KText}, {"ter_category", KText}, {"lower_bound", KNum}, {"upper_bound", KNum},
		{"ter_rate", KNum}, {"source", KText}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "work_injury_office_tiers", SoftDelete: true, Fields: []Field{
		{"office_id", KUUID}, {"tier", KInt}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "work_injury_rates", SoftDelete: true, Fields: []Field{
		{"tier", KInt}, {"tier_name", KText}, {"rate", KNum}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "salary_component_categories", SoftDelete: true, Fields: []Field{
		{"category_code", KText}, {"category_name", KText}, {"notes", KText},
	}},
	{Name: "salary_component_rules", SoftDelete: true, Fields: []Field{
		{"salary_component_id", KUUID}, {"rule_key", KText}, {"rule_value", KText}, {"notes", KText},
		{"effective_from", KDate}, {"effective_to", KDate},
	}},
	{Name: "payroll_approvals", SoftDelete: true, Fields: []Field{
		{"employee_id", KUUID}, {"employee_number", KText}, {"employee_name", KText},
		{"type", KText}, {"basic_salary", KNum}, {"overtime_hours", KNum},
		{"request_date", KDate}, {"status", KText}, {"decided_at", KTimestamp},
		{"decided_by", KUUID}, {"notes", KText},
	}},
}

func indexTables(tables []Table) map[string]Table {
	m := make(map[string]Table, len(tables))
	for _, t := range tables {
		m[t.Name] = t
	}
	return m
}

var tableByName = indexTables(Tables)

func (t Table) field(name string) (Field, bool) {
	for _, f := range t.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}
