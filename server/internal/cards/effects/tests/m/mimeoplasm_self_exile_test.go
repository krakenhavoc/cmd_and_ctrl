package testsm

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// CR 614.13a: "You can't choose the object that will become that permanent":
// a Mimeoplasm entering from a graveyard is not one of the two cards.

const copyA4Mimeoplasm = "55123455-d435-46d4-b0cd-0c1614343be2"

// Control: with two other creature cards the reanimated Mimeoplasm asks, and
// the two are offered.
func TestCopyA4AReanimatedMimeoplasmOffersTheOtherCreatureCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.AdvanceToMain(t, g)
	giant := effectstest.GraveyardCreature(opp, "Hill Giant", "Giant", 3, 3)
	wurm := effectstest.GraveyardCreature(me, "Craw Wurm", "Wurm", 6, 4)
	ooze := effectstest.PushCatalogGraveyardCard(me, "The Mimeoplasm", "Legendary Creature — Ooze", copyA4Mimeoplasm, 0, 0)
	effectstest.B30Reanimate(t, g, ooze, me.ID)
	p := effectstest.CopyPrompt(g)
	if p == nil {
		t.Fatal("no question for the reanimated Mimeoplasm")
	}
	if !slices.Contains(p.CopyOptions, giant) || !slices.Contains(p.CopyOptions, wurm) {
		t.Errorf("options %v lack one of the two other cards", p.CopyOptions)
	}
}

func TestCopyA4AReanimatedMimeoplasmCannotChooseItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.AdvanceToMain(t, g)
	effectstest.GraveyardCreature(opp, "Hill Giant", "Giant", 3, 3)
	effectstest.GraveyardCreature(me, "Craw Wurm", "Wurm", 6, 4)
	ooze := effectstest.PushCatalogGraveyardCard(me, "The Mimeoplasm", "Legendary Creature — Ooze", copyA4Mimeoplasm, 0, 0)
	effectstest.B30Reanimate(t, g, ooze, me.ID)
	p := effectstest.CopyPrompt(g)
	if p == nil {
		t.Fatal("no question for the reanimated Mimeoplasm")
	}
	if slices.Contains(p.CopyOptions, ooze) {
		t.Error("The Mimeoplasm is offered itself as a creature card to exile")
	}
}

// With one other creature card there are not two to exile, so nothing is asked.
func TestCopyA4AReanimatedMimeoplasmIsNotOneOfTheTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.AdvanceToMain(t, g)
	giant := effectstest.GraveyardCreature(opp, "Hill Giant", "Giant", 3, 3)
	ooze := effectstest.PushCatalogGraveyardCard(me, "The Mimeoplasm", "Legendary Creature — Ooze", copyA4Mimeoplasm, 0, 0)
	effectstest.B30Reanimate(t, g, ooze, me.ID)
	if p := effectstest.CopyPrompt(g); p != nil {
		t.Errorf("asked with options %v; the only other creature card is %s", p.CopyOptions, giant)
	}
}

// CR 614.13a reaches every card entering at the same time: with Storm of Souls
// bringing back its controller's whole graveyard, only another graveyard's
// cards are left to exile.
func TestCopyA4AMimeoplasmIsNotOfferedACardEnteringWithIt(t *testing.T) {
	for _, others := range []int{1, 2} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
		effectstest.AdvanceToMain(t, g)
		wurm := effectstest.GraveyardCreature(me, "Craw Wurm", "Wurm", 6, 4)
		ooze := effectstest.PushCatalogGraveyardCard(me, "The Mimeoplasm", "Legendary Creature — Ooze", copyA4Mimeoplasm, 0, 0)
		for i := 0; i < others; i++ {
			effectstest.GraveyardCreature(opp, "Hill Giant", "Giant", 3, 3)
		}
		effectstest.CastCatalogSpell(t, g, "Storm of Souls", "Sorcery", "7022ae9a-2589-493b-a050-a230fd02f80b", nil)
		effectstest.PassPriorityAroundTable(t, g)
		p := effectstest.CopyPrompt(g)
		if others == 1 {
			if p != nil {
				t.Errorf("asked with options %v; one other card is not two", p.CopyOptions)
			}
			if !g.Battlefield.Contains(wurm) || !g.Battlefield.Contains(ooze) {
				t.Error("the two did not both return")
			}
			continue
		}
		if p == nil {
			t.Fatal("not asked with two cards in another graveyard")
		}
		if len(p.CopyOptions) != 2 || slices.Contains(p.CopyOptions, wurm) || slices.Contains(p.CopyOptions, ooze) {
			t.Errorf("options %v, want only the opponent's two cards", p.CopyOptions)
		}
	}
}
