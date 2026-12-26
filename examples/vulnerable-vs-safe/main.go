package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
)

type request struct {
	OperationID string `json:"operation_id"`
}

type state struct {
	ProcessedCount uint64          `json:"processed_count"`
	Operations     map[string]bool `json:"operations"`
}

type server struct {
	mu           sync.Mutex
	safe         bool
	dropFirstACK bool
	droppedACK   bool
	state        state
}

func newServer(safe, dropFirstACK bool) *server {
	return &server{
		safe:         safe,
		dropFirstACK: dropFirstACK,
		state: state{
			Operations: make(map[string]bool),
		},
	}
}

func (s *server) handleEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	defer r.Body.Close()

	var input request
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "expected one JSON object", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(input.OperationID) == "" {
		http.Error(w, "operation_id is required", http.StatusBadRequest)
		return
	}

	s.mu.Lock()

	if !s.safe || !s.state.Operations[input.OperationID] {
		s.state.ProcessedCount++
		s.state.Operations[input.OperationID] = true
	}

	dropACK := s.dropFirstACK && !s.droppedACK
	if dropACK {
		s.droppedACK = true
	}

	s.mu.Unlock()

	if dropACK {
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "connection hijacking unavailable", http.StatusInternalServerError)
			return
		}

		conn, _, err := hijacker.Hijack()
		if err != nil {
			return
		}

		_ = conn.Close()
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "accepted",
	})
}

func (s *server) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.Lock()
	snapshot := state{
		ProcessedCount: s.state.ProcessedCount,
		Operations:     make(map[string]bool, len(s.state.Operations)),
	}
	for id, processed := range s.state.Operations {
		snapshot.Operations[id] = processed
	}
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(snapshot)
}

func main() {
	action := flag.String("action", "server", "server or run")
	mode := flag.String("mode", "vulnerable", "vulnerable or safe")
	addr := flag.String("addr", "127.0.0.1:8081", "listen address")
	dropACK := flag.Bool("drop-first-ack", true, "drop first acknowledgement after processing")
	flag.Parse()

	if *mode != "vulnerable" && *mode != "safe" {
		log.Fatal("mode must be vulnerable or safe")
	}

	if *action == "run" {
		if err := runDemo(*mode == "safe"); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *action != "server" {
		log.Fatal("action must be server or run")
	}

	if !strings.HasPrefix(*addr, "127.0.0.1:") &&
		!strings.HasPrefix(*addr, "localhost:") &&
		!strings.HasPrefix(*addr, "[::1]:") {
		log.Fatal("demo server must listen on loopback")
	}

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}

	s := newServer(*mode == "safe", *dropACK)

	mux := http.NewServeMux()
	mux.HandleFunc("/events", s.handleEvent)
	mux.HandleFunc("/state", s.handleState)

	log.Printf("ERK demo mode=%s address=%s", *mode, listener.Addr())
	log.Printf("POST /events; GET /state")

	if err := http.Serve(listener, mux); err != nil {
		log.Fatal(err)
	}
}
