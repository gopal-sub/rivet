package jarvis

import (
	"net/http"
	"rivet/jarvis/handler"
	"rivet/jarvis/middleware"

)

type Server struct{
	Handler *handler.Handler
}

func NewServer(handler *handler.Handler) *Server{
	return &Server{
		Handler: handler,
	}
}

func (s *Server) Start(){

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.Handler.GetHealth)
	mux.HandleFunc("POST /job", s.Handler.CreateJob)
	mux.HandleFunc("GET /jobs", s.Handler.GetJobs)
	mux.HandleFunc("GET /job/{jobid}", s.Handler.GetJob)

	maskedMux := middleware.Chain(
		mux,
		middleware.RequestVal,
	)
	
	http.ListenAndServe(":8080", maskedMux)
}



