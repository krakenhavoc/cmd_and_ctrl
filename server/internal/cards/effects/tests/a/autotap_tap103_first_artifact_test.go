package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap103_first_artifact_test.go — #9681: Tezzeret, Betrayer of
// Flesh's "The first activated ability of an artifact you activate each
// turn costs {2} less to activate" pays for one activation of an auto-tap
// plan, not for every artifact in it.
//
// Seed 14111301, turn 12: Cryptic Command's {1}{U}{U}{U}, with three
// Islands, three Swamps and Sol Ring locked for the turn plan's later
// casts, was offered off Drowned Catacomb, Eye of Ojer Taq, H.E.R.B.I.E.,
// Lovable Robot and a Swamp. The planner priced H.E.R.B.I.E.'s
// "{1}, {T}: Add one mana of any color" as free and tapped the Eye beside
// it. The executor tapped the Eye first, so the filter cost {1} again, and
// the cast was refused three times with `insufficient mana`.

const (
	tap103HerbieOracle  = "064a2f4a-ff3f-4622-8727-24b22965416d"
	tap103EyeOracle     = "0b1557e8-3dd6-4276-8b8e-505e7ea944ec"
	tap103SolRingOracle = "6ad8011d-3471-4369-9d68-b264cc027487"
	tap103CatacombOracl = "819fc966-434e-470f-91e9-a38df974ad17"
	tap103DimirSignet   = "7d881c57-0bd9-4c57-aa4a-b10808b86143"
)

// tap103Probe asks the planner the question the move list and the
// /autotap preview ask, then makes the cast, and fails unless the two
// agree. It returns the planner's answer.
func tap103Probe(t *testing.T, g *game.Game, me *game.Player, cost string, locked []uuid.UUID, what string) bool {
	t.Helper()
	spell := effectstest.HandSpell(me, "Cryptic probe", "Instant", cost)
	parsed, err := game.ParseCost(cost)
	if err != nil {
		t.Fatal(err)
	}
	excluded := map[uuid.UUID]bool{}
	for _, id := range locked {
		excluded[id] = true
	}
	_, planned := g.AutoTapPlanToppingUp(me.ID, parsed, 0, game.ManaSpendContext{}, excluded, 0)
	castErr := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, LockedSources: locked})
	if planned != (castErr == nil) {
		t.Fatalf("%s: the planner says %v for %s, the cast says %v", what, planned, cost, castErr)
	}
	return planned
}

// tap103Board is seed 14111301's board at the rejection: the sources the
// turn plan locked, and the four it left.
func tap103Board(t *testing.T, tezzeret bool) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	if tezzeret {
		effectstest.PushWalkerForTest(g, me.ID, "Tezzeret, Betrayer of Flesh", effectstest.TezzeretBetrayOracle, 4)
	}
	var locked []uuid.UUID
	for range 3 {
		locked = append(locked, effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false))
		locked = append(locked, effectstest.PushCatalogPermanent(g, me.ID, "Swamp", "Basic Land — Swamp", "", false))
	}
	locked = append(locked, effectstest.PushCatalogPermanent(g, me.ID, "Sol Ring", "Artifact", tap103SolRingOracle, false))
	effectstest.PushCatalogPermanent(g, me.ID, "Drowned Catacomb", "Land", tap103CatacombOracl, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Eye of Ojer Taq", "Legendary Artifact", tap103EyeOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "H.E.R.B.I.E., Lovable Robot", "Legendary Artifact Creature — Robot", tap103HerbieOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Swamp", "Basic Land — Swamp", "", false)
	return g, me, locked
}

// The issue's board: the discount pays for H.E.R.B.I.E.'s filter alone, so
// Cryptic Command is payable from the four unlocked sources, and the cast
// the planner offers is the one the engine takes.
func TestAutoTapTezzeretDiscountPaysOneArtifactOfAPlan(t *testing.T) {
	g, me, locked := tap103Board(t, true)
	if !tap103Probe(t, g, me, "{1}{U}{U}{U}", locked, "seed 14111301's board") {
		t.Fatal("{1}{U}{U}{U} is payable: the filter takes the discount and is activated first")
	}
	if n := g.ArtifactActivationsThisTurn(me.ID); n != 2 {
		t.Errorf("artifact activations this turn = %d, want 2 (H.E.R.B.I.E. and the Eye)", n)
	}
}

