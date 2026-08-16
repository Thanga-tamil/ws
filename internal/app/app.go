package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"ws/internal/config"
	"ws/internal/service"
	"ws/internal/utils"
	cors "ws/internal/middleware"
	log "ws/internal/logger"
	"ws/session"
)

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

func handleWS(mux *http.ServeMux){
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := utils.Upgrader.Upgrade(w, r, nil)

		if err != nil {
			panic("Error while upgrading http to websocket: %s" + err.Error())
		}

		log.Info("new conn: ", conn.RemoteAddr())

		service.RouteAvailableSessionsToConn(conn, r.URL.Query().Get("userId"))

		defer conn.Close()
		defer log.Info("defer execution")

		conn.SetReadDeadline(time.Now().Add(utils.PongWait))
		conn.SetPongHandler(func(string) error {
			conn.SetReadDeadline(time.Now().Add(utils.PongWait))
			return nil
		})
		go service.SendPing(conn)

		for {
			// Read message from browser
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Debug("damn r u the one? ", err.Error())
				break
			}

			var pkt utils.Pkt
			if err := json.Unmarshal(msg, &pkt); err != nil {
				log.Error(err.Error())
			}
			log.Infof("pkt: %s", string(msg))

			log.Debug("pkt type: ", pkt.Role)
			if pkt.Role == "close" {
				conn.Close()
				delete(session.Session, pkt.Id)
				log.Infof("%s conn closed", conn.RemoteAddr())
				return; // stop the routine
			}

			processPkt(conn, pkt.Role, &msg)
		}
	})
}

func processPkt(conn *websocket.Conn, role string, msg *[]byte) {
	switch role {
	case "vcard":
		service.SetProfile(conn, msg)
	case "chat":
		if msgId, state := service.IsMessage(msg); state {
			// send ack for every message packets
			ack, err := json.Marshal(map[string]string{"messageId": msgId, "receipt": "ack"})
			if err != nil {
				log.Error(err.Error())
			}
			if err = conn.WriteMessage(websocket.TextMessage, []byte(ack)); err != nil {
				log.Errorf("Err sending 'ack' to conn: %s .. %s\n", conn.RemoteAddr(), err.Error())
			}
		}
	case "normal":
		log.Info("packet role normal is not hanlded yet")
	default:
		log.Info("unknown packet role")
	}
}
