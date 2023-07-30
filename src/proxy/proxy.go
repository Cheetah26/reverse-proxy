package proxy

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
)

type Proxy struct {
	configLocation string
	config         *Config
	httpServer     *http.Server
	httpsServer    *http.Server
	restart        chan bool
}

func Create(configLocation string) *Proxy {
	var p Proxy
	p.configLocation = configLocation

	if configLocation == "" { // Use default config if no config file is set
		c := Default()
		p.config = &c
	} else { // Load the config file
		c, err := LoadFromFile(configLocation)
		if err != nil {
			log.Fatal("Error creating proxy: ", err.Error())
		}
		p.config = c
	}

	p.config.AbsolutifyPaths()

	// Objects for each listener
	p.httpServer = &http.Server{
		Addr: ":" + strconv.Itoa(p.config.HttpPort),
		TLSConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		ErrorLog: log.Default(),
		Handler:  p.handler("http"),
	}

	p.httpsServer = &http.Server{
		Addr: ":" + strconv.Itoa(p.config.HttpsPort),
		TLSConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		ErrorLog: log.Default(),
		Handler:  p.handler("http"),
	}
	return &p
}

// Run the server and handle restarts upon config changes
func (p *Proxy) Run() {
	restart := make(chan bool)

	p.startListeners(restart)

	for <-restart {
		log.Printf("Loading new config and restarting...")

		err := p.httpServer.Shutdown(context.TODO())
		if err != nil {
			log.Print(err)
		}

		err = p.httpsServer.Shutdown(context.TODO())
		if err != nil {
			log.Print(err)
		}

		p = Create(p.configLocation) // Re-create proxy with updated config

		p.startListeners(restart)
	}
}

func (p *Proxy) startListeners(restart chan bool) {
	p.restart = restart

	// Start http
	go func() {
		log.Printf("Starting http at %s", p.httpServer.Addr)
		err := p.httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Web server (HTTP): ", err)
		}
	}()

	// Start https
	go func() {
		log.Printf("Starting https at %s", p.httpsServer.Addr)
		err := p.httpsServer.ListenAndServeTLS(p.config.CertFile, p.config.KeyFile)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Web server (HTTPS): ", err)
		}
	}()
}

// Proxy handler function
func (p *Proxy) handler(proto string) http.HandlerFunc {
	c := p.config
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s: %s %s%s", proto, r.Method, r.Host, r.URL)

		// Split the URL into parts
		host := strings.Split(r.Host, ".")[0]

		// Check if the request is for the Config webui
		if c.EnableWebUI && host == c.ConfigEndpoint {
			p.handleConfigEndpoint(w, r)
			return
		}

		// Get the appropriate endpoint
		var endpoint *Endpoint
		for _, ep := range c.Endpoints {
			if ep.Name == host {
				endpoint = &ep
				break
			}
		}

		// Endpoint is not found, return error message to the client
		if endpoint == nil {
			log.Printf("%s: no endpoint found for host: %s", proto, host)
			w.WriteHeader(http.StatusNotFound)
			errorFile := path.Join(p.config.ErrorPagesRoot, "endpoint_not_found.html")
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

		proxy.ErrorHandler = func(writer http.ResponseWriter, r *http.Request, err error) {
			// Log the error
			log.Printf("%s: endpoint request error: %s", proto, err)
			// Write an error page to the client
			w.WriteHeader(http.StatusBadGateway)
			errorFile := path.Join(p.config.ErrorPagesRoot, "endpoint_not_responding.html")
			fileBytes, err := os.ReadFile(errorFile)
			if err != nil {
				log.Printf("Warning: could not open error file: %s\n%s", errorFile, err.Error())
				w.Write([]byte("Error: Not responding"))
				return
			}
			writer.Write(fileBytes)
		}

		// proxy.Transport = &http.Transport{
		// 	TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		// }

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
		// Serve the webui
		webuiPath := p.config.WebUIRoot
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
	oldPort := p.config.HttpPort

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

	err = p.config.WriteToFile(p.configLocation)
	if err != nil {
		log.Print(err.Error())
		return
	}

	location := "http://" + r.Host
	location = strings.Replace(location, oldEndpoint, p.config.ConfigEndpoint, 1)
	location = strings.Replace(location, fmt.Sprint(oldPort), fmt.Sprint(p.config.HttpPort), 1)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(location))
	p.restart <- true
}
