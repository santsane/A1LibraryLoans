package catalog_test

import (
	"example.com/assignment1/catalog"
	"testing"
)

// Check 1: an invalid period on a book that is already on loan.
func TestInvalidPeriodOnActiveLoan(t *testing.T) {
	var c catalog.Catalog
	c.Add(7, "Solaris")
	c.Borrow(7, 30)
	if got := c.Borrow(7, 0); got != "INVALID_DAYS" {
		t.Fatalf("got %s, want INVALID_DAYS", got)
	}
	if b, _ := c.Lookup(7); b.LoanDays != 30 {
		t.Fatalf("loan changed to %d days", b.LoanDays)
	}
}

// Check 2: returning the same book twice.
func TestSecondReturn(t *testing.T) {
	var c catalog.Catalog
	c.Add(42, "Dune")
	c.Borrow(42, 14)
	if got := c.Return(42); got != "OK" {
		t.Fatalf("first return: %s", got)
	}
	if got := c.Return(42); got != "AVAILABLE" {
		t.Fatalf("second return: got %s, want AVAILABLE", got)
	}
	if b, _ := c.Lookup(42); b.LoanDays != 0 {
		t.Fatalf("LoanDays is %d, want 0", b.LoanDays)
	}
}
