// Package payroll calculates a payroll run and stores the result.
package payroll

import (
	"errors"
	"math"
	"sort"
	"strings"
)

var (
	// ErrNoTaxProfile means the employee has no tax profile for the run year.
	ErrNoTaxProfile = errors.New("employee has no tax profile for the payroll year")
	// ErrNoTaxRate means neither a TER rate nor progressive brackets apply.
	ErrNoTaxRate = errors.New("no applicable PPh 21 rate")
)

// ComponentLine is one earning or deduction component before calculation.
type ComponentLine struct {
	ComponentID  string
	Code         string
	Name         string
	Type         string
	Amount       float64
	IsTaxable    bool
	IsHealthBase bool
	IsLaborBase  bool
	IsProrata    bool
	IsSystem     bool
	IsOvertime   bool
	SlipOrder    int
	SourceTable  string
	SourceID     string
}

// BPJSRate is one applicable BPJS rate for an employee.
type BPJSRate struct {
	Kind          string
	ProgramTypeID string
	ProgramCode   string
	EmployeePct   float64
	CompanyPct    float64
	SalaryCap     *float64
	SourceTable   string
	SourceID      string
}

// TaxProfile is the employee's PTKP/TER profile.
type TaxProfile struct {
	PTKPID      string
	Code        string
	TERCategory string
	AnnualPTKP  float64
}

// TERRate is one monthly TER bracket.
type TERRate struct {
	ID       string
	Lower    float64
	Upper    float64
	HasUpper bool
	Rate     float64
}

// TaxBracket is one progressive annual PPh 21 bracket.
type TaxBracket struct {
	Layer    int
	Lower    float64
	Upper    float64
	HasUpper bool
	Rate     float64
}

// JobExpense is the annual job expense rule used by the progressive fallback.
type JobExpense struct {
	RatePct   float64
	AnnualCap float64
}

// CalcInput is everything the pure calculator needs for one employee.
type CalcInput struct {
	BaseSalary        float64
	BaseLine          *ComponentLine
	NormalWorkdays    int
	EffectiveWorkdays int
	FixedEarnings     []ComponentLine
	VariableEarnings  []ComponentLine
	Deductions        []ComponentLine
	BPJS              []BPJSRate
	TaxProfile        *TaxProfile
	TERRates          []TERRate
	Progressive       []TaxBracket
	JobExpense        *JobExpense
	LoanDeduction     float64
}

// ResultLine is one payslip line to persist.
type ResultLine struct {
	ComponentID string
	Code        string
	Name        string
	Type        string
	Amount      float64
	IsProrata   bool
	SlipOrder   int
	SourceTable string
	SourceID    string
}

// BPJSResult is one social security contribution to persist.
type BPJSResult struct {
	Kind                 string
	ProgramTypeID        string
	ProgramCode          string
	ContributionBase     float64
	EmployeePct          float64
	CompanyPct           float64
	EmployeeContribution float64
	CompanyContribution  float64
	SourceTable          string
	SourceID             string
}

// TaxResult is the PPh 21 calculation to persist.
type TaxResult struct {
	Method              string
	TERRateID           string
	TERRate             float64
	TaxableIncome       float64
	TaxAmount           float64
	AnnualTaxableIncome float64
	AnnualTax           float64
	PTKPID              string
	PTKPCode            string
	TERCategory         string
}

// CalcResult is the complete payroll result for one employee.
type CalcResult struct {
	BaseSalary              float64
	TotalFixedAllowances    float64
	TotalVariableAllowances float64
	TotalOvertime           float64
	GrossPay                float64
	EmployerBPJS            float64
	TaxableIncome           float64
	EmployeeBPJS            float64
	IncomeTax               float64
	LoanDeduction           float64
	OtherDeductions         float64
	TotalDeductions         float64
	NetPay                  float64
	EmployerCost            float64
	NormalWorkdays          int
	EffectiveWorkdays       int
	Lines                   []ResultLine
	BPJS                    []BPJSResult
	Tax                     *TaxResult
}

