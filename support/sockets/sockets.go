// Package sockets sets up our own socket server, which screens hear of changes from.
package sockets

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/config"
)

// An update is sent while its request waits, so a server that doesn't answer is given
// up on soon.
const sendTimeout = 2 * time.Second

func Configure(cfg *config.Config) {
	reverb := cfg.Broadcasting.Connections["reverb"]
	reverb.Timeout = sendTimeout
	cfg.Broadcasting.Connections["reverb"] = reverb

	// Browsers only listen.
	for i := range cfg.Reverb.Apps {
		cfg.Reverb.Apps[i].ClientEvents = config.ClientEventsFromNone
	}
}

// Server is what a browser needs to connect. The secret is no part of it.
type Server struct {
	Key    string `json:"key"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	Scheme string `json:"scheme"`
}

// PublicServer is the server at REVERB_SCHEME, REVERB_HOST and REVERB_PORT.
func PublicServer(cfg *config.Config) (Server, error) {
	reverb := cfg.Broadcasting.Connections["reverb"]

	address, err := url.Parse(reverb.URL)
	if err != nil {
		return Server{}, fmt.Errorf("reading the socket server's address: %w", err)
	}
	port, err := strconv.Atoi(address.Port())
	if err != nil {
		return Server{}, fmt.Errorf("reading the socket server's port: %w", err)
	}

	return Server{Key: reverb.Key, Host: address.Hostname(), Port: port, Scheme: address.Scheme}, nil
}
