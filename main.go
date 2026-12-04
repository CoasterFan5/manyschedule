package main

import "fmt"

func main() {

	jobs := ReadJobs()
	machines := generateMachineSlice(12)

	fmt.Println(jobs)
	fmt.Println(machines)
	// use a recursive pairwise style algorithm to schedule jobs
}
