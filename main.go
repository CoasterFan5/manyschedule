package main

func main() {

	jobManager := JobManager{}
	jobManager.LoadFromFile()

	machineManager := MachineManager{}
	machineManager.init(12)
	machineManager.WriteSnapshot("init")

	lpt(machineManager, jobManager)

	//reset and run it again!
	jobManager = JobManager{}
	jobManager.LoadFromFile()

	machineManager = MachineManager{}
	machineManager.init(12)

	spt(machineManager, jobManager)

	//reset and run it again...
	jobManager = JobManager{}
	jobManager.LoadFromFile()

	machineManager = MachineManager{}
	machineManager.init(12)

	randAssignment(machineManager, jobManager)
}
