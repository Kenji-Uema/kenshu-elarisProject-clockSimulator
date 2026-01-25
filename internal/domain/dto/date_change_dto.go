package dto

import (
	"encoding/json"
	"log/slog"
	"time"
)

type RabbitMqMessage interface {
	GetKey() string
	GetContentType() string
	GetBody() []byte
	GetHeaders() map[string]string
	Validate() error
}

type DateChangeBody struct {
	NewDate string `json:"new_date"`
}

type DateChangeDto struct {
	headers map[string]string
	body    DateChangeBody
}

func NewDateChangeDto(newDate time.Time) DateChangeDto {
	return DateChangeDto{
		headers: map[string]string{},
		body: DateChangeBody{
			NewDate: newDate.Format("2006-01-02"),
		},
	}
}

func (d DateChangeDto) GetContentType() string {
	return "application/json"
}

func (d DateChangeDto) GetKey() string {
	return ""
}

func (d DateChangeDto) GetBody() []byte {
	b, err := json.Marshal(d.body)

	if err != nil {
		slog.Error("marshal date change body", "error", err)
		return nil
	}

	return b
}

func (d DateChangeDto) GetHeaders() map[string]string {
	return d.headers
}

func (d DateChangeDto) Validate() error {
	return nil
}
