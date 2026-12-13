// Package redact keeps secrets out of what stellwerk says: errors in the log,
// the audit log, the UI and the self ping, and the output of -print-config.
//
// Secrets are more than passwords. The path and the query of a webhook URL,
// an ntfy topic and the value of a header work like one, and an error can
// carry them: net/http names the URL, and a server may repeat what it was sent.
//
// Text finds a secret as it is configured, in any case, and URL-encoded,
// HTML-escaped, as JSON or as Base64. It does not find one that a server
// shortened, hashed, encoded in another way (hex, Base64 of a longer text) or
// spread over several values, nor one of fewer than four characters. Of a path
// in a URL it looks for the whole, the last part, and other parts that have
// eight characters or a digit; a server that repeats only a shorter word of it
// is not noticed.
package redact

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

// Mark stands in for what was removed.
const Mark = "<redacted>"

// minLen: shorter values are not looked for in a text. They are no useful
// secrets, and removing every "a" makes an error unreadable.
const minLen = 4

// Key reports whether a setting of this name holds a secret.
func Key(k string) bool {
	k = strings.ToLower(k)
	if strings.HasSuffix(k, "_header") {
		return false // the name of a header, not its value
	}
	for _, s := range []string{"password", "token", "secret", "key", "authorization"} {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// Headers is the name of a mapping whose values are secret, except those of a
// PublicHeader: X-Auth and Cookie carry credentials too, and no list of such
// names is complete.
func Headers(k string) bool { return strings.EqualFold(k, "headers") }

// PublicHeader reports whether a header only says something about the format.
func PublicHeader(name string) bool {
	name = strings.ToLower(name)
	return strings.HasPrefix(name, "accept") || strings.HasPrefix(name, "content-") || name == "user-agent" || name == "cache-control"
}

// PublicAddress reports whether the address of a destination of this target
// type may be shown. A room ID or a mail address opens nothing. A topic or a
// path can, and so can the address of a type this package does not know.
func PublicAddress(targetType string) bool { return targetType == "matrix" || targetType == "email" }

var scheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)

// IsURL reports whether s is a URL with a scheme and a host part.
func IsURL(s string) bool { return scheme.MatchString(s) }

// URL returns s with only scheme and host, and a mark for the rest, if any.
func URL(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return Mark
	}
	out := u.Scheme + "://" + u.Host
	if strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return out + "/" + Mark
	}
	return out + u.Path
}

// maxText is how much of an error is kept. Most of it comes from another
// system, which may answer whatever it likes.
const maxText = 4 << 10

// Error returns err without URLs and without the given secrets in its text.
// What it wraps stays reachable for errors.Is and errors.As. nil stays nil.
//
// An error in the tree may have a method Fixed() string, the beginning of its
// text that stellwerk wrote itself. It is left alone, or a path called
// /webhook would garble "webhook answered 500".
func Error(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	text, head := err.Error(), ""
	var f interface {
		error
		Fixed() string
	}
	if errors.As(err, &f) && strings.HasPrefix(text, f.Fixed()) {
		head = f.Fixed()
		text = text[len(head):]
	}
	for _, ue := range urlErrors(err) {
		text = strings.ReplaceAll(text, ue.Error(), withoutURL(ue))
		if len(ue.URL) >= minLen {
			text = strings.ReplaceAll(text, ue.URL, Mark)
		}
	}
	if n := maxText; len(text) > n {
		for !utf8.RuneStart(text[n]) {
			n--
		}
		text = text[:n] + Cut
	}
	return &cleaned{text: head + Text(text, secrets...), err: err}
}

type cleaned struct {
	text string
	err  error
}

func (c *cleaned) Error() string { return c.text }
func (c *cleaned) Unwrap() error { return c.err }

// withoutURL is the message of ue with the operation and the cause only.
func withoutURL(ue *url.Error) string {
	if ue.Op == "parse" {
		return "not a valid URL" // the cause quotes the part it stumbled over
	}
	return fmt.Sprintf("%s request: %v", strings.ToLower(ue.Op), ue.Err)
}

func urlErrors(err error) []*url.Error {
	var out []*url.Error
	for err != nil {
		if ue, ok := err.(*url.Error); ok { //nolint:errorlint // this walks the tree itself, to find every one
			out = append(out, ue)
		}
		switch x := err.(type) { //nolint:errorlint // see above
		case interface{ Unwrap() []error }:
			for _, e := range x.Unwrap() {
				out = append(out, urlErrors(e)...)
			}
			return out
		default:
			err = errors.Unwrap(err)
		}
	}
	return out
}

// Text replaces every secret in s, also in the spellings a server uses when
// it repeats one. The package comment says which.
func Text(s string, secrets ...string) string {
	var find []string
	for _, v := range secrets {
		for _, f := range spellings(v) {
			if len(f) >= minLen {
				find = append(find, f)
			}
		}
	}
	// The longest first, or a part of a secret would leave the rest behind.
	slices.SortFunc(find, func(a, b string) int { return cmp.Or(len(b)-len(a), strings.Compare(a, b)) })
	for _, f := range slices.Compact(find) {
		s = replace(s, f)
	}
	return s
}

