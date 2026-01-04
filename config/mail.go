package config

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"path/filepath"
)

// Removed MailSettings struct as we use AppConfig now

func SendMail[T any](to string, subject string, templateName string, data T) error {
	// Parse the template
	// Assuming running from the root of the project
	templatePath := filepath.Join("views", "mail", templateName)
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// Render the template with data
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	// Prepare email message
	headers := make(map[string]string)
	headers["From"] = AppConfig.MailFrom
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=\"UTF-8\""

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body.String()

	// Send email
	auth := (smtp.Auth)(nil) // No auth for MailHog
	// If you had auth, it would be: smtp.PlainAuth("", user, password, host)

	addr := fmt.Sprintf("%s:%s", AppConfig.MailSmtpHost, AppConfig.MailSmtpPort)
	if err := smtp.SendMail(addr, auth, AppConfig.MailFrom, []string{to}, []byte(message)); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
