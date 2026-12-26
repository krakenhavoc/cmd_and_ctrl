package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_lotus_cobra_mana_8463_test.go — #8463: Lotus
// Cobra's "Landfall — add one mana of any color" uses the stack (it is
// not a mana ability, CR 605.1b), and no footprint kind described adding
// mana, so every land drop beside another landfall row asked ("The game
// can't yet compare Lotus Cobra's trigger with the others"): beside
// Courser of Kruphix's 1 life in trig71's games (seeds 7171000 and
// 7172002, T4). The mana stays in its controller's pool until the step
// ends (CR 106.4), and no described step reads or spends a pool, so the
// order can't show. The colour is picked as the item resolves, so a step
// that shows its controller a hidden card first still asks.

const t72BalothsOracle = "2d3e6549-6cc6-434f-a189-ba3b55e64c34"

func TestLotusCobraDeclaresAnAddManaFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.B02LotusCobraOracle)
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	fp := rows[0].Footprint
	if len(fp) != 1 || fp[0].Kind != game.FootprintAddMana || fp[0].N != 1 || !fp[0].ManaPick {
		t.Fatalf("footprint %+v, want one add_mana step of 1 with a colour pick", fp)
	}
}

// t72CobraLandDrop is Lotus Cobra and the landfall rows named under the
// active player, three cards on top of the library, and a land played
// from hand.
func t72CobraLandDrop(t *testing.T, others ...[3]string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Lotus Cobra", "Creature — Snake", effectstest.B02LotusCobraOracle, false)
	for _, o := range others {
		effectstest.PushCatalogPermanent(g, me.ID, o[0], o[1], o[2], false)
	}
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	return g, me
}

func t72PoolSize(p *game.Player) int { return p.ManaPool.Total() }

// Courser's gain touches only its controller's life: every order gives
// the same life and the same mana.
func TestLotusCobraBesideCourserDoesNotAsk(t *testing.T) {
	g, me := t72CobraLandDrop(t,
		[3]string{"Courser of Kruphix", "Enchantment Creature — Centaur", effectstest.CourserOracle},
	)
	life := me.Life
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.RiderAnswerManaPicks(t, g, me.ID, "R"); n != 1 {
		t.Fatalf("%d mana picks answered, want Lotus Cobra's one", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Courser's +1", life, me.Life)
	}
	if got := t72PoolSize(me); got != 1 {
		t.Errorf("%d mana in the pool, want Lotus Cobra's one", got)
	}
}

// A Beast entering beside the mana: neither touches the other.
func TestLotusCobraBesideBalothsAndCourserDoesNotAsk(t *testing.T) {
	g, me := t72CobraLandDrop(t,
		[3]string{"Courser of Kruphix", "Enchantment Creature — Centaur", effectstest.CourserOracle},
		[3]string{"Rampaging Baloths", "Creature — Beast", t72BalothsOracle},
	)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.RiderAnswerManaPicks(t, g, me.ID, "G")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountOnBattlefield(g, "Beast", me.ID); got != 1 {
		t.Errorf("%d Beasts, want the Baloths' one", got)
	}
}

// Tatyova's draw shows its controller a hidden card, and the Cobra's
// colour is picked as it resolves: drawn first, the pick can follow the
// card. So the order shows, and it still asks.
func TestLotusCobraBesideADrawStillAsks(t *testing.T) {
	g, _ := t72CobraLandDrop(t,
		[3]string{"Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", effectstest.TatyovaOracle},
	)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Lotus Cobra's pick beside Tatyova's draw did not ask")
	}
}
