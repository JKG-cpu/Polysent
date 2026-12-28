package testing

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func Run() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // Must happen BEFORE launching the goroutine
		go func(id int) {
			defer wg.Done() // Ensures Done runs even if the function panics or returns early

			timeAmt := rand.IntN(5)

			time.Sleep(time.Duration(timeAmt) * time.Second)
			fmt.Printf("Worker %d finished\n", id)
		}(i)
	}

	wg.Wait()

	fmt.Println("All done")
}
