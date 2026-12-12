package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"
)


func main() {
	repo := NewMemRepo()
	svc := NewPaymentService(repo)
	h := NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /pay", h.Pay)

	log.Println("Listening on: 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}



func slowCall(ctx context.Context) error {
	select {
		case <-time.After(3 * time.Second):
			fmt.Println("slowCall: finished")
			return nil
		case <-ctx.Done():
			return ctx.Err()
	}
}

func main12() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	err := slowCall(ctx)
	fmt.Println("result:", err)
	fmt.Println(errors.Is(err, context.DeadlineExceeded))
}

func fetch() int {
	ch := make(chan int, 1) // unbuffered
	go func() {
		ch <- 42 // blocks forever: nobody receives
	}()
	return 1 // never reads from ch
}

func main11() {
	for i := 0; i < 1000; i++ {
		fetch()
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println("goroutines:", runtime.NumGoroutine())
}

func main10() {

	var wg sync.WaitGroup

	counter := 0
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			counter++
			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}


func main13() {

	// ctx, cancel := context.WithDeadline(context.Background(), time.Date(2026, 12, 9, 19, 50, 0, 0, time.Local))
	// defer cancel()

	ctx, cancel := context.WithCancel(context.Background())

	ch := producer(ctx)
	fmt.Println(<-ch, <-ch, <-ch)
	cancel()

	time.Sleep(100 * time.Millisecond)
	fmt.Println(runtime.NumGoroutine())
}

func producer(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 0; ; i++ {
			select {
			case out <- i:
			case <- ctx.Done():
				fmt.Println("Listened")
				return
			}
		}
	}()
	return out
}


func main7() {
	ctx, cancel := context.WithCancel(context.Background())
	go worker(ctx)
	time.Sleep(2 * time.Second)
	cancel()
	time.Sleep(1 * time.Second)
	fmt.Println("Done")
}

func worker(ctx context.Context) {
	for {
		select {
		case <- ctx.Done():
			fmt.Println("worker stopping", ctx.Err())
			return
		default:
			fmt.Println("worker working")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func main6() {

	for i := 0; i < 1000; i++ {
		fetch()
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println(runtime.NumGoroutine())
}

func fetch2() int {
	ch := make(chan int)
	go func() {
		ch <- 40
	}()
	return <-ch
}

func main5() {
	var wg sync.WaitGroup
	var mu sync.Mutex

	counter := 0

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func ()  {
			mu.Lock()
			counter++
			mu.Unlock()
			defer wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}

func main4() {
	ch := make(chan int, 3)

	ch <- 10
	ch <- 20

	close(ch)

	for value := range ch {
		fmt.Println(value)
	}
}

func main3() {
    ch1 := make(chan int)
    ch2 := make(chan int)

    go func() {
        ch1 <- 100
    }()

    go func() {
        ch2 <- 200
    }()

    select {
    case x := <-ch1:
        fmt.Println("Channel 1:", x)

    case y := <-ch2:
        fmt.Println("Channel 2:", y)
    }
}
func main2() {
	response := make(chan string)

	go func() {
		time.Sleep(4 * time.Second)
		response <- "Data ready"
	}()

	select {
		case result := <- response:
			fmt.Println(result)
		case <- time.After(3 * time.Second):
			fmt.Println("Timeout")
	}
}