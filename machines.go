package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Assignments = map[int]*JobsStruct
type MachineStruct struct {
	Name                    string      `json:"name"`
	Assignments             Assignments `json:"assignments"`
	ProcessingTimeRemaining int
	ActiveTimeSum           int `json:"activeTime"`
	FinishTime              int `json:"finishTime"`
	InactiveTotal           int `json:"inactiveTotal"`
}

type MachineSlice = []*MachineStruct
type MachineManager struct {
	machines MachineSlice
}

func (mcm *MachineManager) init(machines int) {

	for m := range machines {
		machineItem := MachineStruct{
			Name:        fmt.Sprintf("Machine #%d", m),
			Assignments: make(Assignments),
		}
		mcm.machines = append(mcm.machines, &machineItem)
	}
}

func (mc MachineManager) WriteSnapshot(name string) {
	data, err := json.Marshal(mc.machines)
	if err != nil {
		log.Panic(err)
		os.Exit(1)
	}
	fileName := fmt.Sprintf("./snapshots/%s.json", name)
	os.WriteFile(fileName, data, 0o777)
}

func (mc *MachineManager) GetAvailableMachine() *MachineStruct {
	for _, machine := range mc.machines {
		if machine.ProcessingTimeRemaining == 0 {
			return machine
		}
	}
	return nil
}

func (mm MachineManager) Update(minute int) {
	for _, machine := range mm.machines {
		// get the longest
		max := 0
		for start, job := range machine.Assignments {
			rmt := (start + job.Duration) - minute
			if rmt > max {
				max = rmt
			}
			// also we just slide this in because yeah, a bad place for it but whatever
			if rmt <= 0 {
				job.Completed = true
			}
		}
		machine.ProcessingTimeRemaining = max

	}
}

func (mm *MachineManager) CalculateResults() {
	latestEndTime := 0
	for _, machine := range mm.machines {
		latestMachineEndTime := 0
		processingTime := 0
		for startTime, job := range machine.Assignments {
			processingTime += job.Duration
			endTime := job.Duration + startTime
			if endTime > latestEndTime {
				latestEndTime = endTime
			}
			if endTime > latestMachineEndTime {
				latestMachineEndTime = endTime
			}

		}
		machine.FinishTime = latestMachineEndTime
		machine.ActiveTimeSum = processingTime
	}

	for _, machine := range mm.machines {
		machine.InactiveTotal = latestEndTime - machine.ActiveTimeSum
	}

}
