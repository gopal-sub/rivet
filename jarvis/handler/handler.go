package handler

// talk http

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"rivet/jarvis/service"
	"rivet/jarvis/types"
)

type Handler struct{
	Service *service.Service
}

func NewHandler(svc *service.Service) *Handler{
	return &Handler{
		Service: svc,
	}
}

func (h *Handler) GetHealth(w http.ResponseWriter, r *http.Request){
	w.Write([]byte("all good man"))
}

func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request){	
	var job types.Job
	jsonDecoder:= json.NewDecoder(r.Body)
	jsonDecoder.DisallowUnknownFields()

	err := jsonDecoder.Decode(&job)
	if err != nil {
		log.Print(err)
	}
	err = job.Validate()
	if err != nil {
		log.Print(err)
	}

	h.Service.CreateJob(&job)
	
	
	
}

func (h *Handler) GetJobs(w http.ResponseWriter, r *http.Request){

}

func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request){

	jobID := r.PathValue("jobid")
	fmt.Println(jobID)
	
}



