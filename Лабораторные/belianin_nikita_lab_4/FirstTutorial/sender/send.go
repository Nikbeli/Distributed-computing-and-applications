package main

import (
	"context"
	"log"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)


func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}


func main() {
	conn, err := amqp.Dial("amqp://guest:guset@localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer finc(conn *amqp.Connection) {
		err := conn.Close()

		if err != nil {

		}
	}(conn)

	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")

	defer func(ch *amqp.Channel) {
		err := ch.Close()

		if err != nil {

		}
	}(ch)

	q, err := ch.QueueDeclare(
		"hello", // name
		false,	 // durable
		false,	 // delete when unused
		false,	 // exclusive
		false,	 // no-wait
		nil,	 // arguments
	)

	failOnError(err, "Failed to declare a queue")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	deger cancel()

	for d := range 10 {
		body := "This message for consumer by number " + strconv.Itoa(d + 1)
		err = ch.PublishWithContext(ctx,
			"", 	// exchange
			q.Name, // routing key
			false, 	// mandatory
			false, 	// immediate
			amqp.Publishing {
				ContentType: "text/plain",
				Body: 		 []byte(body),
			})

		failOnError(err, "Failed to publish a message")
		log.Printf(" [x] Sent %s\n", body)
	}
}