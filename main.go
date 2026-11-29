package main

import (
	"GMB/controllers"
	"GMB/models"
	"GMB/services"
	"flag"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

func main() {

	port := flag.Int("port", 8080, "Server port")
	queue_count := flag.Int("count", 0, "Queues count")
	logging := flag.Bool("logging", false, "On/Off logging")
	test := flag.Bool("test", false, "Is it will be tested?")

	flag.Parse()

	if *port < 1 {
		fmt.Println("Port can not be less than 1")
		return
	}

	if *queue_count < 1 && !*test {
		fmt.Println("Queue count can not be less than 1")
		return
	}

	if *logging {
		fmt.Println("Get port -", *port)
		fmt.Println("Get queue count -", *queue_count)
	}

	queues := make(map[string]*models.Queue)

	if *test {
		for i := range 10_000 {
			id := "Some_queue_" + strconv.Itoa(i)
			queues[id] = &models.Queue{
				Id: id,
			}
		}
	} else {
		for range *queue_count {
			id, err := services.GenerateUUID()
			if err != nil {
				fmt.Println("Error with generation:", err)
				return
			}
			queues[id] = &models.Queue{
				Id: id,
			}
			if *logging {
				fmt.Println("Generated:", id)
			}
		}
	}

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
	if err := server.ListenAndServe(); err != nil {
		fmt.Println("Server error:", err)
	}
}
