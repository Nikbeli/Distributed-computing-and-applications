package handlers

import (
	"encoding/json"
	"log"
	"messageService/internal/app/models"
	"messageService/internal/app/services"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)


func RegisterMessageRoutes(router *mux.Router, svc services.MessageService, streamSvc services.StreamClient) {
	router.HandleFunc("/messages", GetAllMessages(svc, streamSvc)).Methods("GET")
	router.HandleFunc("/messages/{id}", GetMessage(svc, streamSvc)).Methods("GET")
	router.HandleFunc("/messages/all/{streamId}", GetMessagesByStreamID(svc, streamSvc)).Methods("GET")
	router.HandleFunc("/messages", CreateMessage(svc)).Methods("POST")
	router.HandleFunc("/messages/{id}", UpdateMessage(svc)).Methods("PUT")
	router.HandleFunc("/messages/{id}", DeleteMessage(svc)).Methods("DELETE")
}


func GetAllMessages(svc services.MessageService, streamSvc services.StreamClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		messages, err := svc.GetAllMessages()

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var response []models.MessageResponse
		for _, message := range messages {
			stream, err := streamSvc.GetStreamTitleByID(message.StreamID)
			log.Printf("Result: %s", stream)

			if err != nil {
				http.Error(w, "Stream not found", http.StatusNotFound)
				return
			}

			response = append(response, models.MessageResponse {
				ID: 		 message.ID,
				Content: 	 message.Content,
				StreamTitle: stream,
				CreatedAt: 	 message.CreatedAt,
			})
		}

		err = json.NewEncoder(w).Encode(response)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func GetMessagesByStreamID(svc services.MessageService, streamSvc services.StreamClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["streamId"]
		id, err := strconv.Atoi(idStr)

		if err != nil {
			http.Error(w, "Invalid StreamID", http.StatusBadRequest)
			return
		}

		messages, err := svc.GetMessagesByStreamID(uint(id))
		
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var response []models.MessageResponse
		for _, message := range messages {
			stream, err := streamSvc.GetStreamTitleByID(message.StreamID)

			if err != nil {
				http.Error(w, "Stream not found", http.StatusNotFound)
				return
			}

			response = append(response, models.MessageResponse {
				ID:			 message.ID,
				Content:	 message.Content,
				StreamTitle: stream,
				CreatedAt:	 message.CreatedAt,
			})
		}

		err = json.NewEncoder(w).Encode(response)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func GetMessage(svc services.MessageService, streamSvc services.StreamClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)

		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		message, err := svc.GetMessageByID(uint(id))

		if err != nil {
			http.Error(w, "Message not found", http.StatusNotFound)
			return
		}

		var response models.MessageResponse
		stream, err := streamSvc.GetStreamTitleByID(message.StreamID)

		if err != nil {
			http.Error(w, "Stream not found", http.StatusNotFound)
			return
		}

		response = models.MessageResponse {
			ID: message.ID,
			Content: message.Content,
			StreamTitle: stream,
			CreatedAt: message.CreatedAt,
		}

		err = json.NewEncoder(w).Encode(response)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func CreateMessage(svc services.MessageService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var message models.Message
		err := json.NewDecoder(r.Body).Decode(&message)

		if err != nil {
			http.Error(w, "Failed to decode request body", http.StatusBadRequest)
			return
		}

		err = svc.CreateMessage(&message)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		err = json.NewEncoder(w).Encode(message)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func UpdateMessage(svc services.MessageService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var message models.Message
		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)

		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			http.Error(w, "Failed to decode request body" , http.StatusBadRequest)
			return
		}

		message.ID = uint(id)
		err = svc.UpdateMessage(&message)

		if err != nil {
			http.Error(w, "Message not found", http.StatusNotFound)
			return
		}

		err = json.NewEncoder(w).Encode(message)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}


func DeleteMessage(svc services.MessageService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)

		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		err = svc.DeleteMessage(uint(id))

		if err != nil {
			http.Error(w, "Message not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}