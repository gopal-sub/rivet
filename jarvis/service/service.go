package service

// BUSINESS logic

import (
	"rivet/jarvis/repository"

)


type Service struct{
	Repo *repository.Repo
}

func NewService (repo *repository.Repo)*Service{
	return &Service{
		Repo: repo,
	}
}