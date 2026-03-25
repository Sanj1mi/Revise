package concurency

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"time"
)

func leakyFuncForMem() {
	go func() {
		select{}
	}()
}

func MainLeak() {
	ticker := time.NewTicker(time.Second)
	var m  runtime.MemStats

	for {
		select {
		case <- ticker.C:
			runtime.ReadMemStats(&m)
			for range 14888 {
				leakyFuncForMem()
			}
			fmt.Println("gorutines (><): ", runtime.NumGoroutine())
			fmt.Println("total heap", m.HeapAlloc/1024/1024, " Mb")
			fmt.Println("total stack", m.StackInuse/1024/1024, " Mb")
		}
	}
}

// Find and fix it (^^)
func leakyFunc() {
	// fix
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
		go func() {
		// select - locked operation
		select{
		case <- ctx.Done():
		}
	}()
}

func leakyChannles() {
	ch := make(chan int)

	go func() {
		for i := range 3 {
			ch <- i
		}
		// fix
		close(ch)
	}()

	go func() {
		for v := range ch {
			fmt.Println("(^^): ", v)
		}
	}()
}
// Lost Writer/Reader
func WithChannel() {
	ch := make(chan int)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		defer fmt.Println("writer done (><)")
		defer close(ch)
		for i := range 3 {
			select {
				case ch <- i:
					return
				case <-ctx.Done():
					return
			}
		}
	}()

	go func() {
		defer fmt.Println("reader done (><)")
		for v := range ch {
			fmt.Println("(^^): ", v)
		}
	}()

	time.Sleep(3 * time.Second)
}

func GorutLeak() {
	ticker := time.NewTicker(time.Second)
	ch := make(chan any)
	errCh := make(chan error)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second * 5)
	defer cancel()
	cfgLoadedStr := "10"

	go func() {
		defer ticker.Stop()
		counter := 0
		
		for {
			select {
			// wuth ctx fix
			case <-ctx.Done():
				return
			case <- ticker.C:
				counter++	

				// wuth err fix
				cfgLoaded, err := strconv.Atoi(cfgLoadedStr) 
				if err != nil {
					errCh <- err
					return 
				}

				if(counter == cfgLoaded) {
					close(ch)
					// leak fix
					return
				}
			}
		}
	}()

	select {
	case <-ch:
	case err := <-errCh:
		fmt.Println("error (_-_)", err)
	case <-ctx.Done():
	}

	server := http.Server{
		Addr: "localhost:1488",
	}

	fmt.Println("server start (^^)")
	server.ListenAndServe()

}
