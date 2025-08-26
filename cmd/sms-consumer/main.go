package main

import (
    "log"
    "os"

    "github.com/marcosriveraa/go-sms-consumer/internal/config"
    "github.com/marcosriveraa/go-sms-consumer/internal/rabbitmq"
    "github.com/marcosriveraa/go-sms-consumer/internal/sms"
)

func main() {
    // Logs en tiempo real
    log.SetFlags(log.LstdFlags | log.Lshortfile)
    log.SetOutput(os.Stdout)

    cfg := config.LoadConfig()
    provider := sms.NewSMSProvider(cfg.SMSApiKey, cfg.SMSApiURL, cfg.SMSFrom)

    if err := rabbitmq.StartConsumer(cfg.RabbitURL, cfg.QueueName, provider); err != nil {
        log.Fatalf("Error iniciando consumidor de SMS: %s", err)
    }
}
