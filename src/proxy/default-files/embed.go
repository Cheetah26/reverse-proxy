package defaultfiles

import _ "embed"

type ConfFiles struct {
	EndpointNotFound      []byte
	EndpointNotResponding []byte
	Certificate           []byte
	Key                   []byte
}

//go:embed endpoint_not_found.html
var endpointNotFound []byte

//go:embed endpoint_not_responding.html
var endpointNotResponding []byte

//go:embed certificate.pem
var certificate []byte

//go:embed key.pem
var key []byte

func Get() ConfFiles {
	return ConfFiles{
		EndpointNotFound:      endpointNotFound,
		EndpointNotResponding: endpointNotResponding,
		Certificate:           certificate,
		Key:                   key,
	}
}
