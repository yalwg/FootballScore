package main

import (
	"log"

	"footballscore/internal/app"
)

func main() {
	server, cleanup, err := app.NewServer()
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	log.Printf("FootballScore API started on http://localhost%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
