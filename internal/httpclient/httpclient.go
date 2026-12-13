// Package httpclient makes the HTTP clients stellwerk sends with.
package httpclient

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/johnnycube/stellwerk/internal/redact"
)

// New returns a client for messages and credentials, see CheckRedirect.
func New(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: CheckRedirect}
}

// CheckRedirect follows a redirect only if nothing gets lost: a 307 or 308,
// which keeps method and body, on the same host name and not from https to
// http. For any other one the caller gets the 3xx answer, and has to treat it
// as a failure. net/http by itself would repeat a POST as a GET without its
// body after a 301, 302 or 303, so a message is lost and looks delivered, and
// take message and headers to any other host after a 307 or 308.
func CheckRedirect(req *http.Request, via []*http.Request) error {
	from, code := via[len(via)-1].URL, req.Response.StatusCode
	keeps := code == http.StatusTemporaryRedirect || code == http.StatusPermanentRedirect
	if !keeps || len(via) >= 10 || !strings.EqualFold(req.URL.Hostname(), from.Hostname()) || (from.Scheme == "https" && req.URL.Scheme != "https") {
		return http.ErrUseLastResponse
	}
	if req.URL.User == nil {
		req.URL.User = from.User // the new address does not repeat the credentials
	}
	return nil
}

// FollowRedirect is for requests that only have to arrive somewhere: it
// follows like net/http, without telling the new host the address it comes
// from, which can be a secret.
func FollowRedirect(req *http.Request, via []*http.Request) error {
	req.Header.Del("Referer")
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	return nil
}

// Status describes an answer. For a redirect it says where to, without path
// and query, since that is what has to change in the configuration.
func Status(resp *http.Response) string {
	if resp.StatusCode/100 != 3 {
		return resp.Status
	}
	to := ""
	if loc, err := resp.Location(); err == nil {
		to = " to " + redact.URL(loc.String())
	}
	return fmt.Sprintf("%s, a redirect%s that is not followed: configure the final URL", resp.Status, to)
}
