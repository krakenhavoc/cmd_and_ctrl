package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap98_graveyard_casts_test.go — tap98's audit of the auto-tapper
// on casts out of the graveyard, on catalog rows: it pays the price that
// zone charges and keeps the colours a held card needs. Each board runs in
// both board orders. All of these were already right on develop; they
// pin it.

const (
	tap98ThinkTwiceOracle   = "fa85c5a2-8e83-4624-a35a-a0bbf17ecbb4"
	tap98RottingRatsOracle  = "1f361ae9-98a2-40ff-a579-fa5b9f510df4"
	tap98UroOracle          = "ee302659-59ed-4eef-babe-451b9ccf7f14"
	tap98LightningBoltPrice = "{R}"
)

// Think Twice's flashback is {2}{U}, not its printed {1}{U}: three Islands
// pay it, and the Mountain stays for the held Bolt.
func TestAutoTapPaysThinkTwicesFlashbackAndKeepsTheMountain(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, me, _ := effectstest.SpendTable(t)
		mountain := tap98Lands(g, me, "Mountain", 1, "Island", 3, swap)[0]
		twice := tap47Graveyard(me, "Think Twice", "Instant", tap98ThinkTwiceOracle, "{1}{U}")
		effectstest.HandSpell(me, "Lightning Bolt", "Instant", tap98LightningBoltPrice)
		if err := g.CastSpell(me.ID, twice, game.CastSpellParams{Strict: true, AutoTap: true,
			FromZone: "graveyard", AlternativeCost: "flashback"}); err != nil {
			t.Fatalf("flashback Think Twice: %v", err)
		}
		assertTapped(t, g, mountain, false, "Mountain last "+tap98Order(swap)+": the Mountain")
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Island" && !c.Tapped {
				t.Errorf("Mountain last %s: an Island is untapped; the flashback's {2}{U} wants all three", tap98Order(swap))
			}
		}
	}
}

// Disturb casts the back face at {1}{U}: an Island and an Island pay, and
// the Mountain stays for the held Bolt.
func TestAutoTapPaysDisturbAndKeepsTheMountain(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, me, _ := effectstest.SpendTable(t)
		mountain := tap98Lands(g, me, "Mountain", 1, "Island", 2, swap)[0]
		angler := effectstest.ImportToGraveyard(t, g, effectstest.BaithookAnglerRow(), me)
		effectstest.HandSpell(me, "Lightning Bolt", "Instant", tap98LightningBoltPrice)
		if err := g.CastSpell(me.ID, angler, game.CastSpellParams{Strict: true, AutoTap: true,
			FromZone: "graveyard", AlternativeCost: "disturb"}); err != nil {
			t.Fatalf("disturb Baithook Angler: %v", err)
		}
		assertTapped(t, g, mountain, false, "Mountain last "+tap98Order(swap)+": the Mountain")
	}
}

// Unearth is an activation out of the graveyard ({1}{B}): two Swamps pay,
// and the Mountain stays for the held Bolt.
func TestAutoTapPaysUnearthAndKeepsTheMountain(t *testing.T) {
	for _, swap := range []bool{false, true} {
		g, me, _ := effectstest.SpendTable(t)
		mountain := tap98Lands(g, me, "Mountain", 1, "Swamp", 2, swap)[0]
		rats := tap47Graveyard(me, "Rotting Rats", "Creature — Zombie Rat", tap98RottingRatsOracle, "{1}{B}")
		effectstest.HandSpell(me, "Lightning Bolt", "Instant", tap98LightningBoltPrice)
		if err := g.ActivateCatalogAbility(me.ID, rats, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("unearth Rotting Rats: %v", err)
		}
		assertTapped(t, g, mountain, false, "Mountain last "+tap98Order(swap)+": the Mountain")
	}
}

// tap98HeldEscapeBoard is two Forests first, then three Islands, a {1}
// artifact in hand, and, unless `others` is negative, Uro in the
// graveyard beside `others` other cards. Uro's escape ({G}{G}{U}, exile
// five other cards) needs five. It reports how many Forests the {1} tapped.
func tap98HeldEscapeBoard(t *testing.T, others int) int {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	forests := []uuid.UUID{
		effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false),
		effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false),
	}
	for i := 0; i < 3; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	}
	if others >= 0 {
		tap47Graveyard(me, "Uro, Titan of Nature's Wrath", "Legendary Creature — Elder Giant", tap98UroOracle, "{1}{G}{U}")
	}
	for i := 0; i < others; i++ {
		tap47Graveyard(me, "Fodder", "Instant", "", "{5}")
	}
	spell := effectstest.HandSpell(me, "Trinket", "Artifact", "{1}")
	tap44Cast(t, g, me, spell, "the {1} artifact")
	n := 0
	for _, id := range forests {
		if c := effectstest.FindBattlefieldCardByID(g, id); c != nil && c.Tapped {
			n++
		}
	}
	return n
}

// With five other cards to exile, the held escape keeps both Forests.
func TestAutoTapKeepsTheForestsForAHeldEscape(t *testing.T) {
	if n := tap98HeldEscapeBoard(t, 5); n != 0 {
		t.Errorf("%d Forests tapped beside a held Uro escape, want 0", n)
	}
}

// With four, the escape can't be paid, so Uro is not held: the {1} is paid
// as it is with an empty graveyard.
func TestAutoTapHoldsNoEscapeTheGraveyardCantPay(t *testing.T) {
	empty := tap98HeldEscapeBoard(t, -1)
	if empty == 0 {
		t.Skip("with nothing held the board's order taps no Forest either, so this board can't tell")
	}
	if n := tap98HeldEscapeBoard(t, 4); n != empty {
		t.Errorf("%d Forests tapped beside an Uro with four other cards, want %d, as with an empty graveyard", n, empty)
	}
}
