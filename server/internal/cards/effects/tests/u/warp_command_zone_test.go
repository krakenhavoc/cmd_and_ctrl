package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// warp_command_zone_test.go — warp is "You may cast this card from your
// hand for its warp cost" (CR 702.185a), so a commander with warp is cast
// from the command zone for its mana cost only.

const haliyaGuidedOracle = "9b0af3ad-1b4d-4480-af91-fe9baee5d1c5"

func TestACommanderCannotBeWarpedFromTheCommandZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	haliya := game.Card{
		InstanceID: uuid.New(), Name: "Haliya, Guided by Light",
		TypeLine: "Legendary Creature — Human Soldier", ManaCost: "{2}{W}", Colors: []string{"W"},
		OracleID: haliyaGuidedOracle, Power: 3, Toughness: 3,
		Owner: me.ID, Controller: me.ID, IsCommander: true,
	}
	me.Command.PushTop(haliya)
	effectstest.AdvanceToMainForTest(t, g)

	offers := func(zone game.ZoneKind) []string {
		var keys []string
		g.WithWriteLock(func() {
			for _, o := range g.CastOffersForLocked(me.ID, haliya, zone, nil) {
				if o == nil {
					keys = append(keys, "printed")
				} else {
					keys = append(keys, o.Key)
				}
			}
		})
		return keys
	}
	if got := offers(game.ZoneCommand); len(got) != 1 || got[0] != "printed" {
		t.Errorf("offers from the command zone %v, want the printed cost alone", got)
	}
	if got := offers(game.ZoneHand); len(got) != 2 || got[1] != "warp" {
		t.Errorf("offers from the hand %v, want the printed cost and warp", got)
	}
	if err := g.CastSpell(me.ID, haliya.InstanceID, game.CastSpellParams{
		FromZone: string(game.ZoneCommand), AlternativeCost: "warp",
	}); err == nil {
		t.Fatal("Haliya was warped from the command zone")
	}
	if err := g.CastSpell(me.ID, haliya.InstanceID, game.CastSpellParams{
		FromZone: string(game.ZoneCommand),
	}); err != nil {
		t.Fatalf("cast from the command zone for the mana cost: %v", err)
	}
}
