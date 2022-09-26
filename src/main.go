package main

import (
	"log"
	"os"
	"reverse-proxy/config"
	"reverse-proxy/proxy"
)

func main() {
	// filename = "/app/data/config.json"
	var filename string
	if len(os.Args) > 1 {
		filename = os.Args[1]
	} else {
		filename = os.Getenv("CONFIG_LOC")
	}
	if filename == "" {
		log.Fatal("Config file path is required")
	}

	config, err := config.LoadFromFile(filename)
	if err != nil {
		log.Fatal(err)
		return
	}

	p := proxy.FromConfig(config)

	log.Print(p.Run().Error())
}
