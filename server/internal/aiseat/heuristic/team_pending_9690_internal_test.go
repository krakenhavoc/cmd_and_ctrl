package heuristic

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_pending_9690_internal_test.go pins #9690 and #9691 at a Two-Headed
// Giant table seen by seat 0: seats 0 and 1 are team 1, seats 2 and 3 team 2.

func tableSeat(i int) string {
	return uuid.MustParse("00000000-0000-0000-0000-00000009690" + string(rune('0'+i))).String()
}

// teamTable is the 2HG view with board on the battlefield and items (and
// their spell cards) on the stack, priced by cfg.
func teamTable(cfg Config, step string, myTurn bool, board []protocol.CardView, stackCards []protocol.CardView, items ...protocol.StackItemView) *state {
	active := 0
	if !myTurn {
		active = 2
	}
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 6, Step: step, ActiveSeat: active}}
	for i := range 4 {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: tableSeat(i), Seat: i, Team: 1 + i/2, Life: 30})
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Count: len(board), Cards: board}
	v.Stack = protocol.ZoneView{Kind: "stack", Count: len(stackCards), Cards: stackCards}
	v.StackItems = items
	return NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(tableSeat(0))})
}

func tableCreature(name string, seat, p, t int, mut ...func(*protocol.CardView)) protocol.CardView {
	c := protocol.CardView{InstanceID: uuid.NewString(), Name: name, TypeLine: "Creature — Beast",
		Controller: tableSeat(seat), Owner: tableSeat(seat), Power: p, Toughness: t}
	for _, m := range mut {
		m(&c)
	}
	return c
}

func asToken(c *protocol.CardView) { c.IsToken = true; c.TypeLine = "Token Creature — Frog Lizard" }

// judged120 seed 12012400 turn 8: the teammate's Hullbreaker Horror trigger
// bounces the opposing Frog Lizard token, and the bot then cast Putrefy at it.
func TestAModalBounceOfATokenDoomsIt(t *testing.T) {
	frog := tableCreature("Frog Lizard", 2, 3, 3, asToken)
	sower := tableCreature("Oblivion Sower", 2, 5, 8)
	horror := tableCreature("Hullbreaker Horror", 1, 7, 8)
	bounce := func(target string) protocol.StackItemView {
		return protocol.StackItemView{ID: uuid.NewString(), Kind: "triggered", Controller: tableSeat(1), Owner: tableSeat(1),
			SourceCardID: horror.InstanceID, Label: "Hullbreaker Horror — choose up to one",
			Targets: []protocol.TargetRefView{{Kind: "card", ID: target}}, Modes: []int{1},
			ModeLabels: []string{"Return target nonland permanent to its owner's hand."}}
	}
	board := []protocol.CardView{frog, sower, horror}
	for _, on := range []bool{true, false} {
		cfg := DefaultConfig()
		cfg.StackModeBounceTokens = on
		st := teamTable(cfg, "precombat_main", false, board, nil, bounce(frog.InstanceID))
		if got := st.doomedOnStack(st.bf[frog.InstanceID], true, true); got != on {
			t.Errorf("StackModeBounceTokens=%v: the bounced token doomed = %v", on, got)
		}
		if on {
			if v := st.cardTargetValue(cfg, frog.InstanceID); v != 0 {
				t.Errorf("removal at the bounced token priced %.2f, want 0", v)
			}
		}
		st = teamTable(cfg, "precombat_main", false, board, nil, bounce(sower.InstanceID))
		if st.doomedOnStack(st.bf[sower.InstanceID], true, true) {
			t.Errorf("StackModeBounceTokens=%v: a bounced nontoken counted as removed; it comes back to be recast", on)
		}
	}
}

// The labels are in printed order and a pick's Mode indexes the announced
// modes, so a bullet announced second but printed first is read as its own.
func TestModeLabelAtMapsPrintedOrderBack(t *testing.T) {
	it := &protocol.StackItemView{Modes: []int{2, 0}, ModeLabels: []string{"Draw a card.", "Return target creature to its owner's hand."}}
	if got := modeLabelAt(it, 0); got != "Return target creature to its owner's hand." {
		t.Errorf("occurrence 0 (mode 2) = %q", got)
	}
	if got := modeLabelAt(it, 1); got != "Draw a card." {
		t.Errorf("occurrence 1 (mode 0) = %q", got)
	}
	for _, l := range []string{"Return target nonland permanent to its owner's hand.", "Return up to one target creature to its owner's hand.", "Return another target creature you don't control to its owner's hand."} {
		if !bounceBullet.MatchString(strings.ToLower(l)) {
			t.Errorf("%q is not read as a bounce", l)
		}
	}
	for _, l := range []string{"Return target creature card from your graveyard to your hand.", "Draw a card."} {
		if bounceBullet.MatchString(strings.ToLower(l)) {
			t.Errorf("%q is read as a bounce", l)
		}
	}
}

