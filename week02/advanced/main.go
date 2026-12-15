package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

type SliceCatalog struct {
	books []catalog.Book
}

func (s SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

func main() {
	c := catalog.New()
	_ = c.Add(catalog.Book{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015})
	_ = c.Add(catalog.Book{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022})
	_ = c.Add(catalog.Book{ID: 3, Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017})

	// A1:
	fmt.Println("--- A1 ---")
	if err := c.Rename(2, "Let's Go (2nd Edition)"); err != nil {
		fmt.Println("rename error:", err)
	}
	show(c, 2)
	if err := c.Rename(999, "Missing"); err != nil {
		fmt.Println("missing rename:", err)
	}

	// A2:
	fmt.Println("--- A2 ---")
	for _, b := range c.Search("go") {
		fmt.Println("match:", b)
	}

	// A3:
	fmt.Println("--- A3 ---")
	if err := c.Remove(2); err != nil {
		fmt.Println("remove error:", err)
	}
	fmt.Println("len after remove:", c.Len())
	show(c, 2)
	show(c, 3)

	// A4:
	fmt.Println("--- A4 ---")
	sc := SliceCatalog{
		books: []catalog.Book{
			{ID: 10, Title: "Clean Code", Author: "Robert C. Martin", Year: 2008},
			{ID: 20, Title: "Designing Data-Intensive Applications", Author: "Martin Kleppmann", Year: 2017},
		},
	}
	show(sc, 20)
	show(sc, 99)
}
