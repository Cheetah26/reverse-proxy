package proxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reverse-proxy/config"
	"strconv"
	"strings"
)

type Proxy struct {
	config  *config.Config
	server  *http.Server
	restart chan bool
}

func FromConfig(config *config.Config) *Proxy {
	var p Proxy

	p.config = config

	p.server = &http.Server{
		Addr:    ":" + strconv.Itoa(config.Port),
		Handler: p.handler(),
	}

	p.restart = make(chan bool)

	return &p
}

// Run the server and handle restarts upon config changes
func (p *Proxy) Run() error {
	log.Printf("Server listening at %s", p.server.Addr)
	go p.server.ListenAndServe()

	for <-p.restart {
		p.server.Shutdown(context.Background())
		p = FromConfig(p.config)
		log.Printf("Server listening at %s", p.server.Addr)
		go p.server.ListenAndServe()
	}
	return errors.New("None")
}

// Proxy handler function
func (p *Proxy) handler() http.HandlerFunc {
	c := p.config
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL)

		// Split the URL into parts
		host := strings.Split(r.Host, ".")[0]

		// Check if matches Config Locatoin
		if c.EnableWebUI && host == c.ConfigEndpoint {
			p.handleConfigEndpoint(w, r)
			return
		}

		// Get the appropriate endpoint
		var endpoint *config.Endpoint
		for _, ep := range c.Endpoints {
			if ep.Name == host {
				endpoint = &ep
				break
			}
		}

		// Endpoint is not found, return error message to the client
		if endpoint == nil {
			log.Printf("no endpoint found for host: %s", host)
			w.WriteHeader(http.StatusNotFound)
			errorRoot := p.config.ErrorPagesRoot
			// Handle locations relative to the executable file
			if !path.IsAbs(errorRoot) {
				exLoc, err := os.Executable()
				if err != nil {
					panic(err)
				}
				basePath := filepath.Dir(exLoc)
				errorRoot = path.Join(basePath, errorRoot)
			}
			errorFile := path.Join(errorRoot, "endpoint_not_found.html")
			fileBytes, err := os.ReadFile(errorFile)
			if err != nil {
				log.Printf("Warning: could not open error file: %s\n%s", errorFile, err.Error())
				w.Write([]byte("Error: Endpoint not found"))
				return
			}
			w.Write(fileBytes)
			return
		}

		// Create the proxy
		url, err := url.Parse(endpoint.URL)
		if err != nil {
			log.Printf("error parsing url: %s", err)
			return
		}
		proxy := httputil.NewSingleHostReverseProxy(url)

		proxy.ErrorHandler = func(writer http.ResponseWriter, r *http.Request, _ error) {
			w.WriteHeader(http.StatusBadGateway)
			errorRoot := p.config.ErrorPagesRoot
			// Handle locations relative to the executable file
			if !path.IsAbs(errorRoot) {
				exLoc, err := os.Executable()
				if err != nil {
					panic(err)
				}
				basePath := filepath.Dir(exLoc)
				errorRoot = path.Join(basePath, errorRoot)
			}
			errorFile := path.Join(errorRoot, "endpoint_not_responding.html")
			fileBytes, err := os.ReadFile(errorFile)
			if err != nil {
				log.Printf("Warning: could not open error file: %s\n%s", errorFile, err.Error())
				w.Write([]byte("Error: Not responding"))
				return
			}
			writer.Write(fileBytes)
		}
		// Run and return response
		proxy.ServeHTTP(w, r)
	})
}

// Web configurator
func (p *Proxy) handleConfigEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/config" {
		switch r.Method {
		case "GET":
			p.sendConfig(w, r)
		case "PUT":
			p.recieveConfig(w, r)
		}
	} else {
		webuiPath := p.config.WebUIRoot
		// Handle locations relative to the executable file
		if !path.IsAbs(webuiPath) {
			exLoc, err := os.Executable()
			if err != nil {
				panic(err)
			}
			basePath := filepath.Dir(exLoc)
			webuiPath = path.Join(basePath, webuiPath)
		}

		// Serve the webui
		log.Printf("Serving webui from: %s", webuiPath)
		fileserver := http.FileServer(http.Dir(webuiPath))
		fileserver.ServeHTTP(w, r)
	}
}

func (p *Proxy) sendConfig(w http.ResponseWriter, r *http.Request) {
	data, err := p.config.ToJSON()
	if err != nil {
		log.Printf("Error marshalling config: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error marshalling config"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(data))
}

func (p *Proxy) recieveConfig(w http.ResponseWriter, r *http.Request) {
	// Used in string replacement for redirection
	oldEndpoint := p.config.ConfigEndpoint
	oldPort := p.config.Port

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
	bodyString := string(bodyBytes)

	err = p.config.FromJson(bodyString)
	if err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	err = p.config.WriteToFile(p.config.ConfigFileLocation)
	if err != nil {
		log.Print(err.Error())
		return
	}

	location := "http://" + r.Host
	location = strings.Replace(location, oldEndpoint, p.config.ConfigEndpoint, 1)
	location = strings.Replace(location, fmt.Sprint(oldPort), fmt.Sprint(p.config.Port), 1)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(location))
	p.restart <- true
}
