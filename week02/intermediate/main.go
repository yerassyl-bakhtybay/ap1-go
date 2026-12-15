package main

import (
	"errors"
	"fmt"
)

// I1
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func runI1() {
	fmt.Println("--- I1 ---")
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))
}

// I2
type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func byAuthor(books []Book) map[string][]Book {
	grouped := make(map[string][]Book)
	for _, b := range books {
		grouped[b.Author] = append(grouped[b.Author], b)
	}
	return grouped
}

func runI2() {
	fmt.Println("--- I2 ---")
	books := []Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2020},
	}

	grouped := byAuthor(books)
	targetAuthor := "Alex Edwards"
	fmt.Printf("Books by %s:\n", targetAuthor)
	for _, b := range grouped[targetAuthor] {
		fmt.Println("-", b.Title)
	}
}

// I3
func runI3() {
	fmt.Println("--- I3 ---")
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)
}

// I4
var ErrNotFound = errors.New("book not found")

type Finder interface {
	FindByID(id int) (Book, error)
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (Book, error) {
	return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
}

func show(f Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

func runI4() {
	fmt.Println("--- I4 ---")
	show(emptyFinder{}, 42)
}

func main() {
	runI1()
	runI2()
	runI3()
	runI4()
}
