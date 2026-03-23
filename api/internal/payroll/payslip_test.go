package payroll

import (
	"os"
	"strings"
	"testing"
)

func TestPayslip(t *testing.T) {
	s := Slip{School: "Greenfield Public School", Address: "14 Lake Road, Bengaluru", Month: "2026-02", Name: "दीपा Rao", EmployeeNo: "=1+1", JobTitle: "Teacher", Days: 28, UnpaidDays: 1.5,
		Lines: []PayLine{{"earning", "Basic pay", 2650000}, {"earning", "Bonus", 50000}, {"earning", "Bonus", 1}, {"deduction", "Provident fund", 180000}}, Earned: 2700001, Deducted: 180000, Net: 2520001}
	doc, err := drawSlip(s, "2026-02-28", "bottle", nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := doc.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if path := os.Getenv("PAYSLIP_PDF"); path != "" {
		if err := os.WriteFile(path, out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rows := sheetRows([]Slip{s, {Name: "B", Lines: []PayLine{{"earning", "Basic pay", 100}}}})
	if got := strings.Join(rows[1], "|"); got != "'=1+1|दीपा Rao|Teacher|28|1.5|26500.00|500.01|1800.00|27000.01|1800.00|25200.01" {
		t.Error(got)
	}
	if len(rows[2]) != len(rows[0]) || rows[2][6] != "0.00" {
		t.Error(rows[2])
	}
}
