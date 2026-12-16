package catalog

import (
	"errors"
	"fmt"
)

var (
	ErrDuplicateID = errors.New("duplicate ID")
	ErrNotFound    = errors.New("not found")
)

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("#%d %s - %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

type Catalog struct {
	books []Book
	byID  map[int]int
}

func New() *Catalog {
	return &Catalog{
		byID: make(map[int]int),
	}
}

func (c *Catalog) Add(b Book) error {
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}
	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

func (c *Catalog) FindByID(id int) (Book, error) {
	i, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return c.books[i], nil
}

func (c *Catalog) Len() int {
	return len(c.books)
}

func (c *Catalog) All() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

type Finder interface {
	FindByID(id int) (Book, error)
}

var _ Finder = (*Catalog)(nil)
