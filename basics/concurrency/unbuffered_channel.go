package concurrency

import (
	"fmt"
)

/*
An unbuffered channel is a synchronous pipe between goroutines.
A send (ch <- v) blocks until another goroutine is ready to receive (<-ch).
A receive (v := <-ch) blocks until another goroutine sends.
That blocking is how channels provide synchronization.
They are often used to signal completion or pass single values safely.
*/

func UnbufferedChannelSimple() {
	ch := make(chan int)
	go func() {
		ch <- 42
	}()
	val := <-ch
	fmt.Println("Received value from channel is:", val)
}

// Problem 1: Producer-consumer: Start a goroutine that sends three numbers 10,20,30 into an unbuffered channel (one by one). In main, receive the three numbers and print them.
func SendThreeNumbersInUnbufferedChannel() {
	ch := make(chan int)
	start := 10
	go func() {
		for range 3 {
			ch <- start
			start += 10
		}
		close(ch)
	}()
	fmt.Print("Values in channel are: ")
	for val := range ch {
		fmt.Print(val, " ")
	}
}

// Problem 2: Pipeline: Make a goroutine gen that sends 1..5 into channel a, and another goroutine sq that receives from a, squares the number, and sends into channel b. In main, receive from b and print the squared numbers. (Use unbuffered channels.)
func SquareNumbersInUnbufferedChannels() {
	numCh := make(chan int)
	squaredCh := make(chan int)
	go func() {
		for i := range 5 {
			numCh <- i + 1
		}
		close(numCh)
	}()
	go func() {
		for val := range numCh {
			squared := val * val
			squaredCh <- squared
		}
		close(squaredCh)
	}()

	fmt.Println("Squared values are: ")
	for val := range squaredCh {
		fmt.Print(val, " ")
	}
}

func PrintOddNumbers(oddCh chan int, evenCh chan int, done chan bool) {
	for {
		val, ok := <-oddCh
		if !ok {
			return
		}
		if val > 10 {
			done <- true
			close(evenCh)
			return
		}
		fmt.Print(val, " ")
		evenCh <- val + 1
	}

}

func PrintEvenNumbers(oddCh chan int, evenCh chan int, done chan bool) {
	for {
		val, ok := <-evenCh
		if !ok {
			return
		}
		if val >= 10 {
			fmt.Print(val, " ")
			done <- true
			close(oddCh)
			return
		}
		fmt.Print(val, " ")
		oddCh <- val + 1
	}

}

func PrintOddEvenUsingUnbufferedChannels() {
	oddCh := make(chan int)
	evenCh := make(chan int)
	doneCh := make(chan bool)

	go PrintOddNumbers(oddCh, evenCh, doneCh)

	go PrintEvenNumbers(oddCh, evenCh, doneCh)

	oddCh <- 1
	<-doneCh
}
