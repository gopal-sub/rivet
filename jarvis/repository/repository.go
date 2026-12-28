package repository

// low level database talk

import (
	"context"
	"fmt"
	"rivet/internal/db"
	"rivet/internal/job"
)


type Repo struct{
	DB *db.DB
}

func NewRepo (db *db.DB)*Repo{
	return &Repo{
		DB: db,
	}
}


func (r *Repo) AddJobToDB(job *job.Job)error{
	ctx := context.Background()
	
	_, err := r.DB.Pool.ExecContext(
		ctx,
        `INSERT INTO jobs (
            id,
            type,
            payload,
            status,
            created_at
        ) VALUES ($1, $2, $3, $4, $5)`,
        job.JobId,
        job.TaskName,
        job.Args,
        job.Status,
        job.CreateAt,
    )
	fmt.Println("err")
	fmt.Println(err)

    return err
}