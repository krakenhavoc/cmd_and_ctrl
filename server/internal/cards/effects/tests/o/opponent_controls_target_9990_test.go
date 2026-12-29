package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponent_controls_target_9990_test.go — #9990: two rows wrote "an
// opponent controls" as "not you", so at a team table they reached a
// teammate's permanents (CR 102.3). Emperor seed 15330101: the player
// Bladegriff Prototype hit chose Gonti, the emperor of Bladegriff's own
// team, and it was destroyed.

const (
	o9990Bladegriff = "9fff90b6-98ef-4f78-b08d-7e46dfc03403"
	o9990SorrowPath = "5419eae0-3c12-4748-9cf8-d927752e527e"
)

// Bladegriff Prototype: the damaged player chooses among the nonland
// permanents of Bladegriff's controller's opponents, never its teammate's.
func TestBladegriffChoiceSkipsATeammatesPermanent(t *testing.T) {
	tables8732(t, func(t *testing.T, g *game.Game, _ map[uuid.UUID]uuid.UUID) {
		me := g.Seats[g.Turn.ActiveSeat]
		var opp, mate *game.Player
		for _, p := range g.Seats {
			switch {
			case p.ID == me.ID:
			case g.IsOpponent(me.ID, p.ID) && opp == nil:
				opp = p
			case !g.IsOpponent(me.ID, p.ID) && mate == nil:
				mate = p
			}
		}
		griff := effectstest.B12Push(g, me.ID, "Bladegriff Prototype", "Artifact Creature — Griffin", o9990Bladegriff, 3, 2)
		mine := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
		theirs := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
		var mates uuid.UUID
		if mate != nil {
			mates = effectstest.B12Permanent(g, mate.ID, "Teammate's Rock", "Artifact")
		}
		effectstest.DealCombatDamageToPlayer(g, griff, opp.ID, 3)
		p := effectstest.LatestPickTarget(g, opp.ID)
		if p == nil {
			t.Fatal("the damaged player was not asked to choose")
		}
		offered := map[uuid.UUID]bool{}
		for _, id := range p.PickTargetCards {
			offered[id] = true
		}
		if !offered[theirs] {
			t.Error("the damaged opponent's own rock was not offered")
		}
		if offered[mine] {
			t.Error("Bladegriff's controller's rock was offered")
		}
		if mate != nil && offered[mates] {
			t.Error("Bladegriff's controller's teammate's rock was offered: a teammate is not an opponent (CR 102.3)")
		}
		if g.TeamsInPlay() != (mate != nil) {
			t.Fatalf("teams in play %v, teammate found %v", g.TeamsInPlay(), mate != nil)
		}
	})
}

// Sorrow's Path: "target blocking creature controlled by an opponent". At
// a Two-Headed Giant table the defending team's two players each block;
// one of them may not pick the other's blockers, and the attacking team may.
func TestSorrowsPathFirstTargetIsAnOpponentsBlocker(t *testing.T) {
	on := true
	g, _ := table8732(t, 4, game.SettingsPatch{TwoHeadedGiant: &on})
	me := g.Seats[g.Turn.ActiveSeat]
	var defender, defenderMate *game.Player
	for _, p := range g.Seats {
		if g.IsOpponent(me.ID, p.ID) {
			if defender == nil {
				defender = p
			} else {
				defenderMate = p
			}
		}
	}
	a1 := effectstest.B12Creature(g, me.ID, "Attacker One", "Creature — Ogre", 4, 4)
	a2 := effectstest.B12Creature(g, me.ID, "Attacker Two", "Creature — Ogre", 4, 4)
	b1 := effectstest.B12Creature(g, defender.ID, "Blocker One", "Creature — Bear", 2, 5)
	b2 := effectstest.B12Creature(g, defender.ID, "Blocker Two", "Creature — Bear", 2, 5)
	effectstest.Pr7bAttack(t, g, defender.ID, a1, a2)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{b1: a1, b2: a2})

	spec, ok := effects.Lookup(o9990SorrowPath)
	if !ok || len(spec.Activated) == 0 || spec.Activated[0].Targets == nil {
		t.Fatal("Sorrow's Path is not registered with a target clause")
	}
	first := spec.Activated[0].Targets
	has := func(ids []uuid.UUID, want uuid.UUID) bool {
		for _, id := range ids {
			if id == want {
				return true
			}
		}
		return false
	}
	if got := g.SpecCandidatesForEffect(me.ID, first).Cards; !has(got, b1) || !has(got, b2) {
		t.Errorf("the attacking player can't pick the defenders' blockers: %v", got)
	}
	if got := g.SpecCandidatesForEffect(defenderMate.ID, first).Cards; has(got, b1) || has(got, b2) {
		t.Errorf("the blocker's teammate may pick its blockers (%d candidates): a teammate is not an opponent (CR 102.3)", len(got))
	}
}
