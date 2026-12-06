package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f243_test.go — GAP7 batch f243 (#6479), through the real catalog.

const f243Zirl = "089390fe-d521-4d96-8aec-4008a15901f7"

func TestF243ZirlIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(f243Zirl)
	if !ok || spec.Name != "The Zassacre Zirl" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v as %q (%v, caveats %v)", ok, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func f243Commander(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	id := effectstest.DcSeed(g, owner, name, "Legendary Creature — Human", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].IsCommander = true
			}
		}
	})
	return id
}

func f243Designated(g *game.Game, id uuid.UUID) bool {
	c, ok := g.LookupCardForEffect(id)
	return ok && c.IsCommander
}

// f243CastAndTarget casts the Zirl from hand and picks `victim` for its
// enters trigger, then resolves it.
func f243CastAndTarget(t *testing.T, g *game.Game, me *game.Player, victim uuid.UUID) {
	t.Helper()
	effectstest.Msc17Play(t, g, me, game.Card{Name: "The Zassacre Zirl", TypeLine: "Legendary Creature — Human Assassin",
		OracleID: f243Zirl, Power: 4, Toughness: 4})
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("cast: no target prompt for the enters trigger")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: victim}); err != nil {
		t.Fatalf("pick the commander: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF243ZirlDestroysAnOpponentsCommanderAndStripsAPartner(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	victim := f243Commander(g, opp.ID, "Victim")
	partner := game.NewCard("Their Partner", opp.ID)
	partner.TypeLine, partner.IsCommander = "Legendary Creature — Human", true
	opp.Command.PushTop(partner)
	f243CastAndTarget(t, g, me, victim)
	if g.Battlefield.Contains(victim) {
		t.Fatal("the commander was not destroyed")
	}
	if f243Designated(g, victim) {
		t.Error("with two commanders the destroyed card stayed a commander")
	}
	if !f243Designated(g, partner.InstanceID) {
		t.Error("the other commander lost its designation")
	}
}

func TestF243ZirlLeavesASoleCommanderDesignated(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	victim := f243Commander(g, opp.ID, "Victim")
	f243CastAndTarget(t, g, me, victim)
	if !f243Designated(g, victim) {
		t.Error("a sole commander stopped being a commander")
	}
}

func TestF243ZirlDoesNotTriggerWhenPutOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	victim := f243Commander(g, opp.ID, "Victim")
	effectstest.PushCatalogPermanent(g, me.ID, "The Zassacre Zirl", "Legendary Creature — Human Assassin", f243Zirl, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(victim) {
		t.Error("an uncast Zirl destroyed a commander")
	}
}

func TestF243ZirlDrawsWhenAnotherCommanderDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "The Zassacre Zirl", "Legendary Creature — Human Assassin", f243Zirl, false)
	cmdr := f243Commander(g, opp.ID, "Doomed")
	plain := effectstest.DcSeed(g, opp.ID, "Plain", "Creature — Bear", "", 1, 1)
	hand := me.Hand.Size()
	effectstest.DealDamageTo(t, g, plain, plain, 5)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Error("a noncommander dying drew a card")
	}
	effectstest.DealDamageTo(t, g, cmdr, cmdr, 5)
	effectstest.AnswerCommanderReturn(t, g, opp.ID, false) // it died first (CR 903.9a)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d when another commander died, want 1", got)
	}
}
