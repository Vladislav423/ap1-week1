package main

import "fmt"

const MaxLoanDays = 30

func validateLoanPeriod(days int) (bool, string) {
	switch {
	case days < 0:
		return false, "a loan period cannot be negative"
	case days == 0:
		return false, "a loan must last at least 1 day"
	case days > MaxLoanDays:
		return false, fmt.Sprintf("the maximum is %d days", MaxLoanDays)
	default:
		return true, "ok"
	}
}

func report(days int) {
	if ok, reason := validateLoanPeriod(days); ok {
		fmt.Printf("%3d days: VALID\n", days)
	} else {
		fmt.Printf("%3d days: INVALID (%s)\n", days, reason)
	}
}

func main() {
	report(14)
	report(1)
	report(30)
	report(0)
	report(-5)
	report(45)
}
