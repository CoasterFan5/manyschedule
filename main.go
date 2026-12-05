package main

func main() {

	jobManager := JobManager{}
	jobManager.LoadFromFile()

	machineManager := MachineManager{}
	machineManager.init(12)
	machineManager.WriteSnapshot("init")

	lpt(machineManager, jobManager)
	// use a recursive pairwise style algorithm to schedule jobs
}
