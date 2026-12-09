package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondWithJSON(w http.ResponseWriter, status int, payload interface{}){
	data,err:=json.Marshal(payload)
	if err!=nil{
		w.WriteHeader(500)
		log.Println("failed to marshal json: %v", payload)
		return
	}
	w.Header().Add("Content-Type","application/json")

	w.WriteHeader(200)
	w.Write(data)
}