package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const luxiorIgnitedOracle = "23b10fbe-8de0-4829-ac49-6ff425acca1e"

func luxiorIgnitedTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: id, Name: "Luxior, Ignited", OracleID: luxiorIgnitedOracle,
		TypeLine: "Legendary Artifact Planeswalker — Equipment Luxior",
		Owner:    me.ID, Controller: me.ID,
		Counters: map[string]int{game.CounterLoyalty: 1},
	})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	return g, me, id, bear
}

func TestLuxiorIgnitedAttachesItselfAndCountsItsCounters(t *testing.T) {
	g, me, luxior, bear := luxiorIgnitedTable(t)
	effectstest.B16Activate(t, g, me.ID, luxior, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	l, ok := effectstest.BattlefieldCard(g, luxior)
	if !ok || l.AttachedTo.ID != bear {
		t.Fatalf("Luxior is not attached to the Bear (on battlefield %v, attached %+v)", ok, l.AttachedTo)
	}
	if !l.IsPlaneswalker() || !l.HasSubtype("Equipment") {
		t.Error("Luxior stopped being a planeswalker Equipment")
	}
	if got := effectstest.LoyaltyOf(g, luxior); got != 2 {
		t.Errorf("loyalty %d, want 2", got)
	}
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("Bear is %d/%d with two counters on Luxior, want 4/4", p, tough)
	}
}

func TestLuxiorIgnitedPlusOneMayAttachToNothing(t *testing.T) {
	g, me, luxior, bear := luxiorIgnitedTable(t)
	effectstest.B16Activate(t, g, me.ID, luxior, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if l, _ := effectstest.BattlefieldCard(g, luxior); l.IsAttached() {
		t.Error("attached with no target")
	}
	if got := effectstest.LoyaltyOf(g, luxior); got != 2 {
		t.Errorf("loyalty %d, want 2", got)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 2 {
		t.Errorf("an unequipped Bear got the bonus: power %d", p)
	}
}

func TestLuxiorIgnitedCantAttachToAnOpponentsCreature(t *testing.T) {
	g, me, luxior, _ := luxiorIgnitedTable(t)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, luxior, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(theirs)}); err == nil {
		t.Error("targeted a creature an opponent controls")
	}
}

// The −2 leaves Luxior with no loyalty, so it is put into its owner's
// graveyard before the ability resolves; the creature it was attached to
// still gets +2/+2 and double strike (CR 608.2h), and loses the counter
// bonus.
func TestLuxiorIgnitedMinusTwoPumpsTheEquippedCreatureEvenAsLuxiorDies(t *testing.T) {
	g, me, luxior, bear := luxiorIgnitedTable(t)
	effectstest.B16Activate(t, g, me.ID, luxior, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassTurnsTo(t, g, 1)
	effectstest.PassTurnsTo(t, g, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, luxior, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(luxior) {
		t.Fatal("Luxior with no loyalty stayed on the battlefield")
	}
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("Bear is %d/%d, want 4/4 (+2/+2 until end of turn)", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "double strike") {
		t.Error("the Bear lacks double strike")
	}
}
