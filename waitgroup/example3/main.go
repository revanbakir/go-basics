
package main

import (
	"fmt"
	"sync"
)

func compute(i int) int {
	result := i * 10
	fmt.Println(result)
	return result
}

func main() {
	var wg sync.WaitGroup
	counter := 0

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++
			fmt.Println(counter)
		}()
	}

	wg.Wait()
	fmt.Println("counter:", counter)

	// Fixing race condition using Mutex

	var mu sync.Mutex
	counter2 := 0

	for m := 0; m < 100; m++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			mu.Lock()
			defer mu.Unlock()

			counter2++
			fmt.Println(counter2)
		}()
	}

	wg.Wait()
	fmt.Println("counter2:", counter2)

	// Using channels

	results := make(chan int, 100)

	for i := 0; i < 100; i++ {
		wg.Go(func() {
			results <- compute(i)
		})
	}

	wg.Wait()
	close(results)

	for r := range results {
		fmt.Println(r)
	}
}
