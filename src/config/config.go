package config

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"os"
)

type Config struct {
	// Runtime-only data
	ConfigFileLocation string `json:"-"`

	// Settings configurable from config.json
	EnableWebUI    bool   `json:",omitempty"`
	WebUIRoot      string `json:",omitempty"`
	ErrorPagesRoot string `json:",omitempty"`

	// Settings configurable from config.json & webui
	Port           int        `json:",string,omitempty"`
	ConfigEndpoint string     `json:",omitempty"`
	Endpoints      []Endpoint `json:",omitempty"`
}

type Endpoint struct {
	Name string
	URL  string
}

func Default() Config {
	location := ""
	port := 8080
	endpoints := []Endpoint{}
	configEndpoint := "proxy"

	return Config{
		ConfigFileLocation: location,
		Port:               port,
		Endpoints:          endpoints,
		ConfigEndpoint:     configEndpoint,
	}
}

// Create a config from a file
// Loads the file and attempts to Unmarshal the JSON
func LoadFromFile(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	c := Default()
	c.FromJson(string(data))
	c.ConfigFileLocation = file
	return &c, nil
}

// Write the config to a file
func (c *Config) WriteToFile(file string) error {
	data, err := c.ToJSONPretty()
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

// Marshal a Config into a human-friendly JSON string
func (c *Config) ToJSONPretty() (string, error) {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Unmarshall a JSON string into a Config
func (c *Config) FromJson(data string) error {
	n := *c
	err := json.Unmarshal([]byte(data), &n)
	*c = n
	log.Printf("Running Config: %+v", n)
	if err != nil {
		return err
	}
	return nil
}
