package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {

	jobs := generateJobs(500)
	fileData, err := json.Marshal(jobs)
	if err != nil {
		log.Panic(err)
		os.Exit(1)
	}
	os.WriteFile("jobs.json", fileData, 0o777)
	// we assume all machines are identicle
	machineCount := 10
	machines := generateMachineSlice(machineCount)

	// assign jobs to machines in order
	for index, job := range jobs {
		machinePlacement := index % machineCount
		machines[machinePlacement].AssignedJobs = append(machines[machinePlacement].AssignedJobs, job)
	}

	writeMachinesToIterationFile(machines, 0)
	bestProcessingTime := getProcessingTime(machines)

	iterationNumber := 1
	for true {
		fmt.Println("Starting pairwise iteration")
		pairs := generatePairwisePairs(machines, bestProcessingTime)
		if len(pairs) < 1 {
			fmt.Println("Done!")
		}
		changed := false
		for _, pair := range pairs {
			newProcessingTime := getProcessingTime(pair)
			if newProcessingTime < bestProcessingTime {
				bestProcessingTime = newProcessingTime
				machines = pair
				changed = true
			}
		}

		if !changed {
			break
		} else {
			writeMachinesToIterationFile(machines, iterationNumber)
			iterationNumber += 1
		}

	}

	// use a recursive pairwise style algorithm to schedule jobs
}
