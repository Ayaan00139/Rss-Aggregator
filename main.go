package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env")
	portstring := os.Getenv("PORT")

	if portstring == "" {
		log.Fatal("PORT is not found")
	}

	router:=chi.NewRouter() //makes a router

	router.Use(cors.Handler(cors.Options{
	AllowedOrigins:   []string{"https://*", "http://*"},
	AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	AllowedHeaders:   []string{"*"},
	ExposedHeaders:   []string{"Link"},
	AllowCredentials: false,
	MaxAge:           300,
}))

	v1Router:=chi.NewRouter()

	v1Router.Get("/healthz",handlerReadiness) //This Creates a endpoint, controller in this case like the url after router /../healthz
	v1Router.Get("/err",handlerErr)

	router.Mount("/v1",v1Router) // this creates a router like /v1/...

	srv:= &http.Server{
		Handler: router,
		Addr:":"+portstring,
	}//makes the server

	log.Printf("Server started on port: %v",portstring)
	err:=srv.ListenAndServe()//starts the server
	if err!=nil{
		log.Fatal(err)
	}


	fmt.Println("Port: ", portstring)
}
