package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8334: in the plan's order, each member cast before a storm member is
// one more copy of it; a held instant and a land are not cast, a member
// after it adds nothing, and a member left out of the set adds nothing.
func TestStormLiftCountsTheMembersBeforeIt(t *testing.T) {
	cantrip := &planCandidate{card: &protocol.CardView{Name: "Opt", TypeLine: "Instant"}}
	held := &planCandidate{card: &protocol.CardView{Name: "Held", TypeLine: "Instant"}, instant: true}
	land := &planCandidate{card: &protocol.CardView{Name: "Island", TypeLine: "Land"}}
	boots := &planCandidate{card: &protocol.CardView{Name: "Winged Boots", TypeLine: "Artifact"}}
	eruption := &planCandidate{card: &protocol.CardView{Name: "Elemental Eruption", TypeLine: "Instant"}, stormCopy: 3}
	after := &planCandidate{card: &protocol.CardView{Name: "After", TypeLine: "Sorcery"}}
	cands := []*planCandidate{cantrip, held, land, boots, eruption, after}
	order := identityOrder(len(cands))
	all := uint(1)<<len(cands) - 1
	if got := stormLift(cands, order, all); got != 6 {
		t.Errorf("lift %.2f with Opt and Winged Boots before it; want two copies at 3", got)
	}
	if got := stormLift(cands, order, all&^1); got != 3 {
		t.Errorf("lift %.2f without Opt in the set; want one copy", got)
	}
	if got := stormLift(cands, []int{4, 0, 1, 2, 3, 5}, all); got != 0 {
		t.Errorf("lift %.2f with the storm member first; want none", got)
	}
}

// The plan's copy price is recorded by the cast's price, at the turn's
// count, and only with the switch on.
func TestStormCopyIsRecordedForThePlan(t *testing.T) {
	card := &protocol.CardView{InstanceID: "e", Purpose: &protocol.PurposeView{Storm: 1}}
	for _, on := range []bool{true, false} {
		p := New()
		p.cfg.PriceStormCopies = on
		st := &state{view: &protocol.GameView{Seats: []protocol.PlayerView{{SpellsCastThisTurn: 2}, {}}}}
		v := p.stormCopiesValue(st, card, 4, 0)
		want, copyWant := 0.0, 0.0
		if on {
			want, copyWant = 2*4*p.cfg.StormCopyWeight, 4*p.cfg.StormCopyWeight
		}
		if v != want || st.stormCopy["e"] != copyWant {
			t.Errorf("switch %v: value %.2f copy %.2f; want %.2f and %.2f", on, v, st.stormCopy["e"], want, copyWant)
		}
	}
}
