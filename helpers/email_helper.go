package helpers

import (
	"fmt"
	"net/smtp"
)

func SendResetPasswordEmail(email string, token string) {
	from := "admin@example.com"
	to := []string{email}
	smtpHost := "localhost"
	smtpPort := "1025"

	message := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: Reset Password\r\n"+
		"\r\n"+
		"Use this token to reset your password: %s\r\n", email, token))

	// Connect to the server, authenticate, set the sender and recipient,
	// and send the email all in one step.
	err := smtp.SendMail(smtpHost+":"+smtpPort, nil, from, to, message)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Email Sent Successfully!")
}
