package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hideaway_offer_bot_test.go — #9082 through the real engine, enumerator and
// heuristic: a hideaway land offers its hidden spell as the ability
// resolves. The bot casts one worth casting, leaves one it can't use
// hidden, and the table goes on either way.

// botHideaway puts a Mosswort Bridge that hid `hidden`, with ten power
// beside it, on the active seat's side, in its main phase.
func botHideaway(t *testing.T, hidden game.Card) (g *game.Game, me *game.Player, bridge, card uuid.UUID) {
	t.Helper()
	g = newSettledTable(t, 9082)
	me = g.Seats[g.Turn.ActiveSeat]
	advanceToStep(t, g, game.StepPrecombatMain)
	me.Hand.Cards = nil
	me.Command.Cards = nil
	src := game.Card{InstanceID: uuid.New(), Name: "Mosswort Bridge", OracleID: "7cb9e29f-835f-4155-a2a5-4b778866c773",
		TypeLine: "Land", Owner: me.ID, Controller: me.ID}
	g.Battlefield.PushTop(src)
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Big", TypeLine: "Creature — Beast", Power: 10, Toughness: 10, Owner: me.ID, Controller: me.ID})
	hidden.InstanceID, hidden.Owner, hidden.Controller = uuid.New(), me.ID, me.ID
	me.Library.PushTop(hidden)
	g.WithWriteLock(func() {
		if _, err := g.ExileHiddenForEffect(game.ObjectRefOf(src), me.ID, hidden.InstanceID); err != nil {
			t.Fatalf("ExileHiddenForEffect: %v", err)
		}
	})
	return g, me, src.InstanceID, hidden.InstanceID
}

func botActivateHideaway(t *testing.T, g *game.Game, me *game.Player, bridge uuid.UUID) {
	t.Helper()
	if err := g.ActivateCatalogAbility(me.ID, bridge, 0, game.ActivateAbilityParams{AutoTap: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	botPassUntilOwed(t, g, me.ID)
}

func TestHeuristicCastsAGoodHiddenSpell(t *testing.T) {
	for _, tc := range []struct {
		name string
		card game.Card
	}{
		{"a creature", game.Card{Name: "Huge Wurm", TypeLine: "Creature — Wurm", ManaCost: "{7}{G}", Power: 8, Toughness: 8}},
		{"burn", game.Card{Name: "Lightning Bolt", OracleID: "4457ed35-7c10-48c8-9776-456485fdf070", TypeLine: "Instant", ManaCost: "{R}"}},
		{"a sorcery", game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", OracleID: "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, bridge, card := botHideaway(t, tc.card)
			botActivateHideaway(t, g, me, bridge)
			botAnswersTheDoor(t, g, me.ID, game.MayCastKeywordFreeCast)
			if !g.Stack.Contains(card) {
				t.Error("the bot left a good free spell hidden")
			}
		})
	}
}

func TestHeuristicLeavesAHiddenSpellItCannotUse(t *testing.T) {
	g, me, bridge, card := botHideaway(t, game.Card{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5",
		TypeLine: "Instant", ManaCost: "{U}{U}"})
	botActivateHideaway(t, g, me, bridge)
	if took := driveChoices(t, g, heuristic.New(), me.ID, 2); len(took) != 1 {
		t.Fatalf("took %v", took)
	}
	if g.ResolutionPaused() || !g.Exile.Contains(card) || len(me.CastPermissions) != 0 {
		t.Errorf("paused %v, in exile %v, permissions %+v", g.ResolutionPaused(), g.Exile.Contains(card), me.CastPermissions)
	}
}

// Two heuristic seats play on from a hideaway land whose ability is live,
// over a spell the bot casts and one it never can: every decision is
// answered and the turns go by.
func TestABotTableWithAHideawayLandPlaysOn(t *testing.T) {
	for _, tc := range []struct {
		name string
		card game.Card
		cast bool
	}{
		{"castable", game.Card{Name: "Huge Wurm", TypeLine: "Creature — Wurm", ManaCost: "{7}{G}", Power: 8, Toughness: 8}, true},
		{"never castable", game.Card{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5", TypeLine: "Instant", ManaCost: "{U}{U}"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _, bridge, card := botHideaway(t, tc.card)
			pol := map[uuid.UUID]aiseat.Policy{}
			for _, s := range g.Seats {
				pol[s.ID] = heuristic.New()
			}
			activations, start := 0, g.Turn.Seq
			for step := 0; step < 1500 && g.State == game.StateActive && g.Turn.Seq < start+4; step++ {
				moved := false
				for _, s := range g.Seats {
					moves := legal.EnumerateFor(g, s.ID)
					if len(moves) == 0 {
						continue
					}
					d, err := pol[s.ID].Decide(context.Background(), aiseat.Input{
						View: protocol.ViewOfGameFor(g, s.ID.String()), Seat: s.ID, Moves: moves})
					if err != nil {
						t.Fatalf("decide: %v", err)
					}
					if d.Index == aiseat.Decline {
						continue
					}
					mv := moves[d.Index]
					if mv.Source == bridge && mv.Kind == legal.KindActivate {
						activations++
					}
					if err := actions.Dispatch(g, actions.Action{Type: actions.Type(mv.Type), Player: mv.Player, Caller: s.ID, Params: mv.Params}); err != nil {
						t.Fatalf("dispatch %q: %v", mv.Label, err)
					}
					moved = true
					break
				}
				if !moved {
					t.Fatalf("nobody moved: turn %d, step %v, choices %+v", g.Turn.Seq, g.Turn.Step, g.PendingChoices)
				}
			}
			if g.State == game.StateActive && g.Turn.Seq < start+4 {
				t.Fatalf("the table did not get past turn %d (from %d)", g.Turn.Seq, start)
			}
			t.Logf("%d activations; still hidden: %v", activations, g.Exile.Contains(card))
			if tc.cast == g.Exile.Contains(card) {
				t.Errorf("still hidden = %v, want %v", g.Exile.Contains(card), !tc.cast)
			}
		})
	}
}
