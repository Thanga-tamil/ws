package service

import (
	"encoding/json"
	"ws/internal/dispatch"
	log "ws/internal/logger"
	"ws/internal/repo"
	"ws/internal/utils"
	"ws/session"

	"github.com/gorilla/websocket"
)

func RouteAvailableSessionsToConn(conn *websocket.Conn, id string){
	// lock the session map on read and writes to solve the 
	// current write issue when multiple goroutines involes
	session.Mu.Lock()
	session.Session[id] = conn

	keys := make([]string, 0, len(session.Session))
	for k, v := range session.Session {
		keys = append(keys, k)

		// On iteration of each exinting session id collection to a slice,
		// route the current opening session id to existing connectoins.
		// this will let existing connections to stream data to new connection 
		// wihtout needing to refresh the web page repeatedly.
		val, err := json.Marshal([]string{id})
		if err != nil {
			log.Error("Err while Marshal: ", err.Error())
		}
		if err := v.WriteMessage(websocket.TextMessage, val); err != nil {
			log.Infof("Err while writing new conn availability to existing: %s\n", err.Error())
		}
	}
	// unlock it after manifest
	session.Mu.Unlock()

	data, err := json.Marshal(keys)
	if err != nil {
		log.Error("Err while Marshal: ", err.Error())
	}

	// send the existing connections unique identifier 
	// to current opening connection *this will allow sessions 
	// to stream data without needing to refresh the web page repeatedly 
	if err = conn.WriteMessage(websocket.TextMessage, []byte(data)); err != nil {
		log.Infof("Err while streaming to client: %s\n", err.Error())
	}
}

func SendMessage(msg *[]byte) (string, bool) {
	var m utils.ReadMsg
	if err := json.Unmarshal(*msg, &m); err != nil {
		log.Error("Err while Unmarshal: ", err.Error()); return "", false
	}
	log.Debug("message packet: ", m)

	// Write message back to browser
	data := &utils.WriteMsg{FromUserId: m.FromUserId, ToUserId: m.ToUserId, 
				MsgId: m.MsgId, Message: m.Message, Role: "chat",}

	repo.SaveMessage(data)

	dispatch.Dispatch(data)

	return m.MsgId, true
}

func SetProfile(conn *websocket.Conn, msg *[]byte) {
	var m utils.Users
	if err := json.Unmarshal(*msg, &m); err != nil {
		log.Error(err.Error())
	}
	log.Debug("User profile packet: ", m)
	repo.SaveVcard(&m)
}

