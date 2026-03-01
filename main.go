package main

import (
	"concurrent-analytics/handlers"
	"fmt"
	"net/http"
	"sync"
)

func stressTesting(n int) {
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			handlers.Analytics.Increment("/home")
			handlers.Analytics.Increment("/home")
			handlers.C.Increment()
		}()
	}

	wg.Wait()
}

func main() {

	stressTesting(10000)

	http.HandleFunc("/home", handlers.Homefunc)
	http.HandleFunc("/visit", handlers.Visits)
	fmt.Println("Server is running")
	http.ListenAndServe(":8080", nil)
}
