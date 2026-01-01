package main

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)


func failError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}


func main() {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	failError(err, "Не удалось подключиться к RabbitMQ")

	defer func(conn *amqp.Connection) {
		err := conn.Close()
		if err != nil {

		}
	}(conn)

	ch, err := conn.Channel()
	failError(err, "Не удалось открыть канал")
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

	failError(err, "Не удалось объявить exchange")

	q, err := ch.QueueDeclare(
		"fast_consumer_queue",	// name queue
		false,					// durable
		false,					// delete when unused
		false,					// exclusive
		false,					// no-wait
		nil,					// arguments
	)

	failError(err, "Не удалось объявить очередь")

	err = ch.QueueBind(
		q.Name,				 // name queue
		"",					 // routing key
		"tax_notifications", // exchange
		false,
		nil,
	)

	failError(err, "Не удалось привязать очередь")

	msgs, err := ch.Consume(
		q.Name,	// queue
		"",		// firstConsumer
		false,	// auto-ack
		false,	// exclusive
		false,	// no-local
		false,	// no-wait
		nil,	// arguments
	)

	failError(err, "Не удалось зарегистрировать firstConsumer")

	var forever chan struct{}

	go func() {
		for d := range msgs {
			log.Printf(" [x] Получено: %s", d.Body)
			log.Printf(" [x] Обработка завершена")

			err := d.Ack(false)
			if err != nil {
				return
			}
		}
	}()

	log.Printf(" [*] Ожидание сообщений. Для выхода нажмите CTRL+C")
	<-forever
}