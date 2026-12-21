package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit8_test.go — the auto-tapper's boards from tapaudit7 that
// tap8 split out: a land enchanted with Weirding Wood whose two mana the
// planner never reached (#7037), and an Izzet Signet left unused where
// funding it keeps a held card payable (#7039).

const (
	testTapaudit8Grove    = "test-7037-weirding-wood-grove"
	testTapaudit8Talisman = "test-7039-talisman-of-progress"
)

// withTapaudit8Talisman serves Talisman of Progress with a rider that
// deals its 1 damage, so a test reads the colour it was tapped for off
// the controller's life, and the Signets and lands of costedHook.
func withTapaudit8Talisman(t *testing.T) {
	t.Helper()
	withCatalogHook(t, costedHook)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID != testTapaudit8Talisman {
			return nil
		}
		return []ManaAbilityShape{
			{TapCost: true, Produced: "{C}", Label: "Add {C}"},
			{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}. 1 damage to you", RiderSelfDamage: 1,
				Rider: func(g *Game, controller, _ uuid.UUID) error {
					for _, p := range g.Seats {
						if p.ID == controller {
							p.Life--
						}
					}
					return nil
				}},
		}
	})
}

// tapaudit8Table is neighbourTable with Sunpetal Grove enchanted with
// Weirding Wood: its own {G} or {W}, and the Aura's two of any one colour.
func tapaudit8Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := neighbourTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testTapaudit8Grove {
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G|W}", Label: "Add {G} or {W}"},
				{TapCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
			}
		}
		return nil
	})
	return g, p
}

// Ugin's Mastery's board (seed 37203, #7037) at its root: with On the
// Trail {1}{G} in hand, the Grove alone could not pay {1}{G} or {1}{W}.
// The coloured pass booked its own {G|W}, and the move onto the
// {G}{G} sibling (#6833) was refused because the booked candidate kept
// the gather's hand-demand stamp while the recruit had re-stamped the
// sibling. So a payable cast was refused, and the held-card judge read On
// the Trail as unpayable from the Grove.
func TestAutoTapPaysOneAndAColourFromAWeirdingWoodLandAloneBesideAHeldCard(t *testing.T) {
	for _, cost := range []string{"{1}{G}", "{1}{W}"} {
		t.Run(cost, func(t *testing.T) {
			g, p := tapaudit8Table(t)
			grove := pushBattlefieldForTest(g, p.ID, "Sunpetal Grove", "Land", testTapaudit8Grove)
			pushHandSpell(p, "On the Trail", "Enchantment", "{1}{G}")

			if !topUpPays(g, p.ID, costFor(t, cost)) {
				t.Errorf("the move list says %s is unpayable", cost)
			}
			if err := castAutoTapped(g, p, cost); err != nil {
				t.Fatalf("auto-tapped %s: %v", cost, err)
			}
			if !tappedForTest(g, grove) {
				t.Error("the Grove was not tapped")
			}
			if n := p.ManaPool.Total(); n != 0 {
				t.Errorf("pool = %v, want nothing floating", p.ManaPool)
			}
		})
	}
}