// Compute calculates one employee's payroll. It is pure so the financial
// rules can be tested without a database.
func Compute(in CalcInput) (CalcResult, error) {
	if in.TaxProfile == nil {
		return CalcResult{}, ErrNoTaxProfile
	}
	if len(in.TERRates) == 0 && len(in.Progressive) == 0 {
		return CalcResult{}, ErrNoTaxRate
	}

	base := Round2(in.BaseSalary)
	if in.NormalWorkdays > 0 {
		base = Prorate(base, in.EffectiveWorkdays, in.NormalWorkdays)
	}

	baseLine := in.BaseLine
	if baseLine == nil {
		baseLine = &ComponentLine{
			Code: "BASIC_SALARY", Name: "Gaji Pokok", Type: "EARNING",
			IsTaxable: true, IsHealthBase: true, IsLaborBase: true, IsSystem: true,
		}
	}

	var lines []ResultLine
	earnings := []ComponentLine{}
	addLine := func(line ComponentLine, amount float64) {
		if line.ComponentID != "" {
			lines = append(lines, ResultLine{
				ComponentID: line.ComponentID,
				Code:        line.Code,
				Name:        line.Name,
				Type:        line.Type,
				Amount:      amount,
				IsProrata:   line.IsProrata,
				SlipOrder:   line.SlipOrder,
				SourceTable: line.SourceTable,
				SourceID:    line.SourceID,
			})
		}
	}

	baseCopy := *baseLine
	baseCopy.Amount = base
	baseCopy.Type = "EARNING"
	addLine(baseCopy, base)
	earnings = append(earnings, baseCopy)

	fixedTotal := 0.0
	for _, line := range in.FixedEarnings {
		amount := Round2(line.Amount)
		if line.IsProrata && in.NormalWorkdays > 0 {
			amount = Prorate(amount, in.EffectiveWorkdays, in.NormalWorkdays)
		}
		copyLine := line
		copyLine.Amount = amount
		copyLine.Type = "EARNING"
		earnings = append(earnings, copyLine)
		addLine(copyLine, amount)
		fixedTotal += amount
	}

	variableTotal := 0.0
	overtimeTotal := 0.0
	for _, line := range in.VariableEarnings {
		amount := Round2(line.Amount)
		if line.IsProrata && in.NormalWorkdays > 0 {
			amount = Prorate(amount, in.EffectiveWorkdays, in.NormalWorkdays)
		}
		copyLine := line
		copyLine.Amount = amount
		copyLine.Type = "EARNING"
		earnings = append(earnings, copyLine)
		addLine(copyLine, amount)
		variableTotal += amount
		if line.IsOvertime {
			overtimeTotal += amount
		}
	}

	gross := Round2(base + fixedTotal + variableTotal)

	healthBase := 0.0
	laborBase := 0.0
	for _, line := range earnings {
		if line.IsHealthBase {
			healthBase += line.Amount
		}
		if line.IsLaborBase {
			laborBase += line.Amount
		}
	}
	if healthBase == 0 {
		healthBase = base
	}
	if laborBase == 0 {
		laborBase = base
	}

	bpjsResults := make([]BPJSResult, 0, len(in.BPJS))
	employeeBPJS := 0.0
	employerBPJS := 0.0
	for _, rate := range in.BPJS {
		basis := laborBase
		if strings.EqualFold(rate.Kind, "HEALTH") {
			basis = healthBase
		} else if !strings.EqualFold(rate.Kind, "LABOR") {
			continue
		}
		if rate.SalaryCap != nil && *rate.SalaryCap > 0 && basis > *rate.SalaryCap {
			basis = *rate.SalaryCap
		}
		basis = Round2(basis)
		employee := Round2(basis * rate.EmployeePct / 100)
		company := Round2(basis * rate.CompanyPct / 100)
		bpjsResults = append(bpjsResults, BPJSResult{
			Kind:                 strings.ToUpper(rate.Kind),
			ProgramTypeID:        rate.ProgramTypeID,
			ProgramCode:          rate.ProgramCode,
			ContributionBase:     basis,
			EmployeePct:          rate.EmployeePct,
			CompanyPct:           rate.CompanyPct,
			EmployeeContribution: employee,
			CompanyContribution:  company,
			SourceTable:          rate.SourceTable,
			SourceID:             rate.SourceID,
		})
		employeeBPJS += employee
		employerBPJS += company
	}
	employeeBPJS = Round2(employeeBPJS)
	employerBPJS = Round2(employerBPJS)

	taxable := 0.0
	for _, line := range earnings {
		if line.IsTaxable {
			taxable += line.Amount
		}
	}
	taxable = Round2(taxable)

	tax := &TaxResult{
		TaxableIncome: taxable,
		PTKPID:        in.TaxProfile.PTKPID,
		PTKPCode:      in.TaxProfile.Code,
		TERCategory:   in.TaxProfile.TERCategory,
	}
	if rate := findTER(taxable, in.TERRates); rate != nil {
		tax.Method = "TER"
		tax.TERRateID = rate.ID
		tax.TERRate = rate.Rate
		tax.TaxAmount = Round2(taxable * rate.Rate / 100)
	} else if len(in.Progressive) > 0 {
		tax.Method = "PROGRESSIVE"
		annualGross := taxable * 12
		annualJobExpense := 0.0
		if in.JobExpense != nil {
			annualJobExpense = annualGross * in.JobExpense.RatePct / 100
			if in.JobExpense.AnnualCap > 0 && annualJobExpense > in.JobExpense.AnnualCap {
				annualJobExpense = in.JobExpense.AnnualCap
			}
			annualJobExpense = Round2(annualJobExpense)
		}
		annualNet := annualGross - annualJobExpense
		annualTaxable := annualNet - in.TaxProfile.AnnualPTKP
		if annualTaxable < 0 {
			annualTaxable = 0
		}
		annualTaxable = Round2(annualTaxable)
		annualTax := ProgressiveTax(annualTaxable, in.Progressive)
		tax.AnnualTaxableIncome = annualTaxable
		tax.AnnualTax = Round2(annualTax)
		tax.TaxAmount = Round2(annualTax / 12)
	} else {
		return CalcResult{}, ErrNoTaxRate
	}

	otherDeductions := 0.0
	for _, line := range in.Deductions {
		amount := Round2(line.Amount)
		if line.IsProrata && in.NormalWorkdays > 0 {
			amount = Prorate(amount, in.EffectiveWorkdays, in.NormalWorkdays)
		}
		copyLine := line
		copyLine.Amount = amount
		copyLine.Type = "DEDUCTION"
		addLine(copyLine, amount)
		otherDeductions += amount
	}
	otherDeductions = Round2(otherDeductions)
	loan := Round2(in.LoanDeduction)
	totalDeductions := Round2(employeeBPJS + tax.TaxAmount + loan + otherDeductions)

	sort.SliceStable(lines, func(i, j int) bool {
		if lines[i].SlipOrder != lines[j].SlipOrder {
			return lines[i].SlipOrder < lines[j].SlipOrder
		}
		return lines[i].Code < lines[j].Code
	})

	return CalcResult{
		BaseSalary:              base,
		TotalFixedAllowances:    Round2(fixedTotal),
		TotalVariableAllowances: Round2(variableTotal),
		TotalOvertime:           Round2(overtimeTotal),
		GrossPay:                gross,
		EmployerBPJS:            employerBPJS,
		TaxableIncome:           taxable,
		EmployeeBPJS:            employeeBPJS,
		IncomeTax:               tax.TaxAmount,
		LoanDeduction:           loan,
		OtherDeductions:         otherDeductions,
		TotalDeductions:         totalDeductions,
		NetPay:                  Round2(gross - totalDeductions),
		EmployerCost:            Round2(gross + employerBPJS),
		NormalWorkdays:          in.NormalWorkdays,
		EffectiveWorkdays:       in.EffectiveWorkdays,
		Lines:                   lines,
		BPJS:                    bpjsResults,
		Tax:                     tax,
	}, nil
}

