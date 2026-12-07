# DataDex
Projet d'API


il faudra mettre les handlers dans le main 

en mode :

    loadTemplates()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleIndex) 
	mux.HandleFunc("GET /artists/{id}", handleArtist)
	mux.HandleFunc("GET /", handleNotFound) 

	log.Fatal(http.ListenAndServe(":8080", mux))