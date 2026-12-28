package actions

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8521 (ADR 0248): the in-game table settings menu turns Two-Headed
// Giant on before Start, as the lobby's PATCH /settings does, and the
// engine still refuses it once the game has started.
func TestSetTableSettingsTurnsOnTwoHeadedGiantBeforeStart(t *testing.T) {
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Cmdr %d", i+1), uuid.Nil)}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	a, err := Decode(string(TypeSetTableSettings), "", params(t, map[string]bool{"two_headed_giant": true}))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if err := Dispatch(g, a); err != nil {
		t.Fatalf("set_table_settings two_headed_giant before Start: %v", err)
	}
	if !g.TableSettingsSnapshot().TwoHeadedGiant {
		t.Fatal("two_headed_giant is off after the patch")
	}

	started := newGame(t)
	a, _ = Decode(string(TypeSetTableSettings), "", params(t, map[string]bool{"two_headed_giant": true}))
	if err := Dispatch(started, a); !errors.Is(err, game.ErrTwoHeadedGiantLocked) {
		t.Fatalf("after Start: got %v, want ErrTwoHeadedGiantLocked", err)
	}
}

// #9339: at a Two-Headed Giant table each player attacks with one
// declare_attackers, as the page sends it. The first player's pass gives
// the teammate the open declaration, and the attack is announced once,
// when the teammate is done (CR 805.10b).
func TestBothTeammatesAttackWithDeclareAttackers(t *testing.T) {
	for name, joins := range map[string]bool{"both attack": true, "the teammate passes": false} {
		t.Run(name, func(t *testing.T) {
			g := game.NewGame()
			for i := range 4 {
				deck := []game.Card{game.NewCommander(fmt.Sprintf("Cmdr %d", i+1), uuid.Nil)}
				for j := range 20 {
					deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
				}
				if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
					t.Fatal(err)
				}
			}
			on := true
			if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
				t.Fatal(err)
			}
			if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
				t.Fatal(err)
			}
			for _, p := range g.Seats {
				if err := g.KeepHand(p.ID); err != nil {
					t.Fatal(err)
				}
			}
			bears := make([]uuid.UUID, 2)
			for i := range bears {
				c := game.NewCard("Bear", g.Seats[i].ID)
				c.TypeLine, c.Power, c.Toughness = "Creature — Bear", 2, 2
				bears[i] = c.InstanceID
				g.Battlefield.PushTop(c)
			}
			for g.Turn.Step != game.StepDeclareAttackers {
				if _, err := g.AdvanceStep(); err != nil {
					t.Fatal(err)
				}
			}
			send := func(seat int, typ Type, p any) error {
				t.Helper()
				a, err := Decode(string(typ), g.Seats[seat].ID.String(), params(t, p))
				if err != nil {
					t.Fatal(err)
				}
				a.Caller = g.Seats[seat].ID
				return Dispatch(g, a)
			}
			attack := func(seat, target int) error {
				return send(seat, TypeDeclareAttackers, map[string]any{"attackers": []map[string]string{
					{"attacker": bears[seat].String(), "target": g.Seats[target].ID.String()},
				}})
			}
			count := func() (n int) {
				for _, ev := range g.Events {
					if ev.Kind == game.EventAttack {
						n++
					}
				}
				return n
			}
			if err := attack(0, 2); err != nil {
				t.Fatalf("the first player's declare_attackers: %v", err)
			}
			if err := send(0, TypePassPriority, map[string]any{}); err != nil {
				t.Fatal(err)
			}
			if g.Turn.Step != game.StepDeclareAttackers || g.Turn.PriorityHolder != 1 || count() != 0 {
				t.Fatalf("%s, seat %d has priority, %d attacks announced; want declare_attackers, seat 1, none", g.Turn.Step, g.Turn.PriorityHolder, count())
			}
			want := 1
			if joins {
				want = 2
				if err := attack(1, 3); err != nil {
					t.Fatalf("the teammate's declare_attackers: %v", err)
				}
				// CR 508.2 (#9438): the first player has priority over it.
				if err := send(0, TypePassPriority, map[string]any{}); err != nil {
					t.Fatal(err)
				}
			}
			if err := send(1, TypePassPriority, map[string]any{}); err != nil {
				t.Fatal(err)
			}
			if count() != want {
				t.Errorf("%d attacks announced, want %d", count(), want)
			}
		})
	}
}
