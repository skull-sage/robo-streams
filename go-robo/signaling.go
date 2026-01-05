package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

// SignalingServer handles WebRTC signaling
type SignalingServer struct {
	webrtcManager *WebRTCManager
}

// NewSignalingServer creates a new signaling server
func NewSignalingServer(webrtcManager *WebRTCManager) *SignalingServer {
	return &SignalingServer{
		webrtcManager: webrtcManager,
	}
}

// HandleOffer handles WebRTC offer from client
func (s *SignalingServer) HandleOffer(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read offer from request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	log.Printf("Received offer from %s", r.RemoteAddr)

	// Process offer and create answer
	answer, err := s.webrtcManager.HandleOffer(string(body))
	if err != nil {
		log.Printf("Error handling offer: %v", err)
		http.Error(w, "Failed to process offer", http.StatusInternalServerError)
		return
	}

	// Send answer back to client
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(answer))

	log.Println("Answer sent to client")
}

// HandleHealth handles health check requests
func (s *SignalingServer) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	
	response := map[string]string{
		"status": "ok",
		"service": "robo-streams",
	}
	
	json.NewEncoder(w).Encode(response)
}
