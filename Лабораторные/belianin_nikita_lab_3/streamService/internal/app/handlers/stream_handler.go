package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"streamService/internal/app/models"
	"streamService/internal/app/services"

	"github.com/gorilla/mux"
)

func RegisterStreamRoutes(router *mux.Router, svc services.StreamService) {
	router.HandleFunc("/streams", GetAllStreams(svc)).Methods("GET")
	router.HandleFunc("/streams/{id}", GetStream(svc)).Methods("GET")
	router.HandleFunc("/streams", CreateStream(svc)).Methods("POST")
	router.HandleFunc("/streams/{id}", UpdateStream(svc)).Methods("PUT")
	router.HandleFunc("/streams/{id}", DeleteStream(svc)).Methods("DELETE")
}


func GetAllStreams(svc services.StreamService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		streams, err := svc.GetAllStreams()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(streams)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func GetStream(svc services.StreamService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		log.Printf("Response Body: %s", body)
		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)

		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		stream, err := svc.GetStreamByID(uint(id))
		if err != nil {
			http.Error(w, "Stream not found", http.StatusNotFound)
			return
		}

		err = json.NewEncoder(w).Encode(stream)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func CreateStream(svc services.StreamService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var stream models.Stream
		err := json.NewDecoder(r.Body).Decode(&stream)

		if err != nil {
			http.Error(w, "Failes to decode request body", http.StatusBadRequest)
			return
		}

		err = svc.CreateStream(&stream)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		err = json.NewEncoder(w).Encode(stream)

		if err != nil{
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func UpdateStream(svc services.StreamService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var stream models.Stream
		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)

		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		if err := json.NewDecoder(r.Body).Decode(&stream); err != nil {
			http.Error(w, "Failed to decode request body", http.StatusBadRequest)
			return
		}

		stream.ID = uint(id)
		err = svc.UpdateStream(&stream)

		if err != nil {
			http.Error(w, "Stream not found", http.StatusNotFound)
			return
		}

		err = json.NewEncoder(w).Encode(stream)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func DeleteStream(svc services.StreamService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)

		err = svc.DeleteStream(uint(id))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}