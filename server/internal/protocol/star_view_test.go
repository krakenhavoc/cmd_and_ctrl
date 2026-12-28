package protocol

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// star_view_test.go: the wire half of the Star variant (ADR 0252 §5).

func starForView(t *testing.T) (*game.Game, []string) {
	t.Helper()
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Star: &on}); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i := range game.StarSeats {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		p, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck)
		if err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
		ids = append(ids, p.ID.String())
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, ids
}

// PlayerView.star_enemies is each player's two enemies, the same for
// every viewer, and TableSettingsView.star the option.
func TestStarViewListsEnemies(t *testing.T) {
	g, ids := starForView(t)
	for _, viewer := range []string{ids[0], ids[3]} {
		v := ViewOfGameFor(g, viewer)
		for s := range game.StarSeats {
			e := game.StarEnemySeats(s)
			want := []string{ids[e[0]], ids[e[1]]}
			if got := v.Seats[s].StarEnemies; !slices.Equal(got, want) {
				t.Errorf("viewer %s: seat %d star_enemies %v, want %v", viewer, s, got, want)
			}
			if v.Seats[s].Team != 0 {
				t.Errorf("seat %d has team %d", s, v.Seats[s].Team)
			}
		}
		if v.Settings == nil || !v.Settings.Star {
			t.Error("the view's settings have star off")
		}
	}
}

// The log names a Star win's cause.
func TestStarWinLogLine(t *testing.T) {
	g, ids := starForView(t)
	for _, s := range []int{2, 3} {
		if err := g.Concede(uuid.MustParse(ids[s])); err != nil {
			t.Fatal(err)
		}
	}
	if g.Outcome == nil || g.Outcome.Cause != game.OutcomeCauseStarEnemiesOut {
		t.Fatalf("outcome %+v", g.Outcome)
	}
	v := ViewOfGameFor(g, ids[0])
	found := false
	for _, e := range v.Log {
		if strings.Contains(e.Text, "both of their enemies are out") {
			found = true
		}
	}
	if !found {
		t.Error("no log line names the Star win")
	}
}
