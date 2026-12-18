package main

import (
	"errors"
	"fmt"
)

func totalRequests(successful, failed int) int {
	return successful + failed
}

func requestStats(successful, failed int) (int, float64, error) {

	if successful < 0 || failed < 0 {
		return 0, 0, errors.New("request count cannot be negative")
	}

	total := totalRequests(successful, failed)

	if total == 0 {
		return 0, 0, nil
	}
	average := float64(successful) / float64(total) * 100

	return total, average, nil
}

func main() {
	//fmt.Println("Hello, Weave!")
	//fmt.Println("Day 1 of my Go engineering journey")
	//fmt.Println("Total Requests:", totalRequests(150, 25))
	total, successRate, err := requestStats(100, -25)

	if err != nil {
		fmt.Println("Invalid input")
	} else {
		fmt.Printf("Total: %d, Success rate: %.2f%%\n", total, successRate)
	}
}
