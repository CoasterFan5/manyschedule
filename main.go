package main

import "fmt"

func main() {

	jobs := ReadJobs()
	machines := generateMachineSlice(12)
	sm := createSequenceMangaer()

	sm = sequenceJobs(sm, jobs)

	fmt.Println(jobs)
	fmt.Println(machines)
	fmt.Println(sm)
	// use a recursive pairwise style algorithm to schedule jobs
}
