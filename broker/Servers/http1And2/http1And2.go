package http1And2

import (
	"GMB/controllers"
	"GMB/models"
	"fmt"
	"net/http"
	"time"
)

func StartServer(queues map[string]*models.Queue, logging *bool, port *int, certFile *string, keyFile *string, isLocal *bool) {
	mux := http.NewServeMux()

	controllers.InitializeIn(mux, queues, logging)
	controllers.InitializeOut(mux, queues, logging)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Println("Server started on port:", *port)

	if !*isLocal {
		if err := server.ListenAndServeTLS(*certFile, *keyFile); err != nil {
			fmt.Println("Server error:", err)
		}
	} else {
		if err := server.ListenAndServeTLS("Servers/cert.pem", "Servers/key.pem"); err != nil {
			fmt.Println("Server error:", err)
		}
	}
}
