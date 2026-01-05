package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

const (
	ServerPort = ":8222"
)

func main() {
	log.Println("Starting Robo Streams Server...")

	// Create WebRTC manager
	webrtcManager := NewWebRTCManager()
	log.Println("WebRTC manager initialized")

	// Create signaling server
	signalingServer := NewSignalingServer(webrtcManager)

	// Set up HTTP routes
	http.HandleFunc("/offer", signalingServer.HandleOffer)
	http.HandleFunc("/health", signalingServer.HandleHealth)

	// Handle root path
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("Robo Streams Server - WebRTC Desktop Control\n"))
		w.Write([]byte("POST /offer - WebRTC signaling endpoint\n"))
		w.Write([]byte("GET /health - Health check\n"))
	})

	// Start HTTP server in a goroutine
	go func() {
		log.Printf("Server listening on http://localhost%s", ServerPort)
		if err := http.ListenAndServe(ServerPort, nil); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")
}
