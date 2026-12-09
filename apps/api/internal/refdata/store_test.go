package refdata

import "testing"

func TestQualified(t *testing.T) {
	t.Parallel()

	if got, want := (Table{Name: "bpjs_health_rates"}).qualified(), "ref.bpjs_health_rates"; got != want {
		t.Fatalf("qualified() = %q, want %q", got, want)
	}
	if got, want := (Table{Schema: "master", Name: "employees"}).qualified(), "master.employees"; got != want {
		t.Fatalf("qualified() = %q, want %q", got, want)
	}
}

func TestProjectionAndPlaceholder(t *testing.T) {
	t.Parallel()

	master := Table{Schema: "master", Name: "employees", Fields: []Field{{"employee_number", KText}}}
	if got, want := master.projection(), "id::text AS id, employee_number AS employee_number"; got != want {
		t.Fatalf("master projection = %q, want %q", got, want)
	}

	contracts := Table{
		Schema:     "payroll",
		Name:       "employee_contracts",
		SoftDelete: true,
		EnumCasts:  map[string]string{"worker_category": "master.worker_category"},
		Fields:     []Field{{"worker_category", KText}},
	}
	if got, want := contracts.projection(), "id::text AS id, worker_category::text AS worker_category, created_at, updated_at"; got != want {
		t.Fatalf("contracts projection = %q, want %q", got, want)
	}
	if got, want := contracts.placeholder(contracts.Fields[0], 1), "$1::master.worker_category"; got != want {
		t.Fatalf("enum placeholder = %q, want %q", got, want)
	}
}
