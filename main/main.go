package main

import (
	//"encoding/json"
	//"fmt"
	"log"
	"net/http"
	//"strconv"
	//"api\dino"
)

func main() {
	loadPages()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleAccueil)
	mux.HandleFunc("GET /dinosaurs", handleDinosaurs)
	mux.HandleFunc("GET /sites", handleSites)
	log.Fatal(http.ListenAndServe(":6001", mux))
	fmt.Println()

}
