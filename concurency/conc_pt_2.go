package concurency

import (
	"fmt"
	"os"
	"os/signal"
)

func squares(c chan int) {
	for i := 0; i <= 3; i++ {
		num := <-c
		fmt.Println(num * num)
	}
}
func ChanPtSec() {
	fmt.Println("main(^^)")
	c := make(chan int, 3)

	go squares(c)
	
	c <- 1
	c <- 2
	c <- 3

	fmt.Println("than u stopped...")
}

func ServerStart() {
	for {

	}
}
func Signal() {
	// used for graceful??? shutdown f.e. web-server, buffer size = count of os. signals(basicly 1)
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, os.Interrupt /*syscall.PTRACE_KILL*/)

	// func w.o. exit condition
	go ServerStart() 

	<-ch
	fmt.Println("saving data (_-_)")
	fmt.Println("cloasing connection's (_-_)")
}
