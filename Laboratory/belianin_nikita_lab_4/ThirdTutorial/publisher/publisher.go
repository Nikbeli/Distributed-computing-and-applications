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
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	failOnError(err, "Не удалось подключиться к RabbitMQ")

	defer func(conn *amqp.Connection) {
		err := conn.Close()
		if err != nil {

		}
	}(conn)

	ch, err := conn.Channel()
	failOnError(err, "Не удалось открыть канал")

	defer func(ch *amqp.Channel) {
		err := ch.Close()
		if err != nil {

		}
	}(ch)

	err = ch.ExchangeDeclare(
		"tax_notifications",	// name
		"fanout",				// type
		true,					// durable
		false,					// auto-deleted
		false,					// internal
		false,					// no-wait
		nil,					// arguments
	)

	failOnError(err, "Не удалось объявить exchange")

	i := 1

	for {
		ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
		defer cancel()

		body := "Уведомление о штрафе за нарушение ПДД №" + strconv.Itoa(i)
		err := ch.PublishWithContext(ctx,
			"tax_notifications",	// exchange
			"",						// routing key
			false,					// mandatory
			false,					// immediate
			amqp.Publishing{
				ContentType:	"text/plain",
				Body:			[]byte(body),
			})

		failOnError(err, "Не удалось отправить сообщение")

		log.Printf(" [x] Отправлено: %s", body)
		
		// Генерация сообщений раз в секунду
		time.Sleep(1 * time.Second)
		i++;
	}
}