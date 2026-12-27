package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// modal_bounce_shield_test.go is #8210's window (seed 11600212, round 5) on
// the real engine and wire: an opponent's Cryptic Command, bounce and tap
// modes, targets the bot's Aurelia while the bot can cast Flawless
// Maneuver. Indestructible stops no bounce (CR 702.12b), and only the
// chosen mode's purpose says it is one.

// maneuverUnder is what the bot does with Flawless Maneuver in hand once an
// opponent has cast `threat` at Aurelia. unread takes the modes off the
// stack's cards first: the wire as it was when #8210 was filed.
func maneuverUnder(t *testing.T, threat game.Card, modes []int, unread bool) legal.Move {
	t.Helper()
	g := newRoom(t, 2, 8210).Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	opp := g.Seats[g.Turn.ActiveSeat]
	bot := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var aurelia, spell uuid.UUID
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards, p.Command.Cards = nil, nil
		}
		aurelia = seedBattlefield(g, bot, game.Card{Name: "Aurelia, the Law Above", TypeLine: "Legendary Creature — Angel",
			ManaCost: "{3}{R}{W}", Power: 4, Toughness: 4})
		for i := 0; i < 3; i++ {
			seedBattlefield(g, bot, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"})
		}
		for i := 0; i < 4; i++ {
			seedBattlefield(g, opp, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
		}
		seedHand(g, bot, game.Card{Name: "Flawless Maneuver", TypeLine: "Instant", ManaCost: "{2}{W}",
			OracleID: "4e183439-17d2-47ff-9d99-5e22821d91e3"})
		spell = seedHand(g, opp, threat)
	})
	g.BumpLayerVersionForTest()
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{Modes: modes,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: aurelia}}}); err != nil {
		t.Fatalf("cast %s: %v", threat.Name, err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("PassPriority: %v", err)
	}
	in := aiseat.Input{Seat: bot.ID, View: protocol.ViewOfGameFor(g, bot.ID.String()), Moves: legal.EnumerateFor(g, bot.ID)}
	if len(in.View.Stack.Cards) != 1 {
		t.Fatalf("%d cards on the stack, want the threat", len(in.View.Stack.Cards))
	}
	if unread {
		in.View.Stack.Cards[0].Modes = nil
	}
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s (modes unread %v): %s: %s", threat.Name, unread, in.Moves[d.Index].Label, d.Reason)
	return in.Moves[d.Index]
}

func TestTheBotKeepsFlawlessManeuverUnderAModalBounce(t *testing.T) {
	cryptic := game.Card{Name: "Cryptic Command", TypeLine: "Instant", ManaCost: "{1}{U}{U}{U}", OracleID: "a3e51a35-09df-4189-b131-08a21e6a557d"}
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: "938b4e2c-88d9-4637-bc00-e228920c9a78"}
	if m := maneuverUnder(t, cryptic, []int{1, 2}, false); m.Kind == legal.KindCast {
		t.Errorf("under Cryptic Command's bounce the bot chose %q, want the shield kept", m.Label)
	}
	// Without the modes the bounce reads as a destroy and the shield is
	// wasted, as in the logged game.
	if m := maneuverUnder(t, cryptic, []int{1, 2}, true); m.Kind != legal.KindCast {
		t.Errorf("with the modes unread the bot chose %q: the test shows no difference", m.Label)
	}
	if m := maneuverUnder(t, murder, nil, false); m.Kind != legal.KindCast {
		t.Errorf("under Murder the bot chose %q, want the shield", m.Label)
	}
}
