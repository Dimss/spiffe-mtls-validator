package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/spiffe/go-spiffe/v2/svid/jwtsvid"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
)

type Config struct {
	SocketPath         string
	AllowedTrustDomain string
	ListenAddr         string
}

func main() {
	cfg := Config{}
	flag.StringVar(&cfg.SocketPath, "socket-path", "unix:///run/secrets/workload-spiffe-uds/socket", "")
	flag.StringVar(&cfg.AllowedTrustDomain, "allowed-domain-prefix", "cluster-b", "allowed domain prefix")
	flag.StringVar(&cfg.ListenAddr, "listen-addr", "0.0.0.0:8443", "Listen address")
	flag.Parse()
	if err := run(context.Background(), &cfg); err != nil {
		log.Fatal(err)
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
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	printWorkloadSpiffeId(ctx, cfg)
	// Set up a `/` resource handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("Request received")
		_, _ = io.WriteString(w, "success")
	})

	// Create a `workloadapi.X509Source`, it will connect to Workload API using provided socket.
	// If socket path is not defined using `workloadapi.SourceOption`, value from environment variable `SPIFFE_ENDPOINT_SOCKET` is used.
	source, err := workloadapi.NewX509Source(ctx, workloadapi.WithClientOptions(workloadapi.WithAddr(cfg.SocketPath)))
	if err != nil {
		return fmt.Errorf("unable to create X509Source: %w", err)
	}
	defer source.Close()

	// Allowed SPIFFE ID
	allowedTrustDomain := spiffeid.RequireFromString("spiffe://" + cfg.AllowedTrustDomain)
	// Create a `tls.Config` to allow mTLS connections, and verify that presented certificate has SPIFFE ID `spiffe://example.org/client`
	//tlsConfig := tlsconfig.MTLSServerConfig(source, source, tlsconfig.AuthorizeMemberOf(allowedTrustDomain.TrustDomain()))
	tlsConfig := tlsconfig.MTLSServerConfig(source, source, tlsconfig.AuthorizeAny())
	server := &http.Server{
		Addr:              cfg.ListenAddr,
		TLSConfig:         tlsConfig,
		ReadHeaderTimeout: time.Second * 10,
	}
	log.Println("allowed trust domain: " + allowedTrustDomain.String())
	log.Printf("listening on %s\n", cfg.ListenAddr)
	if err := server.ListenAndServeTLS("", ""); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}
	return nil
}
