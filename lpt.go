package main

type LptResponse struct {
	Time     int          `json:"time"`
	Machines MachineSlice `json:"machines"`
}

// Schedules to machines based on longest processing time, it will then write to a file called ./out/lpt.json
func lpt(machines MachineSlice, sm SequenceManager) {
	// while jobs > 0
	for len(sm) > 0 {
		// assign jobs where a machine has 0 duration
		for _, machine := range machines {
			if machine.JobDuration == 0 {

			}
		}
	}
	return
}
