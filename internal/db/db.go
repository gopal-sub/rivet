package db


import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"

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
	if err = newDb.Ping();err != nil {
        newDb.Close()
        log.Fatal(err)
    }

	db.Pool = newDb


}