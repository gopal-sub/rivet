package repository

// low level database talk

import (
	"rivet/internal/db"

)


type Repo struct{
	DB *db.DB
}

func NewRepo (db *db.DB)*Repo{
	return &Repo{
		DB: db,
	}
}