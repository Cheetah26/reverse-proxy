package main

import (
	"os"
	"reverse-proxy/proxy"
)

func main() {
	configLocation := os.Getenv("CONFIG_LOCATION")

	p := proxy.Create(configLocation)

	p.Run()
}
