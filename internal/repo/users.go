package repo

import (
	"time"
	"ws/internal/utils"
	"ws/internal/config"
	log "ws/internal/logger"
)

func SaveVcard(v *utils.Vcard){
	sqlStatement := `
		INSERT INTO vcard (user_id, nickname, created_at, is_deleted) 
		VALUES ($1, $2, $3, $4) ON CONFLICT (user_id) 
		DO UPDATE SET nickname = EXCLUDED.nickname, updated_at = now();`

	if err := config.Psql.Exec(sqlStatement, v.UserId, v.NickName, time.Now(), false).Error; err != nil {
		log.Error("Err while saving user profile in database: ", err.Error())
	}
	log.Info("Vcard saved successfully")
}
