package main

import (
	"GMB/Servers/http1And2"
	"GMB/models"
	"GMB/services"
	"flag"
	"fmt"
	"strconv"
)

func main() {

	port := flag.Int("port", 8080, "Server port")
	queue_count := flag.Int("count", 0, "Queues count")
	logging := flag.Bool("logging", false, "On/Off logging")
	test := flag.Bool("test", false, "Will it be tested?")
	certFile := flag.String("cert", "", "Path to the http certificate file")
	keyFile := flag.String("key", "", "Path to the http key file")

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

	isLocalCertAndKey := false
	if *certFile == "" || !services.IsExistingFile(*certFile) {
		isLocalCertAndKey = true
		fmt.Println("Certificate file can not be empty or unable!")
	}
	if *keyFile == "" || !services.IsExistingFile(*keyFile) {
		isLocalCertAndKey = true
		fmt.Println("Key file can not be empty or unable!")
	}

	http1And2.StartServer(queues, logging, port, certFile, keyFile, &isLocalCertAndKey)
}
