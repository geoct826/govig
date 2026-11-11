package helper

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderMailLinkKeepsFragment(t *testing.T) {
	const link = "https://govig.example/account/verify#token=abc.def"
	text, html, err := RenderMail("Confirm your email", "Use this link.", link)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, link) || !strings.Contains(text, "Use this link.") {
		t.Fatalf("text: %s", text)
	}
	if !strings.Contains(html, `href="`+link+`"`) {
		t.Fatalf("href escaped the fragment: %s", html)
	}
	if !strings.Contains(html, "Govig") {
		t.Fatalf("html: %s", html)
	}
}

func TestRenderMailEscapesIntro(t *testing.T) {
	_, html, err := RenderMail("Hello", `a <script>alert("x")</script>`, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, "<script>") || strings.Contains(html, "href=") {
		t.Fatalf("html: %s", html)
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatalf("intro not escaped: %s", html)
	}
}

func TestSmtp2goPayloadIncludesHTML(t *testing.T) {
	raw, err := json.Marshal(smtp2goSendBody{
		Sender:   "no-reply@gctstudio.com",
		To:       []string{"ada@example.com"},
		Subject:  "Hello",
		TextBody: "plain",
		HTMLBody: "<p>rich</p>",
	})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["html_body"] != "<p>rich</p>" || got["text_body"] != "plain" {
		t.Fatalf("payload: %s", raw)
	}
}
