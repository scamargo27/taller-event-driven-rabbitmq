package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	producerID  := env("PRODUCER_ID",  "producer-go")
	targetQueue := env("TARGET_QUEUE", "queue.D")
	host        := env("RABBITMQ_HOST","rabbitmq")
	user        := env("RABBITMQ_USER","admin")
	pass        := env("RABBITMQ_PASS","admin123")

	if len(os.Args) < 2 {
		fmt.Println("Uso: ./producer <mensaje> [cantidad]")
		os.Exit(1)
	}

	text  := os.Args[1]
	count := 1
	if len(os.Args) > 2 {
		if n, err := strconv.Atoi(os.Args[2]); err == nil {
			count = n
		}
	}

	url  := fmt.Sprintf("amqp://%s:%s@%s:5672/", user, pass, host)
	conn, err := amqp.Dial(url)
	if err != nil { panic(err) }
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil { panic(err) }
	defer ch.Close()

	ch.QueueDeclare(targetQueue, true, false, false, false, nil)

	type Msg struct {
		From      string `json:"from"`
		Queue     string `json:"queue"`
		Message   string `json:"message"`
		Timestamp string `json:"timestamp"`
	}

	for i := 0; i < count; i++ {
		msg := text
		if count > 1 {
			msg = fmt.Sprintf("%s [%d/%d]", text, i+1, count)
		}
		body, _ := json.Marshal(Msg{
			From:      producerID,
			Queue:     targetQueue,
			Message:   msg,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
		ch.Publish("", targetQueue, false, false, amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		})
		fmt.Printf("  ✓ [%s] → %s: %s\n", producerID, targetQueue, msg)
	}
}