// judged120 seed 12012206 turn 11: the teammate's Darksteel Mutation is on
// the stack at the opposing Oblivion Sower, and the bot cast Ephara's
// Dispersal at the Sower, which undoes the Mutation (CR 608.2b).
func TestABounceDoesNotUndoTheTeamsAura(t *testing.T) {
	sower := tableCreature("Oblivion Sower", 2, 5, 8)
	other := tableCreature("Hill Giant", 3, 3, 3)
	mutation := protocol.CardView{InstanceID: uuid.NewString(), Name: "Darksteel Mutation", TypeLine: "Enchantment — Aura",
		Controller: tableSeat(1), Owner: tableSeat(1)}
	aura := protocol.StackItemView{ID: mutation.InstanceID, Kind: "spell", Controller: tableSeat(1), Owner: tableSeat(1),
		SourceCardID: mutation.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: sower.InstanceID}}}
	dispersal := &protocol.CardView{InstanceID: uuid.NewString(), Name: "Ephara's Dispersal", TypeLine: "Instant",
		Purpose: &protocol.PurposeView{RemovesByBounce: true, Answers: &[]string{"remove"}}}
	none := func(targetRef) *protocol.TargetPurposeView { return nil }
	for _, on := range []bool{true, false} {
		cfg := DefaultConfig()
		cfg.TeamAuraUndone = on
		st := teamTable(cfg, "precombat_main", false, []protocol.CardView{sower, other}, []protocol.CardView{mutation}, aura)
		p := NewWithConfig(cfg)
		at := []targetRef{{Kind: "card", ID: sower.InstanceID}}
		waste, _ := p.wastedTargetsValue(st, dispersal, castParams{}, at, none)
		price := st.cardTargetValue(cfg, sower.InstanceID)
		if price <= 0 {
			t.Fatalf("the Sower's removal price is %.2f; the test shows nothing", price)
		}
		if on && waste != price {
			t.Errorf("the bounce at the Mutation's Sower kept %.2f of its %.2f price, want none", price-waste, price)
		}
		if !on && waste != 0 {
			t.Errorf("switch off: waste %.2f; the test no longer shows the difference", waste)
		}
		// A bounce elsewhere keeps its price.
		if w, _ := p.wastedTargetsValue(st, dispersal, castParams{}, []targetRef{{Kind: "card", ID: other.InstanceID}}, none); w != 0 {
			t.Errorf("TeamAuraUndone=%v: a bounce of a creature no Aura targets wasted %.2f", on, w)
		}
	}
	// An opponent's Aura on its way is not the team's to keep.
	cfg := DefaultConfig()
	theirs := aura
	theirs.Controller = tableSeat(3)
	m := mutation
	m.Controller = tableSeat(3)
	st := teamTable(cfg, "precombat_main", false, []protocol.CardView{sower, other}, []protocol.CardView{m}, theirs)
	if st.teamAuraAt(cfg, sower.InstanceID) {
		t.Error("an opponent's Aura spell was read as the team's")
	}
}

// judged120 seed 12012506 turns 6 and 7: Eldrazi Displacer exiled the
// teammate's Storm Crow token at +0.40 in the team's precombat main, and every
// opposing creature, untapped blockers included, was priced 0.
func TestDisplacerKeepsTheTeammatesTokenAndTapsABlocker(t *testing.T) {
	crow := tableCreature("Storm Crow", 1, 3, 4, func(c *protocol.CardView) { c.IsToken = true; c.TypeLine = "Token Creature — Bird" })
	mateBear := tableCreature("Grizzly Bears", 1, 2, 2)
	blocker := tableCreature("Baird, Steward of Argive", 2, 2, 4)
	attacker := tableCreature("Ulalek, Fused Atrocity", 0, 6, 6)
	displacer := tableCreature("Eldrazi Displacer", 0, 3, 3)
	board := []protocol.CardView{crow, mateBear, blocker, attacker, displacer}
	e := &protocol.TargetPurposeView{Flickers: true, FlickersTapped: true}
	entry := func(targetRef) *protocol.TargetPurposeView { return e }
	price := func(cfg Config, id string) float64 {
		st := teamTable(cfg, "precombat_main", true, board, nil)
		v, _ := NewWithConfig(cfg).pricedTargetsGross(st, []targetRef{{Kind: "card", ID: id}}, entry, nil, st.bf[displacer.InstanceID])
		return v
	}
	cfg := DefaultConfig()
	if v := price(cfg, crow.InstanceID); v >= 0 {
		t.Errorf("exiling the teammate's token priced %.2f, want a cost", v)
	}
	if v := price(cfg, mateBear.InstanceID); v >= 0 {
		t.Errorf("returning the teammate's untapped creature tapped priced %.2f, want a cost", v)
	}
	if bv, cv := price(cfg, blocker.InstanceID), price(cfg, crow.InstanceID); bv <= cv || bv <= 0 {
		t.Errorf("the opposing blocker priced %.2f against the teammate's token's %.2f, want the blocker", bv, cv)
	}
	t.Logf("token %.2f, mate's creature %.2f, blocker %.2f", price(cfg, crow.InstanceID), price(cfg, mateBear.InstanceID), price(cfg, blocker.InstanceID))
	off := DefaultConfig()
	off.TeamFlickersPriced = false
	off.TappedFlickerPicks = false
	if v := price(off, crow.InstanceID); v <= 0 {
		t.Errorf("switches off: the teammate's token priced %.2f; the test no longer shows the difference", v)
	}
	if v := price(off, blocker.InstanceID); v != 0 {
		t.Errorf("switches off: the opposing blocker priced %.2f; the test no longer shows the difference", v)
	}
}
