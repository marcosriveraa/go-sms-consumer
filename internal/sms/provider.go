package sms

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "time"

    "github.com/marcosriveraa/go-sms-consumer/internal/models"
)

type SMSProvider struct {
    APIKey string
    APIURL string
    From   string
}

func NewSMSProvider(apiKey, apiURL, from string) *SMSProvider {
    return &SMSProvider{
        APIKey: apiKey,
        APIURL: apiURL,
        From:   from,
    }
}

func (p *SMSProvider) SendSMS(msg models.SMSMessage) error {
    // Construir el payload que espera la API del proveedor
    payload := map[string]string{
        "from": p.From,
        "to":   msg.Telefono,
        "text": msg.Message, // el proveedor espera "text"
    }

    // Convertir a JSON
    data, err := json.Marshal(payload)
    if err != nil {
        return fmt.Errorf("error al serializar payload: %w", err)
    }

    log.Printf("Payload enviado: %s", string(data)) // ver lo que se envía

    // Crear cliente HTTP
    client := &http.Client{Timeout: 10 * time.Second}
    req, err := http.NewRequest("POST", p.APIURL, bytes.NewBuffer(data))
    if err != nil {
        return fmt.Errorf("error creando request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.APIKey))

    // Enviar request
    resp, err := client.Do(req)
    if err != nil {
        return fmt.Errorf("error enviando request: %w", err)
    }
    defer resp.Body.Close()

    // Leer body de la respuesta para depuración
    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("error leyendo respuesta: %w", err)
    }

    log.Printf("Respuesta API (status %d): %s", resp.StatusCode, string(respBody))

    if resp.StatusCode >= 300 {
        return fmt.Errorf("failed to send SMS, status code: %d", resp.StatusCode)
    }

    log.Printf("SMS sent to %s", msg.Telefono)
    return nil
}
