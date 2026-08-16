package repo

import (
	"time"
	"ws/internal/config"
	log "ws/internal/logger"
	"ws/internal/utils"
)

func PersistMessage(pkt *utils.WriteMsg){

	sqlStatement := `
	INSERT INTO messages (from_user, to_user, msg, created_at, is_deleted)
	VALUES ($1, $2, $3, $4, $5)`

	if err := config.Psql.Exec(sqlStatement, pkt.FromUserId, pkt.ToUserId, pkt.Message, time.Now(), false).Error; 
	err != nil {
		panic(err)
	}

	log.Info("Message persisted successfully")
}

func SaveVcard(v *utils.Vcard){
	sqlStatement := `
	insert into vcard (user_id, nickname, created_at, is_deleted) 
	VALUES ($1, $2, $3, $4) ON CONFLICT (user_id) 
	DO UPDATE SET nickname = EXCLUDED.nickname, updated_at = now();`

	if err := config.Psql.Exec(sqlStatement, v.UserId, v.NickName, time.Now(), false).Error; 
	err != nil {
		panic(err)
	}
	log.Info("Vcard saved successfully")
}
