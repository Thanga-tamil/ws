package main

import (
	"fmt"
	"net/http"
	"ws/internal/app"
)

func main(){
	go httpTest()
	app.App()
	app.Run()
}

func httpTest(){
	http.HandleFunc("/damn", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("chech hello new damn"))
	})
	fmt.Println("check new or not ! http routing started in port 9090")
	err := http.ListenAndServe("0.0.0.0:9090", nil)
	if err != nil {
		fmt.Println("Err while starting http server: ", err.Error())
	}
}
