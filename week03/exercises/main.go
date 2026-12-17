package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"time"

	"batchapp/batch"
)

// B4: compute every square in its own goroutine and return results in input order.
func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func(idx, val int) {
			defer wg.Done()
			res[idx] = val * val // each goroutine writes to its own index: no race
		}(i, n)
	}
	wg.Wait()
	return res
}

// I2: return the first value from ch or an error after duration d.
func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(d):
		return "", errors.New("timeout")
	}
}

// I3: safely append book titles from multiple goroutines using a mutex.
// Why append is not safe without a lock: append reads and updates the shared slice
// header (length, capacity, backing array pointer) and may allocate/copy a new array.
// Concurrent appends cause a data race, lost elements, or corrupted slice state.
func collectTitlesSafe(books []batch.Book, workers int) []string {
	var (
		mu     sync.Mutex
		titles []string
		wg     sync.WaitGroup
	)
	size := (len(books) + workers - 1) / workers
	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)
		go func(part []batch.Book) {
			defer wg.Done()
			for _, b := range part {
				mu.Lock()
				titles = append(titles, b.Title)
				mu.Unlock()
			}
		}(books[start:end])
	}
	wg.Wait()
	return titles
}

// I4: workers send the year of each book after 2000; main builds map[int]int.
// Main is the only goroutine writing to the map, so no mutex is needed and there is no data race.
func countByYear(books []batch.Book, after, workers int) map[int]int {
	jobs := make(chan batch.Book)
	years := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > after {
					years <- b.Year
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(years)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			jobs <- b
		}
	}()

	counts := make(map[int]int)
	for y := range years {
		counts[y]++
	}
	return counts
}

// A1: two counts (after 2000 and before 1970) in one pass using a struct result.
type TwoCounts struct {
	After2000  int
	Before1970 int
}

func countTwoPass(ctx context.Context, books []batch.Book, workers int) (TwoCounts, error) {
	jobs := make(chan batch.Book)
	results := make(chan TwoCounts)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				var c TwoCounts
				if b.Year > 2000 {
					c.After2000 = 1
				} else if b.Year < 1970 {
					c.Before1970 = 1
				} else {
					continue
				}
				select {
				case results <- c:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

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

	var total TwoCounts
	for r := range results {
		total.After2000 += r.After2000
		total.Before1970 += r.Before1970
	}
	return total, ctx.Err()
}

// A2: CountChannels with slow workers (1ms sleep per book) to test context.WithTimeout.
func countChannelsSlow(ctx context.Context, books []batch.Book, after, workers int) (int, error) {
	jobs := make(chan batch.Book)
	results := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				time.Sleep(time.Millisecond)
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

	go func() {
		wg.Wait()
		close(results)
	}()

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

// A4: each worker counts locally and sends one number when jobs is closed.
func countChannelsLocal(ctx context.Context, books []batch.Book, after, workers int) (int, error) {
	jobs := make(chan batch.Book)
	results := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := 0
			for b := range jobs {
				if b.Year > after {
					local++
				}
			}
			select {
			case results <- local:
			case <-ctx.Done():
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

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

func main() {
	// B1. Wait for them
	// Without a WaitGroup, main may finish before some or all goroutines print.
	// With a WaitGroup, main waits until all 5 goroutines have finished printing.
	fmt.Println("=== B1 ===")
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Println("hello", n)
		}(i)
	}
	wg.Wait()

	// B2. Predict
	// Prediction: 10 20 0 false
	fmt.Println("=== B2 ===")
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)
	for v := range ch {
		fmt.Print(v, " ")
	}
	v, ok := <-ch
	fmt.Println(v, ok)

	// B3. Fix the deadlock in two different ways
	fmt.Println("=== B3 ===")
	// Way 1: use a buffered channel with capacity 1
	ch1 := make(chan string, 1)
	ch1 <- "ping (buffered)"
	fmt.Println(<-ch1)
	// Way 2: send in a separate goroutine
	ch2 := make(chan string)
	go func() {
		ch2 <- "ping (goroutine)"
	}()
	fmt.Println(<-ch2)

	// B4. Results in order
	fmt.Println("=== B4 ===")
	fmt.Println("squares:", squares([]int{1, 2, 3, 4, 5}))

	// I1. Predict select
	// Prediction:
	// queued 1
	// full 2
	// full 3
	fmt.Println("=== I1 ===")
	jobs := make(chan int, 1)
	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}

	// I2. Timeout
	fmt.Println("=== I2 ===")
	fastCh := make(chan string, 1)
	fastCh <- "ready"
	val, err := firstOrTimeout(fastCh, 20*time.Millisecond)
	fmt.Println("fast:", val, err)
	slowCh := make(chan string)
	val, err = firstOrTimeout(slowCh, 10*time.Millisecond)
	fmt.Println("slow:", val, err)

	// I3. Find and fix the race
	fmt.Println("=== I3 ===")
	books := batch.Generate(1000)
	titles := collectTitlesSafe(books, 4)
	fmt.Println("collected titles:", len(titles))

	// I4. Count by year
	fmt.Println("=== I4 ===")
	byYear := countByYear(books, 2000, 4)
	var years []int
	for y := range byYear {
		years = append(years, y)
	}
	sort.Ints(years)
	fmt.Printf("distinct years > 2000: %d (e.g. %d: %d, %d: %d)\n",
		len(years), years[0], byYear[years[0]], years[len(years)-1], byYear[years[len(years)-1]])

	// A1. Two counts, one pass
	fmt.Println("=== A1 ===")
	two, err := countTwoPass(context.Background(), books, 4)
	fmt.Printf("after 2000: %d, before 1970: %d, err: %v\n", two.After2000, two.Before1970, err)

	// A2. Timeout instead of cancel
	fmt.Println("=== A2 ===")
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()
	partial, err := countChannelsSlow(ctx, books, 2000, 4)
	time.Sleep(15 * time.Millisecond)
	fmt.Println("partial count:", partial)
	fmt.Println("error:", err)
	fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	// A3. Benchmark the idea (1,000,000 books)
	// Sequential is usually fastest here because the work per book (b.Year > after) is tiny,
	// while CountChannels sends every book and every match through channels (high synchronization overhead)
	// and CountMutex contends on a single mutex lock for every match.
	fmt.Println("=== A3 ===")
	bigBooks := batch.Generate(1_000_000)
	t0 := time.Now()
	seqBig := batch.CountSequential(bigBooks, 2000)
	dSeq := time.Since(t0)

	t1 := time.Now()
	chBig, _ := batch.CountChannels(context.Background(), bigBooks, 2000, 4)
	dCh := time.Since(t1)

	t2 := time.Now()
	muBig := batch.CountMutex(bigBooks, 2000, 4)
	dMu := time.Since(t2)

	fmt.Printf("1M books — sequential: %d (%v), channels: %d (%v), mutex: %d (%v)\n",
		seqBig, dSeq, chBig, dCh, muBig, dMu)

	// A4. Fewer messages (local count per worker)
	fmt.Println("=== A4 ===")
	t3 := time.Now()
	localBig, err := countChannelsLocal(context.Background(), bigBooks, 2000, 4)
	dLocal := time.Since(t3)
	fmt.Printf("local worker pool: %d (%v), matches sequential: %v, err: %v\n",
		localBig, dLocal, localBig == seqBig, err)
}
