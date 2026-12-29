package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The look25 window: curated table 3, seed 2525203 (develop 9c5cdc3a5),
// round 8. izzet-spellslinger (seat 0) declares attackers with seven
// flying 1/1 Bird Illusions, two flying Drakes and Talrand (no flying).
// heuristic3 is on 4 with a 1/1 flying Thopter, Sai, Vedalken Archmage
// and Wurmcoil Engine (deathtouch, lifelink); heuristic1 is on 35.

func withoutPushStarvesLifelink() Config {
	c := DefaultConfig()
	c.PushStarvesLifelink = false
	return c
}

// TestTheFliersKillPastAWurmcoilWithNothingToBlock: with the switch the
// first attacker goes all-in at the seat on 4; without it, at the seat
// on 35, because Talrand handed Wurmcoil a block worth 6 life.
func TestTheFliersKillPastAWurmcoilWithNothingToBlock(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look25-fliers-past-wurmcoil.json.gz")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; !strings.HasPrefix(got, "Attack heuristic3 with") || strings.Contains(got, "Talrand") || !strings.HasPrefix(d.Reason, "attack: all-in for the kill") {
		t.Fatalf("on: picked %q (%s), want a flier all-in at heuristic3", got, d.Reason)
	}
	d, err = NewWithConfig(withoutPushStarvesLifelink()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; !strings.HasPrefix(got, "Attack heuristic1 with") {
		t.Fatalf("off: picked %q (%s), want the old attack at heuristic1", got, d.Reason)
	}
}

// TestTalrandIsNotSentAtTheStarvedKill: Talrand, the one attacker
// Wurmcoil can block, is left out of the push at heuristic3, and the
// fliers are not.
func TestTalrandIsNotSentAtTheStarvedKill(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look25-fliers-past-wurmcoil.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var def *SeatEval
	for _, o := range st.opps {
		if o.Life == 4 {
			def = o
		}
	}
	if def == nil || !p.lethalPush(st, def) {
		t.Fatal("want a push at the seat on 4")
	}
	if p.lethalPushFrom(st, def, nil, false) {
		t.Fatal("the whole swing kills without starving: the window no longer tests anything")
	}
	talrand, flier := 0, 0
	for _, c := range st.bf {
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		switch {
		case c.Name == "Talrand, Sky Summoner":
			if !p.feedsStarvedKill(st, def, c) {
				t.Error("Talrand would be sent at the starved kill")
			}
			talrand++
		case hasKeyword(c, "flying"):
			if p.feedsStarvedKill(st, def, c) {
				t.Errorf("%s left out of the kill", c.Name)
			}
			flier++
		}
	}
	if talrand != 1 || flier == 0 {
		t.Fatalf("found %d Talrand and %d fliers", talrand, flier)
	}
}

// TestStarveLifelinkKeepsDeclaredAttackers: an attacker already declared
// stays in the count, and a seat with no lifelink blocker is unchanged.
func TestStarveLifelinkKeepsDeclaredAttackers(t *testing.T) {
	st := &state{me: "me"}
	wurm := &protocol.CardView{InstanceID: "w", Name: "Wurmcoil Engine", Controller: "them", TypeLine: "Artifact Creature — Phyrexian Wurm", Power: 6, Toughness: 6, Abilities: []string{"deathtouch", "lifelink"}}
	bear := &protocol.CardView{InstanceID: "b", Name: "Bear", Controller: "me", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	bird := &protocol.CardView{InstanceID: "f", Name: "Bird", Controller: "me", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Abilities: []string{"flying"}}
	got, ok := starveLifelink(st, "them", []*protocol.CardView{bear, bird}, []*protocol.CardView{wurm})
	if !ok || len(got) != 1 || got[0] != bird {
		t.Fatalf("starved %v %v, want the Bird alone", names(got), ok)
	}
	declared := *bear
	declared.AttackingTarget = "them"
	if got, ok := starveLifelink(st, "them", []*protocol.CardView{&declared, bird}, []*protocol.CardView{wurm}); ok || len(got) != 2 {
		t.Fatalf("with the Bear declared: %v %v, want both kept", names(got), ok)
	}
	plain := *wurm
	plain.Abilities = []string{"deathtouch"}
	if _, ok := starveLifelink(st, "them", []*protocol.CardView{bear, bird}, []*protocol.CardView{&plain}); ok {
		t.Fatal("no lifelink blocker, but attackers were left out")
	}
}

func names(cs []*protocol.CardView) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}
