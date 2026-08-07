package service

import (
	"encoding/json"
	"fmt"

	"ws/session"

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

func IsMessage(msg []byte) bool {

	var m ReadMsg
	if err := json.Unmarshal(msg, &m); err != nil {
		fmt.Println("Err while Unmarshal: ", err.Error()); return false
	}
	fmt.Println("message pkt: ", m)

	// Write message back to browser
	data := WriteMsg{FromUserId: m.FromUserId, ToUserId: m.ToUserId, MsgId: m.MsgId, Message: m.Message}

	buf, err := json.Marshal(data)
	if err != nil {
		fmt.Println("Err while Marshal: ", err.Error())
	}
	
	if err := session.Session[m.ToUserId].WriteMessage(websocket.TextMessage, buf); err != nil {
		fmt.Println("Err while s2c: ", err.Error())
	}

	return true
}

