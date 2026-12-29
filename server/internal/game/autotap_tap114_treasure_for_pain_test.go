package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap114_treasure_for_pain_test.go — tap114: the held-cards
// judge's thrift counted a Talisman's painful colour and a Treasure as one
// "dear" source each, so a swap that cracked a Treasure in place of a
// point of life passed "spends nothing the first plan did not". The
// planner ranks a source that costs life above one the payment sacrifices
// (sortTapSources), and keepHeldCardsLocked's rule 2 says no more
// Treasures, so the swap must not be made.
//
// Seed 11411105 (tap114's table t1, m3c-eldrazi-incursion's seat, turn
// 35): Eternal Witness's {1}{G}{G} from Island, Talisman of Progress,
// Talisman of Impulse, Talisman of Resilience and a Treasure, with
// Endbringer's {C}{C} ability held. The first plan paid the two {G} with
// the two Talismans (2 life) and kept the Treasure; the judge swapped the
// Talisman of Impulse for the Treasure (1 life), which keeps a second {C}
// open for Endbringer, and cracked it.

func tap114PainTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	damage := func(n int) func(*Game, uuid.UUID, uuid.UUID) error {
		return func(g *Game, controller, _ uuid.UUID) error {
			if p := g.playerByIDLocked(controller); p != nil {
				p.Life -= n
			}
			return nil
		}
	}
	talisman := func(colours string) []ManaAbilityShape {
		return []ManaAbilityShape{
			{TapCost: true, Produced: "{C}", Label: "Add {C}"},
			{TapCost: true, Produced: colours, Label: "Add a colour. 1 damage to you", Rider: damage(1), RiderSelfDamage: 1},
		}
	}
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case "test-tap114-impulse":
			return talisman("{R|G}")
		case "test-tap114-resilience":
			return talisman("{B|G}")
		case "test-tap114-progress":
			return talisman("{W|U}")
		case "test-tap114-treasure":
			return []ManaAbilityShape{{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color"}}
		case "test-tap114-island":
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	toMainPhase(t, g)
	p := g.Seats[0]
	p.Hand.Cards = nil
	p.Life = 12
	return g, p
}

// TestAutoTapHeldCardSwapCracksNoTreasureForALife is the game's board:
// the Treasure stays, and the two Talismans pay the {G}{G} for 2 life.
func TestAutoTapHeldCardSwapCracksNoTreasureForALife(t *testing.T) {
	g, p := tap114PainTable(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "test-tap114-island")
	pushBattlefieldForTest(g, p.ID, "Talisman of Progress", "Artifact", "test-tap114-progress")
	treasure := pushBattlefieldForTest(g, p.ID, "Treasure", "Token Artifact — Treasure", "test-tap114-treasure")
	pushBattlefieldForTest(g, p.ID, "Talisman of Impulse", "Artifact", "test-tap114-impulse")
	pushBattlefieldForTest(g, p.ID, "Talisman of Resilience", "Artifact", "test-tap114-resilience")
	// Endbringer's "{C}{C}, {T}: …" stands in as a held card that prints {C}{C}.
	pushTypedCardToHandWithCost(p, "Held {C}{C}", "Instant", "{C}{C}")

	if err := castAutoTapped(g, p, "{1}{G}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}{G}: %v", err)
	}
	if !g.Battlefield.Contains(treasure) {
		t.Errorf("the Treasure was sacrificed for a {G} a Talisman pays for 1 life")
	}
	if p.Life != 10 {
		t.Errorf("life = %d, want 10 (the two Talismans' {G})", p.Life)
	}
}

// TestAutoTapHeldCardSwapStillTradesPainForPain: the fix bounds Treasures
// only. Where the held {C}{C} is kept by a plan that spends the same life
// and no Treasure, the swap is still made.
func TestAutoTapHeldCardSwapStillTradesPainForPain(t *testing.T) {
	g, p := tap114PainTable(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "test-tap114-island")
	pushBattlefieldForTest(g, p.ID, "Talisman of Progress", "Artifact", "test-tap114-progress")
	pushBattlefieldForTest(g, p.ID, "Talisman of Impulse", "Artifact", "test-tap114-impulse")
	pushBattlefieldForTest(g, p.ID, "Talisman of Resilience", "Artifact", "test-tap114-resilience")
	pushTypedCardToHandWithCost(p, "Held {C}", "Instant", "{C}")

	if err := castAutoTapped(g, p, "{1}{G}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}{G}: %v", err)
	}
	if !tappedForTest(g, island) {
		t.Errorf("the Island should pay the {1}, keeping Talisman of Progress's {C} for the held {C}")
	}
	if p.Life != 10 {
		t.Errorf("life = %d, want 10", p.Life)
	}
}
