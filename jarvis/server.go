package jarvis

import (
	"net/http"
	"rivet/jarvis/handler"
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
	
	http.ListenAndServe(":8080", mux)
}



