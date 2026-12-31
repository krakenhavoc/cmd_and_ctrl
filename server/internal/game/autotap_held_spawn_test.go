package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_spawn_test.go — #10302 (the owner's decision of
// 2026-12-31): the held-card climb may sacrifice one {C}-only Eldrazi
// Spawn or Scion for a held card castable in this step, unless the token
// is needed as a blocker. The boards are tap127's audit's, from seeds
// 1270002, 1272002 and 1270501.

func pushScion(g *Game, p *Player) uuid.UUID {
	return pushIntrinsicPermanent(g, p, "Eldrazi Scion", "Token Creature — Eldrazi Scion", spawnAbility(), nil)
}

func spawnsLeft(g *Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if g.Battlefield.Contains(id) {
			n++
		}
	}
	return n
}

// hermitBoard is seed 1270002's turn 20, seat 1's precombat main: Forest
// ×2, Swamp ×2, Temple of Malady and three Eldrazi Spawn, with Squirrel
// Sovereign {1}{G} and Crack Open {2}{G} in hand. It returns the three
// green sources and the Spawns.
func hermitBoard(t *testing.T) (*Game, *Player, []uuid.UUID, []uuid.UUID) {
	t.Helper()
	g, p := heldTable(t)
	p.Hand.Cards = nil
	forests := []uuid.UUID{
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", ""),
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", ""),
	}
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	forests = append(forests, pushBattlefieldForTest(g, p.ID, "Temple of Malady", "Land — Swamp Forest", ""))
	spawns := []uuid.UUID{pushSpawn(g, p), pushSpawn(g, p), pushSpawn(g, p)}
	pushHandSpell(p, "Squirrel Sovereign", "Creature — Squirrel Noble", "{1}{G}")
	pushHandSpell(p, "Crack Open", "Sorcery", "{2}{G}")
	return g, p, forests, spawns
}

// Seed 1270002, turn 20: Deep Forest Hermit {3}{G}{G} took both Forests,
// both Swamps and the Temple, and Squirrel Sovereign was stranded. One
// Spawn for a generic pip keeps a Forest, and a Forest and a Spawn pay
// for the Sovereign.
func TestAutoTapSpendsASpawnToKeepAHeldCard1270002(t *testing.T) {
	g, p, forests, spawns := hermitBoard(t)
	if err := castAutoTapped(g, p, "{3}{G}{G}"); err != nil {
		t.Fatalf("auto-tapped {3}{G}{G}: %v", err)
	}
	if got := tappedAmong(g, forests...); got != 2 {
		t.Errorf("%d of the Forests and the Temple tapped, want 2: the third is Squirrel Sovereign's {G}", got)
	}
	if got := spawnsLeft(g, spawns); got != 2 {
		t.Errorf("%d Spawns left, want 2: one pays a generic pip", got)
	}
}

// Seed 1272002, turn 26 (its shape): a {1}{U} sorcery from an Island and
// a Forest stranded Sakura-Tribe Elder {1}{G} beside two Eldrazi Scion.
// The Island and a Scion pay, and the Forest and the other Scion pay for
// the Elder.
func TestAutoTapSpendsAScionToKeepAHeldCard1272002(t *testing.T) {
	g, p := heldTable(t)
	p.Hand.Cards = nil
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	scions := []uuid.UUID{pushScion(g, p), pushScion(g, p)}
	pushHandSpell(p, "Sakura-Tribe Elder", "Creature — Snake Shaman", "{1}{G}")
	if err := castAutoTapped(g, p, "{1}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}: %v", err)
	}
	if tappedForTest(g, forest) {
		t.Error("the Forest was tapped: Sakura-Tribe Elder needs it")
	}
	if !tappedForTest(g, island) {
		t.Error("the Island was not tapped for the {U}")
	}
	if got := spawnsLeft(g, scions); got != 1 {
		t.Errorf("%d Scions left, want 1", got)
	}
}

