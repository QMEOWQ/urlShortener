package emailsender

import (
	"fmt"
	"net/smtp"

	"github.com/QMEOWQ/urlShortener/config"
	mail "github.com/jordan-wright/email"
)

type EmailSender struct {
	addr    string
	myEMail string
	subject string
	auth    smtp.Auth
}

func NewEmailSender(cfg config.EmailConfig) (*EmailSender, error) {
	emailSender := &EmailSender{
		addr:    fmt.Sprintf("%s:%s", cfg.HostAddress, cfg.HostPort),
		myEMail: cfg.Username,
		subject: cfg.Subject,
		// PLAIN验证方式是一种基于明文的SMTP验证方法。它的工作原理是将用户名和密码以特定格式组合后发送给服务器
		auth: smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.HostAddress),
	}
	if err := emailSender.Send(cfg.TestEmail, "test email"); err != nil {
		return nil, err
	}

	return emailSender, nil
}

func (e *EmailSender) Send(email, emailCode string) error {
	instance := mail.NewEmail()
	instance.From = e.myEMail
	instance.To = []string{email}
	instance.Subject = e.subject
	instance.Text = []byte(fmt.Sprintf("Your verification code is: %s", emailCode))

	return instance.Send(e.addr, e.auth)
}
