package session

import(
	"sync"
	"github.com/gorilla/websocket"
)

var (
    Session = make(map[string]*websocket.Conn)
    Mu        sync.RWMutex
)
