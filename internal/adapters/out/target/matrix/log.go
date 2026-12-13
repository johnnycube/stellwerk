package matrix

import (
	"bytes"
	"encoding/json"
	"io"

	"github.com/rs/zerolog"

	"github.com/johnnycube/stellwerk/internal/redact"
)

// libraryLog is the logger for mautrix. It shows warnings and errors, which
// name the address of the request they are about, so they are cleaned first.
func libraryLog(out io.Writer, cfg Settings) zerolog.Logger {
	w := &cleanLog{
		out:     zerolog.ConsoleWriter{Out: out},
		secrets: append(redact.URLParts(cfg.Homeserver), cfg.Password, cfg.PickleKey, cfg.RecoveryKey),
	}
	return zerolog.New(w).Level(zerolog.WarnLevel).With().Timestamp().Logger()
}

// cleanLog gets one JSON object per line from zerolog.
type cleanLog struct {
	out     io.Writer
	secrets []string
}

func (l *cleanLog) Write(line []byte) (int, error) {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	var fields map[string]any
	if err := dec.Decode(&fields); err != nil {
		return 0, err
	}
	clean, err := json.Marshal(l.clean(fields))
	if err != nil {
		return 0, err
	}
	if _, err := l.out.Write(clean); err != nil {
		return 0, err
	}
	return len(line), nil
}

func (l *cleanLog) clean(v any) any {
	switch v := v.(type) {
	case string:
		return redact.Text(redact.URLs(v), l.secrets...)
	case []any:
		for i := range v {
			v[i] = l.clean(v[i])
		}
	case map[string]any:
		for k := range v {
			v[k] = l.clean(v[k])
		}
	}
	return v
}