// Cut is what a text that was shortened ends with. Text looks for the
// beginning of a secret in front of it.
const Cut = "…"

// replace puts the mark in place of f, in any case. A short f only counts as a
// whole word: the path /hook is no reason to garble "unhook".
func replace(s, f string) string {
	s = replaceCut(s, f)
	hay, needle := lower(s), lower(f)
	var b strings.Builder
	done := 0 // s up to here is in b
	for at := 0; ; {
		i := strings.Index(hay[at:], needle)
		if i < 0 {
			break
		}
		start, end := at+i, at+i+len(needle)
		if len(f) < 2*minLen && !wholeWord(s, start, end) {
			at = start + 1
			continue
		}
		b.WriteString(s[done:start])
		b.WriteString(Mark)
		at, done = end, end
	}
	b.WriteString(s[done:])
	return b.String()
}

func wholeWord(s string, start, end int) bool {
	return (start == 0 || !wordChar(s[start-1])) && (end == len(s) || !wordChar(s[end]))
}

// lower changes ASCII letters only, so that positions stay the same.
func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// replaceCut puts the mark in place of the beginning of f before a Cut.
func replaceCut(s, f string) string {
	body, ok := strings.CutSuffix(s, Cut)
	if !ok {
		return s
	}
	end := lower(body[max(0, len(body)-len(f)):])
	f = lower(f)
	for n := len(f) - 1; n >= minLen; n-- {
		if strings.HasSuffix(end, f[:n]) {
			return body[:len(body)-n] + Mark + Cut
		}
	}
	return s
}

func wordChar(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func spellings(v string) []string {
	j, _ := json.Marshal(v)
	return []string{
		v, url.QueryEscape(v), url.PathEscape(v), html.EscapeString(v), strings.Trim(string(j), `"`),
		base64.StdEncoding.EncodeToString([]byte(v)), base64.RawURLEncoding.EncodeToString([]byte(v)),
	}
}

// URLs shortens every URL in s to scheme and host.
func URLs(s string) string { return anyURL.ReplaceAllStringFunc(s, URL) }

var anyURL = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s"'<>]+`)

// Settings collects the secrets in the settings of a target: values of
// sensitive keys, headers, and the parts of URLs.
func Settings(n *yaml.Node) []string { return settings(Resolve(n)) }

func settings(n *yaml.Node) []string {
	if n == nil {
		return nil
	}
	var out []string
	if n.Kind != yaml.MappingNode {
		for _, c := range n.Content {
			out = append(out, settings(c)...)
		}
		return out
	}
	plain := map[string]string{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		out = append(out, setting(k, v)...)
		if v.Kind == yaml.ScalarNode {
			plain[strings.ToLower(k)] = v.Value
		}
	}
	// How a name and its password travel in HTTP Basic and SMTP PLAIN.
	if user, pw := plain["username"], plain["password"]; pw != "" {
		out = append(out, user+":"+pw, "\x00"+user+"\x00"+pw)
	}
	return out
}

func setting(k string, v *yaml.Node) []string {
	switch {
	case v.Kind == yaml.ScalarNode && Key(k):
		return []string{v.Value}
	case v.Kind == yaml.ScalarNode && IsURL(v.Value):
		return URLParts(v.Value)
	case v.Kind == yaml.MappingNode && Headers(k):
		var out []string
		for j := 0; j+1 < len(v.Content); j += 2 {
			if !PublicHeader(v.Content[j].Value) {
				out = append(out, headerParts(v.Content[j+1].Value)...)
			}
		}
		return out
	}
	return settings(v)
}

// headerParts is the value of a header and what a server may repeat of it
// alone: the credentials after a scheme such as Bearer, the single cookies.
func headerParts(v string) []string {
	out := []string{v}
	if _, cred, ok := strings.Cut(v, " "); ok {
		out = append(out, cred)
	}
	for c := range strings.SplitSeq(v, ";") {
		c = strings.TrimSpace(c)
		_, value, _ := strings.Cut(c, "=")
		out = append(out, c, value)
	}
	return out
}

// URLParts returns everything of a URL that can be a secret: all but scheme
// and host. It takes a path with a query as well.
func URLParts(s string) []string {
	out := []string{s}
	u, err := url.Parse(s)
	if err != nil {
		return out
	}
	if u.User != nil {
		pw, _ := u.User.Password()
		out = append(out, u.User.String(), u.User.Username(), pw, u.User.Username()+":"+pw)
	}
	if strings.Trim(u.Path, "/") != "" {
		out = append(out, u.RequestURI(), u.Path, strings.Trim(u.Path, "/"))
		segments := strings.Split(strings.Trim(u.Path, "/"), "/")
		for i, seg := range segments {
			// "api" and "webhook" at the start of a path are words an error
			// needs. The last part and everything long is the secret.
			if i == len(segments)-1 || len(seg) >= 8 || strings.ContainsAny(seg, "0123456789") {
				out = append(out, seg)
			}
		}
	}
	out = append(out, u.RawQuery)
	for _, values := range u.Query() {
		out = append(out, values...)
	}
	return out
}
