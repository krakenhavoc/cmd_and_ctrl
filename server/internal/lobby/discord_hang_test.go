package lobby

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

// hangingDiscord is a Discord that takes the connection for one path and
// never answers it. The call ends only when its own context does.
type hangingDiscord struct {
	path string
	next http.RoundTripper
}

func (h hangingDiscord) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path != h.path {
		return h.next.RoundTrip(r)
	}
	<-r.Context().Done()
	return nil, r.Context().Err()
}

// A Discord that takes the sign-in's connection and never answers must
// cost the person an error within discordCallTimeout, not a page that
// loads for ever: neither the client nor the server's http.Server puts a
// limit on the call.
func TestDiscordCallbackAnswersWhenDiscordHangs(t *testing.T) {
	for _, path := range []string{"/oauth2/token", "/users/@me"} {
		t.Run(path, func(t *testing.T) {
			old := discordCallTimeout
			discordCallTimeout = 50 * time.Millisecond
			// Registered first, so it runs after the server has closed.
			t.Cleanup(func() { discordCallTimeout = old })

			srv, _, _, store := newDiscordTestStackWith(t, func(c *Config) {
				c.DiscordHTTPClient = &http.Client{Transport: hangingDiscord{path: path, next: http.DefaultTransport}}
			})
			state, _, err := store.Start(uuid.Nil, "")
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			browser := *srv.Client()
			browser.Timeout = 5 * time.Second
			resp, err := browser.Get(srv.URL + "/auth/discord/callback?state=" + state + "&code=code-1")
			if err != nil {
				t.Fatalf("the sign-in never answered while Discord hung: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusFailedDependency {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusFailedDependency)
			}
		})
	}
}
