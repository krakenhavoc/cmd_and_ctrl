package lobby

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planechase_test.go — ADR 0216 §1: the Planechase option on POST
// /games and PATCH /games/{id}/settings, locked once the game starts,
// and a Planechase table the server cannot build a planar deck for
// refuses to start.

type lobbyPlanes struct{ n int }

func (p lobbyPlanes) PlanarCards(game.PlanarKinds) []game.Card {
	out := make([]game.Card, p.n)
	for i := range out {
		c := game.NewCard(fmt.Sprintf("Lobby Plane %02d", i), uuid.Nil)
		c.OracleID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(c.Name)).String()
		c.TypeLine = "Plane — Lobbyworld"
		c.Layout = "planar"
		out[i] = c
	}
	return out
}

func TestCreatingATableWithPlanechaseTurnsTheOptionOn(t *testing.T) {
	s := newTableStack(t)
	alice, _ := s.signIn(t, "discord-4870", "Alice")
	code, out, _, raw := s.create(t, alice, createGameRequest{Name: "Planar table", Planechase: true})
	if code != http.StatusCreated {
		t.Fatalf("create: %d %s", code, raw)
	}
	if !settingsOf(t, s.lobby, out.ID).Planechase {
		t.Error("POST /games with planechase left the option off")
	}
	code, plain, _, raw := s.create(t, alice, createGameRequest{Name: "Plain table"})
	if code != http.StatusCreated {
		t.Fatalf("create: %d %s", code, raw)
	}
	if settingsOf(t, s.lobby, plain.ID).Planechase {
		t.Error("a table created without planechase has it on")
	}
}

// #8970 (ADR 0232): the create request's vanguard and ranks turn on that
// option alone.
func TestCreatingATableWithVanguardAndRanks(t *testing.T) {
	s := newTableStack(t)
	alice, _ := s.signIn(t, "discord-8970", "Alice")
	for _, want := range []struct{ vanguard, ranks bool }{{true, true}, {true, false}, {false, true}} {
		code, out, _, raw := s.create(t, alice, createGameRequest{Name: "Avatars", Vanguard: want.vanguard, Ranks: want.ranks})
		if code != http.StatusCreated {
			t.Fatalf("create: %d %s", code, raw)
		}
		if ts := settingsOf(t, s.lobby, out.ID); ts.Vanguard != want.vanguard || ts.Ranks != want.ranks {
			t.Errorf("asked for %+v, got vanguard %v ranks %v", want, ts.Vanguard, ts.Ranks)
		}
	}
}

func TestPlanechaseIsSetInTheLobbyAndLockedAtStart(t *testing.T) {
	srv, l, a := newTestHTTPStack(t)
	meta, _, aliceTok, _ := settingsTable(t, l, a)
	path := "/games/" + meta.ID.String() + "/settings"

	resp := patchJSON(t, srv, path, aliceTok, map[string]any{"planechase": true})
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("planechase in the lobby: got %d, want 200", resp.StatusCode)
	}
	if !settingsOf(t, l, meta.ID).Planechase {
		t.Fatal("the patch did not turn Planechase on")
	}
	for _, p := range mustGet(t, l, meta.ID).Players {
		uploadDummyDeck(t, l, meta.ID, p.PlayerID)
	}

	// No card database: the table does not start, and the HTTP answer
	// is the 409 a refused start gets.
	prev := game.PlanarCards
	game.PlanarCards = nil
	t.Cleanup(func() { game.PlanarCards = prev })
	_, err := l.Start(meta.ID)
	if !errors.Is(err, game.ErrNoPlanarCards) {
		t.Fatalf("Start with no planar source: %v, want ErrNoPlanarCards", err)
	}
	rec := httptest.NewRecorder()
	writeLobbyError(rec, err)
	if rec.Code != http.StatusConflict {
		t.Errorf("a refused Planechase start is %d, want 409", rec.Code)
	}
	game.PlanarCards = lobbyPlanes{n: 5}
	if _, err := l.Start(meta.ID); !errors.Is(err, game.ErrPlanarDeckTooSmall) {
		t.Fatalf("Start with 5 planes: %v, want ErrPlanarDeckTooSmall", err)
	}

	game.PlanarCards = lobbyPlanes{n: 20}
	if _, err := l.Start(meta.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	resp = patchJSON(t, srv, path, aliceTok, map[string]any{"planechase": false})
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("planechase after Start: got %d, want 422", resp.StatusCode)
	}
	if !settingsOf(t, l, meta.ID).Planechase {
		t.Error("the refused patch turned Planechase off")
	}
}

// ADR 0216 owner answer 3, amended 2026-12-24 (#8042): Planechase is
// offered on every deployment. These stacks are not dev deployments
// (their Config.Env is not EnvDev, as in production): a lobby creates a
// Planechase table, and PATCH settings turns it on and off.
func TestPlanechaseIsOfferedInProduction(t *testing.T) {
	s := newTableStack(t)
	alice, _ := s.signIn(t, "discord-8042", "Alice")
	code, out, _, raw := s.create(t, alice, createGameRequest{Name: "Planar table", Planechase: true})
	if code != http.StatusCreated {
		t.Fatalf("create with planechase in prod: %d %s, want 201", code, raw)
	}
	if !settingsOf(t, s.lobby, out.ID).Planechase {
		t.Error("POST /games with planechase in prod left the option off")
	}

	srv, l, a := newTestHTTPStack(t)
	meta, _, aliceTok, _ := settingsTable(t, l, a)
	path := "/games/" + meta.ID.String() + "/settings"
	for _, on := range []bool{true, false} {
		resp := patchJSON(t, srv, path, aliceTok, map[string]any{"planechase": on})
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("PATCH planechase %v: got %d, want 200", on, resp.StatusCode)
		}
		if got := settingsOf(t, l, meta.ID).Planechase; got != on {
			t.Fatalf("PATCH planechase %v left it %v", on, got)
		}
	}
}
