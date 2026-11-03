package helper

import (
	"bytes"
	"embed"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
)

//go:embed templates/mail.html templates/mail.txt
var mailFS embed.FS

var (
	mailHTML *htmltemplate.Template
	mailText *texttemplate.Template
)

func init() {
	var err error
	mailHTML, err = htmltemplate.ParseFS(mailFS, "templates/mail.html")
	if err != nil {
		panic(err)
	}
	mailText, err = texttemplate.ParseFS(mailFS, "templates/mail.txt")
	if err != nil {
		panic(err)
	}
}

type mailView struct {
	Subject string
	Intro   string
	Link    string
}

// HREF marks a link this server built as safe for the HTML href.
// The token is already query-escaped. A normal href escape would turn # into %23 and drop the fragment.
func (v mailView) HREF() htmltemplate.URL {
	return htmltemplate.URL(v.Link)
}

func RenderMail(subject, intro, link string) (textBody, htmlBody string, err error) {
	view := mailView{
		Subject: strings.TrimSpace(subject),
		Intro:   strings.TrimSpace(intro),
		Link:    strings.TrimSpace(link),
	}
	var text bytes.Buffer
	if err = mailText.Execute(&text, view); err != nil {
		return "", "", err
	}
	var html bytes.Buffer
	if err = mailHTML.Execute(&html, view); err != nil {
		return "", "", err
	}
	return text.String(), html.String(), nil
}

func SendRendered(to, subject, intro, link string) error {
	textBody, htmlBody, err := RenderMail(subject, intro, link)
	if err != nil {
		return err
	}
	return EmailSender(to, subject, textBody, htmlBody)
}
