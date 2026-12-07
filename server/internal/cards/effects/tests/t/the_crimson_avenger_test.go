package testst

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const crimsonAvengerOracle = "9a460790-2261-4ffa-b35d-5c3363b5845d"

func TestTheCrimsonAvengerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(crimsonAvengerOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%v caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

// crimsonAvengerScene: the opponent is active and casts a Lightning Bolt
// (mana value 1) at me; my library is `lib`, top first; I flash in the
// Avenger and target the Bolt; the trigger resolves.
func crimsonAvengerScene(t *testing.T, lib ...game.Card) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		me.Library.Cards = nil
		for i := len(lib) - 1; i >= 0; i-- {
			c := lib[i]
			c.Owner, c.Controller = me.ID, me.ID
			me.Library.PushTop(c)
		}
		g.Turn.ActiveSeat = 1
		g.Turn.PriorityHolder = 1
	})
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{effectstest.PlayerTarget(me.ID)})
	g.WithWriteLock(func() {
		g.Turn.PriorityHolder = 0
		// The test card carries no printed cost; the real one is {R}.
		for i := range g.Stack.Cards {
			if g.Stack.Cards[i].InstanceID == bolt {
				g.Stack.Cards[i].ManaCost = "{R}"
			}
		}
	})
	avenger := effectstest.CastFromSeat(t, g, me, "The Crimson Avenger", "Legendary Creature — Human Wizard", crimsonAvengerOracle, nil)
	effectstest.PassUntilOnBattlefield(t, g, avenger)
	effectstest.PickCard(t, g, me.ID, bolt)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp
}

func crimsonCard(name, typeLine, cost, oracle string) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle}
}

// The first card sharing the Bolt's mana value (1) is cast for free and must
// be: the decline is refused. The cards revealed before it are shuffled back.
func TestTheCrimsonAvengerCastsTheFirstCardSharingAManaValue(t *testing.T) {
	bears := crimsonCard("Grizzly Bears", "Creature — Bear", "{1}{G}", effectstest.SocB7GrizzlyBearsOracle)
	forest := crimsonCard("Forest", "Basic Land — Forest", "", "")
	bolt2 := crimsonCard("Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle)
	under := crimsonCard("Grizzly Bears", "Creature — Bear", "{1}{G}", effectstest.SocB7GrizzlyBearsOracle)
	g, me, opp := crimsonAvengerScene(t, bears, forest, bolt2, under)
	c := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, bolt2.InstanceID)
	if !c.MustCast {
		t.Fatal("the cast is offered as a may")
	}
	if err := g.ResolvePendingChoice(c.ID, me.ID, nil); !errors.Is(err, game.ErrResolutionCastRequired) {
		t.Fatalf("declining: %v, want ErrResolutionCastRequired", err)
	}
	life := opp.Life
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, bolt2.InstanceID, game.CastSpellParams{
		Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)},
	}); err != nil {
		t.Fatalf("the free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-3)
	}
	if me.Library.Size() != 3 {
		t.Errorf("library has %d cards, want the 3 not cast", me.Library.Size())
	}
	for _, id := range []uuid.UUID{bears.InstanceID, forest.InstanceID, under.InstanceID} {
		if !me.Library.Contains(id) {
			t.Errorf("card %s left the library", id)
		}
	}
}

// With no card of that mana value, nothing is cast and the library is
// shuffled whole.
func TestTheCrimsonAvengerFindsNothingAndShuffles(t *testing.T) {
	bears := crimsonCard("Grizzly Bears", "Creature — Bear", "{1}{G}", effectstest.SocB7GrizzlyBearsOracle)
	forest := crimsonCard("Forest", "Basic Land — Forest", "", "")
	g, me, _ := crimsonAvengerScene(t, bears, forest)
	if c := effectstest.ResolutionCastOfferFor(g, me.ID); c != nil {
		t.Fatal("a cast was offered with no card of that mana value")
	}
	if me.Library.Size() != 2 {
		t.Errorf("library has %d cards, want 2", me.Library.Size())
	}
}

// "target spell an opponent controls": my own spell is not a legal target.
func TestTheCrimsonAvengerCannotTargetMyOwnSpell(t *testing.T) {
	spec, _ := effects.Lookup(crimsonAvengerOracle)
	ts := spec.Triggered[0].Targets
	if ts == nil || ts.CardOK == nil {
		t.Fatal("the enters trigger has no target spec")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := game.Card{Name: "Opt", TypeLine: "Instant", Controller: me.ID, Owner: me.ID}
	theirs := game.Card{Name: "Opt", TypeLine: "Instant", Controller: opp.ID, Owner: opp.ID}
	if ts.CardOK(g, me.ID, mine, game.ZoneStack) {
		t.Error("my own spell is a legal target")
	}
	if !ts.CardOK(g, me.ID, theirs, game.ZoneStack) {
		t.Error("an opponent's spell is not a legal target")
	}
}