// Prorate scales an amount by attendance days. A missing summary (normal <= 0)
// keeps the full amount; overtime days do not increase pay.
func Prorate(amount float64, effective, normal int) float64 {
	if normal <= 0 || effective >= normal {
		return Round2(amount)
	}
	if effective <= 0 {
		return 0
	}
	return Round2(amount * float64(effective) / float64(normal))
}

// findTER returns the bracket that contains the income. The latest lower bound
// wins when configured brackets overlap.
func findTER(income float64, rates []TERRate) *TERRate {
	var best *TERRate
	for i := range rates {
		r := &rates[i]
		if income < r.Lower {
			continue
		}
		if r.HasUpper && income > r.Upper {
			continue
		}
		if best == nil || r.Lower > best.Lower {
			best = r
		}
	}
	return best
}

// ProgressiveTax applies non-overlapping annual brackets.
func ProgressiveTax(taxable float64, brackets []TaxBracket) float64 {
	sorted := append([]TaxBracket(nil), brackets...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Lower < sorted[j].Lower })
	tax := 0.0
	for _, b := range sorted {
		if taxable <= b.Lower {
			continue
		}
		upper := taxable
		if b.HasUpper && b.Upper < upper {
			upper = b.Upper
		}
		if upper > b.Lower {
			tax += (upper - b.Lower) * b.Rate / 100
		}
	}
	return Round2(tax)
}

// Round2 rounds half away from zero to two decimal places.
func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}
