package config

import (
	"fmt"
	_ "github.com/lib/pq"
	"github.com/jmoiron/sqlx"

	log "ws/internal/utils"
)

var Postgres *sqlx.DB

func NewPostgreSql(){
	uri := fmt.Sprintf("host=%s port=%d " +
					   "user=%s password=%s " +
					   "dbname=%s sslmode=disable",
					   "localhost", 5432, "postgres", 
					   "root", "chat")

	db, err := sqlx.Open("postgres", uri)
	if err != nil {
		log.Error("Err while opening connection to postgresql: ", err.Error()); panic(err)
	}
	if _, err := db.Exec("SET SEARCH_PATH TO datasource;"); err != nil {
		log.Error("Err while setting SEARCH_PATH in postgresql: ", err.Error()); panic(err)
	}

	Postgres = db
	log.Info("PostgreSQL connected successfully")
}

