package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"dns-manager-go/internal/dns"
)

func main() {
	addr := flag.String("addr", ":8080", "http listen address")
	resolvPath := flag.String("resolv", "/etc/resolv.conf", "path to resolv.conf")
	flag.Parse()

	logger := log.New(os.Stdout, "dns-server ", log.LstdFlags|log.Lshortfile)
	manager := dns.NewManager(*resolvPath)
	srv := dns.NewHTTPServer(manager, logger)

	logger.Printf("starting on %s with resolv file %s", *addr, *resolvPath)
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		logger.Fatalf("server failed: %v", err)
	}
}
