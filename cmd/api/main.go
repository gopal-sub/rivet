package main

import (
	// apiS "rivet/transport/http"
	// "rivet/internal/db"
	"os"
	"log"
	"github.com/joho/godotenv"
	"rivet/jarvis/service"
	"rivet/jarvis/handler"
	"rivet/jarvis/repository"
	"rivet/jarvis"
	"rivet/internal/db"
)

func main(){

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
		return
	}

	dbConnstr := os.Getenv("POSTGRES_CONNECTION_STR")
	newDb := db.NewDB(dbConnstr)
	newDb.Connect()

	
	newRepo := repository.NewRepo(newDb)
	newSvc := service.NewService(newRepo)
	newHandler := handler.NewHandler(newSvc)

	jServer := jarvis.NewServer(newHandler)

	jServer.Start()
	






	// db.NewDB()
	// apiS.NewServer()
}