package app

import (
	"fmt"
	"net/http"
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"

	"ws/internal/config"
	"ws/internal/service"
	"ws/session"
	cors "ws/internal/middleware"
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

type Closer struct {
	Type 	string `json:"type"`
	UserId 	string `json:"id"`
}


func handleWS(mux *http.ServeMux){
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)

		if err != nil {
			panic(fmt.Errorf("Error while upgrading http to websocket: %s", err.Error())) 
		}

		id := r.URL.Query().Get("userId")
		fmt.Println("new connection: ", conn.RemoteAddr())
		session.Mu.Lock()

		session.Session[id] = conn

		keys := make([]string, 0, len(session.Session))
		for k := range session.Session {
			keys = append(keys, k)
		}

		session.Mu.Unlock()
		
		fmt.Println("keys: ", keys)
		data, err := json.Marshal(keys)
		if err != nil {
			panic("Err while Marshal: " + err.Error()) 
		}

		buf := []byte(data)
		fmt.Printf("buf: %s\n", string(buf))

		session.Session[id] = conn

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
			} else if service.IsMessage(msg){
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
		delete(session.Session, c.UserId); return true
	} else {
		return false
	}
}

