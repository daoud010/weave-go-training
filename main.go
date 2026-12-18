package main

import "fmt"

func totalRequests(successful, failed int) int {
	return successful + failed
}

func requestStats(successful, failed int) (int, float64) {
	total := totalRequests(successful, failed)

	if total == 0 {
		return 0, 0
	}
	average := float64(successful) / float64(total) * 100

	return total, average
}

func main() {
	fmt.Println("Hello, Weave!")
	fmt.Println("Day 1 of my Go engineering journey")
	fmt.Println("Total Requests:", totalRequests(150, 25))
	total, successRate := requestStats(150, 25)
	fmt.Printf("Total requests: %d\nSuccess rate: %.2f%%\n", total, successRate)
	fmt.Println(requestStats(0, 0))
}
