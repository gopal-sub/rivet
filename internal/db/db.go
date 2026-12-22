package db


import (
	"database/sql"
	"log"
)

type DB struct{
	ConnStr string
	Pool *sql.DB
}

func NewDB(connstr string) *DB{
	return &DB{
		ConnStr: connstr,
	}
}


func (db *DB) Connect(){

	newDb, err := sql.Open("pgx", db.ConnStr)
	if err != nil {
		log.Fatal(err)
	}
	err = newDb.Ping()
	if err != nil {
		log.Fatal(err)
	}

	db.Pool = newDb


}