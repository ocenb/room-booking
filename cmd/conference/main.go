package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"time"
)

type createLinkRequest struct {
	BookingID string `json:"booking_id"`
}

type createLinkResponse struct {
	Link string `json:"link"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func main() {
	port := getEnv("CONFERENCE_PORT", "8090")
	failRate := getEnvFloat("CONFERENCE_FAIL_RATE", 0.2)
	maxLatencyMs := getEnvInt("CONFERENCE_MAX_LATENCY_MS", 100)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /link", func(w http.ResponseWriter, r *http.Request) {
		if maxLatencyMs > 0 {
			delay := time.Duration(rand.IntN(maxLatencyMs)) * time.Millisecond
			time.Sleep(delay)
		}

		// Fail imitation
		if rand.Float64() < failRate {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(errorResponse{Error: "conference service temporarily unavailable"})
			return
		}

		var req createLinkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.BookingID == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(errorResponse{Error: "booking_id is required"})
			return
		}

		link := fmt.Sprintf("https://conference.example.com/%s", req.BookingID)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(createLinkResponse{Link: link})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := ":" + port
	log.Printf("Conference mock service starting on %s (fail_rate=%.2f, max_latency=%dms)",
		addr, failRate, maxLatencyMs)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("failed to start conference mock: %v", err)
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	if v := os.Getenv(key); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			log.Printf("invalid %s value %q, using default %.2f", key, v, defaultVal)
			return defaultVal
		}
		return f
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil {
			log.Printf("invalid %s value %q, using default %d", key, v, defaultVal)
			return defaultVal
		}
		return i
	}
	return defaultVal
}
