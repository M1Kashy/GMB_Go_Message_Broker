package controllers

import (
	"GMB/models"
	"GMB/services"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func InitializeOut(s *http.ServeMux, queues map[string]*models.Queue, logging *bool) {

	s.HandleFunc("GET /out/{queue}", func(w http.ResponseWriter, r *http.Request) {
		queue_name := r.PathValue("queue")

		if !strings.HasPrefix(queue_name, "Some_queue_") && !services.IsValidUUID(queue_name) {
			if *logging {
				fmt.Println("Error: get unable queue -", queue_name)
			}
			http.Error(w, "Invalid queue name", http.StatusBadRequest)
			return
		}

		queue, ok := queues[queue_name]

		if !ok {
			if *logging {
				fmt.Println("Error: queue does not exist - ", queue_name)
			}
			http.Error(w, "Queue does not exist", http.StatusInternalServerError)
			return
		}

		msg, err := queue.Get()

		if err != nil {
			if *logging {
				fmt.Println("Error:", err, queue_name)
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(msg)
	})
}
