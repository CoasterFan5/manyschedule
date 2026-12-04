package main

func generatePairwisePairs(machines MachineSlice, cap int) []MachineSlice {

	// turn the machines into just a list of jobs
	machineCount := len(machines)
	jobsSlice := JobsList{}
	for _, machine := range machines {
		jobsSlice = append(jobsSlice, machine.AssignedJobs...)
	}
	length := len(jobsSlice)
	pairs := []MachineSlice{}
	// go through each element, except the last one
	for index := range length - 1 {
		// now we need to switch each element after this one, so like yeah
		for switchPos := range length - index {
			switchPos += index
			jobsSliceCopy := make(JobsList, length)
			copy(jobsSliceCopy, jobsSlice)
			ogJob := jobsSliceCopy[switchPos]
			jobsSliceCopy[switchPos] = jobsSliceCopy[index]
			jobsSliceCopy[index] = ogJob
			// put back in machines
			newMachines := generateMachineSlice(machineCount)
			for index, job := range jobsSliceCopy {
				machinePlacement := index % machineCount
				newMachines[machinePlacement].AssignedJobs = append(newMachines[machinePlacement].AssignedJobs, job)
			}
			processingTime := getProcessingTime(newMachines)
			if processingTime > cap {
				continue
			} else {
				pairs = append(pairs, newMachines)
			}
		}
	}
	return pairs
}
