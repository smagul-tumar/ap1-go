package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

// countRacy is WRONG on purpose: the shared counter has no lock.
func countRacy(books []batch.Book, after, workers int) int {
	total := 0
	var wg sync.WaitGroup
	size := (len(books) + workers - 1) / workers
	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)
		go func(part []batch.Book) {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					total++ // DATA RACE: several goroutines write without a lock
				}
			}
		}(books[start:end])
	}
	wg.Wait()
	return total
}

func main() {
	mode := flag.String("mode", "all", "all | racy | cancel")
	flag.Parse()

	books := batch.Generate(1000)
	const after = 2000

	switch *mode {
	case "racy":
		fmt.Println("racy:", countRacy(books, after, 4))

	case "cancel":
		before := runtime.NumGoroutine()
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // cancel at once: the run must stop early
		n, err := batch.CountChannels(ctx, books, after, 4)
		time.Sleep(10 * time.Millisecond)
		fmt.Println("counted before stop:", n <= 325)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	default:
		seq := batch.CountSequential(books, after)
		ch, err := batch.CountChannels(context.Background(), books, after, 4)
		mu := batch.CountMutex(books, after, 4)
		fmt.Println("sequential:", seq)
		fmt.Println("channels:  ", ch, err)
		fmt.Println("mutex:     ", mu)
		fmt.Println("all equal: ", seq == ch && ch == mu)
	}
}
