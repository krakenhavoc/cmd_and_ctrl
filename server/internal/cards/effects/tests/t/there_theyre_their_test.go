package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const thereOracle = "a865ed92-d1aa-416a-b8cd-d4cef11b0fef"

func TestThereTheyreTheirIsFullWithNoCaveats(t *testing.T) {
	for key, name := range map[string]string{thereOracle: "There", thereOracle + "#1": "They're", thereOracle + "#2": "Their"} {
		spec, ok := effects.Lookup(key)
		if !ok {
			t.Errorf("%s (%s) is not registered", name, key)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", key, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// thereCard puts the three-halved card in p's hand, as the importer settles
// it.
func thereCard(p *game.Player) uuid.UUID {
	return effectstest.S39Split(p, thereOracle, "hand",
		game.Face{Name: "There", TypeLine: "Instant — Lesson", ManaCost: "{U}", Colors: []string{"U"},
			OracleText: "Exile target creature you control, then return it to the battlefield under its owner's control."},
		game.Face{Name: "They're", TypeLine: "Instant — Lesson", ManaCost: "{1}{U}", Colors: []string{"U"},
			OracleText: "Up to three target creatures can't be blocked this turn."},
		game.Face{Name: "Their", TypeLine: "Instant — Lesson", ManaCost: "{2}{U}", Colors: []string{"U"},
			OracleText: "Target opponent gains control of target creature you control."},
	)
}

// CR 709.4 over three halves: in hand the card has all three names, the
// mana value of all three costs and every half's type; each half is a face
// it may be cast as (CR 709.3).
func TestThereTheyreTheirIsOneCardOfThreeHalves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := thereCard(me)
	c, ok := effectstest.HandCardByID(g, me, id)
	if !ok {
		t.Fatal("not in hand")
	}
	if !game.IsSplitCard(c) {
		t.Fatal("a three-halved split card is not a split card")
	}
	if c.Name != "There // They're // Their" || c.ManaValue() != 6 || c.TypeLine != "Instant — Lesson" {
		t.Errorf("in hand: %q, mana value %d, %q", c.Name, c.ManaValue(), c.TypeLine)
	}
	if !game.HasName(c, "Their") || !game.HasName(c, "There") {
		t.Error("a half's name is not one of the card's names")
	}
	if faces := c.CastableFaces(); len(faces) != 3 {
		t.Errorf("castable faces %v, want all three", faces)
	}
}

// They're: up to three target creatures can't be blocked this turn; the
// card is whole again in the graveyard.
func TestTheyreMakesThreeCreaturesUnblockable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	var bears []uuid.UUID
	for _, n := range []string{"A", "B", "C", "D"} {
		bears = append(bears, effectstest.B12Creature(g, me.ID, "Bear "+n, "Creature — Bear", 2, 2))
	}
	blocker := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	id := thereCard(me)
	effectstest.FloatForTest(g, me, "CU")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Face: 1, Targets: effectstest.CardRefs(bears[:3]...)}); err != nil {
		t.Fatalf("cast They're: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if top, err := me.Graveyard.Top(); err != nil || top.Name != "There // They're // Their" {
		t.Errorf("graveyard top %q, want the whole card", top.Name)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, b := range bears {
		if err := g.DeclareAttacker(b, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	for _, b := range bears[:3] {
		if effectstest.BlockRefusal(t, g, blocker, b) == "" {
			t.Errorf("%s was blockable", b)
		}
	}
	if got := effectstest.BlockRefusal(t, g, blocker, bears[3]); got != "" {
		t.Errorf("the fourth creature was refused a block: %q", got)
	}
}

// Their: target opponent gains control of target creature you control, for
// good; a creature you don't control is not a legal target.
func TestTheirGivesYourCreatureToAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	id := thereCard(me)
	effectstest.FloatForTest(g, me, "CCU")
	bad := []game.TargetRef{effectstest.PlayerRef(opp.ID), effectstest.CardRefs(theirs)[0]}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Face: 2, Targets: bad}); err == nil {
		t.Fatal("Their targeted a creature I don't control")
	}
	targets := []game.TargetRef{effectstest.PlayerRef(opp.ID), effectstest.CardRefs(mine)[0]}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Face: 2, Targets: targets}); err != nil {
		t.Fatalf("cast Their: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, mine)
	if !ok || c.Controller != opp.ID {
		t.Errorf("Mine is controlled by %v, want the opponent", c.Controller)
	}
}

// There: exile target creature you control, then return it under its
// owner's control; it comes back as a new object.
func TestThereFlickersYourCreatureToItsOwner(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	stolen := effectstest.B12Creature(g, opp.ID, "Stolen", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, stolen).Controller = me.ID })
	id := thereCard(me)
	effectstest.FloatForTest(g, me, "U")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Face: 0, Targets: effectstest.CardRefs(stolen)}); err != nil {
		t.Fatalf("cast There: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.NamedOnBattlefield(g, "Stolen", opp.ID) != 1 {
		t.Error("the creature did not return under its owner's control")
	}
	if _, ok := effectstest.BattlefieldCard(g, stolen); ok {
		t.Error("the creature did not leave and return as a new object")
	}
}
