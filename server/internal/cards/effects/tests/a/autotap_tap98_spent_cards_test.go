package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap98_spent_cards_test.go — tap98 (#9867): a card the cast's own
// cost discards or exiles is not held. The held-card judge, the generic
// recruit and the land-drop colours left out the spell being cast, but
// still kept colours for a jump-start or retrace discard and for escape's
// exiled cards, and stranded a card the player still holds.

const (
	tap98RadicalIdeaOracle       = "fd51dce2-8e8a-4686-910e-1bbc2825d190"
	tap98ClingToDustOracle       = "9c44e556-4c7a-48bf-a108-c584f69c2cfa"
	tap98EmbraceTheUnknownOracle = "9f36dd20-350c-4046-b57f-e6b5cc9aa999"
)

// tap98Lands seats `first` lands named `firstName` and then `rest` lands
// named `restName`, or the other way round, and returns the IDs of the
// `firstName` lands.
func tap98Lands(g *game.Game, me *game.Player, firstName string, nFirst int, restName string, nRest int, swap bool) []uuid.UUID {
	var ids []uuid.UUID
	push := func(name string, n int, keep bool) {
		for i := 0; i < n; i++ {
			id := effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false)
			if keep {
				ids = append(ids, id)
			}
		}
	}
	if !swap {
		push(firstName, nFirst, true)
	}
	push(restName, nRest, false)
	if swap {
		push(firstName, nFirst, true)
	}
	return ids
}

// tap98JumpStart casts Radical Idea ({1}{U}) from the graveyard with
// jump-start, discarding `discard`, on a Mountain and three Islands.
func tap98JumpStart(t *testing.T, swap bool, hand func(me *game.Player) uuid.UUID) (g *game.Game, mountain uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	mountain = tap98Lands(g, me, "Mountain", 1, "Island", 3, swap)[0]
	idea := tap47Graveyard(me, "Radical Idea", "Instant", tap98RadicalIdeaOracle, "{1}{U}")
	discard := hand(me)
	if err := g.CastSpell(me.ID, idea, game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "graveyard",
		AlternativeCost: game.AltCostKeyJumpStart, AltCostIDs: []uuid.UUID{discard}}); err != nil {
		t.Fatalf("jump-start Radical Idea: %v", err)
	}
	return g, mountain
}

// The Bolt jump-start discards needs no Mountain: the Mountain and an
// Island pay, and the held Counterspell keeps its {U}{U}.
func TestAutoTapKeepsNoColourForTheCardJumpStartDiscards(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, mountain := tap98JumpStart(t, swap, func(me *game.Player) uuid.UUID {
			effectstest.HandSpell(me, "Counterspell", "Instant", "{U}{U}")
			return effectstest.HandSpell(me, "Lightning Bolt", "Instant", "{R}")
		})
		assertTapped(t, g, mountain, true, "Mountain last "+tap98Order(swap)+": the Mountain")
	}
}

// Guard: a Bolt the cast doesn't discard is still held, and the Islands pay.
func TestAutoTapStillKeepsTheMountainForABoltJumpStartKeeps(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, mountain := tap98JumpStart(t, swap, func(me *game.Player) uuid.UUID {
			effectstest.HandSpell(me, "Lightning Bolt", "Instant", "{R}")
			return effectstest.HandSpell(me, "Fodder", "Sorcery", "{5}")
		})
		assertTapped(t, g, mountain, false, "Mountain last "+tap98Order(swap)+": the Mountain")
	}
}

