package main

import "fmt"

// Schedules to machines based on longest processing time, it will then write to a file called ./out/lpt.json
func randAssignment(mm MachineManager, jm JobManager) {
	// while jobs > 0
	minute := 0
	for !jm.IsComplete() {
		job := jm.GetNextAllowedJob()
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
	r.TakeSnapshot("rand")
	fmt.Println("done")
}
