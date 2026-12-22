package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

// B1
func b1() {
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println("hello", i)
		}()
	}
	wg.Wait()
}

// B2
func b2() {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)
	for v := range ch {
		fmt.Print(v, " ")
	}
	v, ok := <-ch
	fmt.Println(v, ok)
}

// B3
func b3() {
	a := make(chan string)
	go func() { a <- "ping" }()
	fmt.Println(<-a)

	b := make(chan string, 1)
	b <- "ping"
	fmt.Println(<-b)
}

// B4
func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res[i] = n * n
		}()
	}
	wg.Wait()
	return res
}

// I1
func i1() {
	jobs := make(chan int, 1)
	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
}

// I2
func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case v, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed")
		}
		return v, nil
	case <-time.After(d):
		return "", errors.New("timeout")
	}
}

// I3
func collectTitles(books []batch.Book) []string {
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		titles []string
	)
	for _, b := range books {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			titles = append(titles, b.Title)
		}()
	}
	wg.Wait()
	return titles
}

// I4
func countByYear(books []batch.Book) map[int]int {
	jobs := make(chan batch.Book)
	years := make(chan int)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > 2000 {
					years <- b.Year
				}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, b := range books {
			jobs <- b
		}
	}()
	go func() {
		wg.Wait()
		close(years)
	}()
	m := map[int]int{}
	for y := range years {
		m[y]++
	}
	return m
}

type Counts struct{ After2000, Before1970 int }

// A1, A2, A4
func countBoth(ctx context.Context, books []batch.Book, workers int, delay time.Duration) (Counts, error) {
	jobs := make(chan batch.Book)
	results := make(chan Counts)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var c Counts
			defer func() { results <- c }()
			for b := range jobs {
				time.Sleep(delay)
				if b.Year > 2000 {
					c.After2000++
				}
				if b.Year < 1970 {
					c.Before1970++
				}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, b := range books {
			if ctx.Err() != nil {
				return
			}
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	var total Counts
	for c := range results {
		total.After2000 += c.After2000
		total.Before1970 += c.Before1970
	}
	return total, ctx.Err()
}

func a2() {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()
	c, err := countBoth(ctx, batch.Generate(1000), 4, time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	fmt.Println("partial:", c, "error:", err)
	fmt.Println("all workers exited:", runtime.NumGoroutine() == before)
}

// A3
func a3() {
	books := batch.Generate(1_000_000)
	start := time.Now()
	n := batch.CountSequential(books, 2000)
	fmt.Println("sequential", n, time.Since(start))

	start = time.Now()
	n, _ = batch.CountChannels(context.Background(), books, 2000, 4)
	fmt.Println("channels  ", n, time.Since(start))

	start = time.Now()
	n = batch.CountMutex(books, 2000, 4)
	fmt.Println("mutex     ", n, time.Since(start))
}

func main() {
	b1()
	b2()
	b3()
	fmt.Println(squares([]int{1, 2, 3, 4}))
	i1()

	ch := make(chan string)
	_, err := firstOrTimeout(ch, 20*time.Millisecond)
	fmt.Println(err)

	books := batch.Generate(1000)
	fmt.Println("titles:", len(collectTitles(books)))
	fmt.Println("by year:", countByYear(books))

	c, err := countBoth(context.Background(), books, 4, 0)
	fmt.Println("both:", c, err, "matches:", c.After2000 == batch.CountSequential(books, 2000))

	a2()
	a3()
}
