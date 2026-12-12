package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	periods := []int{14, 0, -3, 45}
	for i, days := range periods {
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> valid=%t (%s)\n", i+1, days, ok, msg)
		defer fmt.Println("done (deferred 1)")
		defer fmt.Println("closing report (deferred 2)")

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
