package lobby

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/appenv"
)

// oathbreaker_lobby_test.go: an Oathbreaker table through the lobby
// (ADR 0249, #8522). The format is offered the way Casual is: in every
// deployment, with no dev gate. A deck of another format is refused with
// one sentence saying so.

// TestOathbreakerTableIsOfferedInProdAndDev creates an Oathbreaker table,
// plain and Casual, in a production and a dev deployment. No feature
// flag stands in the way in either.
func TestOathbreakerTableIsOfferedInProdAndDev(t *testing.T) {
	for _, env := range []appenv.Env{appenv.EnvProd, appenv.EnvDev} {
		for _, casual := range []bool{false, true} {
			srv, l, a := newDevStack(t, env, appenv.LoadFeatures(env), devIndex(t))
			tok, _, err := a.Issue(context.Background(), auth.Principal{Role: auth.RoleAdmin}, time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			body := `{"name":"oath","format":"oathbreaker"`
			if casual {
				body += `,"casual":true`
			}
			resp := req(t, srv, http.MethodPost, "/games", tok, body+"}")
			if resp.StatusCode != http.StatusCreated {
				t.Fatalf("%s casual=%v: create an Oathbreaker table: %d %s", env, casual, resp.StatusCode, bodyOf(resp))
			}
			var out createGameResponse
			if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
				t.Fatal(err)
			}
			// Four seats is the global cap, which the wire leaves out.
			if out.Format != "oathbreaker" || (out.MaxSeats != 0 && out.MaxSeats != game.MaxPlayers) {
				t.Errorf("%s: created meta format %q, max_seats %d; want oathbreaker, %d", env, out.Format, out.MaxSeats, game.MaxPlayers)
			}
			g, err := l.LookupGame(out.ID)
			if err != nil {
				t.Fatal(err)
			}
			ts := g.TableSettingsSnapshot()
			if ts.EffectiveFormat() != game.FormatOathbreaker || ts.StartingLife != 20 || ts.Casual != casual {
				t.Errorf("%s: settings format %q, life %d, casual %v", env, ts.EffectiveFormat(), ts.StartingLife, ts.Casual)
			}
		}
	}
}

func oathbreakerTable(t *testing.T, s *tableStack) createGameResponse {
	t.Helper()
	code, out, _, raw := s.create(t, s.admin(t), createGameRequest{Name: "oath", Format: "oathbreaker"})
	if code != http.StatusCreated {
		t.Fatalf("create an Oathbreaker table: %d %s", code, raw)
	}
	return out
}

// TestOathbreakerTableRefusesAnotherFormatsDeck: a pasted Commander list
// gets the one "isn't an Oathbreaker deck" message, and a Commander or
// Standard built-in gets the format sentence, never a list of
// violations card by card.
func TestOathbreakerTableRefusesAnotherFormatsDeck(t *testing.T) {
	s := newFormatStack(t)
	ob := oathbreakerTable(t, s)
	alice := seatAt(t, s, ob.GameMeta, "Alice")

	code, raw := uploadFor(t, s, ob.ID, alice, uploadDeckRequest{Format: "text", Source: testDeckSource})
	if code != http.StatusUnprocessableEntity || !strings.Contains(raw, "not_an_oathbreaker_deck") ||
		!strings.Contains(raw, "isn't an Oathbreaker deck") {
		t.Errorf("a Commander list at an Oathbreaker table: %d %s", code, raw)
	}
	if strings.Contains(raw, "color_identity_violation") || strings.Contains(raw, "wrong_card_count") {
		t.Errorf("the refusal buries its message in card-by-card violations: %s", raw)
	}

	code, raw = uploadFor(t, s, ob.ID, alice, uploadDeckRequest{Format: "text", Source: standardPaste()})
	if code != http.StatusUnprocessableEntity || !strings.Contains(raw, "not_an_oathbreaker_deck") {
		t.Errorf("a Standard list at an Oathbreaker table: %d %s", code, raw)
	}

	for name, id := range map[string]string{
		"Commander deck": decks.All()[0].ID,
		"Standard deck":  decks.In(game.FormatStandard)[0].ID,
	} {
		code, raw = uploadFor(t, s, ob.ID, alice, uploadDeckRequest{Deck: id})
		if code != http.StatusUnprocessableEntity || !strings.Contains(raw, name) || !strings.Contains(raw, "Oathbreaker table") {
			t.Errorf("a %s built-in at an Oathbreaker table: %d %s", name, code, raw)
		}
	}
}
