package app

import (
	"context"
	"encoding/json"
	"sync"
	"fmt"
	"net/http"
	cors "ws/internal/middleware"

	"ws/internal/config"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}
var ctx = context.Background()

func App(){
	config.NewRedis()
}

const(
	Addr = "localhost:8080"
)

func Run(){

	mux := http.NewServeMux()

	handleWS(mux)

	err := http.ListenAndServe(Addr, cors.Cors(mux))

	if err != nil {
		panic("Err while listen: " + err.Error()) 
	}

}

var (
    Session = make(map[string]*websocket.Conn)
    mu      sync.RWMutex
)

type Closer struct {
	Type 	string `json:"type"`
	UserId 	string `json:"id"`
}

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

func handleWS(mux *http.ServeMux){

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)

		if err != nil {
			panic(fmt.Errorf("Error while upgrading http to websocket: %s", err.Error())) 
		}

		id := r.URL.Query().Get("userId")
		fmt.Println("new connection: ", conn.RemoteAddr())
		mu.Lock()

		Session[id] = conn

		keys := make([]string, 0, len(Session))
		for k := range Session {
			keys = append(keys, k)
		}

		mu.Unlock()
		
		fmt.Println("keys: ", keys)
		data, err := json.Marshal(keys)
		if err != nil {
			panic("Err while Marshal: " + err.Error()) 
		}

		buf := []byte(data)
		fmt.Printf("buf: %s\n", string(buf))

		Session[id] = conn

		fmt.Println("sessionId: ", id)

		// Write message back to browser
		if err = conn.WriteMessage(websocket.TextMessage, buf); err != nil {
			fmt.Printf("Err while streaming to client: %s\n", err.Error())
		}

		for {
			// Read message from browser
			_, msg, err := conn.ReadMessage()
			if err != nil {
				fmt.Println("damn r u the one? ", err.Error())
			}
			if isClosing(conn, msg) { 
				// close signal received from a connection
				// stop the routine 
				return 
			} else if isMessage(msg){
				// send ack for every message packets
				if err = conn.WriteMessage(websocket.TextMessage, []byte("ACK")); err != nil {
					fmt.Printf("Err sending ACK to conn: %s .. %s\n", conn.RemoteAddr(), err.Error())
				}
			}

			fmt.Printf("%s client sent: %s\n", conn.RemoteAddr(), string(msg))
		}
	})

}

func isClosing(conn *websocket.Conn, msg []byte) bool{

	var c Closer
	err := json.Unmarshal(msg, &c)

	if err != nil {
		fmt.Println("Err while Unmarshal: ", err.Error()); return false
	} else if c.Type == "close" {
		conn.Close(); fmt.Printf("%s conn closed\n", conn.RemoteAddr())
		delete(Session, c.UserId); return true
	} else {
		return false
	}

}

func isMessage(msg []byte) bool {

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
	
	if err := Session[m.ToUserId].WriteMessage(websocket.TextMessage, buf); err != nil {
		fmt.Println("Err while s2c: ", err.Error())
	}

	return true
}
