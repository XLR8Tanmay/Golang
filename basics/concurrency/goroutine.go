package concurrency

import (
	"fmt"
	"sync"
	"time"
)

func PrintNumber(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i < 6; i += 1 {
		fmt.Print(i, " ")
		time.Sleep(500 * time.Millisecond)
	}
}

func PrintLetter(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 'A'; i <= 'F'; i += 1 {
		fmt.Print((string)(i), " ")
		time.Sleep(500 * time.Millisecond)
	}
}

func ExecuteNumberLetterPrinter() {
	var wg sync.WaitGroup
	wg.Add(2)
	go PrintNumber(&wg)
	go PrintLetter(&wg)
	wg.Wait()
}
