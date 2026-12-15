package main

import "fmt"

// B1
type Member struct {
	ID    int
	Name  string
	Email string
}

func runB1() {
	fmt.Println("--- B1 ---")
	m1 := Member{
		ID:    1,
		Name:  "Ali",
		Email: "ali@example.com",
	}

	var m2 Member
	m2.ID = 2
	m2.Name = "Dana"
	m2.Email = "dana@example.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)
}

// B2
func runB2() {
	fmt.Println("--- B2 ---")
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
}

// B3
func runB3() {
	fmt.Println("--- B3 ---")
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	names := []string{"aigerim", "daniyar", "timur"}
	for _, name := range names {
		val, ok := scores[name]
		switch {
		case !ok:
			fmt.Printf("%s: no such student\n", name)
		case val == 0:
			fmt.Printf("%s: score 0 (present)\n", name)
		default:
			fmt.Printf("%s: score %d\n", name, val)
		}
	}
}

// B4
type BookItem struct {
	Title string
	Year  int
}

func runB4() {
	fmt.Println("--- B4 ---")
	books := []BookItem{
		{Title: "Book A", Year: 2022},
		{Title: "Book B", Year: 2021},
		{Title: "Book C", Year: 2022},
		{Title: "Book D", Year: 2024},
	}

	byYear := make(map[int]int)
	for _, b := range books {
		byYear[b.Year]++
	}

	fmt.Println("counts by year:", byYear)
	fmt.Println("books from 2022:", byYear[2022])
}

func main() {
	runB1()
	runB2()
	runB3()
	runB4()
}
