package handler
// talk http

import (
	"rivet/jarvis/service"
)

type Handler struct{
	Service *service.Service
}

func NewHandler(svc *service.Service) *Handler{
	return &Handler{
		Service: svc,
	}
}



