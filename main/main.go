package main

import (
	//"encoding/json"
	//"fmt"
	Handlers "dino/handler"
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
	mux.HandleFunc("GET /dinosaurs", Handlers.HandleDinosaures)
	mux.HandleFunc("GET /dinosaurs/{slug}", Handlers.HandleDinoDetail)
	mux.HandleFunc("GET /favoris", Handlers.HandleFavoris)
	mux.HandleFunc("POST /favoris/toggle", Handlers.HandleToggleFavori)
	mux.HandleFunc("GET /sites", Handlers.HandleSites)
	mux.HandleFunc("POST /limit", Handlers.HandleLimit)
	mux.HandleFunc("GET /periods", Handlers.HandlePeriodes)
	mux.HandleFunc("GET /style.css", Handlers.HandleStyle)
	mux.HandleFunc("GET /page/background.jpg", Handlers.HandleBackground)
	mux.HandleFunc("GET /random-dino", Handlers.HandleRandomDino)
	mux.HandleFunc("GET /random-site", Handlers.HandleRandomSite)
	mux.HandleFunc("GET /apropos", Handlers.HandleAPropos)
	mux.HandleFunc("/", Handlers.HandleNotFound)
	log.Fatal(http.ListenAndServe(":6001", mux))
	fmt.Println()

}
