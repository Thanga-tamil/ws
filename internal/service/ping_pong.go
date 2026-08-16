package service

import (
	"time"
	"ws/internal/utils"
	log "ws/internal/logger"

	"github.com/gorilla/websocket"
)

// use backgroud context to stop ping pong go routine
func SendPing(conn *websocket.Conn) {

	ticker := time.NewTicker(utils.PingPeriod)
	defer ticker.Stop()

	for range ticker.C {
		// log.Info("sending ping to connection: ", conn.RemoteAddr())
		if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
			log.Error("Err while sending ping: ", err.Error())
		}
	}
}
