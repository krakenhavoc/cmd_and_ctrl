package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// face_down_labels_test.go — #7407, CR 708.5. A face-down permanent's
// name is its controller's to look at, so a move label offered to any
// other seat must not carry it: the view hides it (name "",
// face_down), and the label travels to the same seat as its
// legal_moves. The case: judged38, seed 1381303, turn 16, where seat 1
// was offered "Block Nature's Lore with Kynaios and Tiro of Meletis"
// against a manifested Nature's Lore.

// faceDownCard puts a manifested card on p's battlefield that only p
// may look at, the way the engine leaves one (ADR 0069 decision 6).
func faceDownCard(g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
	id := battlefieldCard(g, p, game.Card{Name: name, TypeLine: typeLine})
	c := &g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
	if c.InstanceID != id {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				c = &g.Battlefield.Cards[i]
			}
		}
	}
	c.FaceDown = true
	c.FaceDownKind = game.FaceDownManifested
	c.KnownBy = map[uuid.UUID]bool{p.ID: true}
	return id
}

func labelsNaming(moves []legal.Move, name string) []string {
	var out []string
	for _, m := range moves {
		if strings.Contains(m.Label, name) {
			out = append(out, m.Label)
		}
	}
	return out
}

func TestABlockAtAFaceDownAttackerDoesNotNameIt(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	def := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(me)
	clearHand(def)
	hidden := faceDownCard(g, me, "Nature's Lore", "Sorcery")
	freshCreature(g, def, "Kami of the Crescent Moon")
	advanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(hidden, def.ID); err != nil {
		t.Fatal(err)
	}
	advanceTo(t, g, game.StepDeclareBlockers)

	moves := legal.EnumerateFor(g, def.ID)
	dispatchAll(t, g, def.ID, moves)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the defender's labels name the face-down attacker: %v", leaked)
	}
	want := "Block a face-down creature with Kami of the Crescent Moon"
	if got := labelsNaming(moves, want); len(got) != 1 {
		t.Fatalf("want one %q, got %v", want, labels(moves))
	}
}

func TestARequiredBlockAtAFaceDownAttackerDoesNotNameIt(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	def := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(me)
	clearHand(def)
	hidden := faceDownCard(g, me, "Nature's Lore", "Sorcery")
	lure(t, g, hidden)
	freshCreature(g, def, "Wall One")
	freshCreature(g, def, "Wall Two")
	advanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(hidden, def.ID); err != nil {
		t.Fatal(err)
	}
	advanceTo(t, g, game.StepDeclareBlockers)

	moves := legal.EnumerateFor(g, def.ID)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the defender's labels name the face-down attacker: %v", leaked)
	}
	if got := labelsNaming(moves, "Block as required: a face-down creature with"); len(got) != 1 {
		t.Fatalf("want one required block at the face-down creature, got %v", labels(moves))
	}
}

func TestATargetedCastAtAFaceDownCreatureDoesNotNameIt(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	clearHand(active)
	bolt := handCard(active, game.Card{
		Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}",
		Colors: []string{"R"}, OracleID: oracleLightningBolt,
	})
	battlefieldCard(g, active, basic("Mountain", "Mountain"))
	faceDownCard(g, opp, "Nature's Lore", "Sorcery")
	advanceTo(t, g, game.StepPrecombatMain)

	moves := legal.EnumerateFor(g, active.ID)
	dispatchAll(t, g, active.ID, moves)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the caster's labels name the opponent's face-down creature: %v", leaked)
	}
	n := 0
	for _, m := range moves {
		if m.Source == bolt && strings.Contains(m.Label, "targeting a face-down creature") {
			n++
		}
	}
	if n == 0 {
		t.Fatalf("no Bolt at the face-down creature, labelled as one: %v", labels(moves))
	}
}

// TestTheControllerStillSeesItsFaceDownAttackersName: the controller
// may look at its own face-down permanent (CR 708.5), so its attack is
// labelled with the name, as the view shows it.
func TestTheControllerStillSeesItsFaceDownAttackersName(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	clearHand(me)
	faceDownCard(g, me, "Nature's Lore", "Sorcery")
	advanceTo(t, g, game.StepDeclareAttackers)
	if got := labelsNaming(legal.EnumerateFor(g, me.ID), "with Nature's Lore"); len(got) == 0 {
		t.Fatal("the controller's attack lost its own card's name")
	}
}

// TestADamageSplitDoesNotNameAFaceDownBlocker: the attacker dividing
// damage among blockers (CR 510.1c) is told what takes it, and a
// face-down blocker it may not look at is the public object.
func TestADamageSplitDoesNotNameAFaceDownBlocker(t *testing.T) {
	g, me, ids := blockedCombat(t, 6, 6, nil, [][2]int{{2, 2}, {3, 3}})
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == ids[0] {
			c.Name = "Nature's Lore"
			c.TypeLine = "Sorcery"
			c.FaceDown = true
			c.FaceDownKind = game.FaceDownManifested
			c.KnownBy = map[uuid.UUID]bool{c.Controller: true}
		}
	}
	moves := assignmentMoves(t, g, me)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the attacker's damage splits name the face-down blocker: %v", leaked)
	}
	if got := labelsNaming(moves, "to a face-down creature"); len(got) == 0 {
		t.Fatalf("no split names the face-down blocker as one: %v", labels(moves))
	}
}
