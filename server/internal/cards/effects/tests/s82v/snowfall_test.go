package testss82v

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// snowfall_test.go — Snowfall (#5636, S82 #5458): "Cumulative upkeep {U}.
// Whenever an Island is tapped for mana, its controller may add an
// additional {U}. If that Island is snow, its controller may add an
// additional {U}{U} instead. Spend this mana only to pay cumulative upkeep
// costs."

const (
	snowfallOracle = "5ffed544-1656-4753-ac8f-ad8fb4442c7f"
	snowfallOpt    = "713332c1-5bd8-400f-bfff-c1ca0697a043"
)

func TestSnowfallIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(snowfallOracle)
	if !ok {
		t.Fatal("Snowfall is not registered")
	}
	if spec.Name != "Snowfall" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %v, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
	if len(spec.ManaTriggers) != 1 || !spec.ManaTriggers[0].Optional ||
		!slices.Equal(spec.ManaTriggers[0].Restrictions, []string{game.ManaRestrictCumulativeUpkeep}) {
		t.Error("the Island trigger is not an optional, cumulative-upkeep-only mana trigger")
	}
}

func snowfallConfirmFor(g *game.Game, who uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceConfirm && c.Chooser == who {
			return c
		}
	}
	return nil
}

// snowfallPool counts the {U} in a pool: plain, and restricted to
// cumulative upkeep.
func snowfallPool(p *game.Player) (plain, restricted int) {
	for _, tok := range p.ManaPool {
		if tok.Color != "U" {
			continue
		}
		n := max(tok.Count, 1)
		if slices.Contains(tok.Restrictions, game.ManaRestrictCumulativeUpkeep) {
			restricted += n
		} else {
			plain += n
		}
	}
	return plain, restricted
}

func snowfallTap(t *testing.T, g *game.Game, who uuid.UUID, land uuid.UUID, accept bool) {
	t.Helper()
	if err := g.ActivateManaAbility(who, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap: %v", err)
	}
	c := snowfallConfirmFor(g, who)
	if c == nil {
		t.Fatal("tapping an Island did not ask about Snowfall's mana")
	}
	if err := g.ResolveConfirm(c.ID, who, accept); err != nil {
		t.Fatalf("ResolveConfirm: %v", err)
	}
}

func TestSnowfallAnyIslandMayAddRestrictedBlue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Snowfall", "Enchantment", snowfallOracle, false)
	theirIsland := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	snowfallTap(t, g, opp.ID, theirIsland, true)
	if plain, restricted := snowfallPool(opp); plain != 1 || restricted != 1 {
		t.Errorf("opponent's pool: %d plain, %d restricted {U}; want 1 and 1 (\"its controller\")", plain, restricted)
	}
	if plain, restricted := snowfallPool(me); plain+restricted != 0 {
		t.Error("Snowfall's controller got the Island's mana")
	}
}

func TestSnowfallSnowIslandAddsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Snowfall", "Enchantment", snowfallOracle, false)
	island := effectstest.B12Permanent(g, me.ID, "Snow-Covered Island", "Basic Snow Land — Island")
	snowfallTap(t, g, me.ID, island, true)
	if _, restricted := snowfallPool(me); restricted != 2 {
		t.Errorf("restricted {U} = %d, want {U}{U} for a snow Island", restricted)
	}
}

func TestSnowfallDecliningAddsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Snowfall", "Enchantment", snowfallOracle, false)
	island := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	snowfallTap(t, g, me.ID, island, false)
	if plain, restricted := snowfallPool(me); plain != 1 || restricted != 0 {
		t.Errorf("pool %d plain, %d restricted: a declined may added mana", plain, restricted)
	}
}

// A Forest is not an Island.
func TestSnowfallIgnoresOtherLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Snowfall", "Enchantment", snowfallOracle, false)
	forest := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	if err := g.ActivateManaAbility(me.ID, forest, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap: %v", err)
	}
	if snowfallConfirmFor(g, me.ID) != nil {
		t.Error("a Forest triggered Snowfall")
	}
}

// Strict: the restricted {U} cannot pay for a spell.
func TestSnowfallManaCannotCastASpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Snowfall", "Enchantment", snowfallOracle, false)
	island := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	snowfallTap(t, g, me.ID, island, true)
	// Spend the Island's own {U}, leaving only Snowfall's.
	var keep game.ManaPool
	for _, tok := range me.ManaPool {
		if slices.Contains(tok.Restrictions, game.ManaRestrictCumulativeUpkeep) {
			keep = append(keep, tok)
		}
	}
	me.ManaPool = keep
	opt := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: opt, Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: snowfallOpt, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, opt, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("Snowfall's {U} paid for Opt")
	}
}

// The restricted {U} pays a cumulative upkeep cost: Snowfall's own.
func TestSnowfallManaPaysCumulativeUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	sf := effectstest.PushCatalogPermanent(g, me.ID, "Snowfall", "Enchantment", snowfallOracle, false)
	island := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("no cumulative upkeep prompt")
	}
	snowfallTap(t, g, me.ID, island, true)
	var keep game.ManaPool
	for _, tok := range me.ManaPool {
		if slices.Contains(tok.Restrictions, game.ManaRestrictCumulativeUpkeep) {
			keep = append(keep, tok)
		}
	}
	me.ManaPool = keep
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(sf) {
		t.Fatal("Snowfall was sacrificed: its own {U} did not pay its cumulative upkeep")
	}
	if _, restricted := snowfallPool(me); restricted != 0 {
		t.Error("the restricted {U} was not spent on the upkeep")
	}
}
