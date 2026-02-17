package utils

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

func SendVerificationEmail(toEmail string, verifLink string) error {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	smtpSender := os.Getenv("SMTP_SENDER_NAME")
	smtpUser := os.Getenv("SMTP_EMAIL")
	smtpPassword := os.Getenv("SMTP_PASSWORD")

	m := gomail.NewMessage()
	m.SetHeader("From", smtpSender)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Verifikasi Akun Anda")

	htmlBody := fmt.Sprintf(`
       <html>
       <body>
          <h1>Selamat Datang!</h1>
          <p>Silakan klik link di bawah ini untuk memverifikasi akun Anda:</p>
          <a href="%s">Verifikasi Email</a>
          <p>Atau copy link ini: %s</p>
       </body>
       </html>
    `, verifLink, verifLink)

	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(smtpHost, smtpPort, smtpUser, smtpPassword)

	if err := d.DialAndSend(m); err != nil {
		return err
	}

	return nil
}
