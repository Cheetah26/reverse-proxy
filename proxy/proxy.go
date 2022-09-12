package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"reverse-proxy/config"
	"strconv"
	"strings"
)

type Proxy struct {
	config *config.Config
	server *http.Server
}

func FromConfig(config *config.Config) *Proxy {
	var p Proxy

	p.config = config

	p.server = &http.Server{
		Addr:    ":" + strconv.Itoa(config.Port),
		Handler: p.handler(),
	}

	return &p
}

func (p *Proxy) ListenAndServe() error {
	return p.server.ListenAndServe()
}

// Proxy handler function
func (p *Proxy) handler() http.HandlerFunc {
	c := p.config

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL)

		// Split the URL into parts
		host := strings.Split(r.Host, ".")[0]

		// Check if matches Config Locatoin
		if host == c.ConfigLoc {
			// p.serveH(w, r)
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
		if endpoint == nil {
			log.Printf("no endpoint found for host: %s", host)
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(c.ErrorMessage))
			return
		}

		// Create the proxy
		url, err := url.Parse(endpoint.URL)
		if err != nil {
			log.Printf("error parsing url: %s", err)
			return
		}
		proxy := httputil.NewSingleHostReverseProxy(url)

		// Run and return response
		proxy.ServeHTTP(w, r)
	})
}