// Knowledge Is Power's board (seed 37216, #7037): an Island enchanted
// with Weirding Wood, two Islands, two Plains and Hostile Desert pay
// {3}{W}{U}, with Seal of Cleansing {1}{W} held. The planner tapped the
// enchanted Island for its {U} among the five lands, and the held cards'
// climb swapped it for the Desert, so a utility land was tapped. The
// enchanted Island's two, the other Islands and a Plains pay, and a
// Plains and the Desert stay untapped for the Seal.
func TestAutoTapReachesAnIdleWeirdingWoodLandsTwoBeforeAUtilityLand(t *testing.T) {
	g, p := tapaudit8Table(t)
	weirded := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testNeighbourWeirdedIsland)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	desert := pushBattlefieldForTest(g, p.ID, "Hostile Desert", "Land", testKeepStripMine)
	pushHandSpell(p, "Seal of Cleansing", "Enchantment", "{1}{W}")

	if err := castAutoTapped(g, p, "{3}{W}{U}"); err != nil {
		t.Fatalf("auto-tapped {3}{W}{U}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"the enchanted Island": weirded}, map[string]uuid.UUID{"Hostile Desert": desert})
	if n := tappedCount(g, p.ID); n != 4 {
		t.Errorf("%d permanents tapped, want 4", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with no utility land and nothing held, the Weirding Wood
// land left out of a plan of plain lands that pays in full stays out.
// Its two would tap one land fewer, but leave the same mana, so the plan
// is not changed.
func TestAutoTapLeavesAnIdleWeirdingWoodLandWhenNothingIsGained(t *testing.T) {
	g, p := tapaudit8Table(t)
	pushBattlefieldForTest(g, p.ID, "Sunpetal Grove", "Land", testTapaudit8Grove)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	pushBattlefieldForTest(g, p.ID, "Command Tower", "Land", testNeighbourTower)

	if err := castAutoTapped(g, p, "{4}"); err != nil {
		t.Fatalf("auto-tapped {4}: %v", err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Salvation Colossus's board (seed 37509, #7039): four Islands, a
// Mountain, a Plains, Talisman of Progress, Urza's Power Plant (its {C})
// and Izzet Signet pay {6}{W}{W}, with Thought Vessel {2} held and a
// Mountain in hand to play. Lands alone pay, tapping every land and
// stranding the Signet; the costed retry asked only the plain candidates,
// and without the Talisman's painful {W} they cannot make {W}{W}. A land
// funds the Signet, whose {U}{R} pays in its place, so a land stays for
// Thought Vessel beside the Mountain to play: the same eight taps.
func TestAutoTapFundsAStrandedSignetWhenThePlanMustSpendTheTalismansColour(t *testing.T) {
	withTapaudit8Talisman(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	p.Life = 20
	var lands []uuid.UUID
	for range 4 {
		lands = append(lands, pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", ""))
	}
	lands = append(lands, pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", ""))
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Progress", "Artifact", testTapaudit8Talisman)
	pushBattlefieldForTest(g, p.ID, "Urza's Power Plant", "Land — Urza's Power-Plant", "zz-wastes")
	signet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", "zz-izzet")
	pushHandSpell(p, "Thought Vessel", "Artifact", "{2}")
	pushTypedCardToHandWithCost(p, "Mountain", "Basic Land — Mountain", "")

	if err := castAutoTapped(g, p, "{6}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {6}{W}{W}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Izzet Signet": signet, "Plains": plains, "Talisman of Progress": talisman}, nil)
	left := 0
	for _, id := range lands {
		if !tappedForTest(g, id) {
			left++
		}
	}
	if left != 1 {
		t.Errorf("%d of the Islands and the Mountain left untapped, want 1", left)
	}
	if p.Life != 19 {
		t.Errorf("life = %d, want 19: the Talisman's {W} and nothing more", p.Life)
	}
	if n := tappedCount(g, p.ID); n != 8 {
		t.Errorf("%d permanents tapped, want 8", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with a second Plains the plain candidates pay {W}{W}, and
// the Talisman's painful colour is not reached for.
func TestAutoTapFundsAStrandedSignetWithoutTheTalismanWhenPlainsPay(t *testing.T) {
	withTapaudit8Talisman(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	p.Life = 20
	for range 3 {
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	}
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	pushBattlefieldForTest(g, p.ID, "Talisman of Progress", "Artifact", testTapaudit8Talisman)
	signet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", "zz-izzet")

	if err := castAutoTapped(g, p, "{4}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {4}{W}{W}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Izzet Signet": signet}, nil)
	if p.Life != 20 {
		t.Errorf("life = %d, want 20: the Plains pay {W}{W}", p.Life)
	}
}
