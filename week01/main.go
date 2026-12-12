package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	defer fmt.Println("done (deferred 1)")
	defer fmt.Println("closing report (deferred 2)")

	var n int
	fmt.Println("How many periods?")
	fmt.Scan(&n)

	periods := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&periods[i])
	}

	for i, days := range periods {
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> valid=%t (%s)\n", i+1, days, ok, msg)
	}

	reader := "guest"
	switch reader {
	case "student":
		fmt.Println("limit: 14 days")
	case "teacher":
		fmt.Println("limit: 30 days")
	default:
		fmt.Println("limit: 7 days")
	}
}
