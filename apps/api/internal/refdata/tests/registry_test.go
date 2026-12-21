package tests

import (
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/refdata"
)

func TestSchemaRegistries(t *testing.T) {
	t.Parallel()

	if got, want := len(refdata.Tables), 26; got != want {
		t.Fatalf("Tables = %d, want %d", got, want)
	}
	if got, want := len(refdata.MasterTables), 13; got != want {
		t.Fatalf("MasterTables = %d, want %d", got, want)
	}
	if got, want := len(refdata.PayrollTables), 27; got != want {
		t.Fatalf("PayrollTables = %d, want %d", got, want)
	}
	if _, ok := tableByNameForTest(refdata.Tables)["payroll_approvals"]; !ok {
		t.Error("payroll_approvals must be exposed by generic ref CRUD")
	}
	assertUniqueTableNames(t, "Tables", refdata.Tables)
	assertUniqueTableNames(t, "MasterTables", refdata.MasterTables)
	assertUniqueTableNames(t, "PayrollTables", refdata.PayrollTables)

	for _, table := range refdata.MasterTables {
		if table.Schema != "master" {
			t.Errorf("%s schema = %q, want master", table.Name, table.Schema)
		}
		if len(table.Fields) == 0 {
			t.Errorf("%s has no fields", table.Name)
		}
		if table.SoftDelete {
			t.Errorf("%s should not be soft-delete", table.Name)
		}
	}

	for _, table := range refdata.PayrollTables {
		if table.Schema != "payroll" {
			t.Errorf("%s schema = %q, want payroll", table.Name, table.Schema)
		}
		if len(table.Fields) == 0 {
			t.Errorf("%s has no fields", table.Name)
		}
	}

	for _, table := range refdata.Tables {
		if table.Name == "config_revisions" {
			t.Error("config_revisions must not be exposed by generic CRUD")
		}
		assertNoSystemColumns(t, table)
	}
	for _, table := range refdata.MasterTables {
		assertNoSystemColumns(t, table)
	}
	for _, table := range refdata.PayrollTables {
		assertNoSystemColumns(t, table)
	}
}

func tableByNameForTest(tables []refdata.Table) map[string]refdata.Table {
	m := make(map[string]refdata.Table, len(tables))
	for _, table := range tables {
		m[table.Name] = table
	}
	return m
}

func assertUniqueTableNames(t *testing.T, label string, tables []refdata.Table) {
	t.Helper()
	seen := map[string]bool{}
	for _, table := range tables {
		if table.Name == "" {
			t.Errorf("%s contains a table without name", label)
		}
		if seen[table.Name] {
			t.Errorf("%s contains duplicate table %s", label, table.Name)
		}
		seen[table.Name] = true
	}
}

func assertNoSystemColumns(t *testing.T, table refdata.Table) {
	t.Helper()

	system := map[string]bool{
		"id": true, "created_at": true, "updated_at": true, "deleted_at": true,
		"created_by": true, "updated_by": true, "deleted_by": true,
	}
	for _, field := range table.Fields {
		if system[field.Name] {
			t.Errorf("%s exposes system column %s", table.Name, field.Name)
		}
	}
}
