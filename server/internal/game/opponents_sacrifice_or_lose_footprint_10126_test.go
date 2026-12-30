package game

import (
	"testing"

	"github.com/google/uuid"
)

// opponents_sacrifice_or_lose_footprint_10126_test.go — #10126:
// Fandaniel, Telophoroi Ascian's "each opponent may sacrifice a nontoken
// creature … each who doesn't loses 2 life for each instant and sorcery card
// in your graveyard".

func (f condFixture) push10126(p *Player, typeLine string, token bool) uuid.UUID {
	id := uuid.New()
	if token {
		typeLine = "Token " + typeLine
	}
	c := Card{InstanceID: id, Name: "Probe", TypeLine: typeLine, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID}
	f.g.Battlefield.PushTop(c)
	return id
}

func TestOpponentsSacrificeOrLoseReadsTheirNontokenPermanents(t *testing.T) {
	f := newCondFixture(t)
	for i := 0; i < 3; i++ {
		f.me.Graveyard.PushTop(Card{InstanceID: uuid.New(), Name: "Spent", TypeLine: "Instant", Owner: f.me.ID, Controller: f.me.ID})
	}
	theirBear := f.push10126(f.opp, "Creature — Bear", false)
	theirToken := f.push10126(f.opp, "Creature — Wizard", true)
	theirRock := f.push10126(f.opp, "Artifact", false)
	myBear := f.push10126(f.me, "Creature — Bear", false)
	step := FootprintStep{Kind: FootprintOpponentsSacrificeNontokenOrLose, N: 2}
	a := f.targeting(t, step)
	for _, c := range []struct {
		name          string
		id            uuid.UUID
		reads, writes bool
	}{
		{"their nontoken creature", theirBear, true, true},
		{"their creature token", theirToken, false, false},
		{"their noncreature", theirRock, true, false},
		{"my creature", myBear, false, false},
	} {
		if a.reads[c.id] != c.reads || a.writes[c.id] != c.writes {
			t.Errorf("%s: reads %v, writes %v, want %v and %v", c.name, a.reads[c.id], a.writes[c.id], c.reads, c.writes)
		}
	}
	if got := a.lifeLoss[f.opp.ID]; got != 6 {
		t.Errorf("the opponent's loss %d, want 2 for each of 3", got)
	}
	if a.lifeLoss[f.me.ID] != 0 {
		t.Error("the controller loses life")
	}
	if !a.optional || !a.spellCountReads || !a.emits[EventSacrifice] {
		t.Errorf("optional %v, reads the graveyard %v, sacrifices %v", a.optional, a.spellCountReads, a.emits[EventSacrifice])
	}
	if footprintReveals(a.steps) || !footprintDecides(a.steps) {
		t.Error("the step shows nothing hidden and is decided as it resolves")
	}
	treasure := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Artifact — Treasure", TokenNonland: true, TokenUntapped: true}
	for _, c := range []struct {
		name string
		with triggerAccess
		want bool
	}{
		{"a Treasure of mine", f.targeting(t, treasure), false},
		{"a draw", f.targeting(t, drawOne), false},
		{"a destroy of their Bear", f.targeting(t, FootprintStep{Kind: FootprintDestroyTargets}, theirBear), true},
		{"a pump of their Bear", f.targeting(t, FootprintStep{Kind: FootprintPumpTargets, N: 1}, theirBear), true},
	} {
		if r := f.conflict(a, c.with); (r != "") != c.want {
			t.Errorf("beside %s: %q, want a conflict %v", c.name, r, c.want)
		}
	}
	if _, shows := optionalOrderShows([]triggerAccess{a, f.targeting(t, drawOne)}); !shows {
		t.Error("beside a draw: the decision reads as unchanged")
	}
	if _, shows := optionalOrderShows([]triggerAccess{a, f.targeting(t, treasure)}); shows {
		t.Error("beside a Treasure: the decision reads as changed")
	}
}

// A creature card another item returns under an opponent, or a control
// change, can join the choice; a token entering under one can't.
func TestOpponentsSacrificeOrLoseSeesANontokenEnterUnderAnOpponent(t *testing.T) {
	f := newCondFixture(t)
	a := f.targeting(t, FootprintStep{Kind: FootprintOpponentsSacrificeNontokenOrLose, N: 2})
	entering := func(e footprintEntry) triggerAccess {
		x := newTriggerAccess(f.me.ID)
		x.emit(EventETB)
		x.entries = []footprintEntry{e}
		return x
	}
	theirs := entering(footprintEntry{controller: f.opp.ID})
	if !f.g.opponentNontokenSetGrowsLocked(&theirs, &a) {
		t.Error("a card entering under an opponent: no growth")
	}
	token := entering(footprintEntry{controller: f.opp.ID, token: true})
	if f.g.opponentNontokenSetGrowsLocked(&token, &a) {
		t.Error("a token entering under an opponent: growth")
	}
	control := newTriggerAccess(f.opp.ID)
	control.emit(EventControlChanged)
	if !f.g.opponentNontokenSetGrowsLocked(&control, &a) {
		t.Error("a control change: no growth")
	}
	mine := entering(footprintEntry{controller: f.me.ID})
	if f.g.opponentNontokenSetGrowsLocked(&mine, &a) {
		t.Error("a card entering under me: growth")
	}
}
