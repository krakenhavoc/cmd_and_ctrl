package heuristic

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_trick_seen_internal_test.go — Config.AttackTrickSeen (#9545):
// AttackTrickRisk's pump chance read from the defender's hand and the
// combat tricks it has shown in a graveyard this game.

// giantGrowth is an instant pump owned by owner, with id id.
func giantGrowth(id, owner string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Giant Growth", Owner: owner, TypeLine: "Instant", ManaCost: "{G}",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{
			UntilEndOfTurn: targetBenefit, Pump: &protocol.PumpView{Power: 3, Toughness: 3}}}}}
}

// seenPrice is the attack's value with AttackTrickRisk on (with the
// seen-trick chance, or with the flat share when flat), after the policy
// has read the board's graveyards.
func seenPrice(p *Policy, st *state, def *SeatEval, atk *protocol.CardView, defenders []*protocol.CardView) float64 {
	p.noteTricks(st)
	v, _ := p.attackValueOf(st, atk, def, defenders, 0, 0)
	return v
}

func seenPolicy(seen bool) *Policy {
	cfg := DefaultConfig()
	cfg.AttackTrickRisk = true
	cfg.AttackTrickSeen = seen
	return NewWithConfig(cfg)
}

// The chance: low with no trick seen, rising with each one seen, capped,
// and scaled by the hand.
func TestAttackTrickShareReadsTricksSeen(t *testing.T) {
	cfg := DefaultConfig()
	want := func(seen, hand int) float64 {
		q := cfg.AttackTrickCardShare + cfg.AttackTrickSeenShare*float64(min(seen, cfg.AttackTrickSeenMax))
		return 1 - math.Pow(1-q, float64(hand))
	}
	for _, c := range []struct{ seen, hand int }{{0, 3}, {1, 3}, {2, 3}, {3, 3}, {5, 3}, {2, 7}, {2, 0}} {
		st, def, _, _ := trickBoard(c.hand, trickLand("Forest", "{G}", false), "")
		for i := range c.seen {
			st.view.Seats[1].Graveyard.Cards = append(st.view.Seats[1].Graveyard.Cards, giantGrowth("gg"+string(rune('a'+i)), "them"))
		}
		p := seenPolicy(true)
		p.noteTricks(st)
		got := p.attackTrickShare(def)
		if math.Abs(got-want(c.seen, c.hand)) > 1e-9 {
			t.Errorf("%d seen, %d in hand: share %.4f, want %.4f", c.seen, c.hand, got, want(c.seen, c.hand))
		}
	}
	if lo, hi := want(0, 3), want(2, 3); !(lo < 0.1 && hi > lo*4) {
		t.Errorf("shares %.3f (none seen) and %.3f (two seen): want a low base that rises", lo, hi)
	}
}

// A defender that has shown two pumps is priced harder than one that has
// shown none, and both less than the flat share prices it with none seen.
func TestAttackTrickSeenPricesTheShownPump(t *testing.T) {
	forest := trickLand("Forest", "{G}", false)
	st, def, atk, defenders := trickBoard(3, forest, "")
	_, off := trickPrices(st, def, atk, defenders)
	flat := seenPrice(seenPolicy(false), st, def, atk, defenders)
	none := seenPrice(seenPolicy(true), st, def, atk, defenders)

	st2, def2, atk2, defenders2 := trickBoard(3, forest, "")
	st2.view.Seats[1].Graveyard.Cards = []protocol.CardView{giantGrowth("gg1", "them"), giantGrowth("gg2", "them")}
	shown := seenPrice(seenPolicy(true), st2, def2, atk2, defenders2)
	if !(shown < none && none < off && flat < none) {
		t.Errorf("off %.3f, flat %.3f, none seen %.3f, two seen %.3f: want off > none seen > two seen and flat below none seen",
			off, flat, none, shown)
	}
}

