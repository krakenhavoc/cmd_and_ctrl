package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// copy_held_legend_bot_test.go — #7575, through the real cards, the real
// cipher trigger and the real enumerator: a cipher copy of Stolen Identity
// is a cast, so Config.CastCopiesReadLegends reads the legend rule for it.

const (
	botStolenIdentityOracle = "30b533a3-afc3-4500-a8f0-54e84301988f"
	botBlackWidowOracle     = "e8815686-8c47-4067-9dfa-744b2f5c1ba2"
)

// cipherCopyTarget casts Stolen Identity at an opponent's Black Widow and
// encodes it on Memory Guardian, which then connects. It lets pol answer
// the free copy's offer and returns the name of what the copy targets, ""
// when it is not cast. The opponent also has a Resilient Wanderer.
func cipherCopyTarget(t *testing.T, pol aiseat.Policy) string {
	t.Helper()
	const widowName = "Black Widow, Daring Operative"
	g := newSettledTable(t, 7575)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := otherSeat(g, me)
	for _, p := range g.Seats {
		p.Hand.Cards, p.Command.Cards = nil, nil
	}
	widow := game.Card{InstanceID: uuid.New(), Name: widowName, OracleID: botBlackWidowOracle,
		TypeLine: "Legendary Creature — Human Spy Hero", ManaCost: "{4}{B}", Power: 3, Toughness: 4, Owner: opp.ID, Controller: opp.ID}
	widow.AddKnowersAll(seatIDs(g))
	g.Battlefield.PushTop(widow)
	putCreature(g, opp, "Resilient Wanderer", 2, 3)
	guardian := putCreature(g, me, "Memory Guardian", 3, 4)
	identity := game.Card{InstanceID: uuid.New(), Name: "Stolen Identity", OracleID: botStolenIdentityOracle,
		TypeLine: "Sorcery", ManaCost: "{4}{U}{U}", Owner: me.ID, Controller: me.ID}
	identity.AddKnowersAll(seatIDs(g))
	me.Hand.PushTop(identity)
	if err := g.CastSpell(me.ID, identity.InstanceID, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: widow.InstanceID}},
	}); err != nil {
		t.Fatalf("cast Stolen Identity: %v", err)
	}
	botPassUntilOwed(t, g, me.ID)
	encoded := false
	for _, pc := range g.PendingChoices {
		if pc == nil || pc.Kind != game.PendingChoiceOptionPick || pc.Chooser != me.ID {
			continue
		}
		for i, o := range pc.PickOptions {
			if len(o.Cards) == 1 && o.Cards[0] == guardian {
				if err := g.ResolveOptionPick(pc.ID, me.ID, i); err != nil {
					t.Fatalf("encode: %v", err)
				}
				encoded = true
			}
		}
		break
	}
	if !encoded {
		t.Fatal("cipher did not offer Memory Guardian")
	}
	g.SettleResolution()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: guardian, Target: opp.ID, Amount: 3, Combat: true})
	})
	for i := 0; i < 16; i++ { // the token's mill, then the cipher trigger
		if owesChoice(g, me.ID) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	mine := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == widowName && c.Controller == me.ID {
			mine++
		}
	}
	if mine != 1 {
		t.Fatalf("the bot controls %d Black Widows before the copy, want 1", mine)
	}
	if taken := driveChoices(t, g, pol, me.ID, 4); len(taken) != 1 {
		t.Fatalf("answered the cipher offer with %v", taken)
	}
	for _, it := range g.StackMeta {
		if it.Controller != me.ID || len(it.Targets) != 1 {
			continue
		}
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == it.Targets[0].ID {
				return c.Name
			}
		}
	}
	return ""
}

func TestACipherCopyDoesNotCopyALegendTheBotHas(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.CastCopiesReadLegends = false
	if got := cipherCopyTarget(t, heuristic.New()); got == "" || got == "Black Widow, Daring Operative" {
		t.Errorf("the cipher copy targets %q, want a creature the bot keeps the copy of", got)
	}
	if got := cipherCopyTarget(t, heuristic.NewWithConfig(cfg)); got != "Black Widow, Daring Operative" {
		t.Errorf("without CastCopiesReadLegends it targets %q: the test shows nothing", got)
	}
}
