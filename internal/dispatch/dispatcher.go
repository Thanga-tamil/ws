package dispatch

import (
	"github.com/vmihailenco/msgpack/v5"
	"ws/internal/structs"
	log "ws/internal/utils"
	"ws/session"

	"github.com/gorilla/websocket"
)

func Dispatch(data *structs.WriteMsg){
	buf, err := msgpack.Marshal(data)
	if err != nil {
		log.Info("Err while Marshal: ", err.Error())
	}

	if err := session.Session[data.ToUserId].WriteMessage(websocket.TextMessage, buf); 
	err != nil {
		log.Info("Err while s2c: ", err.Error())
	}
}
