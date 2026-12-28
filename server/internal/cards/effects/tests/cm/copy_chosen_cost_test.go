package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.10: "If an effect of the copy refers to objects used to pay its
// costs, it uses the objects used to pay the costs of the original spell".

const (
	copyChosenLivingDestiny = "ba7be3e9-d240-4fed-943d-a405409b13b5"
	copyChosenDragonsFire   = "7237d607-2613-4786-96d6-55792c2e02b9"
)

// Living Destiny: "As an additional cost to cast this spell, reveal a creature
// card from your hand. You gain life equal to the revealed card's mana value."
func TestACopiedLivingDestinyReadsTheRevealedCard(t *testing.T) {
	for _, copied := range []bool{false, true} { // false is the control, passes today
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		reveal, id := uuid.New(), uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: reveal, Name: "Revealed", TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Living Destiny", TypeLine: "Instant", ManaCost: "{3}{G}", OracleID: copyChosenLivingDestiny, Owner: me.ID, Controller: me.ID})
		effectstest.FloatForTest(g, me, "CCCG")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, RevealIDs: []uuid.UUID{reveal}}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		life, want := me.Life, 3
		if copied {
			effectstest.CopyTheSpell(t, g, me, id)
			want = 6
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Life - life; got != want {
			t.Errorf("copied %v: gained %d life, want %d", copied, got, want)
		}
	}
}

// Dragon's Fire: "If you revealed a Dragon card or chose a Dragon as you cast
// this spell, Dragon's Fire deals damage equal to the power of that card or
// creature instead" of 3. The copy keeps that it was revealed and must keep
// which card.
func TestACopiedDragonsFireReadsTheChosenDragon(t *testing.T) {
	for _, copied := range []bool{false, true} { // false is the control, passes today
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 20)
		dragon, id := uuid.New(), uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: dragon, Name: "Test Dragon", TypeLine: "Creature — Dragon", ManaCost: "{5}{R}", Power: 7, Toughness: 7, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Dragon's Fire", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: copyChosenDragonsFire, Owner: me.ID, Controller: me.ID})
		effectstest.FloatForTest(g, me, "CR")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{
			Strict:        true,
			Targets:       []game.TargetRef{{Kind: game.TargetCard, ID: wall}},
			OptionalCosts: []int{0},
			RevealIDs:     []uuid.UUID{dragon},
		}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		want := 7
		if copied {
			effectstest.CopyTheSpell(t, g, me, id)
			want = 14
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.FindCardAnywhere(t, g, wall).DamageMarked; got != want {
			t.Errorf("copied %v: %d damage, want %d", copied, got, want)
		}
	}
}

// Celestial Reunion: "As an additional cost to cast this spell, you may choose
// a creature type and behold two creatures of that type." The type is a choice
// made as the spell was cast (CR 707.10), so the copy's search puts the Elf it
// finds onto the battlefield as the original's would.
func TestACopiedCelestialReunionKeepsTheBeheldType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elf := effectstest.B12Creature(g, me.ID, "Elf Scout", effectstest.ElfCreatureLine, 1, 1)
	inHand := effectstest.HandCard(me, "Elf Friend", effectstest.ElfCreatureLine)
	found := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: found, Name: "Elf Lord", TypeLine: effectstest.ElfCreatureLine, ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	spell, err := effectstest.CastWithTapParams(t, g, "Celestial Reunion", "Sorcery", effectstest.CelestialReunionCost, effectstest.CelestialReunionOracle, game.CastSpellParams{
		XValue: 2, OptionalCosts: []int{effectstest.BeholdOfferIdx}, BeholdType: "Elf", RevealIDs: []uuid.UUID{elf, inHand},
	})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.CopyTheSpell(t, g, me, spell)
	effectstest.CounterNow(t, g, spell)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, found)
	if !g.Battlefield.Contains(found) {
		t.Errorf("the Elf the copy found is not on the battlefield (in hand %v)", me.Hand.Contains(found))
	}
}
