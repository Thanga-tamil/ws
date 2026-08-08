package config

import (
	"fmt"
	_ "github.com/lib/pq"
	"github.com/jmoiron/sqlx"

	log "ws/internal/utils"
)

var Psql *sqlx.DB

func NewPostgreSql(){
	URI := fmt.Sprintf("host=%s port=%d " +
					   "user=%s password=%s " +
					   "dbname=%s sslmode=disable",
					   "localhost", 5432, "postgres", // 172.17.0.1
					   "root", "chat")

	db, err := sqlx.Open("postgres", URI)
	if err != nil {
		log.Error("Err while opening connection to postgresql: ", err.Error()); panic(err)
	}
	if _, err := db.Exec("SET SEARCH_PATH TO chat;"); err != nil {
		log.Error("Err while setting SEARCH_PATH in postgresql: ", err.Error()); panic(err)
	}

	log.Info("PostgreSQL connected successfully")
	Psql = db
}

