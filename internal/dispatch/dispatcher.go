package dispatch

import (
	"encoding/json"
	"github.com/gorilla/websocket"

	"ws/session"
	"ws/internal/utils"
	log "ws/internal/logger"
)

func Dispatch(data *utils.WriteMsg){
	buf, err := json.Marshal(data)
	if err != nil {
		log.Info("Err while Marshal: ", err.Error())
	}

	if err := session.Session[data.ToUserId].WriteMessage(websocket.TextMessage, buf); 
	err != nil {
		log.Info("Err while s2c: ", err.Error())
	}
}
