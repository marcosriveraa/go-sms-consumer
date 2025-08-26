package rabbitmq

import (
    "encoding/json"
    "log"

    "github.com/streadway/amqp"
    "github.com/marcosriveraa/go-sms-consumer/internal/models"
    "github.com/marcosriveraa/go-sms-consumer/internal/sms"
)

func StartConsumer(rabbitURL, queueName string, provider *sms.SMSProvider) error {
    conn, err := amqp.Dial(rabbitURL)
    if err != nil {
        return err
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        return err
    }
    defer ch.Close()

    msgs, err := ch.Consume(
        queueName,
        "",
        true,  
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }

    forever := make(chan bool)

    go func() {
        for d := range msgs {
            var msg models.SMSMessage
            if err := json.Unmarshal(d.Body, &msg); err != nil {
                log.Printf("Error parseando mensaje: %s", err)
                continue
            }

            if err := provider.SendSMS(msg); err != nil {
                log.Printf("Error enviando SMS: %s", err)
            }
        }
    }()

    log.Printf("Consumidor de SMS esperando mensajes...")
    <-forever
    return nil
}
