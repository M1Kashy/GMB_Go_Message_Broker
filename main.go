package main

import (
	"GMB/models"
	"flag"
	"fmt"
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
		fmt.Println("Queue count can not be less than 0")
		return
	}

	if *logging {
		fmt.Println("Get port -", *port)
		fmt.Println("Get queue count -", *queue_count)
	}

	if *test {
		*queue_count = 10_000
	}
	queues := make(map[string]*models.Queue)
}
