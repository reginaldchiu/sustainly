package main

import (
	"log"

	httpplatform "github.com/reginaldchiu/sustainly/backend/internal/platform/http"
)

func main() {
	router := httpplatform.NewRouter()

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
