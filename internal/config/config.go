package config

import (
	"os"
	"strconv"
)

type Config struct {
	RabbitURL string
	QueueName string
	SMSApiKey string
	SMSApiURL string
	SMSFrom   string
	SMSPort   int
}

func LoadConfig() Config {
	// Obtener SMS_PORT y convertirlo a int
	port := 0
	if s := os.Getenv("SMS_PORT"); s != "" {
		p, err := strconv.Atoi(s)
		if err == nil {
			port = p
		}
	}

	return Config{
		RabbitURL: os.Getenv("RABBIT_URL"),
		QueueName: os.Getenv("RABBIT_QUEUE"),
		SMSApiKey: os.Getenv("SMS_API_KEY"),
		SMSApiURL: os.Getenv("SMS_API_URL"),
		SMSFrom:   os.Getenv("SMS_FROM"),
		SMSPort:   port,
	}
}
