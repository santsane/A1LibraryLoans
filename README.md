# Assignment 1. Library loans in Go

**Name:** Sanzhar Zhunis
**Group:** SE-2519
**Repository:** https://github.com/santsane/A1LibraryLoans

## How to run
Needs Go 1.26 or later. From the folder that contains go.mod:

    go test -v ./...
    go run .
    go fmt ./...

`go run .` prints the 16 lines in expected.txt. The program works the results out itself and never reads expected.txt.

## Why a slice and a map
The slice (`books`) keeps the books in the order they arrived, and `Books()` loops over it, so the listing always comes out in that order. Go maps have no fixed order, so a map alone could not do that.
The map (`index`) goes from a book ID to its position in the slice. It lets `Lookup`, `Borrow` and `Return` find a book directly instead of looping through the whole slice each time. `Add` also uses it to spot duplicate IDs.

## Missing ID or position zero
I use the second value that a map lookup gives back: `pos, ok := c.index[id]`. If `ok` is false the ID is not in the catalog. If `ok` is true the book exists, even when `pos` is 0. I never test `pos == 0`, because 0 is the position of the first book. Book ID 0 is valid for the same reason.

## Deferred calls
In `main` I defer two calls, in this order: `fmt.Println("CLOSED")` first, then `printSummary(&c)`. Deferred calls run last-in-first-out, so the summary runs first when main returns and CLOSED prints last.
The arguments of a deferred call are evaluated when the `defer` line runs, not when the function runs. For `printSummary(&c)` the argument is a pointer to the catalog, so the function still reads the books at the end. That is why it shows the final state (after the borrows and the return) and not the empty catalog from when it was deferred. If I had deferred `printSummary(c.Books())`, the copy would have been taken at the start and the totals would be wrong.

## Two extra checks
Both are tests in `catalog/extra_test.go`.

| | Check 1 | Check 2 |
|---|---|---|
| Start state | Book 7 "Solaris" on loan for 30 days | Book 42 "Dune" borrowed for 14 days |
| Request | `Borrow(7, 0)` | `Return(42)` twice |
| Expected | `INVALID_DAYS`, loan stays at 30 | first `OK`, second `AVAILABLE`, LoanDays 0 |
| Actual | `INVALID_DAYS`, LoanDays still 30 | first `OK`, second `AVAILABLE`, LoanDays 0 |

Check 1 shows that the period is checked before the active loan, as the brief says. Both tests passed when I ran `go test -v ./...`.

## Sources and AI acknowledgement
I used Gemini to help me learn certain Go concepts for this assignment by explaining them, e.g. slice and map indexing, comma-ok lookups, etc. I checked the result by running `go test -v ./...`, `go vet ./...` and `go run .`, comparing the output with expected.txt line by line. The supplied tests were not changed. No other sources were used.
