package parser

import (
	"testing"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

func TestCompositeParserFormats(t *testing.T) {
	cp := NewCompositeParser()

	t.Run("json nested and large integer", func(t *testing.T) {
		line := `{"timestamp":"2026-12-30T10:01:45Z","level":"ERROR","msg":"timeout","http":{"status":504,"method":"POST"},"order_id":9876543210123}`
		entry, ok := cp.Parse(line)
		if !ok {
			t.Fatal("expected parse success")
		}
		if entry.Format != domain.FormatJSON || entry.Level != domain.LevelError || entry.Timestamp == nil {
			t.Fatalf("unexpected entry: %+v", entry)
		}
		if got, _ := entry.FieldString("order_id"); got != "9876543210123" {
			t.Fatalf("order_id = %q, want exact integer", got)
		}
		if got, _ := entry.FieldString("http.status"); got != "504" {
			t.Fatalf("http.status = %q, want 504", got)
		}
	})

	t.Run("logfmt with quotes and escapes", func(t *testing.T) {
		line := `time=2026-12-30T10:00:02Z level=warn msg="slow \"db\" query" service=billing latency_ms=850`
		entry, ok := cp.Parse(line)
		if !ok {
			t.Fatal("expected parse success")
		}
		if entry.Format != domain.FormatLogfmt || entry.Level != domain.LevelWarn {
			t.Fatalf("unexpected format/level: %s / %s", entry.Format, entry.Level)
		}
		if entry.Message != `slow "db" query` {
			t.Fatalf("message = %q", entry.Message)
		}
		if got, _ := entry.FieldString("latency_ms"); got != "850" {
			t.Fatalf("latency_ms = %q", got)
		}
	})

	t.Run("clf combined status to level mapping", func(t *testing.T) {
		line500 := `192.168.1.10 - alice [30/Dec/2026:10:01:55 +0000] "POST /api/v1/checkout HTTP/1.1" 500 64 "https://app.example.com/" "Mozilla/5.0"`
		entry, ok := cp.Parse(line500)
		if !ok || entry.Format != domain.FormatCLF || entry.Level != domain.LevelError {
			t.Fatalf("500 CLF entry = %+v ok=%v", entry, ok)
		}
		if got, _ := entry.FieldString("method"); got != "POST" {
			t.Fatalf("method = %q", got)
		}

		line404 := `192.168.1.12 - - [30/Dec/2026:10:01:05 +0000] "GET /missing HTTP/1.1" 404 12 "-" "curl/8"`
		entry404, _ := cp.Parse(line404)
		if entry404.Level != domain.LevelWarn {
			t.Fatalf("404 level = %s, want WARN", entry404.Level)
		}

		line200 := `10.0.0.1 - - [30/Dec/2026:10:00:00 +0000] "GET /healthz HTTP/1.1" 200 10`
		entry200, _ := cp.Parse(line200)
		if entry200.Level != domain.LevelInfo {
			t.Fatalf("200 level = %s, want INFO", entry200.Level)
		}
	})

	t.Run("syslog rfc5424 and rfc3164", func(t *testing.T) {
		line5424 := `<131>1 2026-12-30T10:01:20Z db-01 postgres 4512 ID99 - deadlock detected table=orders`
		e1, ok := cp.Parse(line5424)
		if !ok || e1.Format != domain.FormatSyslog || e1.Level != domain.LevelError {
			t.Fatalf("RFC5424 entry = %+v ok=%v", e1, ok)
		}
		if got, _ := e1.FieldString("table"); got != "orders" {
			t.Fatalf("inline table = %q", got)
		}

		line3164 := `Dec 30 10:02:50 host-01 sshd[8821]: Failed password for invalid user admin`
		e2, ok := cp.Parse(line3164)
		if !ok || e2.Format != domain.FormatSyslog {
			t.Fatalf("RFC3164 entry = %+v ok=%v", e2, ok)
		}
		if got, _ := e2.FieldString("app"); got != "sshd" {
			t.Fatalf("app = %q", got)
		}
	})

	t.Run("plain with timestamp level and inline kv", func(t *testing.T) {
		line := `2026-12-30 10:01:50 [ERROR] Upstream timeout service=billing latency_ms=5000`
		entry, ok := cp.Parse(line)
		if !ok || entry.Format != domain.FormatPlain || entry.Level != domain.LevelError || entry.Timestamp == nil {
			t.Fatalf("plain entry = %+v ok=%v", entry, ok)
		}
		if got, _ := entry.FieldString("service"); got != "billing" {
			t.Fatalf("service = %q", got)
		}
	})

	t.Run("unix timestamp parsing", func(t *testing.T) {
		if ts, ok := ParseTimestamp("1735641600"); !ok || ts == nil {
			t.Fatal("expected epoch seconds to parse")
		}
		if ts, ok := ParseTimestamp("1735641600123"); !ok || ts == nil {
			t.Fatal("expected epoch millis to parse")
		}
	})
}
