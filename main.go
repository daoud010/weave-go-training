package main

import "fmt"

func totalRequests(successful, failed int) int {
	return successful + failed
}

func main() {
	fmt.Println("Hello, Weave!")
	fmt.Println("Day 1 of my Go engineering journey")
	fmt.Println("Total Requests:", totalRequests(150, 25))
}
