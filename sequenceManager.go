package main

// The sequence manager is in charge of managing sequencing between jobs
// Use sequence manager functions where possible

type Sequence struct {
	Jobs JobsList `json:"jobs"`
}

type SequenceManager = map[int]Sequence

func createSequenceMangaer() SequenceManager {
	return make(SequenceManager)
}

func sequenceJobs(sm SequenceManager, jobList JobsList) SequenceManager {
	for _, job := range jobList {
		_, ok := sm[job.Sequence]
		if !ok {
			sm[job.Sequence] = Sequence{
				Jobs: createJobsSlice(),
			}
		}
		item, _ := sm[job.Sequence]
		item.Jobs = append(item.Jobs, job)
		sm[job.Sequence] = item
	}
	return sm
}

func sequenceManagerHasJobs(sm SequenceManager) bool {
	for _, sequence := range sm {
		for _, job := range sequence.Jobs {
			if !job.Completed {
				return true
			}
		}
	}
	return false
}
