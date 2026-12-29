package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap108_locked_reserve_test.go — #9973 (tap108). tap107's audit
// board for tap105's held-card judge (autotap_held_locked.go): a cast whose
// locked source makes a colour another held card needs, so the payment has
// to keep the other held cards castable from the unlocked sources left.

const (
	testTap108Talisman = "test-9973-talisman-of-progress"
	testTap108WU       = "test-9973-wu-dual"
)

// tap108CopyLand is T5 (m3c), seed 10710501, turn 6, seq 1045, as the
// move was sent: Copy Land {2}{U} from Glacial Fortress, Sea of Clouds,
// Talisman of Progress, two Mountains and Clifftop Retreat, with Glacial
// Fortress locked for the hold on Stroke of Midnight {2}{W}, and Tempt
// with Mayhem {1}{R}{R}, Brainstorm {U} and Commander's Sphere {3} in
// hand besides. Sea of Clouds is untapped; its entry rule is no part of
// the payment.
func tap108CopyLand(t *testing.T, tempt bool) (g *Game, p *Player, fortress, clifftop uuid.UUID, mountains []uuid.UUID) {
	t.Helper()
	g, p = tap105Table(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testTap108WU {
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}"}}
		}
		if oracleID != testTap108Talisman {
			return nil
		}
		return []ManaAbilityShape{
			{TapCost: true, Produced: "{C}", Label: "Add {C}"},
			{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}. 1 damage to you", RiderSelfDamage: 1,
				Rider: func(g *Game, controller, _ uuid.UUID) error {
					for _, s := range g.Seats {
						if s.ID == controller {
							s.Life--
						}
					}
					return nil
				}},
		}
	})
	fortress = pushBattlefieldForTest(g, p.ID, "Glacial Fortress", "Land", testTap108WU)
	pushBattlefieldForTest(g, p.ID, "Sea of Clouds", "Land", testTap108WU)
	pushBattlefieldForTest(g, p.ID, "Talisman of Progress", "Artifact", testTap108Talisman)
	for range 2 {
		mountains = append(mountains, pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap105Mountain))
	}
	clifftop = pushBattlefieldForTest(g, p.ID, "Clifftop Retreat", "Land", testTap105RW)
	pushHandSpell(p, "Stroke of Midnight", "Instant", "{2}{W}")
	if tempt {
		pushHandSpell(p, "Tempt with Mayhem", "Sorcery", "{1}{R}{R}")
	}
	pushHandSpell(p, "Brainstorm", "Instant", "{U}")
	pushHandSpell(p, "Commander's Sphere", "Artifact", "{3}")
	return g, p, fortress, clifftop, mountains
}

// The board as tap107 found it: develop tapped Sea of Clouds and both
// Mountains, leaving one red source (Clifftop Retreat) for Tempt with
// Mayhem's {R}{R}. A Mountain and Clifftop Retreat left beside the lock
// keep Tempt, Stroke and Brainstorm each castable.
func TestAutoTapCopyLandKeepsTwoRedSourcesBesideTheLockedFortress(t *testing.T) {
	g, p, fortress, clifftop, mountains := tap108CopyLand(t, true)
	life := p.Life
	if err := castLockedAutoTapped(g, p, "{2}{U}", fortress); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"the locked Glacial Fortress": fortress, "Clifftop Retreat": clifftop})
	left := 0
	for _, id := range mountains {
		if !tappedForTest(g, id) {
			left++
		}
	}
	if left != 1 {
		t.Errorf("%d Mountains left untapped, want 1 beside Clifftop Retreat for Tempt with Mayhem {1}{R}{R}", left)
	}
	if p.Life != life {
		t.Errorf("life %d, want %d: no blue or white is owed beside Sea of Clouds, so the Talisman pays {C} if it pays", p.Life, life)
	}
}

// The guard: with no red card held beyond what the lock pays, the cast
// still pays from three unlocked sources and floats nothing.
func TestAutoTapCopyLandWithNoRedCardHeldStillPaysFromTheUnlocked(t *testing.T) {
	g, p, fortress, _, _ := tap108CopyLand(t, false)
	if err := castLockedAutoTapped(g, p, "{2}{U}", fortress); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"the locked Glacial Fortress": fortress})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
