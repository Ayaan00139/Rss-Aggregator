package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env")
	portstring := os.Getenv("PORT")

	if portstring == "" {
		log.Fatal("PORT is not found")
	}

	fmt.Println("Port: ", portstring)
}
