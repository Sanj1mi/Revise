package concurency

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// --- Go Channel's ---

// func show hard work -> to 100 sec
func randomTimeWork() {
	time.Sleep(time.Duration(rand.Intn(100 + 1)) * time.Second)
}

// write wrapper to this func(), that's will terminate it when working time > 3 sec.
func PredictableTimeWork() {
	ch := make(chan int)
	go func() {
		randomTimeWork()
		close(ch)
 	}()

	select {
	case <-ch:
		fmt.Println("Time less")
	case <-time.After(time.Second * 3):
		fmt.Println("terminate!")
	}
}
// different access
func DifferentAccess() {
	ch := make(chan int)

	go func() {
		for i := range 696 {
			ch <- i
		}
		close(ch)
	}()

	go func() {
		for i := range 696 {
			ch <- i * 2
		}
		close(ch)
	}()

	go func() {
		for v := range ch {
			fmt.Println("(^^) [1]: ", v)
		}
	}()
	
	for v := range ch {
		fmt.Println("(^^) [2]: ", v)
	}
}

// select
func Selection() {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		ch1 <- 1
	}()

	timer := time.NewTimer(1 * time.Millisecond)

	// BEST OPTION (^^)
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()

	ch3 := make(chan int)
	go func() {
		close(ch3)
	}()

	// locked operator (><)
	select {
	case v := <-ch1:
		fmt.Println("ch [1]: ", v)
	case v := <-ch2:
		fmt.Println("ch [2]: ", v)
		
	// unlock select option's
	case <-time.After(1 * time.Second):
	case <-timer.C:
		fmt.Println("(^^) by timer")
	case <-ctx.Done():
		fmt.Println("(^^) by ctx")

	case <-ch3:
		fmt.Println("(_-_) by channel")
	default:
		fmt.Println("(^^) by default")
	}
}

func CtxSelect() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()

	ch := make(chan int)

	go func() {
		for i := range 696 {
			select {
			case ch <- i:
			case <-ctx.Done():
			}
		}
		close(ch)
	}()

	for {
		select {
		case v, ok := <- ch:
			if !ok {
				return
			}
			fmt.Println("(^^): ", v)
		case <-ctx.Done():
			return
		}
	}
}
// Micropattern /* GENERATOR */
func Generator() <-chan int {
	ch := make(chan int)
	wg := &sync.WaitGroup{}

	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 5 {
			ch <- i + 1
		}
	}()

	go func() {
		defer wg.Done()
		for i := range 5 {
			ch <- i + 10
		}
	}()

	// cause gen pattern provide protection from lock (^^)
	go func() {
		wg.Wait()

		// use when range of channel is unknowed(range)
		close(ch)
	}()

	return ch
}


// Micropattern /* PIPELINE pattern */
// --- reader(double(writer()))
func Writer() <-chan int {
	ch := make(chan int)

	go func() {
		for i := range 10 {
			ch <- i + 1
		}
		close(ch)
	}()

	return ch
}

func Doubler(ch <-chan int) <-chan int {
	retCh := make(chan int)
	
	go func() {
		for v := range ch {
			time.Sleep(500 * time.Millisecond)
			retCh <- v * 2
		}
		close(retCh)
	}()

	return retCh
}

func Reader(ch <- chan int) {
	for v := range ch {
		fmt.Println(v)
	}
}

// --- Go Concurency Base ---
func randomWait() int {
	workSeconds := rand.Intn(5 + 1)

	time.Sleep(time.Duration(workSeconds) * time.Second)
	
	return workSeconds
}

func ChannelTask() {
	// channel - system to procces gorutine communication
	ch := make(chan int)

	totalWorkSeconds := 0
	start := time.Now()
	
	for range 100 {
		go func() {
			seconds := randomWait()

			ch <- seconds
		}()
	}

	for range 100 {
		totalWorkSeconds += <- ch
	}
	mainSeconds := time.Since(start)
	fmt.Println("worked main (^^): ", mainSeconds)
	fmt.Println("worked by (^^): ", totalWorkSeconds)
}

func WaitGroupTask() {
	// wait group need to sync gorutines
	wg := &sync.WaitGroup{}
	// mutex for async some (^^)
	locker := &sync.Mutex{}

	totalWorkSeconds := 0
	start := time.Now()

	// add count's of gorutines
	wg.Add(100)
	for range 100 {
		// gorutine syntax
		go func() {
			// check for complete of every gorutin (_-_)
			defer wg.Done()
			seconds := randomWait()

			// lock not-atomicy activity
			locker.Lock()
			totalWorkSeconds += seconds
			locker.Unlock()
		}()
	}

	// wait all gorutines (Join)
	wg.Wait()

	mainSeconds := time.Since(start)
	fmt.Println("worked main (^^): ", mainSeconds)
	fmt.Println("worked by (^^): ", totalWorkSeconds)
}
