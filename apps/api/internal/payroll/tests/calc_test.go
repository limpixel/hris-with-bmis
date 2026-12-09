package payroll_test

import (
	"errors"
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/payroll"
)

func profile() *payroll.TaxProfile {
	return &payroll.TaxProfile{PTKPID: "ptkp", Code: "TK/0", TERCategory: "A", AnnualPTKP: 54_000_000}
}

func ter(rate float64) []payroll.TERRate {
	return []payroll.TERRate{{ID: "ter", Lower: 0, Rate: rate}}
}

func TestProrate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		amount    float64
		effective int
		normal    int
		want      float64
	}{
		{"half month", 10_000_000, 15, 22, 6_818_181.82},
		{"no attendance", 10_000_000, 0, 22, 0},
		{"no summary keeps full", 10_000_000, 0, 0, 10_000_000},
		{"full month", 10_000_000, 22, 22, 10_000_000},
		{"more than normal", 10_000_000, 25, 22, 10_000_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := payroll.Prorate(tt.amount, tt.effective, tt.normal); got != tt.want {
				t.Errorf("Prorate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestComputeTER(t *testing.T) {
	t.Parallel()

	got, err := payroll.Compute(payroll.CalcInput{
		BaseSalary: 10_000_000,
		TaxProfile: profile(),
		TERRates:   ter(5),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseSalary != 10_000_000 || got.GrossPay != 10_000_000 {
		t.Errorf("base/gross = %v/%v, want 10000000", got.BaseSalary, got.GrossPay)
	}
	if got.IncomeTax != 500_000 {
		t.Errorf("tax = %v, want 500000", got.IncomeTax)
	}
	if got.NetPay != 9_500_000 {
		t.Errorf("net = %v, want 9500000", got.NetPay)
	}
	if got.Tax.Method != "TER" || got.Tax.TERRate != 5 {
		t.Errorf("method/rate = %q/%v, want TER/5", got.Tax.Method, got.Tax.TERRate)
	}
}

func TestComputeBPJSCap(t *testing.T) {
	t.Parallel()

	cap := 12_000_000.0
	got, err := payroll.Compute(payroll.CalcInput{
		BaseSalary: 20_000_000,
		TaxProfile: profile(),
		TERRates:   ter(0),
		BPJS: []payroll.BPJSRate{{
			Kind: "HEALTH", EmployeePct: 1, CompanyPct: 4, SalaryCap: &cap,
			SourceTable: "ref.bpjs_health_rates", SourceID: "rate",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.BPJS) != 1 {
		t.Fatalf("BPJS details = %d, want 1", len(got.BPJS))
	}
	if got.BPJS[0].ContributionBase != 12_000_000 {
		t.Errorf("base = %v, want 12000000", got.BPJS[0].ContributionBase)
	}
	if got.EmployeeBPJS != 120_000 || got.EmployerBPJS != 480_000 {
		t.Errorf("employee/employer = %v/%v, want 120000/480000", got.EmployeeBPJS, got.EmployerBPJS)
	}
	if got.NetPay != 19_880_000 {
		t.Errorf("net = %v, want 19880000", got.NetPay)
	}
	if got.EmployerCost != 20_480_000 {
		t.Errorf("employer cost = %v, want 20480000", got.EmployerCost)
	}
}

func TestComputeComponentsDeductionsAndProration(t *testing.T) {
	t.Parallel()

	got, err := payroll.Compute(payroll.CalcInput{
		BaseSalary:        22_000_000,
		NormalWorkdays:    22,
		EffectiveWorkdays: 11,
		FixedEarnings: []payroll.ComponentLine{{
			ComponentID: "fixed", Code: "TRANSPORT", Name: "Transport",
			Amount: 1_000_000, IsTaxable: true, IsHealthBase: true, SlipOrder: 10,
		}},
		VariableEarnings: []payroll.ComponentLine{{
			ComponentID: "var", Code: "OVERTIME", Name: "Lembur",
			Amount: 500_000, IsTaxable: true, IsOvertime: true, SlipOrder: 20,
		}},
		Deductions: []payroll.ComponentLine{{
			ComponentID: "ded", Code: "KOPERASI", Name: "Koperasi",
			Amount: 200_000, SlipOrder: 30,
		}},
		TaxProfile:    profile(),
		TERRates:      ter(5),
		LoanDeduction: 300_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseSalary != 11_000_000 {
		t.Errorf("base = %v, want 11000000", got.BaseSalary)
	}
	if got.TotalFixedAllowances != 1_000_000 || got.TotalVariableAllowances != 500_000 {
		t.Errorf("fixed/variable = %v/%v", got.TotalFixedAllowances, got.TotalVariableAllowances)
	}
	if got.TotalOvertime != 500_000 {
		t.Errorf("overtime = %v, want 500000", got.TotalOvertime)
	}
	if got.GrossPay != 12_500_000 {
		t.Errorf("gross = %v, want 12500000", got.GrossPay)
	}
	if got.TaxableIncome != 12_500_000 {
		t.Errorf("taxable = %v, want 12500000", got.TaxableIncome)
	}
	if got.IncomeTax != 625_000 {
		t.Errorf("tax = %v, want 625000", got.IncomeTax)
	}
	if got.OtherDeductions != 200_000 || got.LoanDeduction != 300_000 {
		t.Errorf("other/loan = %v/%v", got.OtherDeductions, got.LoanDeduction)
	}
	if got.TotalDeductions != 1_125_000 {
		t.Errorf("deductions = %v, want 1125000", got.TotalDeductions)
	}
	if got.NetPay != 11_375_000 {
		t.Errorf("net = %v, want 11375000", got.NetPay)
	}
	if len(got.Lines) != 3 {
		t.Errorf("lines = %d, want 3", len(got.Lines))
	}
}

func TestComputeProgressiveFallback(t *testing.T) {
	t.Parallel()

	got, err := payroll.Compute(payroll.CalcInput{
		BaseSalary: 10_000_000,
		TaxProfile: profile(),
		Progressive: []payroll.TaxBracket{
			{Layer: 1, Lower: 0, Upper: 60_000_000, HasUpper: true, Rate: 5},
			{Layer: 2, Lower: 60_000_000, Upper: 250_000_000, HasUpper: true, Rate: 15},
		},
		JobExpense: &payroll.JobExpense{RatePct: 5, AnnualCap: 6_000_000},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Tax.Method != "PROGRESSIVE" {
		t.Errorf("method = %q, want PROGRESSIVE", got.Tax.Method)
	}
	if got.Tax.AnnualTaxableIncome != 60_000_000 {
		t.Errorf("annual taxable = %v, want 60000000", got.Tax.AnnualTaxableIncome)
	}
	if got.Tax.AnnualTax != 3_000_000 {
		t.Errorf("annual tax = %v, want 3000000", got.Tax.AnnualTax)
	}
	if got.IncomeTax != 250_000 {
		t.Errorf("monthly tax = %v, want 250000", got.IncomeTax)
	}
}

func TestProgressiveTaxMultipleBrackets(t *testing.T) {
	t.Parallel()

	got := payroll.ProgressiveTax(100_000_000, []payroll.TaxBracket{
		{Lower: 0, Upper: 60_000_000, HasUpper: true, Rate: 5},
		{Lower: 60_000_000, Upper: 250_000_000, HasUpper: true, Rate: 15},
	})
	if got != 9_000_000 {
		t.Errorf("ProgressiveTax() = %v, want 9000000", got)
	}
}

func TestComputeRequiresTaxData(t *testing.T) {
	t.Parallel()

	if _, err := payroll.Compute(payroll.CalcInput{BaseSalary: 1}); !errors.Is(err, payroll.ErrNoTaxProfile) {
		t.Errorf("missing profile error = %v, want ErrNoTaxProfile", err)
	}
	if _, err := payroll.Compute(payroll.CalcInput{BaseSalary: 1, TaxProfile: profile()}); !errors.Is(err, payroll.ErrNoTaxRate) {
		t.Errorf("missing rate error = %v, want ErrNoTaxRate", err)
	}
}