// Guard: without Tezzeret the filter costs {1}, the four sources make
// three mana, and neither the planner nor the cast pays four.
func TestAutoTapNoTezzeretFilterStillCostsOne(t *testing.T) {
	g, me, locked := tap103Board(t, false)
	if tap103Probe(t, g, me, "{1}{U}{U}{U}", locked, "no Tezzeret") {
		t.Fatal("four mana from three")
	}
}

// After the turn's first artifact activation, nothing is discounted:
// with the Eye tapped by hand, H.E.R.B.I.E.'s filter costs {1} again.
func TestAutoTapTezzeretDiscountSpentEarlierInTheTurn(t *testing.T) {
	g, me, locked := tap103Board(t, true)
	var eye uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Eye of Ojer Taq" {
			eye = c.InstanceID
		}
	}
	if err := g.ActivateManaAbility(me.ID, eye, 0, game.ManaAbilityParams{Colors: []string{"U"}}); err != nil {
		t.Fatalf("the Eye by hand: %v", err)
	}
	if tap103Probe(t, g, me, "{1}{U}{U}{U}", locked, "after the discount is spent") {
		t.Fatal("four mana from three: the discount was spent on the Eye")
	}
	if !tap103Probe(t, g, me, "{1}{U}{U}", locked, "after the discount is spent") {
		t.Fatal("{1}{U}{U} is payable: the Eye's {U}, the Catacomb, and the Swamp's mana through the filter")
	}
}

// Two Signets and Tezzeret: the first Signet is free, the second costs
// {1} out of the first's mana, so three mana and not four.
func TestAutoTapTezzeretDiscountOnOneOfTwoSignets(t *testing.T) {
	for _, c := range []struct {
		cost string
		want bool
	}{
		{"{U}{U}{B}{B}", false},
		{"{U}{U}{B}", true},
		{"{U}{B}", true},
	} {
		g, me, _ := effectstest.SpendTable(t)
		effectstest.PushWalkerForTest(g, me.ID, "Tezzeret, Betrayer of Flesh", effectstest.TezzeretBetrayOracle, 4)
		effectstest.PushCatalogPermanent(g, me.ID, "Dimir Signet", "Artifact", tap103DimirSignet, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Dimir Signet", "Artifact", tap103DimirSignet, false)
		if got := tap103Probe(t, g, me, c.cost, nil, "two Signets"); got != c.want {
			t.Errorf("two Signets under Tezzeret, %s: payable %v, want %v", c.cost, got, c.want)
		}
	}
}

// The move list's half (#544): the bot's keep-mana hook prices the seven
// sources seed 14111301's turn plan locked, and every Cryptic Command cast
// the enumerator offers, locks and all, is one the engine accepts.
func TestAutoTapTezzeretLockedCastOfferedIsAccepted(t *testing.T) {
	g, me, locked := tap103Board(t, true)
	spell := effectstest.HandSpell(me, "Cryptic probe", "Instant", "{1}{U}{U}{U}")
	keep := map[uuid.UUID]bool{}
	for _, id := range locked {
		keep[id] = true
	}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{
		KeepManaSources: func(_ legal.ManaKeepCast, c legal.TargetCandidate) float64 {
			if keep[c.ID] {
				return 10
			}
			return 0
		},
	})
	offered := 0
	for _, m := range moves {
		if m.Source != spell || m.Type != legal.TypeCastSpell {
			continue
		}
		offered++
		if err := actions.Dispatch(g.Clone(), actions.Action{Type: actions.Type(m.Type), Player: me.ID, Caller: me.ID, Params: m.Params}); err != nil {
			t.Errorf("an offered cast was refused: %v (params %s)", err, m.Params)
		}
	}
	if offered == 0 {
		t.Fatal("the cast is payable from the twelve sources and was not offered")
	}
}
