package main

import (
	"rivet/internal/worker"
)

func main(){
	newWorker := worker.NewWorker()
	newWorker.ConnectToQueue()
	// newWorker.RecieveJobs()

}



