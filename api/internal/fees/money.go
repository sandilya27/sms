package fees

import (
	"strconv"
	"strings"
)

// Rupees shows paise with Indian grouping: 12500050 is ₹1,25,000.50.
func Rupees(paise int64) string {
	sign := ""
	if paise < 0 {
		sign, paise = "-", -paise
	}
	whole := strconv.FormatInt(paise/100, 10)
	out := whole[max(0, len(whole)-3):]
	for rest := whole[:max(0, len(whole)-3)]; rest != ""; rest = rest[:max(0, len(rest)-2)] {
		out = rest[max(0, len(rest)-2):] + "," + out
	}
	if p := paise % 100; p > 0 {
		out += "." + strconv.FormatInt(100+p, 10)[1:]
	}
	return sign + "₹" + out
}

var ones = strings.Fields("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen")
var tens = strings.Fields("- - twenty thirty forty fifty sixty seventy eighty ninety")

func words(n int64) string {
	for _, step := range []struct {
		size int64
		name string
	}{{10_000_000, "crore"}, {100_000, "lakh"}, {1000, "thousand"}, {100, "hundred"}} {
		if n >= step.size {
			out := words(n/step.size) + " " + step.name
			if n%step.size > 0 {
				out += " " + words(n%step.size)
			}
			return out
		}
	}
	if n < 20 {
		return ones[n]
	}
	if n%10 == 0 {
		return tens[n/10]
	}
	return tens[n/10] + "-" + ones[n%10]
}

// InWords writes an amount the way Indian receipts do: "Rupees one lakh and fifty paise only".
func InWords(paise int64) string {
	out := "Rupees " + words(paise/100)
	if p := paise % 100; p > 0 {
		out += " and " + words(p) + " paise"
	}
	return out + " only"
}
