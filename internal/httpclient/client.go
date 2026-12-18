// Package httpclient identifies Sidekick on outgoing HTTP requests.
package httpclient

import "net/http"

// WithUserAgent also covers requests constructed internally by oauth2.
// Copy the client so shared clients such as http.DefaultClient stay unchanged.
func WithUserAgent(client *http.Client) *http.Client {
	c := *client
	if c.Transport == nil {
		c.Transport = http.DefaultTransport
	}
	c.Transport = userAgentTransport{c.Transport}
	return &c
}

type userAgentTransport struct{ http.RoundTripper }

func (t userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("User-Agent", "ChronicleSidekick/1.0 (+https://chronicleclassic.com)")
	return t.RoundTripper.RoundTrip(req)
}
