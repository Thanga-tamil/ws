package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
	cors "ws/internal/middleware"
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
}

func main(){

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			panic(fmt.Errorf("Error while upgrading http to websocket: %s", err.Error())) 
		}

		for {
			// Read message from browser
			msgType, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}

			// Print the message to the console
			fmt.Printf("%s sent: %s\n", conn.RemoteAddr(), string(msg))

			// Write message back to browser
			if err = conn.WriteMessage(msgType, msg); err != nil {
				return
			}
		}
	})

	handler := cors.Cors(mux)

	err := http.ListenAndServe("localhost:8080", handler)
	if err != nil {
		panic("Err while listen: " + err.Error()) 
	}
}
