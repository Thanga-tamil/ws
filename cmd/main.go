package main

import (
	"net/http"
	"ws/internal/app"
	log "ws/internal/logger"

	"github.com/vmihailenco/msgpack"
)

func main(){
	log.Init("socket.log")
	go httpTest()
	app.App()
	app.Run()
}

func httpTest(){
	http.HandleFunc("/damn", func(w http.ResponseWriter, r *http.Request) {
		buf, err := msgpack.Marshal(map[string]string{"message": "no data found", "data": "chech hello new damn"})
		if err != nil {
			log.Error(err.Error())
		}
		w.Write([]byte(buf))
	})
	log.Info("check new or not ! http routing started in port 9090")
	err := http.ListenAndServe("0.0.0.0:9090", nil)
	if err != nil {
		log.Info("Err while starting http server: ", err.Error())
	}
}
