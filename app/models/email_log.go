package models

type EmailLog struct {
	ID           int64
	Recipient    string
	Subject      string
	Body         string
	Status       string
	ErrorMessage string
}

func (e *EmailLog) TableName() string { return "email_logs" }
