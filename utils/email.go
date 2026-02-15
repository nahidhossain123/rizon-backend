package utils

import (
	"fmt"
	"net/smtp"
)

func SendEmail(to, subject, body string) error {
	from := "test96nahid@gmail.com"
	password := "ykvj xeyk ijdy kzbr"

	// SMTP server configuration.
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// Message.
	message := []byte(fmt.Sprintf("Subject: %s\r\n\r\n%s", subject, body))

	// Authentication.
	auth := smtp.PlainAuth("", from, password, smtpHost)

	// Send email.
	return smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, message)
}
