package main

import (
	"net/http"
	"ws/internal/app"
	log "ws/internal/utils"
)

func main(){
	log.Init("socket.log")
	go httpTest()
	app.App()
	app.Run()
}

func httpTest(){
	http.HandleFunc("/damn", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("chech hello new damn"))
	})
	log.Info("check new or not ! http routing started in port 9090")
	err := http.ListenAndServe("0.0.0.0:9090", nil)
	if err != nil {
		log.Info("Err while starting http server: ", err.Error())
	}
}
