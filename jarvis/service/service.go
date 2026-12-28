package service

// BUSINESS logic

import (
	"rivet/internal/job"
	"rivet/jarvis/repository"
	"rivet/jarvis/types"
)


type Service struct{
	Repo *repository.Repo
}

func NewService (repo *repository.Repo)*Service{
	return &Service{
		Repo: repo,
	}
}

func (s *Service) CreateJob(jobApi *types.Job) {

	newJob := job.CreateJob(jobApi.JobType, []byte(`{"order_id": "123", "amount": 500}`))
	s.Repo.AddJobToDB(newJob)


}

func (s *Service) GetJobs() {

}

func (s *Service) GetJob() {

}


