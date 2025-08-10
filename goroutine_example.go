package main

import (
	"fmt"
	"sync"
	"time"
)

// worker simulates doing some work in a goroutine
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // mark this goroutine as finished when we exit

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(2 * time.Second) // simulate a time-consuming task
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup

	numWorkers := 3

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)         // we’re starting one more goroutine
		go worker(i, &wg) // start the worker in its own goroutine
	}

	wg.Wait() // wait until all goroutines have called Done()

	fmt.Println("All workers finished")
}
