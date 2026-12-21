package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

// describe only uses the interface, so any Finder works here.
func describe(f catalog.Finder, id int) string {
	b, ok := f.Lookup(id)
	if !ok {
		return fmt.Sprintf("%d MISSING", id)
	}
	if b.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", b.ID, b.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", b.ID, b.Title, b.LoanDays)
}

// printSummary counts the books when it runs, not when it was deferred.
func printSummary(c *catalog.Catalog) {
	available, onLoan := 0, 0
	for _, b := range c.Books() {
		if b.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", available+onLoan, available, onLoan)
}

func main() {
	// TODO: register two deferred calls and run the sequence in the brief.
	// Add the fmt import when you start printing.
}
