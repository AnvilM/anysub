package proc

import (
	"bytes"
	"strings"
)

const (
	maxOutput = 64 << 10 // kept output of a one-shot command
	maxLine   = 8 << 10  // longest log line
)

// tail is a writer that keeps the last maxOutput bytes.
type tail struct {
	data []byte
	cut  bool // the start of the output was dropped
}

// Write implements io.Writer.
func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	if extra := len(t.data) - maxOutput; extra > 0 {
		t.data = append(t.data[:0], t.data[extra:]...)
		t.cut = true
	}
	return len(p), nil
}

// text returns the kept output, redacted, with the path of the temporary config
// replaced by its file name.
func (t *tail) text(r redactor, config string) string {
	data := t.data
	if t.cut {
		// The first line is incomplete and may start inside a secret.
		if end := bytes.IndexByte(data, '\n'); end >= 0 {
			data = data[end+1:]
		} else {
			data = data[min(r.margin(), len(data)):]
		}
	}
	text := string(data)
	if config != "" {
		// Before redact: a short secret must not break the path apart.
		text = strings.ReplaceAll(text, config, configName)
	}
	return strings.TrimSpace(r.redact(text))
}

// lineSplitter is a writer that hands over redacted lines of at most maxLine
// bytes. The rest of a longer line is dropped.
type lineSplitter struct {
	redactor redactor
	emit     func(string)
	line     []byte
	long     bool // a part of the current line was dropped
}

// Write implements io.Writer.
func (s *lineSplitter) Write(p []byte) (int, error) {
	written := len(p)
	for len(p) > 0 {
		part, rest, ended := bytes.Cut(p, []byte{'\n'})
		// Keep a margin beyond maxLine, so that a secret crossing the limit is
		// still seen whole.
		if room := maxLine + s.redactor.margin() - len(s.line); len(part) > room {
			part = part[:room]
			s.long = true
		}
		s.line = append(s.line, part...)
		if ended {
			s.flush()
		}
		p = rest
	}
	return written, nil
}

// flush hands over the current line, if there is one.
func (s *lineSplitter) flush() {
	if len(s.line) == 0 && !s.long {
		return
	}
	line := s.redactor.redact(strings.TrimSuffix(string(s.line), "\r"))
	limit := maxLine
	if s.long {
		limit = max(0, min(limit, len(line)-s.redactor.margin()))
	}
	s.emit(line[:min(len(line), limit)])
	s.line, s.long = s.line[:0], false
}
