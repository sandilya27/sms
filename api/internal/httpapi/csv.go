package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

// Sheet is a file for a spreadsheet.
type Sheet struct {
	ContentType  string `header:"Content-Type"`
	Disposition  string `header:"Content-Disposition"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

// Cell stops a spreadsheet from running typed text, such as a name, as a formula.
func Cell(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// Rupees writes paise as a plain number: 1234.50.
func Rupees(paise int64) string {
	sign := ""
	if paise < 0 {
		sign, paise = "-", -paise
	}
	return sign + strconv.FormatInt(paise/100, 10) + fmt.Sprintf(".%02d", paise%100)
}

// NewSheet makes a CSV file. Pass typed text through Cell first.
func NewSheet(name string, rows [][]string) (*Sheet, error) {
	var out bytes.Buffer
	out.WriteString("\ufeff") // or Excel misreads names in Indian scripts
	err := csv.NewWriter(&out).WriteAll(rows)
	return &Sheet{"text/csv; charset=utf-8", `attachment; filename="` + name + `.csv"`, "private, no-store", out.Bytes()}, err
}
