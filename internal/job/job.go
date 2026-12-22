package job

import (
	"time"

	"github.com/google/uuid"
)


type Job struct{
	JobId string
	TaskName string // change this after
	Args []byte
	Status JobStatus
	CreateAt time.Time
}

func CreateJob(TaskName string, args []byte)*Job{
	return &Job{
		JobId: uuid.New().String(),
		TaskName: TaskName,
		Args: args,
		Status: PendingJob,
		CreateAt: time.Now(),
	}
}

type JobStatus string


const (
	CompletedJob JobStatus = "CompletedJob"
	IntruptedJob JobStatus = "IntruptedJob"
	FailedJob JobStatus = "FailedJob"
	PendingJob JobStatus = "PendingJob"
	
)
//add job status here

