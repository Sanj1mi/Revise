package concurency

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// FINALLY
// Less than 5 sec. another -> drop

type outVal struct {
	val int
	err error
}

var errTimeout = errors.New("time out (_-_)")

func proccessData(ctx context.Context, v int) chan outVal {
	ch := make(chan struct{})
	out := make(chan outVal)

	go func() {
		time.Sleep(time.Duration(rand.Intn(10)) * time.Second)
		close(ch)
	}()

	go func() {
		select {
		case <-ch:
			out <- outVal{
				val: v * 2,
				err: nil,
			}
		case <-ctx.Done():
			out <- outVal{
				val: 0,
				err: errTimeout,
			}
		}
	}()

	return out
}

// set that in - read, out - write only!!!
func proccessParallel(ctx context.Context, in <-chan int, out chan<- int, numWorkers int) {
	wg := &sync.WaitGroup{}

	for range numWorkers {
		wg.Add(1)
		go worker(ctx, in, out, wg) 
	}

	// use [micPat]: generator - to avoid lock
	go func() {
		wg.Wait()
		close(out)
	}()
}

// MAIN - EXEC
func ExecParallel() {
	in := make(chan int)
	out := make(chan int)

	// Ctx
	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()

	go func() {
		time.Sleep(10 * time.Second)
		defer close(in)
		for i := range 10 {
			// gorutine fix
			select {
			case in <- i + 1:
			case <-ctx.Done():
				return
			}
		}
 	}()

	now := time.Now()
	proccessParallel(ctx, in, out, 5)

	for val := range out {
		fmt.Println("(><): ", val)
	}
	fmt.Println(time.Since(now))
}

func worker(ctx context.Context, in <-chan int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for {
		select {
		case v, ok := <- in:
			if !ok {
				return
			}

			// ctx param too, cause func dnt dependence anf will proccess all time
			select {
			case ov := <- proccessData(ctx, v):
				if ov.err != nil {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- ov.val:
				}
			case <-ctx.Done():
				return
			}
		case <- ctx.Done():
			return
		}
	}
}
