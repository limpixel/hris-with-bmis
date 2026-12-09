package tests

import (
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/refdata"
)

func TestSchemaRegistries(t *testing.T) {
	t.Parallel()

	if got, want := len(refdata.MasterTables), 13; got != want {
		t.Fatalf("MasterTables = %d, want %d", got, want)
	}
	if got, want := len(refdata.PayrollTables), 27; got != want {
		t.Fatalf("PayrollTables = %d, want %d", got, want)
	}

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
