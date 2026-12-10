package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f234_vanguards_test.go — the Vanguard set's vanguards of batch f234
// (S82 #6479, seam S7-20, ADR 0232), each played from its real catalog
// entry while it sits in its owner's command zone.
//
//	902.7  Any abilities of a face-up vanguard card in the command zone
//	       function from that zone.

const (
	f234Oracle     = "cfb8a8cc-293a-4b78-8ae8-5bdbfb61f5a6"
	f234Orim       = "15cdb923-a838-40ff-b2f8-bb00f62bf63d"
	f234Rofellos   = "b4856455-f979-4b08-afff-1c421d803211"
	f234Selenia    = "927aeb03-6491-4c3f-b01b-2a96b0ce6707"
	f234Serra      = "afb96e29-17e2-4621-b563-8d06cb137e11"
	f234SidarKondo = "3aac9724-241f-4a54-806c-a6d3e8cf24ea"
	f234Sisay      = "63ddd795-b876-4546-a405-7154625d4b4c"
	f234SliverQ    = "2c3b4dfb-8e5d-497f-b681-a86192314edc"
	f234Squee      = "57bb0d6f-0b3b-4745-b430-7472ca36adf3"
	f234Starke     = "0c668c8f-4eaf-46d1-97d5-3b91040ef9bd"
)

func TestGap7F234VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f234Oracle:     "Oracle",
		f234Orim:       "Orim",
		f234Rofellos:   "Rofellos",
		f234Selenia:    "Selenia",
		f234Serra:      "Serra",
		f234SidarKondo: "Sidar Kondo",
		f234Sisay:      "Sisay",
		f234SliverQ:    "Sliver Queen, Brood Mother",
		f234Squee:      "Squee",
		f234Starke:     "Starke",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "Creatures you control have reach / vigilance / haste." — its owner's
// creatures only.
func TestGap7F234KeywordVanguardsGrantTheirOwnersCreatures(t *testing.T) {
	for _, c := range []struct{ oracle, kw string }{
		{f234Orim, "reach"}, {f234Selenia, "vigilance"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		if effectstest.HasKeywordOnBattlefield(t, g, mine, c.kw) {
			t.Fatalf("%s: a Bear has %s before the vanguard", c.kw, c.kw)
		}
		effectstest.GiveVanguard(t, g, me, c.oracle, 0, 0)
		if !effectstest.HasKeywordOnBattlefield(t, g, mine, c.kw) {
			t.Errorf("%s: my creature lacks it", c.kw)
		}
		if effectstest.HasKeywordOnBattlefield(t, g, theirs, c.kw) {
			t.Errorf("%s: an opponent's creature has it", c.kw)
		}
	}
}

// "Creatures you control get +0/+2."
func TestGap7F234SerraGivesYourCreaturesPlusZeroPlusTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f234Serra, 1, 1)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 2 || tough != 4 {
		t.Errorf("my Bear is %d/%d, want 2/4", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("their Bear is %d/%d, want 2/2", p, tough)
	}
}

// "Your opponents play with their hands revealed."
func TestGap7F234SqueeRevealsOpponentsHands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f234Squee, 3, -4)
	if got := effectstest.HrRevealed(g, me.ID); len(got) != 0 {
		t.Errorf("my own hand is revealed by %v", got)
	}
	for _, p := range g.Seats[1:] {
		if got := effectstest.HrRevealed(g, p.ID); len(got) != 1 || got[0] != "Squee" {
			t.Errorf("opponent %s: revealed by %v, want [Squee]", p.Name, got)
		}
	}
}

// "Whenever you tap a land for mana, add one mana of any type that land
// produced." — its owner's lands only.
func TestGap7F234SisayDoublesYourLandMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f234Sisay, -2, -3)
	mine := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.TapForMana(t, g, me.ID, mine)
	if got := effectstest.SortedPool(me); len(got) != 2 || got[0] != "G" || got[1] != "G" {
		t.Errorf("my pool = %v, want {G}{G}", got)
	}
	theirs := effectstest.SeedLand(g, opp.ID, "Forest", "Basic Land — Forest", "")
	effectstest.TapForMana(t, g, opp.ID, theirs)
	if got := effectstest.SortedPool(opp); len(got) != 1 {
		t.Errorf("an opponent's pool = %v, want a single {G}", got)
	}
}

