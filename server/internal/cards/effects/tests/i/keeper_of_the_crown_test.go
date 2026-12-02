package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const keeperOracle = "8ba8b599-f724-4845-9169-81adf2aa6142"

func TestKeeperOfTheCrownIsRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{keeperOracle: "Keeper of the Crown", keeperOracle + "#1": "Coronation of the Wilds"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: spec = %+v, %v", name, spec, ok)
		}
	}
}

func keeperCard(owner uuid.UUID) game.Card {
	return effectstest.YsAAdventure(owner, keeperOracle,
		game.Face{Name: "Keeper of the Crown", TypeLine: "Creature — Human Noble", ManaCost: "{2}{L}", Power: 3, Toughness: 4},
		game.Face{Name: "Coronation of the Wilds", TypeLine: "Sorcery — Adventure", ManaCost: "{2}{G}"})
}

func keeperFloat(me *game.Player, legendary bool) {
	k := game.ManaSourceLand
	if legendary {
		k |= game.ManaSourceLegendary
	}
	for range 3 {
		me.ManaPool.AddMana(game.ManaToken{Color: "G", Source: uuid.New(), SourceKinds: k})
	}
}

// {L} is paid only by mana from a legendary source.
func TestKeeperOfTheCrownCostsManaFromALegendarySource(t *testing.T) {
	for _, legendary := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		keeper := keeperCard(me.ID)
		me.Hand.PushTop(keeper)
		keeperFloat(me, legendary)
		err := g.CastSpell(me.ID, keeper.InstanceID, game.CastSpellParams{Strict: true})
		if legendary && err != nil {
			t.Errorf("three green from legendary sources didn't pay {2}{L}: %v", err)
		}
		if !legendary && err == nil {
			t.Error("three green from nonlegendary sources paid {2}{L}")
		}
	}
}

// Other legendary creatures you control get +1/+1 and indestructible.
func TestKeeperOfTheCrownBuffsOtherLegendaryCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	keeper := keeperCard(me.ID)
	effectstest.PushBattlefieldCardWithTimestamp(g, keeper)
	hero := effectstest.B12Creature(g, me.ID, "Hero", "Legendary Creature — Human", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Hero", "Legendary Creature — Human", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, hero); p != 3 || tough != 3 || !effectstest.HasKeywordOf(g, hero, "indestructible") {
		t.Errorf("your legendary creature is %d/%d indestructible=%v, want 3/3 indestructible", p, tough, effectstest.HasKeywordOf(g, hero, "indestructible"))
	}
	for _, id := range []uuid.UUID{bear, theirs} {
		if p, _ := effectstest.EffectivePTOf(t, g, id); p != 2 || effectstest.HasKeywordOf(g, id, "indestructible") {
			t.Errorf("a nonlegendary or opposing creature was buffed")
		}
	}
}

// Coronation of the Wilds makes a creature a legendary Noble that taps for
// any colour, for good, and draws a card; the Keeper then buffs it.
func TestCoronationOfTheWildsCrownsACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { effectstest.BattlefieldCardPtr(t, g, bear).SummonedThisTurn = false })
	keeper := keeperCard(me.ID)
	me.Hand.PushTop(keeper)
	hand := me.Hand.Size()
	if err := g.CastSpell(me.ID, keeper.InstanceID, game.CastSpellParams{Face: 1, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast Coronation of the Wilds: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := g.LookupCardForEffect(bear)
	if !c.IsLegendary() || !c.HasSubtype("Noble") || !c.HasSubtype("Bear") {
		t.Errorf("the Bear is %s %v, want a legendary Noble Bear", c.TypeLine, effectstest.EffectiveOf(t, g, bear).Subtypes)
	}
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d (the adventure left, a card was drawn)", me.Hand.Size(), hand)
	}
	if !g.Exile.Contains(keeper.InstanceID) {
		t.Error("the adventure card is not in exile")
	}
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("setup: active seat %d, want 0", g.Turn.ActiveSeat)
	}
	effectstest.NextTurnOfMine(t, g)
	if c, _ := g.LookupCardForEffect(bear); !c.IsLegendary() {
		t.Error("the crowning ended with the turn")
	}
	if err := g.ActivateManaAbility(me.ID, bear, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("the crowned Bear taps for mana: %v", err)
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceMana) == nil && me.ManaPool.Total() == 0 {
		t.Error("tapping the crowned Bear made no mana and asked for no colour")
	}
}
