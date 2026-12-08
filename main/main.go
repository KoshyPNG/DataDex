package main

import (
	//"encoding/json"
	//"fmt"
	Handlers "dino"
	"fmt"
	"log"
	"net/http"
	//"strconv"
	//"api\dino"
)

func main() {
	Handlers.LoadPages()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", Handlers.HandleAccueil)
	mux.HandleFunc("GET /dinosaures", Handlers.HandleDinosaurs)
	mux.HandleFunc("GET /dinosaurs", Handlers.HandleDinosaurs)
	mux.HandleFunc("GET /sites", Handlers.HandleSites)
	mux.HandleFunc("GET /periodes", Handlers.HandlePeriods)
	mux.HandleFunc("GET /periods", Handlers.HandlePeriods)
	mux.HandleFunc("GET /favoris", Handlers.HandleFavorites)
	mux.HandleFunc("GET /favorites", Handlers.HandleFavorites)
	mux.HandleFunc("GET /style.css", Handlers.HandleStyle)
	log.Fatal(http.ListenAndServe(":6001", mux))
	fmt.Println()

}
