package controllers

import (
	"GMB/models"
	"GMB/services"
	"encoding/json"
	"fmt"
	"net/http"
)

func InitializeIn(s *http.ServeMux, queues map[string]*models.Queue, logging *bool) {

	s.HandleFunc("POST /in/publish", func(w http.ResponseWriter, r *http.Request) {

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		defer r.Body.Close()

		var msg models.Message

		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			fmt.Println("Error with decoding message:", err)
			http.Error(w, "Invalid message", http.StatusBadRequest)
			return
		}

		id, err := services.GenerateUUID()
		if err != nil {
			if *logging {
				fmt.Println("Error with generate uuid:", err)
			}
			http.Error(w, err.Error(), 500)
			return
		}
		msg.Id = id

		queue, ok := queues[msg.Queue_id]
		if !ok {
			if *logging {
				fmt.Println("Queue not found")
			}
			http.Error(w, "Queue not found", http.StatusNotFound)
			return
		}
		queue.Add(msg)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"id": msg.Id})
	})
}
