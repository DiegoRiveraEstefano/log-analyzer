package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

var clfRegex = regexp.MustCompile(
	`^(\S+) (\S+) (\S+) \[([^\]]+)\] "([^"]*)" (\d{3}) (\S+)(?: "([^"]*)" "([^"]*)")?(?: .*)?$`,
)

// CLFParser parses Apache/Nginx Common and Combined Log Format lines.
type CLFParser struct{}

// NewCLFParser creates a CLFParser.
func NewCLFParser() *CLFParser {
	return &CLFParser{}
}

// Name returns FormatCLF.
func (p *CLFParser) Name() domain.Format {
	return domain.FormatCLF
}

// Parse parses a CLF/Combined access log line.
func (p *CLFParser) Parse(line string) (*domain.LogEntry, bool) {
	trimmed := strings.TrimSpace(line)
	m := clfRegex.FindStringSubmatch(trimmed)
	if m == nil {
		return nil, false
	}

	remoteAddr := m[1]
	ident := m[2]
	user := m[3]
	rawTS := m[4]
	request := m[5]
	statusStr := m[6]
	bytesStr := m[7]
	referer := m[8]
	userAgent := m[9]

	status, _ := strconv.Atoi(statusStr)

	fields := map[string]any{
		"remote_addr": remoteAddr,
		"ident":       ident,
		"user":        user,
		"status":      status,
	}

	if bytesStr != "-" {
		if b, err := strconv.Atoi(bytesStr); err == nil {
			fields["bytes"] = b
		} else {
			fields["bytes"] = bytesStr
		}
	} else {
		fields["bytes"] = 0
	}

	reqParts := strings.SplitN(request, " ", 3)
	msg := fmt.Sprintf("%s -> %d (%sB)", request, status, bytesStr)
	if len(reqParts) >= 2 {
		fields["method"] = reqParts[0]
		fields["path"] = reqParts[1]
		if len(reqParts) == 3 {
			fields["protocol"] = reqParts[2]
		}
		msg = fmt.Sprintf("%s %s -> %d (%sB)", reqParts[0], reqParts[1], status, bytesStr)
	}

	if referer != "" && referer != "-" {
		fields["referer"] = referer
	}
	if userAgent != "" && userAgent != "-" {
		fields["user_agent"] = userAgent
	}

	level := domain.LevelInfo
	switch {
	case status >= 500:
		level = domain.LevelError
	case status >= 400:
		level = domain.LevelWarn
	}

	entry := &domain.LogEntry{
		Format:  domain.FormatCLF,
		RawTime: rawTS,
		Level:   level,
		Message: msg,
		Fields:  fields,
		Raw:     line,
	}
	if ts, ok := ParseTimestamp(rawTS); ok {
		entry.Timestamp = ts
	}

	return entry, true
}
