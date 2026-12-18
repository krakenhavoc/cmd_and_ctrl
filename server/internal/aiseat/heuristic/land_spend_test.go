package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func withoutLandSpend() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.LandDropBySpend = false
	return heuristic.NewWithConfig(cfg)
}

func forest(id string) protocol.CardView {
	f := land(id, 0)
	f.Name, f.TypeLine = "Forest", "Basic Land — Forest"
	f.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
	return f
}

func tappedDual(id, name string) protocol.CardView {
	t := land(id, 0)
	t.Name, t.TypeLine = name, "Land"
	t.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{R|G}"}}
	t.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	return t
}

func chooses(t *testing.T, p *heuristic.Policy, moves []legal.Move, v protocol.GameView, want string) {
	t.Helper()
	d := decide(t, p, input(0, v, moves...))
	if got := moves[d.Index].Source.String(); got != want {
		t.Fatalf("chose %s (%s), want %s", got, d.Reason, want)
	}
}

// #6765, judged-dc1b6652-409-s0: two Forests out, Mountain, Forest and
// Wooded Ridgeline in hand, a red three-drop. The Forest casts nothing,
// which made the Ridgeline "idle", but the Mountain casts the three-drop.
func TestTaplandIsIdleOnlyWhenNoUntappedLandBuysAPlay(t *testing.T) {
	bf := []protocol.CardView{forest(cardID(20)), forest(cardID(21))}
	mountain := land(cardID(10), 0)
	f := forest(cardID(11))
	ridge := tappedDual(cardID(12), "Wooded Ridgeline")
	three := creature(cardID(13), 0, "Grumgully", 3, 3, withCost("{1}{R}{G}"))
	hand := []protocol.CardView{mountain, f, ridge, three}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withTurn(5, 0, "precombat_main"), withBattlefield(bf...))
	moves := []legal.Move{passMove(0), landMove(t, 0, ridge.InstanceID), landMove(t, 0, mountain.InstanceID), landMove(t, 0, f.InstanceID)}
	chooses(t, heuristic.New(), moves, v, mountain.InstanceID)
	chooses(t, withoutLandSpend(), moves, v, ridge.InstanceID)
}

// #6765, judged-a50cd815-217-s3: turn 2, a Swamp out, Swamp and
// Terramorphic Expanse in hand, Mind Stone to cast. The fetch puts its
// land in tapped, so the Swamp that casts Mind Stone goes first.
func TestUntappedLandThatCastsGoesBeforeATappedFetch(t *testing.T) {
	swamp := func(id string) protocol.CardView {
		s := land(id, 0)
		s.Name, s.TypeLine = "Swamp", "Basic Land — Swamp"
		s.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
		return s
	}
	terra := land(cardID(10), 0)
	terra.Name, terra.TypeLine, terra.ManaAbilities = "Terramorphic Expanse", "Land", nil
	terra.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	terra.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Purpose: &protocol.PurposeView{Lands: 1}}}
	s := swamp(cardID(11))
	stone := artifact(cardID(12), 0, "Mind Stone")
	stone.ManaCost = "{2}"
	stone.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	hand := []protocol.CardView{terra, s, stone}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withTurn(3, 0, "precombat_main"), withBattlefield(swamp(cardID(20))))
	moves := []legal.Move{passMove(0), landMove(t, 0, terra.InstanceID), landMove(t, 0, s.InstanceID)}
	chooses(t, heuristic.New(), moves, v, s.InstanceID)
}

// #6765, judged-6192784d-2204-s3: three Forests out, a three-drop and a
// one-drop in hand. Either is castable without a land, so neither is
// "unlocked", but only the untapped Forest pays for both.
func TestUntappedLandThatPaysForASecondSpellBeatsTheTapland(t *testing.T) {
	bf := []protocol.CardView{forest(cardID(20)), forest(cardID(21)), forest(cardID(22))}
	f := forest(cardID(10))
	temple := tappedDual(cardID(11), "Temple")
	three := creature(cardID(12), 0, "Three-drop", 3, 3, withCost("{2}{G}"))
	one := creature(cardID(13), 0, "One-drop", 1, 1, withCost("{G}"))
	hand := []protocol.CardView{f, temple, three, one}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withTurn(7, 0, "precombat_main"), withBattlefield(bf...))
	moves := []legal.Move{passMove(0), landMove(t, 0, temple.InstanceID), landMove(t, 0, f.InstanceID)}
	chooses(t, heuristic.New(), moves, v, f.InstanceID)
	chooses(t, withoutLandSpend(), moves, v, temple.InstanceID)

	// With only the three-drop the fourth mana buys nothing: the
	// tapland still goes first.
	hand = []protocol.CardView{f, temple, three}
	v = newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withTurn(7, 0, "precombat_main"), withBattlefield(bf...))
	chooses(t, heuristic.New(), moves, v, temple.InstanceID)
}
