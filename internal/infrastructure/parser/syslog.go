package parser

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

var (
	syslog5424Regex = regexp.MustCompile(`^<(\d{1,3})>(\d+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(-|\[.*?\])(?: (.*))?$`)
	syslog3164Regex = regexp.MustCompile(`^(?:<(\d{1,3})>)?([A-Z][a-z]{2}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2})\s+(\S+)\s+([^\s:\[]+)(?:\[(\d+)\])?:\s*(.*)$`)
)

// SyslogParser parses RFC 5424 and RFC 3164 syslog lines.
type SyslogParser struct{}

// NewSyslogParser creates a SyslogParser.
func NewSyslogParser() *SyslogParser {
	return &SyslogParser{}
}

// Name returns FormatSyslog.
func (p *SyslogParser) Name() domain.Format {
	return domain.FormatSyslog
}

// Parse parses an RFC 5424 or RFC 3164 syslog message.
func (p *SyslogParser) Parse(line string) (*domain.LogEntry, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return nil, false
	}

	if m := syslog5424Regex.FindStringSubmatch(trimmed); m != nil {
		return parseSyslog5424(line, m), true
	}
	if m := syslog3164Regex.FindStringSubmatch(trimmed); m != nil {
		return parseSyslog3164(line, m), true
	}
	return nil, false
}

func parseSyslog5424(raw string, m []string) *domain.LogEntry {
	pri, _ := strconv.Atoi(m[1])
	facility := pri / 8
	severity := pri % 8
	rawTS := m[3]
	hostname := m[4]
	app := m[5]
	procID := m[6]
	msgID := m[7]
	structured := m[8]
	msg := strings.TrimSpace(m[9])

	fields := map[string]any{
		"hostname": hostname,
		"app":      app,
		"facility": facility,
		"severity": severity,
		"version":  m[2],
	}
	if procID != "-" {
		fields["pid"] = procID
	}
	if msgID != "-" {
		fields["msgid"] = msgID
	}
	if structured != "-" {
		fields["structured_data"] = structured
	}

	for k, v := range extractInlineKV(msg) {
		if _, exists := fields[k]; !exists {
			fields[k] = v
		}
	}

	level := syslogSeverityToLevel(severity)
	if level == domain.LevelUnknown {
		level = detectInlineLevel(msg)
	}

	entry := &domain.LogEntry{
		Format:  domain.FormatSyslog,
		RawTime: rawTS,
		Level:   level,
		Message: msg,
		Fields:  fields,
		Raw:     raw,
	}
	if rawTS != "-" {
		if ts, ok := ParseTimestamp(rawTS); ok {
			entry.Timestamp = ts
		}
	}
	return entry
}

func parseSyslog3164(raw string, m []string) *domain.LogEntry {
	priStr := m[1]
	rawTS := m[2]
	hostname := m[3]
	app := m[4]
	pid := m[5]
	msg := strings.TrimSpace(m[6])

	fields := map[string]any{
		"hostname": hostname,
		"app":      app,
	}
	if pid != "" {
		fields["pid"] = pid
	}

	level := domain.LevelUnknown
	if priStr != "" {
		pri, _ := strconv.Atoi(priStr)
		fields["facility"] = pri / 8
		fields["severity"] = pri % 8
		level = syslogSeverityToLevel(pri % 8)
	} else if detected := detectInlineLevel(msg); detected != domain.LevelUnknown {
		level = detected
	}

	for k, v := range extractInlineKV(msg) {
		if _, exists := fields[k]; !exists {
			fields[k] = v
		}
	}

	entry := &domain.LogEntry{
		Format:  domain.FormatSyslog,
		RawTime: rawTS,
		Level:   level,
		Message: msg,
		Fields:  fields,
		Raw:     raw,
	}
	if ts, ok := ParseTimestamp(rawTS); ok {
		entry.Timestamp = ts
	}
	return entry
}

func syslogSeverityToLevel(sev int) domain.Level {
	switch sev {
	case 0, 1, 2:
		return domain.LevelFatal
	case 3:
		return domain.LevelError
	case 4:
		return domain.LevelWarn
	case 5, 6:
		return domain.LevelInfo
	case 7:
		return domain.LevelDebug
	default:
		return domain.LevelUnknown
	}
}
