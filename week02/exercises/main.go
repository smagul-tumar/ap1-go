package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

// B1: Member struct
type Member struct {
	ID    int
	Name  string
	Email string
}

// I1: Shelf with pointer receiver (*Shelf) so changes are kept
type Shelf struct {
	titles []string
}

// One-character fix: (s *Shelf) instead of (s Shelf).
// With a value receiver, Add modifies a copy and the original stays empty.
func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

// I2: Group books by author
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	res := make(map[string][]catalog.Book)
	for _, b := range books {
		res[b.Author] = append(res[b.Author], b)
	}
	return res
}

// I4: emptyFinder always returns catalog.ErrNotFound
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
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
	// B1. Struct
	fmt.Println("=== B1 ===")
	m1 := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}
	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@example.com"
	fmt.Printf("%+v\n%+v\n", m1, m2)

	// B2. Predict len and cap
	// Prediction: 2 3 3 3 4 6
	fmt.Println("=== B2 ===")
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	// B3. Missing or zero?
	fmt.Println("=== B3 ===")
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		v, ok := scores[name]
		if !ok {
			fmt.Println(name, "-> no such student")
		} else if v == 0 {
			fmt.Println(name, "-> score 0 (present)")
		} else {
			fmt.Printf("%s -> score %d\n", name, v)
		}
	}

	// B4. Count by year
	fmt.Println("=== B4 ===")
	books := []catalog.Book{
		{ID: 1, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 2, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
	}
	byYear := make(map[int]int)
	for _, b := range books {
		byYear[b.Year]++
	}
	fmt.Println("books from 2022:", byYear[2022])

	// I1. Fix the bug
	fmt.Println("=== I1 ===")
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println("shelf len:", len(sh.titles)) // 1

	//  I2. Group by author
	fmt.Println("=== I2 ===")
	grouped := byAuthor(books)
	fmt.Println("Alex Edwards books:")
	for _, b := range grouped["Alex Edwards"] {
		fmt.Println("-", b.Title)
	}

	// I3. Predict sharing
	// Prediction: [1 2 99 4] (a shares the underlying array with nums, so 99 overwrites nums[2])
	fmt.Println("=== I3 ===")
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	// I4. Your own Finder
	fmt.Println("=== I4 ===")
	show(emptyFinder{}, 10) // prints: not found: 10

	// --- Advanced A1–A4 demo ---
	fmt.Println("\n=== Advanced A1-A4 ===")
	_ = c.Add(catalog.Book{ID: 3, Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017})

	// A1: Rename
	if err := c.Rename(2, "Let's Go (2nd ed.)"); err != nil {
		fmt.Println("rename error:", err)
	}
	show(c, 2)

	// A2: Search
	fmt.Println("search 'go':", c.Search("go"))

	// A3: Remove middle book (ID 2), then find third book (ID 3)
	if err := c.Remove(2); err != nil {
		fmt.Println("remove error:", err)
	}
	show(c, 3)

	// A4: SliceCatalog with show
	sc := catalog.NewSliceCatalog(c.All())
	show(sc, 3)
}
