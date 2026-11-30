package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const enduringRenewalOracle = "47a080c4-ff04-4f52-aca0-2b8e4f4d931e"

func TestEnduringRenewalIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(enduringRenewalOracle)
	if !ok || spec.Name != "Enduring Renewal" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

func renewalTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Enduring Renewal", "Enchantment", enduringRenewalOracle, false)
	return g, me, opp
}

func drawEventsOf(g *game.Game, card interface{ String() string }) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventDrawCard && ev.CardID.String() == card.String() {
			n++
		}
	}
	return n
}

// A creature card on top goes to the graveyard and is not drawn; anything
// else is drawn. An opponent's draws are untouched.
func TestEnduringRenewalReplacesYourDraws(t *testing.T) {
	g, me, opp := renewalTable(t)
	bear := effectstest.TopOfLibrary(me, "Top Bear", "Creature — Bear", "{1}{G}")
	hand := me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.Graveyard.Contains(bear) || me.Hand.Size() != hand || drawEventsOf(g, bear) != 0 {
		t.Fatalf("a creature card on top: graveyard %v, hand %d (was %d), drawn %d", me.Graveyard.Contains(bear), me.Hand.Size(), hand, drawEventsOf(g, bear))
	}
	spell := effectstest.TopOfLibrary(me, "Top Spell", "Sorcery", "{1}")
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.Hand.Contains(spell) || drawEventsOf(g, spell) != 1 {
		t.Fatal("a noncreature card on top is drawn")
	}
	theirs := effectstest.TopOfLibrary(opp, "Their Bear", "Creature — Bear", "{1}{G}")
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !opp.Hand.Contains(theirs) {
		t.Fatal("an opponent's draw was replaced")
	}
}

// "Draw two": each card is revealed and judged in turn.
func TestEnduringRenewalJudgesEachCardOfADrawTwo(t *testing.T) {
	g, me, _ := renewalTable(t)
	spell := effectstest.TopOfLibrary(me, "Under", "Instant", "{U}")
	bear := effectstest.TopOfLibrary(me, "Over Bear", "Creature — Bear", "{1}{G}")
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 2); err != nil {
			t.Fatalf("draw two: %v", err)
		}
	})
	if !me.Graveyard.Contains(bear) || !me.Hand.Contains(spell) {
		t.Fatalf("bear to graveyard %v, instant to hand %v", me.Graveyard.Contains(bear), me.Hand.Contains(spell))
	}
}

// Play with your hand revealed: to every player, and only while it is on
// the battlefield. A creature you own that dies returns to your hand.
func TestEnduringRenewalRevealsYourHandAndReturnsDeadCreatures(t *testing.T) {
	g, me, opp := renewalTable(t)
	var mine, theirs []string
	g.WithWriteLock(func() {
		mine = g.HandRevealedLocked(me.ID)
		theirs = g.HandRevealedLocked(opp.ID)
	})
	if len(mine) == 0 || len(theirs) != 0 {
		t.Fatalf("revealed: mine %v, theirs %v", mine, theirs)
	}
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Grizzly Bears", "Creature — Bear", "", false)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, bear); err != nil {
		t.Fatalf("kill the bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bear) {
		t.Fatal("the dead creature was not returned to its owner's hand")
	}
}
