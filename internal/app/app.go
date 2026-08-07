package app

import (
	"fmt"
	"context"
	"net/http"
	"encoding/json"
	"github.com/gorilla/websocket"

	"ws/session"
	"ws/internal/config"
	"ws/internal/service"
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
	mux := http.NewServeMux(); handleWS(mux)

	if err := http.ListenAndServe(Addr, cors.Cors(mux)); err != nil {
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

		fmt.Println("new conn: ", conn.RemoteAddr())

		service.RouteAvailableSessionsToConn(conn, r.URL.Query().Get("userId"))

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

