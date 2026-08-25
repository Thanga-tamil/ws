package repo

import (
	"ws/internal/utils"
	log "ws/internal/logger"
)

func SaveMessage(pkt *utils.WriteMsg){
	// sqlStatement := `
	// 	INSERT INTO messages (from_user, to_user, msg, created_at, is_deleted)
	// 	VALUES ($1, $2, $3, $4, $5)`
	//
	// if err := config.Psql.Exec(sqlStatement, pkt.FromUserId, pkt.ToUserId, pkt.Message, time.Now(), false).Error; err != nil {
	// 	log.Error("Err while saving chat message in database: ", err.Error())
	// }
	//
	log.Info("Message not persisted successfully :: you need update the db query structure and struct accordingly mate")
}
