package service

import (
	"ws/session"
	"encoding/json"

	log "ws/internal/utils"
	"github.com/gorilla/websocket"
)

type ReadMsg struct {
	FromUserId  string `json:"FromUserId"`
	ToUserId 	string `json:"toUser"`
	Message 	string `json:"message"`
	MsgId		string `json:"messageId"`
}
type WriteMsg struct {
	FromUserId  string `json:"FromUserId"`
	ToUserId 	string `json:"toUser"`
	Message 	string `json:"message"`
	MsgId		string `json:"messageId"`
}

func RouteAvailableSessionsToConn(conn *websocket.Conn, id string){
	session.Mu.Lock()
	session.Session[id] = conn

	keys := make([]string, 0, len(session.Session))
	for k, v := range session.Session {
		keys = append(keys, k)

		val, err := json.Marshal([]string{id})
		if err != nil {
			panic("Err while Marshal: " + err.Error()) 
		}
		if err := v.WriteMessage(websocket.TextMessage, val); err != nil {
			log.Infof("Err while writing new conn availability to existing: %s\n", err.Error())
		}
	}
	session.Mu.Unlock()

	data, err := json.Marshal(keys)
	if err != nil {
		panic("Err while Marshal: " + err.Error()) 
	}

	buf := []byte(data)
	// Write message back to browser
	if err = conn.WriteMessage(websocket.TextMessage, buf); err != nil {
		log.Infof("Err while streaming to client: %s\n", err.Error())
	}
}

func IsMessage(msg []byte) (string, bool) {

	var m ReadMsg
	if err := json.Unmarshal(msg, &m); err != nil {
		log.Info("Err while Unmarshal: ", err.Error()); return "", false
	}
	log.Info("message pkt: ", m)

	// Write message back to browser
	data := WriteMsg{FromUserId: m.FromUserId, ToUserId: m.ToUserId, MsgId: m.MsgId, Message: m.Message}

	buf, err := json.Marshal(data)
	if err != nil {
		log.Info("Err while Marshal: ", err.Error())
	}
	
	if err := session.Session[m.ToUserId].WriteMessage(websocket.TextMessage, buf); err != nil {
		log.Info("Err while s2c: ", err.Error())
	}

	return m.MsgId, true
}

