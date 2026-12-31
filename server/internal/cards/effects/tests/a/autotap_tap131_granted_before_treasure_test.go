package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap131_granted_before_treasure_test.go — tap131. Brightcap
// Badger gives each Saproling "{T}: Add {G}." (ADR 0093's granted
// creature mana, planned in the last-resort tier with Treasures). Seed
// 1310213 t46: Domri, Anarch of Bolas {1}{R}{G} from Rootbound Crag, Sol
// Ring and a Saproling was paid with a cracked Treasure instead of the
// Saproling. The planner booked the Saproling (a source that stays on
// the battlefield sorts before one it sacrifices, tap96), and the held
// cards' retry (#6857) swapped it for the Treasure: it taps one mana
// creature fewer (#6690's Keep), and its thrift counted the Saproling's
// tap as used up as the Treasure is. A retry now sacrifices no more than
// the plan it replaces.

const (
	tap131CragOracle   = "9516c4c1-d72d-434f-97e1-6a862434a169"
	tap131SolOracle    = "6ad8011d-3471-4369-9d68-b264cc027487"
	tap131BadgerOracle = "f61c0fc0-7241-455e-bbf5-f1f3862d46e3"
)

// tap131Board seats Rootbound Crag, `other` (Sol Ring, or a land with no
// mana ability), a tapped Brightcap Badger, a Saproling and a Treasure,
// with a {1}{R}{G} spell in hand.
func tap131Board(t *testing.T, solRing bool) (g *game.Game, me *game.Player, sap, treasure, spell uuid.UUID) {
	t.Helper()
	g, me, _ = effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Rootbound Crag", "Land", tap131CragOracle, false)
	if solRing {
		effectstest.PushCatalogPermanent(g, me.ID, "Sol Ring", "Artifact", tap131SolOracle, false)
	}
	badger := effectstest.PushCatalogPermanent(g, me.ID, "Brightcap Badger", "Creature — Badger Druid", tap131BadgerOracle, false)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == badger {
			g.Battlefield.Cards[i].Tapped = true
		}
	}
	sap = effectstest.PushCatalogPermanent(g, me.ID, "Saproling", "Token Creature — Saproling", "", false)
	treasure = effectstest.PushToken(g, me.ID, effects.TreasureToken())
	spell = effectstest.HandSpell(me, "Test Walker", "Legendary Planeswalker", "{1}{R}{G}")
	return g, me, sap, treasure, spell
}

func TestAutoTapTapsAGrantedSaprolingBeforeCrackingATreasure(t *testing.T) {
	g, me, sap, treasure, spell := tap131Board(t, true)
	tap41Cast(t, g, me, spell, "{1}{R}{G} beside Sol Ring")
	if !g.Battlefield.Contains(treasure) {
		t.Error("{1}{R}{G} from Rootbound Crag, Sol Ring and a Saproling's granted {G}: the Treasure was cracked")
	}
	assertTapped(t, g, sap, true, "the Saproling")
}

// Guard: with no Sol Ring the Crag, the Saproling and the Treasure are
// all needed, so the Treasure is still cracked.
func TestAutoTapStillCracksATreasureTheGrantedSaprolingCantReplace(t *testing.T) {
	g, me, sap, treasure, spell := tap131Board(t, false)
	tap41Cast(t, g, me, spell, "{1}{R}{G} without Sol Ring")
	if g.Battlefield.Contains(treasure) {
		t.Error("{1}{R}{G} from Rootbound Crag, a Saproling and a Treasure: the Treasure was kept and the cost unpaid")
	}
	assertTapped(t, g, sap, true, "the Saproling")
}
