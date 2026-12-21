package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	// TODO: add private storage for ordered books and an ID index.
}

func (c *Catalog) Add(id int, title string) bool {
	// TODO: validate the record and add it once.
	return false
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	// TODO: find the ID using your index.
	return Book{}, false
}

func (c *Catalog) Books() []Book {
	// TODO: return an independent copy in arrival order.
	return nil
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
