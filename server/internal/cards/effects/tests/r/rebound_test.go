package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rebound_test.go — S82 seam retarget-to-players (#5458, #5627).

const reboundOracle = "9769ed80-b546-49f5-9329-689e619dabdd"

func TestReboundIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(reboundOracle)
	if !ok {
		t.Fatal("Rebound is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

// CR 115.7: a Bolt aimed at a player moves to another player; the prompt
// offers no creature, and an answer naming one is refused.
func TestReboundMovesTheSpellToAnotherPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, victimA, victimB := g.Seats[0].ID, g.Seats[1].ID, g.Seats[2].ID
	bear := effectstest.PushPermanent(g, victimA, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: victimA}})
	effectstest.CastCatalogSpell(t, g, "Rebound", "Instant", reboundOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bolt}})
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestRetarget(g, me)
	if prompt == nil {
		t.Fatal("Rebound opened no retarget prompt")
	}
	if len(prompt.PickTargetCards) != 0 || len(prompt.PickTargetPlayers) == 0 {
		t.Errorf("the prompt offers cards %v and players %v, want players only", prompt.PickTargetCards, prompt.PickTargetPlayers)
	}
	if prompt.PickTargetMin != 1 {
		t.Errorf("a mandatory change offers min %d, want 1", prompt.PickTargetMin)
	}
	if err := g.ResolveRetarget(prompt.ID, me, []game.TargetRef{{Kind: game.TargetCard, ID: bear}}); err == nil {
		t.Error("the new target was a creature")
	}
	if err := g.ResolveRetarget(prompt.ID, me, []game.TargetRef{{Kind: game.TargetPlayer, ID: victimB}}); err != nil {
		t.Fatalf("ResolveRetarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LifeOf(g, victimA) != 40 || effectstest.LifeOf(g, victimB) != 37 {
		t.Errorf("damage landed on the wrong seat: A=%d B=%d", effectstest.LifeOf(g, victimA), effectstest.LifeOf(g, victimB))
	}
}

// "Target spell that targets only a player": a spell aimed at a creature is
// not a legal target (CR 601.2c).
func TestReboundCannotTargetASpellAimedAtACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	victimA := g.Seats[1].ID
	bear := effectstest.PushPermanent(g, victimA, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Rebound", "Instant", reboundOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bolt}}); err == nil {
		t.Error("Rebound targeted a spell that targets a creature")
	}
	atPlayer := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: victimA}})
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Rebound", "Instant", reboundOracle, []game.TargetRef{{Kind: game.TargetCard, ID: atPlayer}}); err != nil {
		t.Errorf("Rebound could not target a spell that targets only a player: %v", err)
	}
}
