package main

import (
	"log"
	"os"
	"reverse-proxy/config"
	"reverse-proxy/proxy"
)

func main() {
	filename := os.Getenv("CONFIG_LOC")
	if filename == "" {
		filename = "/app/data/config.json"
	}

	config, err := config.FromFile(filename)
	if err != nil {
		log.Fatal(err)
		return
	}

	p := proxy.FromConfig(config)

	log.Printf("Starting server on port %d", config.Port)
	log.Fatal(p.ListenAndServe())
}
