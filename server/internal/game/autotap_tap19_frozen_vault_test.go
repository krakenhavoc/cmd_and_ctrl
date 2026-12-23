package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap19_frozen_vault_test.go — #7423. Mana Vault is frozen (it
// doesn't untap in the untap step, #1242), so the planner ranks it last.
// When it has to be tapped anyway, its spare {C} funds Arcum's
// Astrolabe, and the lands stay untapped. The costed planner booked both
// lands before the Vault, and #6931's retries, each with one entry left
// out, still tapped the other land.

// frozenVaultBoard is seed 103306 r3's board: Mana Vault (frozen),
// Arcum's Astrolabe, a snow Island and Highland Weald ({R} or {G}).
func frozenVaultBoard(t *testing.T) (g *Game, p *Player, vault, astrolabe, island, weald uuid.UUID) {
	t.Helper()
	g = newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p = g.Seats[0]
	vault = pushIntrinsicPermanent(g, p, "Test Vault", "Artifact",
		[]ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "{T}: Add {C}{C}{C}"}}, nil)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == vault {
			g.Battlefield.Cards[i].NextUntapSkips = []UntapSkip{{}}
		}
	}
	astrolabe = pushIntrinsicPermanent(g, p, "Test Astrolabe", "Snow Artifact",
		[]ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W|U|B|R|G}", Label: "{1}, {T}: Add one mana of any color"}}, nil)
	island = pushIntrinsicPermanent(g, p, "Test Snow Island", "Basic Snow Land — Island",
		[]ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "{T}: Add {U}"}}, nil)
	weald = pushIntrinsicPermanent(g, p, "Test Weald", "Snow Land",
		[]ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "{T}: Add {R} or {G}"}}, nil)
	return g, p, vault, astrolabe, island, weald
}

// Frost Raptor {2}{U}: the Vault's {C}{C} and the Astrolabe's {U}, which
// the Vault's third {C} funds. The Island and the Weald stay untapped,
// and nothing floats.
func TestAutoTapFundsTheAstrolabeFromAFrozenVaultItMustTap(t *testing.T) {
	g, p, vault, astrolabe, island, weald := frozenVaultBoard(t)
	spell := pushHandSpell(p, "Test Raptor", "Creature — Bird", "{2}{U}")

	castHeld(t, g, p, spell)
	if !tappedForTest(g, vault) || !tappedForTest(g, astrolabe) {
		t.Errorf("Vault tapped = %v, Astrolabe tapped = %v, want both", tappedForTest(g, vault), tappedForTest(g, astrolabe))
	}
	if tappedForTest(g, island) || tappedForTest(g, weald) {
		t.Errorf("Island tapped = %v, Weald tapped = %v, want both untapped", tappedForTest(g, island), tappedForTest(g, weald))
	}
	if len(p.ManaPool) != 0 {
		t.Errorf("pool after the cast = %+v, want nothing floating", p.ManaPool)
	}
}

// {1}{U}: the lands pay alone, so the frozen Vault stays untapped.
func TestAutoTapLeavesAFrozenVaultWhenTheLandsPay(t *testing.T) {
	g, p, vault, _, island, weald := frozenVaultBoard(t)
	spell := pushHandSpell(p, "Test Drake", "Creature — Drake", "{1}{U}")

	castHeld(t, g, p, spell)
	if tappedForTest(g, vault) {
		t.Error("the frozen Vault was tapped; the Island and the Weald pay {1}{U}")
	}
	if !tappedForTest(g, island) || !tappedForTest(g, weald) {
		t.Errorf("Island tapped = %v, Weald tapped = %v, want both", tappedForTest(g, island), tappedForTest(g, weald))
	}
}
