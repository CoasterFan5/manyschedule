package main

import (
	"fmt"
	"math/rand"
)

type JobsStruct = struct {
	Name    string `json:"name"`
	Seconds int    `json:"seconds"`
}
type JobsList = []JobsStruct

func createJobsSlice() JobsList {
	jobs := JobsList{}
	return jobs
}

func generateJobs(count int) JobsList {
	jobs := createJobsSlice()

	for i := range count {
		name := fmt.Sprintf("Job %d", i)
		duration := 3600 + rand.Intn(3600) - 1800
		jobs = append(jobs, JobsStruct{
			Name:    name,
			Seconds: duration,
		})
	}
	return jobs
}
