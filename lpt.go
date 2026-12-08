package main

import "fmt"

type LptResponse struct {
	Time     int          `json:"time"`
	Machines MachineSlice `json:"machines"`
}

// Schedules to machines based on longest processing time, it will then write to a file called ./out/lpt.json
func lpt(mm MachineManager, jm JobManager) {
	// while jobs > 0
	minute := 0
	for !jm.IsComplete() {
		job := jm.GetLongestAllowedJob()
		if job == nil {
			minute++
			mm.Update(minute)
			continue
		}
		// assign it to an open machine
		m := mm.GetAvailableMachine()
		if m != nil {
			m.Assignments[minute] = job
			job.Assigned = true
		} else {
			// increment the minute count
			minute++

		}
		mm.Update(minute)
	}
	// make a snapshot
	r := mm.CalculateResults()
	r.TakeSnapshot("lpt")
	fmt.Println("done")
}
