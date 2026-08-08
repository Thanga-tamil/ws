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
	log "ws/internal/utils"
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
	log.Info("STARTING DEPEND SERVICES FOR GO WEBSOCKET")
	config.NewRedis()
	config.NewPostgreSql()
	log.Info("ALL DEPENDED SERVICES STARTED/CONNECTED SUCCESSFULLY")
}

const(
	Addr = "0.0.0.0:8080"
)

func Run(){
	log.Info("STARTING WEBSOCKET HANDLER WITH ADDRESS: ", Addr)

	done := make(chan string)
	mux := http.NewServeMux(); handleWS(mux)

	go func(arg string){
		done <- arg
		if err := http.ListenAndServe(Addr, cors.Cors(mux)); err != nil {
			panic("Err while listen: " + err.Error()) 
		} 
	}("WEBSOCKET STARTED")
	
	log.Info(<-done)

	// block the service here
	<-done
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

		log.Info("new conn: ", conn.RemoteAddr())

		service.RouteAvailableSessionsToConn(conn, r.URL.Query().Get("userId"))

		for {
			// Read message from browser
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Info("damn r u the one? ", err.Error())
			}
			if isClosing(conn, msg) { 
				// close signal received from a connection
				// stop the routine 
				return 
			} else if msgId, state := service.IsMessage(msg); state {
				// send ack for every message packets
				ack, err := json.Marshal(map[string]string{"messageId": msgId, "receipt": "ack"})
				if err != nil {
					fmt.Printf("Err while Marshal: %s\n", err.Error())
				}
				if err = conn.WriteMessage(websocket.TextMessage, []byte(ack)); err != nil {
					fmt.Printf("Err sending 'ack' to conn: %s .. %s\n", conn.RemoteAddr(), err.Error())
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
		log.Info("Err while Unmarshal: ", err.Error()); return false
	} else if c.Type == "close" {
		conn.Close(); fmt.Printf("%s conn closed\n", conn.RemoteAddr())
		delete(session.Session, c.UserId); return true
	} else {
		return false
	}
}

