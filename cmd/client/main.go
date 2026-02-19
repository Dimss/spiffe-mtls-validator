package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/jwtsvid"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
)

type Config struct {
	SocketPath    string
	ServerAddress string
}

func main() {
	cfg := Config{}
	flag.StringVar(&cfg.SocketPath, "socket-path", "unix:///run/secrets/workload-spiffe-uds/socket", "")
	flag.StringVar(&cfg.ServerAddress, "srv-addr", "https://localhost:8443", "Server address")
	flag.Parse()

	for {
		if err := run(context.Background(), &cfg); err != nil {
			log.Printf("error: %v", err)
		}
		time.Sleep(1 * time.Second)
	}
}

func printWorkloadSpiffeId(ctx context.Context, cfg *Config) {
	log.Println("fetching x509 SVID")
	svidX509, err := workloadapi.FetchX509SVID(ctx, workloadapi.WithAddr(cfg.SocketPath))
	if err != nil {
		log.Fatal(err)
	}
	params := jwtsvid.Params{Audience: "foo-bar"}
	log.Println("fetching JWT SVID")
	svidJwt, err := workloadapi.FetchJWTSVID(ctx, params, workloadapi.WithAddr(cfg.SocketPath))
	if err != nil {
		log.Fatal(err)
	}
	log.Println("workload spiffe id: " + svidX509.ID.String())
	log.Println("workload spiffe svid jwt token: " + svidJwt.Marshal())
}

func run(ctx context.Context, cfg *Config) error {
	makeRequests := func() error {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		printWorkloadSpiffeId(ctx, cfg)

		// Create X509Source for SPIFFE workload API
		source, err := workloadapi.NewX509Source(ctx, workloadapi.WithClientOptions(workloadapi.WithAddr(cfg.SocketPath)))
		if err != nil {
			return fmt.Errorf("unable to create X509Source: %w", err)
		}
		defer source.Close()

		// Configure mTLS client
		tlsConfig := tlsconfig.MTLSClientConfig(source, source, tlsconfig.AuthorizeAny())
		client := &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
			Timeout: 30 * time.Second,
		}
		for {
			// Make HTTP request
			log.Printf("making HTTP request to %s", cfg.ServerAddress)
			resp, err := client.Get(cfg.ServerAddress)
			if err != nil {
				return fmt.Errorf("failed to make HTTP request: %w", err)
			}

			// Read response body
			body, err := io.ReadAll(resp.Body)
			if closeErr := resp.Body.Close(); closeErr != nil {
				log.Printf("Warning: failed to close response body: %v", closeErr)
			}
			if err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}

			log.Printf("[request: %s] [body: %s] [status: %s]", cfg.ServerAddress, string(body), resp.Status)
			time.Sleep(1 * time.Second)
		}
	}
	return makeRequests()
}