// tap98Escape casts Cling to Dust ({3}{B}, exile five other cards) from
// the graveyard on a Swamp, a Mountain and five Islands. Two Faithless
// Lootings (flashback {2}{R}) are in the graveyard; `exileLootings` says
// whether the escape exiles them. A {U}{U}{U} card is held.
func tap98Escape(t *testing.T, swap, exileLootings bool) (g *game.Game, mountain uuid.UUID) {
	t.Helper()
	g, me, opp := effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Swamp", "Basic Land — Swamp", "", false)
	mountain = tap98Lands(g, me, "Mountain", 1, "Island", 5, swap)[0]
	cling := tap47Graveyard(me, "Cling to Dust", "Instant", tap98ClingToDustOracle, "{B}")
	lootings := []uuid.UUID{
		tap47Graveyard(me, "Faithless Looting", "Sorcery", tap47FaithlessLootingOracle, "{R}"),
		tap47Graveyard(me, "Faithless Looting", "Sorcery", tap47FaithlessLootingOracle, "{R}"),
	}
	var fodder []uuid.UUID
	for i := 0; i < 5; i++ {
		fodder = append(fodder, tap47Graveyard(me, "Fodder", "Instant", "", "{5}"))
	}
	pay := fodder
	if exileLootings {
		pay = append(append([]uuid.UUID{}, lootings...), fodder[:3]...)
	} else {
		effectstest.HandSpell(me, "Dig", "Sorcery", "{U}{U}{U}")
	}
	if exileLootings {
		effectstest.HandSpell(me, "Dig", "Sorcery", "{U}{U}{U}")
	}
	prey := game.Card{InstanceID: uuid.New(), Name: "Prey", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID}
	opp.Graveyard.PushTop(prey)
	if err := g.CastSpell(me.ID, cling, game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "graveyard",
		AlternativeCost: "escape", AltCostIDs: pay,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: prey.InstanceID}}}); err != nil {
		t.Fatalf("escape Cling to Dust: %v", err)
	}
	return g, mountain
}

// The Lootings escape exiles can't be flashed back, so the Mountain pays
// and three Islands are left for the held {U}{U}{U}.
func TestAutoTapKeepsNoColourForTheCardsEscapeExiles(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, mountain := tap98Escape(t, swap, true)
		assertTapped(t, g, mountain, true, "Mountain last "+tap98Order(swap)+": the Mountain")
	}
}

// Guard: when the escape exiles other cards, the Lootings stay, and the
// Mountain is kept for their flashback (2 cards over 1).
func TestAutoTapStillKeepsTheMountainForLootingsEscapeLeaves(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, mountain := tap98Escape(t, swap, false)
		assertTapped(t, g, mountain, false, "Mountain last "+tap98Order(swap)+": the Mountain")
	}
}

// tap98Retrace casts Embrace the Unknown ({2}{R}, retrace) from the
// graveyard on an Island and three Mountains, discarding a Plains. Held:
// Opt ({U}) and two {R}{W} cards. `spare` puts a second Plains in hand,
// which stays a land drop.
func tap98Retrace(t *testing.T, swap, spare bool) (g *game.Game, island uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	island = tap98Lands(g, me, "Island", 1, "Mountain", 3, swap)[0]
	embrace := tap47Graveyard(me, "Embrace the Unknown", "Instant", tap98EmbraceTheUnknownOracle, "{2}{R}")
	plains := effectstest.HandCardFull(me, "Plains", "Basic Land — Plains", "", "", nil)
	if spare {
		effectstest.HandCardFull(me, "Plains", "Basic Land — Plains", "", "", nil)
	}
	effectstest.HandSpell(me, "Opt", "Instant", "{U}")
	effectstest.HandSpell(me, "Boros Charm", "Instant", "{R}{W}")
	effectstest.HandSpell(me, "Lightning Helix", "Instant", "{R}{W}")
	if err := g.CastSpell(me.ID, embrace, game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "graveyard",
		AlternativeCost: game.AltCostKeyRetrace, AltCostIDs: []uuid.UUID{plains}}); err != nil {
		t.Fatalf("retrace Embrace the Unknown: %v", err)
	}
	return g, island
}

// The Plains retrace discards is no land drop, so the {R}{W} cards can't
// be cast this turn either way, and the Island is kept for Opt.
func TestAutoTapCountsNoLandDropForTheLandRetraceDiscards(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, island := tap98Retrace(t, swap, false)
		assertTapped(t, g, island, false, "Island last "+tap98Order(swap)+": the Island")
	}
}

// Guard: a second Plains in hand is still a land drop, so a Mountain is
// kept for the two {R}{W} cards and the Island pays.
func TestAutoTapStillCountsTheOtherPlainsAsALandDrop(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, island := tap98Retrace(t, swap, true)
		assertTapped(t, g, island, true, "Island last "+tap98Order(swap)+": the Island")
	}
}

func tap98Order(swap bool) string {
	if swap {
		return "yes"
	}
	return "no"
}
