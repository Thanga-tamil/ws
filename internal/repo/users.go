package repo

import (
	"ws/internal/utils"
	"ws/internal/config"
	"gorm.io/gorm/clause"
	log "ws/internal/logger"
)

func SaveVcard(v *utils.Users){
	if err := config.DB.Clauses(clause.OnConflict{ UpdateAll: true }).Create(v).Error; err != nil {
		log.Error("Err while creating new user entity in db:", err.Error())
	}
	log.Info("User profile saved sccessfully")
}
