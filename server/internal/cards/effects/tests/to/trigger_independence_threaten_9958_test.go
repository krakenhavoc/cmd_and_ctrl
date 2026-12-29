package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_threaten_9958_test.go — #9958: Hideous Taskmaster's
// cast trigger ("gain control of up to one target creature each opponent
// controls until end of turn. Untap those creatures. They gain trample,
// haste, and annihilator 1") was a closure with no footprint, so beside
// Forsaken Monument's "you gain 2 life" (seed 15010803 T8 r9) it asked
// "The game can't yet compare". A steal and a life gain commute.

const forsakenMonument9958Oracle = "7777fab1-df3f-467f-b9e2-46dd2bd2166e"

// castTaskmasterBesideMonument casts Hideous Taskmaster with Forsaken
// Monument in play, picks `steal` for the first opponent's clause and
// nothing for the rest, and returns the why of a trigger-order prompt that
// opened before the stack settled, or "" when none did.
func castTaskmasterBesideMonument(t *testing.T, g *game.Game, me *game.Player, steal uuid.UUID) (why string) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Forsaken Monument", "Legendary Artifact", forsakenMonument9958Oracle, false)
	id := effectstest.PutInHand(me, game.Card{Name: "Hideous Taskmaster", TypeLine: "Creature — Eldrazi",
		OracleID: effectstest.HideousTaskmasterOracle, ManaCost: "{6}{R}", Power: 7, Toughness: 2})
	effectstest.ToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	picked := false
	for i := 0; i < 16; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch.TriggerOrderWhy
		}
		p := effectstest.LatestPickTarget(g, me.ID)
		if p == nil {
			break
		}
		var refs []game.TargetRef
		if !picked && effectstest.HasID(p.PickTargetCards, steal) {
			refs, picked = []game.TargetRef{{Kind: game.TargetCard, ID: steal}}, true
		}
		if err := g.ResolvePickTargets(p.ID, me.ID, refs); err != nil {
			t.Fatalf("ResolvePickTargets: %v", err)
		}
	}
	if !picked {
		t.Fatal("no target prompt offered the creature to steal")
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		return ch.TriggerOrderWhy
	}
	return ""
}

func TestTaskmasterStealBesideALifeGainDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.PushCatalogPermanent(g, opp.ID, "Bear", "Creature — Bear", "", false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	life := me.Life
	if why := castTaskmasterBesideMonument(t, g, me, bear); why != "" {
		t.Fatalf("asked for an order between the steal and the life gain: %q", why)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.AnnCard(t, g, bear)
	if c.Controller != me.ID || c.Tapped || !game.HasKeyword(&c, "haste") || len(game.AnnihilatorAmounts(&c)) != 1 {
		t.Errorf("the Bear: controller %s (want %s), tapped %v, haste %v, annihilator %v",
			c.Controller, me.ID, c.Tapped, game.HasKeyword(&c, "haste"), game.AnnihilatorAmounts(&c))
	}
	if me.Life != life+2 {
		t.Errorf("life %d -> %d, want +2 from the Monument", life, me.Life)
	}
}

// A creature with a triggered ability would watch for its new controller,
// which the check can't follow: stealing Zulaport Cutthroat still asks.
func TestTaskmasterStealOfACreatureWithATriggerStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	zulaport := effectstest.PushCatalogPermanent(g, opp.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	if castTaskmasterBesideMonument(t, g, me, zulaport) == "" {
		t.Fatal("no prompt for a steal of a creature with a triggered ability, want one")
	}
}