// "{3}: Target creature gets +3/+3 until end of turn." — any creature.
func TestGap7F234SidarKondoPumpsAnyCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f234SidarKondo, -1, 12)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	params := game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs)}
	effectstest.B06AddMana(me, "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, params); err == nil {
		t.Fatal("activated for {2}")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "R", "R", "R")
	if err := g.ActivateCatalogAbility(opp.ID, v, 0, params); err == nil {
		t.Fatal("an opponent activated my vanguard")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, params)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 5 || tough != 5 {
		t.Errorf("the Bear is %d/%d, want 5/5", p, tough)
	}
}

// "{3}: Create a 1/1 colorless Sliver creature token."
func TestGap7F234SliverQueenMakesASliver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f234SliverQ, 0, 8)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for {2}")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "R", "R", "R")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Sliver", me.ID); n != 1 {
		t.Fatalf("%d Sliver tokens, want 1", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Sliver" && c.Controller == me.ID {
			if p, tough := effectstest.EffectivePTOf(t, g, c.InstanceID); p != 1 || tough != 1 {
				t.Errorf("the token is %d/%d, want 1/1", p, tough)
			}
		}
	}
}

// "{0}: Untap target attacking creature you control and remove it from
// combat."
func TestGap7F234OracleUntapsAndRemovesAnAttackerFromCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f234Oracle, 1, 9)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	home := effectstest.B12Creature(g, me.ID, "Home Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	if !effectstest.AttackingNow(g, bear) {
		t.Fatal("the Bear is not attacking")
	}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(home)}); err == nil {
		t.Fatal("a creature that is not attacking was a legal target")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.AttackingNow(g, bear) {
		t.Error("the Bear is still attacking")
	}
	c, _ := g.LookupCardForEffect(bear)
	if c.Tapped {
		t.Error("the Bear is still tapped")
	}
}

// "Whenever a creature you control dies, draw a card."
func TestGap7F234RofellosDrawsWhenYourCreatureDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f234Rofellos, -2, 4)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	before := effectstest.HandCount(g, me)
	effectstest.B27Kill(g, theirs)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandCount(g, me); got != before {
		t.Fatalf("an opponent's creature dying drew %d", got-before)
	}
	effectstest.B27Kill(g, mine)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandCount(g, me); got != before+1 {
		t.Errorf("hand %d → %d, want +1", before, got)
	}
}

// "At the beginning of your draw step, you may draw an additional card. If
// you do, put a card from your hand on the bottom of your library."
func TestGap7F234StarkeDrawsThenTucksACard(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[1]
		effectstest.GiveVanguard(t, g, me, f234Starke, 0, -2)
		effectstest.SeedLibrary(me, "Top1", "Top2", "Top3", "Top4", "Top5")
		before := effectstest.HandCount(g, me)
		libBefore := me.Library.Size()
		effectstest.AdvanceToDrawStepOf(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerMayChoice(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		if yes {
			pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
			if pick == nil {
				t.Fatal("no card was asked for the bottom of the library")
			}
			var tucked uuid.UUID
			g.ReadSnapshot(func() { tucked = me.Hand.Cards[0].InstanceID })
			if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{tucked}); err != nil {
				t.Fatalf("ResolveChooseCards: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			// Two draws, one card back: hand +1, library -1 net of the step's draw.
			if got := effectstest.HandCount(g, me); got != before+1 {
				t.Errorf("yes: hand %d → %d, want +1 net (draw step draw, extra draw, one tucked)", before, got)
			}
			if got := me.Library.Size(); got != libBefore-1 {
				t.Errorf("yes: library %d → %d, want -1 net", libBefore, got)
			}
		} else {
			if got := effectstest.HandCount(g, me); got != before+1 {
				t.Errorf("no: hand %d → %d, want +1 (the step's own draw only)", before, got)
			}
			if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick != nil {
				t.Error("no: a card was asked for the bottom after declining")
			}
		}
	}
}
