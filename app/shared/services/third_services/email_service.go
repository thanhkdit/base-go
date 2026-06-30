package third_services

import (
	"go-base-api/global"
	"html/template"
	"log"
	"path/filepath"

	"gopkg.in/gomail.v2"
)

type EmailService struct {
	Host        string
	Port        int
	User        string
	Password    string
	FromEmail   string
	FromName    string
	TemplateDir string
}

func NewEmailService() *EmailService {
	return &EmailService{
		Host:        global.Config.Smtp.Host,
		Port:        global.Config.Smtp.Port,
		User:        global.Config.Smtp.User,
		Password:    global.Config.Smtp.Password,
		FromEmail:   global.Config.Smtp.MailFrom,
		FromName:    global.Config.Smtp.MailUserName,
		TemplateDir: "storage/templates",
	}
}

func (es *EmailService) SendEmail(to []string, subject, templateName string, data interface{}) {
	go func() {
		if err := es.settingAndSendEmail(to, subject, templateName, data); err != nil {
			log.Printf("Failed to send email: %v", err)
		} else {
			log.Println("Email sent successfully")
		}
	}()
}

func (es *EmailService) settingAndSendEmail(to []string, subject, templateName string, data interface{}) error {
	m := gomail.NewMessage()

	// Định dạng người gửi với tên hiển thị
	if es.FromName != "" {
		m.SetHeader("From", m.FormatAddress(es.FromEmail, es.FromName))
	} else {
		m.SetHeader("From", es.FromEmail)
	}

	// Người nhận
	m.SetHeader("To", to...)
	// Tiêu đề mail
	m.SetHeader("Subject", subject)

	body, err := es.renderTemplate(templateName, data)
	if err != nil {
		log.Println("Failed to render template:", err)
		return err
	}

	m.SetBody("text/html", body)
	d := gomail.NewDialer(es.Host, es.Port, es.User, es.Password)
	err = d.DialAndSend(m)
	if err != nil {
		log.Println("Failed to send email:", err)
		return err
	}

	log.Println("Email sent successfully")
	return nil
}

func (es *EmailService) renderTemplate(templateName string, data interface{}) (string, error) {
	// Tạo đường dẫn đầy đủ đến file template
	templatePath := filepath.Join(es.TemplateDir, templateName)

	// Parse template
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return "", err
	}

	// Tạo một buffer để chứa nội dung HTML
	// Sử dụng StringWriter để lưu nội dung email
	var emailBody string
	writer := &StringWriter{content: &emailBody}
	err = tmpl.Execute(writer, data)
	if err != nil {
		return "", err
	}

	return emailBody, nil
}

// StringWriter struct
type StringWriter struct {
	content *string
}

func (sw *StringWriter) Write(p []byte) (n int, err error) {
	*sw.content += string(p)
	return len(p), nil
}
