package people

import "testing"

func TestClassKey(t *testing.T) {
	for in, want := range map[string]string{
		"V-A": "5a", "Std 5 A": "5a", "5th A": "5a", "Class V Section A": "5a", "5A": "5a", "X": "10", "LKG B": "lkgb", "L.K.G - B": "lkgb",
		"11 A": "11a", "1 1A": "1 1a", "5 V": "5v", "Nursery": "nursery", "": "",
	} {
		if got := classKey(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestDate(t *testing.T) {
	for in, want := range map[string]string{
		"1/4/2026": "2026-04-01", "2026-04-01": "2026-04-01", "01-04-26": "2026-04-01", "1-Apr-26": "2026-04-01", "2026-04-01 00:00:00": "2026-04-01",
		"04/25/2016": "", "31/02/2016": "", "42000": "",
	} {
		if got, ok := date(in); got != want || ok != (want != "") {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestNoFieldSharesAHeading(t *testing.T) {
	for _, fields := range [][]ImportField{studentFields, employeeFields} {
		owner := map[string]string{}
		for _, f := range fields {
			for _, a := range append(f.aliases, heading(f.Label)) {
				if other := owner[a]; other != "" && other != f.Name {
					t.Errorf("heading %q belongs to both %s and %s", a, other, f.Name)
				}
				owner[a] = f.Name
			}
		}
	}
}
