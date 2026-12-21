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
	var c catalog.Catalog

	// deferred calls run last-in-first-out, so CLOSED is registered first
	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	adds := []struct {
		id    int
		title string
	}{{42, "Dune"}, {7, "Solaris"}, {42, "Other"}, {0, "Dune"}}
	for _, a := range adds {
		fmt.Println("ADD", a.id, c.Add(a.id, a.title))
	}

	loans := [][2]int{{42, 14}, {42, 7}, {7, 0}, {99, 10}, {7, 30}}
	for _, l := range loans {
		fmt.Println("BORROW", l[0], l[1], c.Borrow(l[0], l[1]))
	}

	fmt.Println("RETURN", 42, c.Return(42))

	for _, b := range c.Books() {
		fmt.Println(describe(&c, b.ID))
	}
	fmt.Println(describe(&c, 99))
}
