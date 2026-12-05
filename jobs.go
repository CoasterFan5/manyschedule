package main

import (
	"encoding/json"
	"log"
	"os"
)

type JobsStruct = struct {
	Id        int `json:"id"`
	Duration  int `json:"duration"`
	Sequence  int `json:"sequence"`
	Completed bool
}
type JobsList = []JobsStruct

func createJobsSlice() JobsList {
	jobs := JobsList{}
	return jobs
}

func ReadJobs() JobsList {
	jobs := createJobsSlice()

	// read file
	fData, err := os.ReadFile("./in.json")
	if err != nil {
		log.Panic(err)
		os.Exit(1)
	}
	json.Unmarshal(fData, &jobs)

	for _, item := range jobs {
		item.Completed = false
	}

	return jobs
}
