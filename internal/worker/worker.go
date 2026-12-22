package worker

import (
	"fmt"
	"log"
	"rivet/internal/job"
	"time"

	"github.com/google/uuid"
	ampq "github.com/rabbitmq/amqp091-go"
)

type Worker struct{
	Id string
	CurrentJob *job.Job
	Status WORKERSTATUS
	LastHeardBeat time.Time
	CreatedOn time.Time
	Conn *ampq.Connection
	Channel *ampq.Channel

}
func NewWorker()*Worker{
	return &Worker{
		Id: uuid.NewString(),
		CurrentJob: nil,
		Status: IDLE,
		CreatedOn: time.Now(),
		Conn: nil,
		Channel: nil,
	}
}





func (w *Worker) ConnectToQueue() error{
	conn, err := ampq.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Print(err)
		return err
	}

	w.Conn = conn

	ch, err := conn.Channel()
	if err != nil {
		log.Print(err)
		return err
	}

	w.Channel = ch
	fmt.Println("connect done")
	return nil

}



// func (w *Worker) RecieveJobs() {
// 	deliveryCh, err := w.Channel.Consume(
// 		"jobs.queue", // queue name
// 		"",           // consumer tag
// 		false,        // auto-ack
// 		false,        // exclusive
// 		false,        // no-local
// 		false,        // no-wait
// 		nil,
// 	)
// 	if err != nil {
// 		log.Print(err)
// 		return
// 	}
// 	// job := <- deliveryCh

// }


