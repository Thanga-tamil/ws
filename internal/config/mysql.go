package config

import (
	log "ws/internal/logger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func NewMysqlConnection(){
	dsn := "milrine:local_guest@tcp(127.0.0.1:3306)/chat?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Error("Err while opening connection to MySQL: ", err.Error()); panic(err)
	}

	DB = db // bollocks
	log.Info("MySQL connected successfully")
}
