package app

import (
	"context"
	"net/http"
	"github.com/vmihailenco/msgpack/v5"
	"github.com/gorilla/websocket"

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

type packet struct {
	Role string  `json:"role"`
}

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

func handleWS(mux *http.ServeMux){
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)

		if err != nil {
			panic("Error while upgrading http to websocket: %s" + err.Error())
		}

		log.Info("new conn: ", conn.RemoteAddr())

		service.RouteAvailableSessionsToConn(conn, r.URL.Query().Get("userId"))

		for {
			// Read message from browser
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Debug("damn r u the one? ", err.Error())
			}

			var pkt packet
			if err := msgpack.Unmarshal(msg, &pkt); err != nil {
				log.Error(err.Error())
			}
			log.Debug("pkt type: ", pkt.Role)

			processPkt(conn, pkt.Role, &msg)
		}
	})
}

func processPkt(conn *websocket.Conn, role string, msg *[]byte){
	switch role {
	case "chat":
		if msgId, state := service.IsMessage(msg); state {
			// send ack for every message packets
			ack, err := msgpack.Marshal(map[string]string{"messageId": msgId, "receipt": "ack"})
			if err != nil {
				log.Error(err.Error())
			}
			if err = conn.WriteMessage(websocket.TextMessage, []byte(ack)); err != nil {
				log.Errorf("Err sending 'ack' to conn: %s .. %s\n", conn.RemoteAddr(), err.Error())
			}
		}
	case "normal":
		log.Info("packet role normal is not hanlded yet")
	case "close":
		if service.IsClosing(conn, msg) { 
			return; // stop the routine 
		}
	case "vcard":
		service.SetProfile(conn, msg)
	default:
		log.Info("unknown packet role")
	}
}
