package dto

import (
	"encoding/json"
	"time"
)

type RabbitMqMessage interface {
	GetExchange() string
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
	headers  map[string]string
	body     DateChangeBody
	exchange string
}

func NewDateChangeDto(newDate time.Time, exchange string) DateChangeDto {
	return DateChangeDto{
		headers: map[string]string{},
		body: DateChangeBody{
			NewDate: newDate.Format("2006-01-02"),
		},
		exchange: exchange,
	}
}

func (d DateChangeDto) GetContentType() string {
	return "application/json"
}

func (d DateChangeDto) GetKey() string {
	return ""
}

func (d DateChangeDto) GetExchange() string {
	return d.exchange
}

func (d DateChangeDto) GetBody() []byte {
	b, err := json.Marshal(d.body)

	if err != nil {
		panic(err)
	}

	return b
}

func (d DateChangeDto) GetHeaders() map[string]string {
	return d.headers
}

func (d DateChangeDto) Validate() error {
	return nil
}
