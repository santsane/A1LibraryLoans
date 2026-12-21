package catalog

// MaxLoanDays is the longest loan period allowed.
const MaxLoanDays = 30

type Book struct {
	ID       int
	Title    string
	LoanDays int // 0 means the book is available
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

// Catalog keeps books in arrival order (books) and remembers where each
// ID is stored (index). The zero value is ready to use.
type Catalog struct {
	books []Book
	index map[int]int // book ID -> position in books
}

func (c *Catalog) Add(id int, title string) bool {
	if id < 0 || title == "" {
		return false
	}
	if _, exists := c.index[id]; exists {
		return false
	}
	if c.index == nil { // a nil map can be read but not written
		c.index = make(map[int]int)
	}
	c.index[id] = len(c.books)
	c.books = append(c.books, Book{ID: id, Title: title})
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	pos, ok := c.index[id] // ok is what tells a miss from position 0
	if !ok {
		return Book{}, false
	}
	return c.books[pos], true
}

func (c *Catalog) Books() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

func ValidPeriod(days int) bool {
	// TODO: check both limits.
	return false
}

func (c *Catalog) Borrow(id, days int) string {
	// TODO: check errors in the order given in the brief.
	return ""
}

func (c *Catalog) Return(id int) string {
	// TODO: update the book only on a successful return.
	return ""
}
