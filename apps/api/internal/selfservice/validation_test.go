package selfservice

import "testing"

func TestMonthRange(t *testing.T) {
	t.Parallel()

	from, to, ok := monthRange("2026-12")
	if !ok {
		t.Fatal("monthRange returned false")
	}
	if from != "2026-12-01" || to != "2027-01-01" {
		t.Fatalf("monthRange = %s..%s, want 2026-12-01..2027-01-01", from, to)
	}

	if _, _, ok := monthRange("2026-13"); ok {
		t.Fatal("monthRange accepted an invalid month")
	}
}

func TestValidDate(t *testing.T) {
	t.Parallel()

	if !validDate("2026-12-09") {
		t.Error("validDate rejected a valid date")
	}
	if validDate("09-12-2026") {
		t.Error("validDate accepted the wrong format")
	}
}