// What counts as a trick: an instant pump or protection grant on a
// creature, or a team pump. A sorcery pump, a burn spell and a creature do
// not, and neither does another seat's trick.
func TestAttackTrickSeenCountsTricksOnly(t *testing.T) {
	sorcery := giantGrowth("s", "them")
	sorcery.TypeLine = "Sorcery"
	shield := protocol.CardView{InstanceID: "h", Owner: "them", TypeLine: "Instant", Purpose: &protocol.PurposeView{
		Targets: &[]protocol.TargetPurposeView{{UntilEndOfTurn: targetBenefit, Pump: &protocol.PumpView{Keywords: []string{"indestructible"}}}}}}
	team := protocol.CardView{InstanceID: "team", Owner: "them", TypeLine: "Instant", Purpose: &protocol.PurposeView{
		TeamPump: &protocol.PumpView{Power: 2, Toughness: 2}}}
	bolt := protocol.CardView{InstanceID: "b", Owner: "them", TypeLine: "Instant", Purpose: &protocol.PurposeView{
		Targets: &[]protocol.TargetPurposeView{{Damage: 3}}}}
	bear := protocol.CardView{InstanceID: "bear", Owner: "them", TypeLine: "Creature — Bear"}
	for _, c := range []struct {
		name string
		card protocol.CardView
		want bool
	}{
		{"an instant pump", giantGrowth("g", "them"), true},
		{"an instant protection grant", shield, true},
		{"an instant team pump", team, true},
		{"a sorcery pump", sorcery, false},
		{"a burn spell", bolt, false},
		{"a creature", bear, false},
	} {
		if got := isCombatTrick(&c.card); got != c.want {
			t.Errorf("%s: isCombatTrick %v, want %v", c.name, got, c.want)
		}
	}
	st, _, _, _ := trickBoard(3, trickLand("Forest", "{G}", false), "")
	st.view.Seats[0].Graveyard.Cards = []protocol.CardView{giantGrowth("mine", "me")}
	p := seenPolicy(true)
	p.noteTricks(st)
	if p.tricksSeenBy("them") != 0 || p.tricksSeenBy("me") != 1 {
		t.Errorf("seen: them %d, me %d; want 0 and 1", p.tricksSeenBy("them"), p.tricksSeenBy("me"))
	}
}

// The memo keeps a trick once it leaves the graveyard, counts a card once
// however many decisions read it, and starts over with a new game.
func TestAttackTrickSeenMemo(t *testing.T) {
	st, _, _, _ := trickBoard(3, trickLand("Forest", "{G}", false), "")
	st.view.ID = "g1"
	st.view.Seats[1].Graveyard.Cards = []protocol.CardView{giantGrowth("gg1", "them")}
	p := seenPolicy(true)
	p.noteTricks(st)
	p.noteTricks(st)
	st.view.Seats[1].Graveyard.Cards = nil // exiled by a Bojuka Bog
	p.noteTricks(st)
	if got := p.tricksSeenBy("them"); got != 1 {
		t.Errorf("after the graveyard left: %d seen, want 1", got)
	}
	st.view.ID = "g2"
	p.noteTricks(st)
	if got := p.tricksSeenBy("them"); got != 0 {
		t.Errorf("a new game: %d seen, want 0", got)
	}
}

// Fair play: a pump in the defender's hand or library, whatever its
// purpose says, is not seen.
func TestAttackTrickSeenReadsNoHiddenCard(t *testing.T) {
	st, _, _, _ := trickBoard(3, trickLand("Forest", "{G}", false), "")
	st.view.Seats[1].Hand = protocol.ZoneView{Kind: "hand", Owner: "them", Count: 3, Cards: []protocol.CardView{giantGrowth("h", "them")}}
	st.view.Seats[1].Library = protocol.ZoneView{Kind: "library", Owner: "them", Count: 1, Cards: []protocol.CardView{giantGrowth("l", "them")}}
	p := seenPolicy(true)
	p.noteTricks(st)
	if got := p.tricksSeenBy("them"); got != 0 {
		t.Errorf("hidden pumps counted: %d, want 0", got)
	}
}

// A modal trick (Boros Charm) says its modes only on the stack: it counts
// there, for its caster, and once when it reaches the graveyard under the
// same instance id.
func TestAttackTrickSeenReadsTheStack(t *testing.T) {
	charm := protocol.CardView{InstanceID: "charm", Name: "Boros Charm", Owner: "them", Controller: "them", TypeLine: "Instant",
		Modes: &protocol.ModeSpecView{Options: []protocol.ModeOptionView{
			{Label: "4 damage", Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: 4}}}},
			{Label: "indestructible", Purpose: &protocol.PurposeView{TeamPump: &protocol.PumpView{Keywords: []string{"indestructible"}}}},
		}}}
	if !isCombatTrick(&charm) {
		t.Fatal("Boros Charm's indestructible mode is not a trick")
	}
	st, _, _, _ := trickBoard(3, trickLand("Forest", "{G}", false), "")
	st.view.Stack.Cards = []protocol.CardView{charm}
	p := seenPolicy(true)
	p.noteTricks(st)
	st.view.Stack.Cards = nil
	gy := charm
	gy.Modes = nil
	gy.Purpose = &protocol.PurposeView{}
	st.view.Seats[1].Graveyard.Cards = []protocol.CardView{gy, giantGrowth("gg", "them")}
	p.noteTricks(st)
	if got := p.tricksSeenBy("them"); got != 2 {
		t.Errorf("seen %d, want 2 (the Charm once, the Growth)", got)
	}
}
