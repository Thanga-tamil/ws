package service

import (
	"time"
	log "ws/internal/utils"

	"github.com/gorilla/websocket"
)

const (
  pongWait   = 3 * time.Second
  pingPeriod = (pongWait * 1) / 2 // must be less than pongWait
)

// use backgroud context to stop ping pong go routine
func SendPing(conn *websocket.Conn) {
	ticker := time.NewTicker(time.Second*3)
	defer ticker.Stop()

	for range ticker.C {
		log.Info("sending ping to connection: ", conn.RemoteAddr())
		if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
			log.Error("Err while sending ping: ", err.Error())
		}
	}
}
