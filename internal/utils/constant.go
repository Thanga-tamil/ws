package utils

import (
	"time"
	"net/http"
	"github.com/gorilla/websocket"
)

var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const (
	PongWait   = 60 * time.Second
	PingPeriod = (PongWait * 9) / 10 // must be less than pongWait
)