// Seed 1270501, turn 26: Ulalek, Fused Atrocity's five {C/X} pips took
// one Scion and the Swamp for its {C/B}, which stranded Black Market
// Connections {2}{B}. The second Scion's {C} pays {C/B} and leaves the
// Swamp, a Forest and an Island for it. (The game's Arcane Signet is a
// Talisman's {C} here: one more source for a {C/X} pip.)
func TestAutoTapSpendsAScionOnAColorlessHybridPip1270501(t *testing.T) {
	g, p := heldTable(t)
	p.Hand.Cards = nil
	pushBattlefieldForTest(g, p.ID, "Talisman of Indulgence", "Artifact", testHeldTalisman)
	for range 2 {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	}
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	scions := []uuid.UUID{pushScion(g, p), pushScion(g, p)}
	pushHandSpell(p, "Black Market Connections", "Enchantment", "{2}{B}")
	if err := castAutoTapped(g, p, "{C/W}{C/U}{C/B}{C/R}{C/G}"); err != nil {
		t.Fatalf("auto-tapped Ulalek: %v", err)
	}
	if tappedForTest(g, swamp) {
		t.Error("the Swamp was tapped: Black Market Connections needs it")
	}
	if got := spawnsLeft(g, scions); got != 0 {
		t.Errorf("%d Scions left, want 0", got)
	}
}

// The exception: a Spawn the player may need as a blocker is kept, and
// the Forest pays as before.
func TestAutoTapKeepsASpawnForAHeldCardWhenItMayBlock(t *testing.T) {
	for _, tc := range []struct {
		name   string
		power  int // one opponent's creature, against 40 life
		others int // other untapped creatures of the payer's
		spends bool
	}{
		{name: "no threat", spends: true},
		{name: "under 40% of life", power: 15, spends: true},
		{name: "40% of life", power: 16},
		// #7562's count: a body goes when three untapped creatures stay
		// beside it, the other Spawns included.
		{name: "a big attacker, one other blocker", power: 20, others: 1, spends: true},
		{name: "a big attacker, the Spawns alone", power: 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p, forests, spawns := hermitBoard(t)
			if tc.power > 0 {
				pushCreatureFor(t, g, g.Seats[1], tc.power, tc.power)
			}
			for range tc.others {
				pushCreatureFor(t, g, p, 1, 1)
			}
			if err := castAutoTapped(g, p, "{3}{G}{G}"); err != nil {
				t.Fatalf("auto-tapped {3}{G}{G}: %v", err)
			}
			want := 3
			if tc.spends {
				want = 2
			}
			if got := spawnsLeft(g, spawns); got != want {
				t.Errorf("%d Spawns left, want %d", got, want)
			}
			if tc.spends {
				if got := tappedAmong(g, forests...); got != 2 {
					t.Errorf("%d green sources tapped, want 2", got)
				}
			}
		})
	}
}

// Guards: a Treasure, two Spawns, and a held card the next turn's mana
// pays are not reasons to sacrifice.
func TestAutoTapHeldSpawnGuards(t *testing.T) {
	t.Run("a Treasure is not spent for a held card", func(t *testing.T) {
		g, p := heldTable(t)
		p.Hand.Cards = nil
		forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
		treasure := pushTreasure(g, p)
		pushHandSpell(p, "Sakura-Tribe Elder", "Creature — Snake Shaman", "{1}{G}")
		if err := castAutoTapped(g, p, "{1}{U}"); err != nil {
			t.Fatalf("auto-tapped {1}{U}: %v", err)
		}
		if !tappedForTest(g, forest) || !g.Battlefield.Contains(treasure) {
			t.Error("the Treasure was cracked to keep the Forest")
		}
	})
	t.Run("one Spawn, not two", func(t *testing.T) {
		g, p := heldTable(t)
		p.Hand.Cards = nil
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
		spawns := []uuid.UUID{pushSpawn(g, p), pushSpawn(g, p), pushSpawn(g, p)}
		pushHandSpell(p, "Rampant Growth", "Sorcery", "{1}{G}{G}")
		if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
			t.Fatalf("auto-tapped {2}{U}: %v", err)
		}
		if got := spawnsLeft(g, spawns); got != 3 {
			t.Errorf("%d Spawns left, want 3: two would be needed", got)
		}
	})
	t.Run("a held card already payable", func(t *testing.T) {
		g, p := heldTable(t)
		p.Hand.Cards = nil
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
		spawn := pushSpawn(g, p)
		pushHandSpell(p, "Llanowar Elves", "Creature — Elf Druid", "{G}")
		if err := castAutoTapped(g, p, "{1}{U}"); err != nil {
			t.Fatalf("auto-tapped {1}{U}: %v", err)
		}
		if !g.Battlefield.Contains(spawn) {
			t.Error("the Spawn was sacrificed though a Forest pays the held card")
		}
	})
}
