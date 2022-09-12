package config

import (
	"encoding/json"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
)

type Config struct {
	Port         int        `json: ",omitempty"`
	Endpoints    []Endpoint `json: ",omitempty"`
	ConfigLoc    string     `json: ",omitempty"`
	ErrorMessage string     `json: ",omitempty"`
}

type Endpoint struct {
	Name string
	URL  string
}

func Default() Config {
	port := 8080
	endpoints := []Endpoint{}
	configLoc := "proxy"
	errorMessage := "No endpoint found"

	return Config{
		Port:         port,
		Endpoints:    endpoints,
		ConfigLoc:    configLoc,
		ErrorMessage: errorMessage,
	}
}

// Create a config from a file
// Loads the file and attempts to Unmarshal the JSON
func FromFile(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	c := Default()
	c.FromJson(string(data))
	return &c, nil
}

// Write the config to a file
func (c *Config) WriteToFile(file string) error {
	data, err := c.ToJSON()
	if err != nil {
		return err
	}

	bytes := []byte(data)

	err = ioutil.WriteFile(file, bytes, 0644)
	if err != nil {
		return err
	}

	return nil
}

// Marshal a Config into a JSON string
func (c *Config) ToJSON() (string, error) {
	data, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Unmarshall a JSON string into a Config
func (c *Config) FromJson(data string) error {
	n := *c
	err := json.Unmarshal([]byte(data), &n)
	log.Printf("Old: %+v", *c)
	*c = n
	log.Printf("New: %+v", n)
	if err != nil {
		return err
	}
	return nil
}

// Web configurator
func (c *Config) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/config":
		switch r.Method {
		case "GET":

			data, err := c.ToJSON()
			if err != nil {
				log.Printf("Error marshalling config: %s", err)
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Error marshalling config"))
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(data))

		case "POST":
			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				log.Fatal(err)
			}
			bodyString := string(bodyBytes)
			log.Printf("Received config: %s", bodyString)
			c.FromJson(bodyString)
		}
	default:
		w.Write([]byte("Server config page"))
	}
}
