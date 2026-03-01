package logger

import "fmt"

func StartLogger() chan<- string {
	logchain := make(chan string)

	go func() {
		for msg := range logchain {
			fmt.Println("[LOG] : ", msg)
		}
	}()
	return logchain

}
