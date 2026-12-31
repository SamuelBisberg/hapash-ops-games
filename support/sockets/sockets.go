// Package sockets sets up the socket server that screens hear of changes from. Which one,
// if any, is LIVE_UPDATES.
package sockets

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
)

// An update is sent while its request waits, so a server that doesn't answer is given
// up on soon.
const sendTimeout = 2 * time.Second

// Driver is how screens hear of changes.
type Driver string

const (
	// Polling needs no socket server.
	Polling Driver = "polling"
	// Reverb is this app's own server, of which there can only be one.
	Reverb Driver = "reverb"
	// Sockudo is a separate server, several of which can share a Redis.
	Sockudo Driver = "sockudo"
)

// Connection names the broadcast connection of the chosen driver.
const Connection = "live"

var credentials = map[Driver][]string{
	Reverb:  {"REVERB_APP_ID", "REVERB_APP_KEY", "REVERB_APP_SECRET"},
	Sockudo: {"SOCKUDO_APP_ID", "SOCKUDO_APP_KEY", "SOCKUDO_APP_SECRET"},
}

// Chosen is the driver LIVE_UPDATES names, or Polling if it can't be used.
func Chosen(env *config.Env) Driver {
	driver := Driver(strings.ToLower(env.String("LIVE_UPDATES", string(Polling))))
	if driver == Polling || driver == "" {
		return Polling
	}

	needed, known := credentials[driver]
	if !known {
		slog.Warn("LIVE_UPDATES names no known driver, so screens poll.", "driver", driver)

		return Polling
	}
	var missing []string
	for _, variable := range needed {
		if env.String(variable) == "" {
			missing = append(missing, variable)
		}
	}
	if len(missing) > 0 {
		slog.Warn("Screens poll, as the chosen driver has no credentials.",
			"driver", driver, "missing", strings.Join(missing, ", "))

		return Polling
	}

	return driver
}

func Configure(cfg *config.Config, env *config.Env) {
	connection := cfg.Broadcasting.Connections["reverb"]
	if Driver(strings.ToLower(env.String("LIVE_UPDATES"))) == Sockudo {
		address := net.JoinHostPort(env.String("SOCKUDO_HOST", "localhost"), env.String("SOCKUDO_PORT", "6001"))
		// Both speak the Pusher protocol, which the reverb driver publishes with.
		connection = config.BroadcastConnection{
			Driver: "reverb",
			AppID:  env.String("SOCKUDO_APP_ID"),
			Key:    env.String("SOCKUDO_APP_KEY"),
			Secret: env.String("SOCKUDO_APP_SECRET"),
			URL:    env.String("SOCKUDO_SCHEME", "http") + "://" + address,
		}
	}
	connection.Timeout = sendTimeout
	cfg.Broadcasting.Connections[Connection] = connection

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

// PublicServer is the chosen driver's server, at its SCHEME, HOST and PORT.
func PublicServer(cfg *config.Config) (Server, error) {
	connection := cfg.Broadcasting.Connections[Connection]

	address, err := url.Parse(connection.URL)
	if err != nil {
		return Server{}, fmt.Errorf("reading the socket server's address: %w", err)
	}
	port, err := strconv.Atoi(address.Port())
	if err != nil {
		return Server{}, fmt.Errorf("reading the socket server's port: %w", err)
	}

	return Server{Key: connection.Key, Host: address.Hostname(), Port: port, Scheme: address.Scheme}, nil
}
