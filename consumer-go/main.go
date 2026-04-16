package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	amqp "github.com/rabbitmq/amqp091-go"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type Message struct {
	From      string `json:"from"`
	Queue     string `json:"queue"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

func main() {
	consumerID := env("CONSUMER_ID",  "consumer-go")
	queueName  := env("QUEUE_NAME",   "queue.go")
	host       := env("RABBITMQ_HOST","rabbitmq")
	user       := env("RABBITMQ_USER","admin")
	pass       := env("RABBITMQ_PASS","admin123")

	url := fmt.Sprintf("amqp://%s:%s@%s:5672/", user, pass, host)

	conn, err := amqp.Dial(url)
	if err != nil {
		panic(fmt.Sprintf("Error conectando: %v", err))
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		panic(fmt.Sprintf("Error abriendo canal: %v", err))
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		panic(fmt.Sprintf("Error declarando cola: %v", err))
	}

	err = ch.Qos(1, 0, false)
	if err != nil {
		panic(fmt.Sprintf("Error configurando QoS: %v", err))
	}

	msgs, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		panic(fmt.Sprintf("Error registrando consumidor: %v", err))
	}

	fmt.Printf("[%s] Escuchando cola: %s  — esperando mensajes...\n\n", consumerID, queueName)

	// Capturar señal para cierre limpio
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for d := range msgs {
			var data Message
			if err := json.Unmarshal(d.Body, &data); err != nil {
				fmt.Printf("[ERROR] No se pudo parsear el mensaje: %v\n\n", err)
			} else {
				fmt.Println("┌─────────────────────────────────────────")
				fmt.Printf("│  CONSUMIDOR : %s\n", consumerID)
				fmt.Printf("│  COLA       : %s\n", queueName)
				fmt.Printf("│  DE         : %s\n", data.From)
				fmt.Printf("│  MENSAJE    : %s\n", data.Message)
				fmt.Printf("│  TIMESTAMP  : %s\n", data.Timestamp)
				fmt.Println("└─────────────────────────────────────────\n")
			}
			d.Ack(false)
		}
	}()

	<-stop
	fmt.Println("Consumidor detenido.")
}
