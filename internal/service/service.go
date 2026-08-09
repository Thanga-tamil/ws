package service

import (
	"ws/session"
	"ws/internal/dispatch"
	"ws/internal/repo"
	"ws/internal/structs"
	log "ws/internal/utils"

	"github.com/gorilla/websocket"
	"github.com/vmihailenco/msgpack/v5"
)

func RouteAvailableSessionsToConn(conn *websocket.Conn, id string){
	session.Mu.Lock()
	session.Session[id] = conn

	keys := make([]string, 0, len(session.Session))
	for k, v := range session.Session {
		keys = append(keys, k)

		val, err := msgpack.Marshal([]string{id})
		if err != nil {
			panic("Err while Marshal: " + err.Error()) 
		}
		if err := v.WriteMessage(websocket.TextMessage, val); err != nil {
			log.Infof("Err while writing new conn availability to existing: %s\n", err.Error())
		}
	}
	session.Mu.Unlock()

	data, err := msgpack.Marshal(keys)
	if err != nil {
		panic("Err while Marshal: " + err.Error()) 
	}

	buf := []byte(data)
	// Write message back to browser
	if err = conn.WriteMessage(websocket.TextMessage, buf); err != nil {
		log.Infof("Err while streaming to client: %s\n", err.Error())
	}
}

func IsMessage(msg *[]byte) (string, bool) {

	var m structs.ReadMsg
	if err := msgpack.Unmarshal(*msg, &m); err != nil {
		log.Error("Err while Unmarshal: ", err.Error()); return "", false
	}
	log.Debug("message packet: ", m)

	// Write message back to browser
	data := &structs.WriteMsg{FromUserId: m.FromUserId, ToUserId: m.ToUserId, 
				MsgId: m.MsgId, Message: m.Message, Role: "chat",}

	repo.PersistMessage(data)

	dispatch.Dispatch(data)

	return m.MsgId, true
}

// close signal received from a connection
func IsClosing(conn *websocket.Conn, msg *[]byte) bool{
	var c structs.Closer
	err := msgpack.Unmarshal(*msg, &c)

	if err != nil {
		log.Error(err.Error()); return false
	} else if c.Type == "close" {
		conn.Close(); log.Infof("%s conn closed\n", conn.RemoteAddr())
		delete(session.Session, c.UserId); return true
	} else {
		return false
	}
}

func SetProfile(conn *websocket.Conn, msg *[]byte){
	var m structs.Vcard

	if err := msgpack.Unmarshal(*msg, &m); err != nil {
		log.Error(err.Error())
	}
	log.Debug("vcard pkt: ", m)

	repo.SaveVcard(&m)
}

