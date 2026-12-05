package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type HealthResponse struct {
	Status    string  `json:"status"`
	UptimeSec float64 `json:"uptime_sec"`
}

type StressResponse struct {
	AllocatedChunks int `json:"allocated_chunks"`
	ApproxMB        int `json:"approx_mb"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type ServiceState struct {
	mu           sync.Mutex
	startTime    time.Time
	requestCount int
	leakChunks   [][]byte
}

func (s *ServiceState) recordRequest() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requestCount++
	return s.requestCount
}

func (s *ServiceState) snapshot() (count int, uptimeSec float64, leakedMB int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requestCount, time.Since(s.startTime).Seconds(), len(s.leakChunks) * 50
}

func (s *ServiceState) allocateChunks(requested int) (totalChunks int, approxMB int) {
	if requested < 1 {
		requested = 1
	}
	if requested > 20 {
		requested = 20
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for i := 0; i < requested; i++ {
		// Each slice holds 50 MB of bytes
		chunk := make([]byte, 50*1024*1024)
		// Touch the first byte of each page so the OS actually maps memory
		for p := 0; p < len(chunk); p += 4096 {
			chunk[p] = 1
		}
		s.leakChunks = append(s.leakChunks, chunk)
	}
	totalChunks = len(s.leakChunks)
	return totalChunks, totalChunks * 50
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func main() {
	state := &ServiceState{
		startTime: time.Now(),
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		state.recordRequest()
		_, uptime, _ := state.snapshot()
		writeJSON(w, http.StatusOK, HealthResponse{
			Status:    "ok",
			UptimeSec: float64(int(uptime*10)) / 10.0,
		})
	})

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		state.recordRequest()
		count, uptime, leakedMB := state.snapshot()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w,
			"# HELP pulse_requests_total Total HTTP requests\n"+
				"# TYPE pulse_requests_total counter\n"+
				"pulse_requests_total %d\n"+
				"# HELP pulse_uptime_seconds Service uptime in seconds\n"+
				"# TYPE pulse_uptime_seconds gauge\n"+
				"pulse_uptime_seconds %.2f\n"+
				"# HELP pulse_leaked_mb Allocated test buffer in MB\n"+
				"# TYPE pulse_leaked_mb gauge\n"+
				"pulse_leaked_mb %d\n",
			count, uptime, leakedMB,
		)
	})

	mux.HandleFunc("/stress/memory", func(w http.ResponseWriter, r *http.Request) {
		state.recordRequest()
		chunksParam := r.URL.Query().Get("chunks")
		chunks, err := strconv.Atoi(chunksParam)
		if err != nil || chunksParam == "" {
			chunks = 2
		}
		totalChunks, approxMB := state.allocateChunks(chunks)
		writeJSON(w, http.StatusOK, StressResponse{
			AllocatedChunks: totalChunks,
			ApproxMB:        approxMB,
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		state.recordRequest()
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not found"})
	})

	server := &http.Server{
		Addr:              "0.0.0.0:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("pulse-api listening on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

