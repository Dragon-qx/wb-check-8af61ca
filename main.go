package main

import (
	"encoding/json"
	"flag"
	"log"
	"net"
	"net/http"
	"time"
)

const releaseMarker = "probe-accepted-8af61ca"

func ready(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ready": true, "marker": releaseMarker})
}

func main() {
	address := flag.String("listen", "127.0.0.1:0", "IPv4 loopback address and port")
	flag.Parse()
	host, _, err := net.SplitHostPort(*address)
	if err != nil || host != "127.0.0.1" {
		log.Fatal("expected IPv4 loopback listen address")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/readyz", ready)
	server := &http.Server{Addr: *address, Handler: mux, ReadHeaderTimeout: 2 * time.Second, IdleTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
