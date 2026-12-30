package game

import (
	"testing"

	"github.com/google/uuid"
)

// untap_up_to_lands_footprint_10049_test.go — #10049: Peregrine Drake's
// "untap up to five lands", a pick made as it resolves among every land at
// the table.

func (f condFixture) pushLand10049(p *Player, tapped bool) uuid.UUID {
	id := uuid.New()
	f.g.Battlefield.PushTop(Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Tapped: tapped, Owner: p.ID, Controller: p.ID})
	return id
}

func TestUntapUpToLandsReadsEveryLandAndWritesTheTappedOnes(t *testing.T) {
	f := newCondFixture(t)
	mine := f.pushLand10049(f.me, true)
	upright := f.pushLand10049(f.me, false)
	theirs := f.pushLand10049(f.opp, true)
	theirsUpright := f.pushLand10049(f.opp, false)
	untap := f.targeting(t, FootprintStep{Kind: FootprintUntapUpToLands, N: 5})
	for _, c := range []struct {
		name          string
		id            uuid.UUID
		reads, writes bool
	}{
		{"my tapped land", mine, true, true},
		{"my untapped land", upright, true, false},
		{"an opponent's tapped land", theirs, true, true},
		{"an opponent's untapped land", theirsUpright, true, false},
		{"a creature", f.src, false, false},
	} {
		if untap.reads[c.id] != c.reads || untap.writes[c.id] != c.writes {
			t.Errorf("%s: reads %v, writes %v, want %v and %v", c.name, untap.reads[c.id], untap.writes[c.id], c.reads, c.writes)
		}
	}
	if !untap.optional || !untap.picks || !untap.emits[EventUntapCard] {
		t.Errorf("optional %v, picks %v, emits an untap %v: want a pick that untaps", untap.optional, untap.picks, untap.emits[EventUntapCard])
	}
	if footprintReveals(untap.steps) || !footprintDecides(untap.steps) {
		t.Error("the untap shows nothing hidden and is decided as it resolves")
	}
	land := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Land — Forest"}
	treasure := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Artifact — Treasure", TokenNonland: true, TokenUntapped: true}
	for _, c := range []struct {
		name string
		with triggerAccess
		want TriggerOrderReason
	}{
		{"a life gain", f.targeting(t, gainOne), ""},
		{"a draw (the pick is the batch's question)", f.targeting(t, drawOne), ""},
		{"a Treasure", f.targeting(t, treasure), ""},
		{"a land token, which joins the pick", f.targeting(t, land), TriggerOrderReasonReactor},
		{"a tap of an opponent's untapped land", f.targeting(t, FootprintStep{Kind: FootprintTapTargets}, theirsUpright), TriggerOrderReasonObjectTie},
		{"a destroy of an opponent's tapped land", f.targeting(t, FootprintStep{Kind: FootprintDestroyTargets}, theirs), TriggerOrderReasonObjectTie},
		{"a tap of a creature", f.targeting(t, FootprintStep{Kind: FootprintTapTargets}, f.src), ""},
	} {
		if r := f.conflict(untap, c.with); r != c.want {
			t.Errorf("beside %s: %q, want %q", c.name, r, c.want)
		}
	}
	// The pick is made as it resolves: a draw first can change it (#8572's
	// rule), a gain can't.
	if _, shows := optionalOrderShows([]triggerAccess{untap, f.targeting(t, drawOne)}); !shows {
		t.Error("beside a draw of mine: the pick reads as unchanged")
	}
	if _, shows := optionalOrderShows([]triggerAccess{untap, f.targeting(t, gainOne)}); shows {
		t.Error("beside a life gain: the pick reads as changed")
	}
}

// With its controller out of the game the step is refused.
func TestUntapUpToLandsRefusesALeftController(t *testing.T) {
	f := newCondFixture(t)
	f.me.Eliminated = true
	if _, ok := f.access(t, FootprintStep{Kind: FootprintUntapUpToLands, N: 5}); ok {
		t.Error("described for a controller who left the game")
	}
}
