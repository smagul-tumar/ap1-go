// Package catalog keeps books in order and finds them by ID.
package catalog

import (
	"errors"
	"fmt"
	"strings"
)

// Book is one record in the catalog.
type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

// String makes fmt.Println print a book nicely (fmt.Stringer).
func (b Book) String() string {
	return fmt.Sprintf("#%d %s — %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

// Errors the caller can check with errors.Is.
var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

// Catalog stores books in a slice (order) and an index map (fast lookup).
type Catalog struct {
	books []Book
	byID  map[int]int
}

// New returns an empty catalog that is ready to use.
func New() *Catalog {
	return &Catalog{byID: make(map[int]int)}
}

// Add puts a book at the end. A book with an ID that already exists is rejected.
func (c *Catalog) Add(b Book) error {
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}
	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

// FindByID returns the book with this ID or ErrNotFound.
func (c *Catalog) FindByID(id int) (Book, error) {
	i, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return c.books[i], nil
}

// Len returns the number of books.
func (c *Catalog) Len() int {
	return len(c.books)
}

// All returns a copy of the books in order, so the caller cannot change the catalog by accident.
func (c *Catalog) All() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

// Finder is anything that can look up a book by ID.
type Finder interface {
	FindByID(id int) (Book, error)
}

// Compile-time check: *Catalog satisfies Finder.
var _ Finder = (*Catalog)(nil)

// A1. Rename changes the title of a book by ID.
// Only c.books[i] needs to be updated because the book is stored in one place (byID stores only the index).
func (c *Catalog) Rename(id int, title string) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("rename %d: %w", id, ErrNotFound)
	}
	c.books[i].Title = title
	return nil
}

// A2. Search returns books whose title contains q (case-insensitive), keeping catalog order.
func (c *Catalog) Search(q string) []Book {
	q = strings.ToLower(q)
	var out []Book
	for _, b := range c.books {
		if strings.Contains(strings.ToLower(b.Title), q) {
			out = append(out, b)
		}
	}
	return out
}

// A3. Remove deletes a book by ID and updates indices of all books that shifted left.
func (c *Catalog) Remove(id int) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("remove %d: %w", id, ErrNotFound)
	}
	c.books = append(c.books[:i], c.books[i+1:]...)
	delete(c.byID, id)
	for j := i; j < len(c.books); j++ {
		c.byID[c.books[j].ID] = j
	}
	return nil
}

// A4. SliceCatalog is a second Finder implementation that searches a slice with a loop.
// For 100,000 books, Catalog is much faster because map lookup takes O(1) (one step),
// whereas SliceCatalog has to scan up to 100,000 elements in a loop (O(n)).
type SliceCatalog struct {
	books []Book
}

func NewSliceCatalog(books []Book) *SliceCatalog {
	cp := make([]Book, len(books))
	copy(cp, books)
	return &SliceCatalog{books: cp}
}

func (s *SliceCatalog) FindByID(id int) (Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
}

var _ Finder = (*SliceCatalog)(nil)
