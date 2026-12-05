package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type MachineStruct struct {
	Name         string   `json:"name"`
	AssignedJobs JobsList `json:"jobs"`
	JobDuration  int
}

type MachineSlice = []MachineStruct

func generateMachineSlice(count int) MachineSlice {
	mc := MachineSlice{}
	for m := range count {
		mc = append(mc, MachineStruct{
			Name:         fmt.Sprintf("Machine #%d", m),
			AssignedJobs: JobsList{},
			JobDuration:  0,
		})
	}
	return mc
}

func writeMachinesToIterationFile(machines MachineSlice, iteration int) {
	data, err := json.Marshal(machines)
	if err != nil {
		log.Panic(err)
		os.Exit(1)
	}
	fileName := fmt.Sprintf("./iterations/%d.json", iteration)
	os.WriteFile(fileName, data, 0o777)
}

func getProcessingTime(machines MachineSlice) int {
	longest := 0
	for _, machine := range machines {
		sum := 0
		for _, job := range machine.AssignedJobs {
			sum += job.Duration
		}
		if sum > longest {
			longest = sum
		}
	}
	return longest
}
