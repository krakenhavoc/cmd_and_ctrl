package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap32_keep_held_test.go — tap32, #7815. #6834's Keep retry
// funded a Signet from a plain source to keep a mana creature untapped,
// and took that plan whatever it did to the held cards: for a lone {G}
// beside Llanowar Elves, Simic Signet and a Mountain it tapped the Signet
// and the Mountain, floated a {U}, and left a held {1}{U} with only the
// Elves. The retry now keeps the ordinary plan when its costed plan
// leaves fewer held cards payable.

const (
	testT32Elves    = "test-tap32-llanowar-elves"
	testT32Simic    = "test-tap32-simic-signet"
	testT32Talisman = "test-tap32-talisman-of-impulse"
)

// tap32Table is seat 0's precombat main with an empty hand and the
// stubs for the Elves, Simic Signet and Talisman of Impulse.
func tap32Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testT32Elves:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testT32Simic:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{U}", Label: "{1}, {T}: Add {G}{U}"}}
		case testT32Talisman:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}. 1 damage to you", RiderSelfDamage: 1,
					Rider: func(*Game, uuid.UUID, uuid.UUID) error { return nil }},
			}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Life = 40
	p.Hand.Cards = nil
	return g, p
}

func tap32Elves(g *Game, p *Player) uuid.UUID {
	return pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testT32Elves)
}

func tap32Signet(g *Game, p *Player) uuid.UUID {
	return pushBattlefieldForTest(g, p.ID, "Simic Signet", "Artifact", testT32Simic)
}

func tap32Mountain(g *Game, p *Player) uuid.UUID {
	return pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
}

// tap32Untapped fails for each named permanent that was tapped, and for
// mana left floating.
func tap32Untapped(t *testing.T, g *Game, p *Player, want map[string]uuid.UUID) {
	t.Helper()
	heldUntapped(t, g, want)
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The filed board: a lone {G} with {1}{U} held. The Elves pay; the Signet
// and the Mountain stay for the {1}{U}.
func TestKeepRetryLeavesTheSignetForAHeldBlueCard(t *testing.T) {
	g, p := tap32Table(t)
	tap32Elves(g, p)
	signet := tap32Signet(g, p)
	mountain := tap32Mountain(g, p)
	pushHandSpell(p, "Counterspell's cousin", "Instant", "{1}{U}")
	castHeld(t, g, p, pushHandSpell(p, "Giant Growth", "Instant", "{G}"))
	tap32Untapped(t, g, p, map[string]uuid.UUID{"Simic Signet": signet, "Mountain": mountain})
}

// With Talisman of Impulse as the Signet's funder: the retry tapped two
// rocks for a {G} and left the Elves and the Mountain, which pay neither
// held card.
func TestKeepRetryLeavesTheRocksForAHeldBlueCard(t *testing.T) {
	g, p := tap32Table(t)
	signet := tap32Signet(g, p)
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Impulse", "Artifact", testT32Talisman)
	tap32Elves(g, p)
	tap32Mountain(g, p)
	pushHandSpell(p, "Terminate", "Instant", "{B}{R}")
	pushHandSpell(p, "Think Twice", "Instant", "{2}{U}")
	castHeld(t, g, p, pushHandSpell(p, "Giant Growth", "Instant", "{G}"))
	tap32Untapped(t, g, p, map[string]uuid.UUID{"Simic Signet": signet, "Talisman of Impulse": talisman})
	if p.Life != 40 {
		t.Errorf("life = %d, want 40: no Talisman pain", p.Life)
	}
}

// {1}{G} with two Mountains: the Elves and a Mountain pay, and the Signet
// and the other Mountain stay for the {1}{U}.
func TestKeepRetryPaysOneGreenWithTheElvesAndAMountain(t *testing.T) {
	g, p := tap32Table(t)
	elves := tap32Elves(g, p)
	signet := tap32Signet(g, p)
	tap32Mountain(g, p)
	tap32Mountain(g, p)
	pushHandSpell(p, "Mana Leak", "Instant", "{1}{U}")
	castHeld(t, g, p, pushHandSpell(p, "Rampant Growth", "Sorcery", "{1}{G}"))
	tap32Untapped(t, g, p, map[string]uuid.UUID{"Simic Signet": signet})
	if !tappedForTest(g, elves) {
		t.Error("Llanowar Elves stayed untapped: without it a Mountain is the Signet's only funder and the {1}{U} is stranded")
	}
}

// The guard: with no held card at stake the retry still spares the
// Elves (#6834), funding the Signet from the Mountain.
func TestKeepRetryStillSparesTheElvesWithNothingHeld(t *testing.T) {
	g, p := tap32Table(t)
	elves := tap32Elves(g, p)
	tap32Signet(g, p)
	tap32Mountain(g, p)
	castHeld(t, g, p, pushHandSpell(p, "Giant Growth", "Instant", "{G}"))
	if tappedForTest(g, elves) {
		t.Error("Llanowar Elves was tapped: with nothing held, #6834's retry funds the Signet instead")
	}
}

// And when the costed plan leaves as many held cards payable (here a
// held {R} the Mountain-less plan leaves nothing for either way), the
// retry is taken as before.
func TestKeepRetryTakenWhenTheHeldCardsAreNoWorseOff(t *testing.T) {
	g, p := tap32Table(t)
	elves := tap32Elves(g, p)
	tap32Signet(g, p)
	tap32Mountain(g, p)
	tap32Mountain(g, p)
	pushHandSpell(p, "Shock", "Instant", "{R}")
	castHeld(t, g, p, pushHandSpell(p, "Giant Growth", "Instant", "{G}"))
	if tappedForTest(g, elves) {
		t.Error("Llanowar Elves was tapped: Signet and a Mountain pay, and the other Mountain still pays the held {R}")
	}
}
