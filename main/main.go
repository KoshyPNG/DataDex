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
	mux := http.NewServeMux()
	log.Fatal(http.ListenAndServe(":6001", mux))
}
