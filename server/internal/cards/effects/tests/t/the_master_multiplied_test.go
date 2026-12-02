package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_master_multiplied_test.go — The Master, Multiplied (#6099): myriad,
// "The legend rule doesn't apply to creature tokens you control" and
// "Triggered abilities you control can't cause you to sacrifice or exile
// creature tokens you control", end to end through the catalog.

const (
	masterMultipliedOracle = "0741e5b5-35c8-4f4d-b49f-c53e960240b9"
	masterMultipliedName   = "The Master, Multiplied"
	masterMultipliedType   = "Legendary Creature — Time Lord Rogue"
	masterKikiJikiOracle   = "a34b7416-cfe3-4a1e-a8c1-a3056b747519"
	masterBallLightning    = "7485cf25-eb41-4397-be13-7f0b8c10c70a"
)

func pushTheMaster(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B21Push(g, owner, masterMultipliedName, masterMultipliedType, masterMultipliedOracle, 4, 3)
}

func TestMasterMultipliedIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(masterMultipliedOracle)
	if !ok {
		t.Fatal("The Master, Multiplied is not registered")
	}
	if spec.Name != masterMultipliedName || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// Myriad makes legendary token copies; the legend rule leaves them and the
// card alone, and the end-of-combat exile (a delayed trigger) can't take
// them.
func TestMasterMultipliedMyriadCopiesStayThroughTheLegendRuleAndEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	master := pushTheMaster(g, me)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, master)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me, true)
	effectstest.AnswerMayChoice(t, g, me, true)
	effectstest.B21SettleStack(t, g)

	masters := effectstest.S58Named(g, me, masterMultipliedName)
	if len(masters) != 3 {
		t.Fatalf("Masters = %d, want the card and two copies", len(masters))
	}
	tokens := 0
	for _, c := range masters {
		if c.IsToken() {
			tokens++
		}
	}
	if tokens != 2 {
		t.Fatalf("token copies = %d, want 2", tokens)
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceLegendRule {
			t.Fatalf("the legend rule asked about the Masters: %+v", c)
		}
	}
	if len(g.DelayedTriggers) != 1 {
		t.Fatalf("delayed triggers = %d, want myriad's exile", len(g.DelayedTriggers))
	}

	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.B21SettleStack(t, g)
	if len(g.DelayedTriggers) != 0 {
		t.Fatalf("myriad's exile never fired (%d delayed triggers left)", len(g.DelayedTriggers))
	}
	if got := len(effectstest.S58Named(g, me, masterMultipliedName)); got != 3 {
		t.Fatalf("Masters after end of combat = %d, want 3: the trigger can't exile the tokens", got)
	}
}

// Kiki-Jiki's "sacrifice it at the beginning of the next end step" is a
// delayed trigger its controller controls: the token copy stays.
func TestMasterMultipliedKeepsAKikiJikiCopyAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	pushTheMaster(g, me)
	kiki := effectstest.B21Push(g, me, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", masterKikiJikiOracle, 2, 2)
	bear := effectstest.B21Push(g, me, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me, kiki, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("activate Kiki-Jiki: %v", err)
	}
	effectstest.B21SettleStack(t, g)
	if got := len(effectstest.S58Named(g, me, "Grizzly Bears")); got != 2 {
		t.Fatalf("Bears = %d, want the card and Kiki-Jiki's copy", got)
	}
	if len(g.DelayedTriggers) != 1 {
		t.Fatalf("delayed triggers = %d, want the sacrifice", len(g.DelayedTriggers))
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.B21SettleStack(t, g)
	if len(g.DelayedTriggers) != 0 {
		t.Fatal("the delayed sacrifice never fired")
	}
	if got := len(effectstest.S58Named(g, me, "Grizzly Bears")); got != 2 {
		t.Fatalf("Bears at the end step = %d, want 2: the trigger can't sacrifice the token", got)
	}
}

// Ball Lightning's own "sacrifice this" at the end step: a token copy's
// trigger can't sacrifice it, the card's still sacrifices the card.
func TestMasterMultipliedKeepsABallLightningTokenButNotTheCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	pushTheMaster(g, me)
	token := effectstest.B21Push(g, me, "Ball Lightning", "Token Creature — Elemental", masterBallLightning, 6, 1)
	card := effectstest.B21Push(g, me, "Ball Lightning", "Creature — Elemental", masterBallLightning, 6, 1)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.B21SettleStack(t, g)
	if !g.Battlefield.Contains(token) {
		t.Error("the token's own trigger sacrificed it")
	}
	if g.Battlefield.Contains(card) {
		t.Error("the nontoken Ball Lightning was not sacrificed")
	}
}

// Fleshbag Marauder's enters trigger is its controller's: their creature
// token is not a legal choice, so they sacrifice a nontoken creature. The
// opponents' tokens are theirs to give up.
func TestMasterMultipliedOwnEdictTriggerCantTakeATokenButOpponentsGiveTheirs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	master := pushTheMaster(g, me)
	myToken := effectstest.B21Push(g, me, "Soldier", "Token Creature — Soldier", "", 1, 1)
	oppToken := effectstest.B21Push(g, opp, "Soldier", "Token Creature — Soldier", "", 1, 1)
	effectstest.AdvanceToMain(t, g)

	marauder := effectstest.CastCatalogSpell(t, g, "Fleshbag Marauder", "Creature — Zombie Warrior", effectstest.FleshbagMarauderOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	c := effectstest.SacrificeChoiceFor(g, me)
	if c == nil {
		t.Fatal("the controller was not asked to sacrifice")
	}
	opts := effectstest.SacrificeOptions(c)
	if effectstest.EdictOffers(opts, myToken) {
		t.Fatal("the controller's own trigger offered their creature token")
	}
	if !effectstest.EdictOffers(opts, master) || !effectstest.EdictOffers(opts, marauder) {
		t.Fatalf("the nontoken creatures must be offered: %v", opts)
	}
	effectstest.AnswerSacrifice(t, g, me, marauder)
	effectstest.B21SettleStack(t, g)
	if !g.Battlefield.Contains(myToken) || g.Battlefield.Contains(marauder) {
		t.Error("the controller kept the wrong creature")
	}
	if g.Battlefield.Contains(oppToken) {
		t.Error("an opponent's creature token is not protected")
	}
}

// A sacrifice COST is its own ability's: Goblin Bombardment still eats a
// token while The Master is out.
func TestMasterMultipliedLetsACostSacrificeAToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	pushTheMaster(g, me)
	bomb := effectstest.PushCatalogPermanent(g, me, "Goblin Bombardment", "Enchantment", effectstest.GoblinBombardmentOracle, false)
	token := effectstest.B21Push(g, me, "Goblin", "Token Creature — Goblin", "", 1, 1)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me, bomb, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{token},
		Targets:      []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(token) {
		t.Error("the sacrifice cost was blocked")
	}
}
