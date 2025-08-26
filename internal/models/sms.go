package models

type SMSMessage struct {
    Telefono string `json:"telefono"`
    Code     string `json:"code"`
    Message  string `json:"message"`
}