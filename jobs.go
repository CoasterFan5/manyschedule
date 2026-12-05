package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type JobsStruct = struct {
	Id        int  `json:"id"`
	Duration  int  `json:"duration"`
	Sequence  int  `json:"sequence"`
	DependsOn int  `json:"dependsOn"`
	Completed bool `json:"completed"`
	Assigned  bool `json:"assigned"`
}
type JobMap = map[int]*JobsStruct
type JobsList = []*JobsStruct

type JobManager struct {
	Jobs   JobsList `json:"jobs"`
	JobMap JobMap   `json:"jobMap"`
}

func createJobsSlice() JobsList {
	jobs := JobsList{}
	return jobs
}

func (j *JobManager) LoadFromFile() {
	jobs := createJobsSlice()

	// read file
	fData, err := os.ReadFile("./in.json")
	if err != nil {
		log.Panic(err)
		os.Exit(1)
	}
	json.Unmarshal(fData, &jobs)

	jobMap := make(JobMap)
	for _, item := range jobs {
		jobMap[item.Id] = item
	}

	j.JobMap = jobMap
	j.Jobs = jobs
}

/**
 * This will fetch every job that has its dependency complete
 */
func (j *JobManager) GetAllowedJobs() JobsList {

	allowedJobs := createJobsSlice()
	for _, item := range j.Jobs {
		if item.Completed || item.Assigned {
			continue
		}
		if item.DependsOn == 0 {
			allowedJobs = append(allowedJobs, item)
			continue
		}
		mapItem, ok := j.JobMap[item.DependsOn]
		if !ok {
			fmt.Println("Tried to lookup dependecny but it was not in the job map")
			os.Exit(1)
		}
		if mapItem.Completed {
			allowedJobs = append(allowedJobs, item)
			continue
		}
	}

	return allowedJobs

	// get all the jobs

}

func (j *JobManager) GetLongestAllowedJob() *JobsStruct {
	allowed := j.GetAllowedJobs()
	if len(allowed) == 0 {
		return nil
	}
	longest := allowed[0]
	for _, item := range allowed {
		if item.Duration > longest.Duration {
			longest = item
		}
	}
	return longest
}

func (j *JobManager) GetShortestAllowedJob() *JobsStruct {
	allowed := j.GetAllowedJobs()
	if len(allowed) == 0 {
		return nil
	}
	shortest := allowed[0]
	for _, item := range allowed {
		if item.Duration < shortest.Duration {
			shortest = item
		}
	}
	return shortest
}

func (j *JobManager) GetNextAllowedJob() *JobsStruct {
	allowed := j.GetAllowedJobs()
	if len(allowed) == 0 {
		return nil
	}
	return allowed[0]
}

func (j *JobManager) IsComplete() bool {
	for _, item := range j.Jobs {
		if !item.Completed {
			return false
		}
	}
	return true
}

func (j JobManager) WriteSnapshot(name string) {
	s, err := json.Marshal(j)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	os.WriteFile(fmt.Sprintf("./snapshots/jm_%s.json", name), s, 0o777)
}
