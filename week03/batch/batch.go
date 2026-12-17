// Package batch counts catalog records sequentially and concurrently.
package batch

import (
	"context"
	"fmt"
	"sync"
)

// Book is one catalog record.
type Book struct {
	ID    int
	Title string
	Year  int
}

// Generate makes n books with years 1950..2025.
func Generate(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{ID: i + 1, Title: fmt.Sprintf("Book %d", i+1), Year: 1950 + i%76}
	}
	return books
}

// CountSequential is the reference answer: one loop, no goroutines.
func CountSequential(books []Book, after int) int {
	n := 0
	for _, b := range books {
		if b.Year > after {
			n++
		}
	}
	return n
}

// CountChannels counts with a worker pool.
// A producer sends books into jobs, workers send 1 for each match into results,
// and a coordinator closes results after all workers have finished.
// If ctx is cancelled, everyone stops and the error is returned.
func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	jobs := make(chan Book)
	results := make(chan int)
	var wg sync.WaitGroup

	// workers
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	// coordinator: close results only after every worker has finished
	go func() {
		wg.Wait()
		close(results)
	}()

	// producer: send every book, stop early if the context is cancelled
	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for r := range results {
		total += r
	}
	return total, ctx.Err()
}

// CountMutex splits the books into parts; every goroutine adds to one shared
// counter, protected by a mutex.
func CountMutex(books []Book, after, workers int) int {
	var (
		mu    sync.Mutex
		total int
		wg    sync.WaitGroup
	)
	size := (len(books) + workers - 1) / workers
	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)
		go func(part []Book) {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}(books[start:end])
	}
	wg.Wait()
	return total
}
