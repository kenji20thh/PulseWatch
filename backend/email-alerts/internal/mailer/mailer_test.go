package mailer

import (
	"strings"
	"testing"
	"time"
)

func TestMessageBlocksHeaderInjection(t *testing.T) {
	m := string(message("a@example.com", "b@example.com", "x\r\nBcc: evil@example.com", "one\ntwo", time.Now()))
	if strings.Contains(m, "\r\nBcc:") {
		t.Fatal("subject injected a header")
	}
	if !strings.Contains(m, "one\r\ntwo") {
		t.Fatal("body line breaks not normalised")
	}
}
