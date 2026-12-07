package main

import (
	"fmt"
	"log"
	"net/http"
)

var Url string = "https://dinofyi.com/api/v1/"

func main() {
	loadPages()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleAccueil)
	mux.HandleFunc("GET /dinosaurs", handleDinosaurs)
	mux.HandleFunc("GET /sites", handleSites)
	log.Fatal(http.ListenAndServe(":6001", mux))
	fmt.Println()

}
