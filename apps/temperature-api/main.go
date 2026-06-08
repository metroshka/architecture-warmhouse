package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

type TemperatureResponse struct {
	Value       float64 `json:"value"`
	Unit        string  `json:"unit"`
	Timestamp   string  `json:"timestamp"`
	Location    string  `json:"location"`
	Status      string  `json:"status"`
	SensorID    string  `json:"sensor_id"`
	SensorType  string  `json:"sensor_type"`
	Description string  `json:"description"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/temperature", temperatureByLocationHandler)
	mux.HandleFunc("/temperature/", temperatureBySensorIDHandler)

	port := getEnv("PORT", "8081")

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	log.Printf("temperature-api started on port %s", port)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("failed to start temperature-api: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func temperatureByLocationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	location := strings.TrimSpace(r.URL.Query().Get("location"))
	sensorID := strings.TrimSpace(r.URL.Query().Get("sensorId"))

	location, sensorID = normalizeLocationAndSensorID(location, sensorID)

	writeJSON(w, http.StatusOK, buildTemperatureResponse(location, sensorID))
}

func temperatureBySensorIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	sensorID := strings.TrimPrefix(r.URL.Path, "/temperature/")
	sensorID = strings.TrimSpace(sensorID)

	location, sensorID := normalizeLocationAndSensorID("", sensorID)

	writeJSON(w, http.StatusOK, buildTemperatureResponse(location, sensorID))
}

func normalizeLocationAndSensorID(location string, sensorID string) (string, string) {
	// If no location is provided, use a default based on sensor ID.
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	// If no sensor ID is provided, generate one based on location.
	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}

	return location, sensorID
}

func buildTemperatureResponse(location string, sensorID string) TemperatureResponse {
	value := 18 + rand.Float64()*12

	return TemperatureResponse{
		Value:       round(value, 1),
		Unit:        "C",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Location:    location,
		Status:      "ok",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: fmt.Sprintf("Temperature sensor in %s", location),
	}
}

func round(value float64, precision int) float64 {
	multiplier := 1.0

	for i := 0; i < precision; i++ {
		multiplier *= 10
	}

	return float64(int(value*multiplier+0.5)) / multiplier
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}