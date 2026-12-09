package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}){
	data,err:=json.Marshal(payload)
	if err!=nil{
		w.WriteHeader(500)
		log.Printf("failed to marshal json: %v\n", payload)
		return
	}
	w.Header().Add("Content-Type","application/json")

	w.WriteHeader(200)
	w.Write(data)
}