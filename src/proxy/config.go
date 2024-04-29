package proxy

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
)

type Config struct {
	// Settings configurable from config.json
	EnableWebUI    bool   `json:""`
	WebUIRoot      string `json:""`
	ErrorPagesRoot string `json:""`
	CertFile       string `json:""`
	KeyFile        string `json:""`

	// Settings configurable from config.json & webui
	HttpPort       int        `json:",string"`
	HttpsPort      int        `json:",string"`
	ConfigEndpoint string     `json:""`
	Endpoints      []Endpoint `json:""`
}

type Endpoint struct {
	Name    string
	URL     string
	Enabled bool
	// Protocols []string
}

func Default() Config {
	return Config{
		EnableWebUI:    true,
		WebUIRoot:      "webui",
		ErrorPagesRoot: "config/error-pages",
		CertFile:       "config/certificate.pem",
		KeyFile:        "config/key.pem",
		HttpPort:       8080,
		HttpsPort:      8443,
		ConfigEndpoint: "proxy",
		Endpoints: []Endpoint{
			{
				Name:    "example",
				URL:     "http://example.com",
				Enabled: true,
				// Protocols: []string{"http", "https"},
			}},
	}
}

// I hate this but it'll work
// Make sure all paths in the config are absolute
func (c *Config) AbsolutifyPaths() {
	c.WebUIRoot, _ = filepath.Abs(c.WebUIRoot)
	c.ErrorPagesRoot, _ = filepath.Abs(c.ErrorPagesRoot)
	c.CertFile, _ = filepath.Abs(c.CertFile)
	c.KeyFile, _ = filepath.Abs(c.KeyFile)
}

// Create a config from a file
// Loads the file and attempts to Unmarshal the JSON
// If the file does not exist, it will attempt to create it default settings
func LoadFromFile(file string) (*Config, error) {
	c := Default()

	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		c.WriteToFile(file)
		return &c, nil
	} else if err != nil {
		return nil, err
	}

	err = c.FromJson(string(data))
	if err != nil {
		return nil, err
	}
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
	if err != nil {
		return err
	}
	*c = n
	log.Printf("Running Config: %+v", n)
	return nil
}
