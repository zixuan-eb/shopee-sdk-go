package client

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"
)

type LoggingTransport struct {
	Base   http.RoundTripper
	Logger *log.Logger
}

func splitLines(s string, maxLen int) string {
	var b strings.Builder
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		for len(line) > maxLen {
			b.WriteString(line[:maxLen])
			b.WriteString("\n")
			line = line[maxLen:]
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func (t *LoggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var b strings.Builder

	b.WriteString(strings.Repeat("=", 120) + "\n")
	b.WriteString("------------------ SHOPEE HTTP REQUEST BEGIN ------------------\n")
	b.WriteString(fmt.Sprintf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05")))

	reqDump, _ := httputil.DumpRequestOut(req, true)
	b.WriteString(splitLines(string(reqDump), 120))
	b.WriteString("\n------------------ SHOPEE HTTP REQUEST END --------------------\n")

	resp, err := t.Base.RoundTrip(req)
	if err != nil {
		b.WriteString(fmt.Sprintf("HTTP ERROR: %v\n", err))
		b.WriteString(strings.Repeat("=", 120) + "\n")
		t.logOutput(b.String())
		return nil, err
	}

	b.WriteString("------------------ SHOPEE HTTP RESPONSE BEGIN -----------------\n")
	b.WriteString(fmt.Sprintf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05")))

	respDump, _ := httputil.DumpResponse(resp, true)
	b.WriteString(splitLines(string(respDump), 120))
	b.WriteString("\n------------------ SHOPEE HTTP RESPONSE END -------------------\n")
	b.WriteString(strings.Repeat("=", 120) + "\n")

	t.logOutput(b.String())
	return resp, nil
}

func (t *LoggingTransport) logOutput(s string) {
	if t.Logger == nil {
		log.Print(s)
		return
	}
	t.Logger.Print(s)
}
