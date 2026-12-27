package lobby

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The client tells the two 401s from a dead session by their text
// (client/src/lib/session.ts, INVITE_REFUSALS), and the two 409s from any
// other refusal (client/src/lib/joinCodeError.ts). Reworded on one side
// only, a mistyped invite code signs a person out again (#8908). It is the
// response body that is pinned, not the error, since that is what it reads.
func TestInviteRefusalWording(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		want   string
	}{
		{ErrInvalidInvite, http.StatusUnauthorized, "invalid invite token"},
		{ErrInvalidReclaim, http.StatusUnauthorized, "invalid or expired reclaim link"},
		{ErrGameFull, http.StatusConflict, "game is full"},
		{ErrGameStarted, http.StatusConflict, "game already started"},
	} {
		w := httptest.NewRecorder()
		writeLobbyError(w, tc.err)
		var body struct{ Error string }
		if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || body.Error != tc.want {
			t.Errorf("%v = %d %q, want %d %q", tc.err, w.Code, body.Error, tc.status, tc.want)
		}
	}
}
