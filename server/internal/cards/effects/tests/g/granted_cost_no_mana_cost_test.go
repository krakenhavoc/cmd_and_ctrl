package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 118.6: a flashback or escape cost "equal to its mana cost" is unpayable
// for a card with no mana cost.

const ancestralVisionOracle = "9728dec9-d482-4c7a-8cdc-44d010dc878d"

func grantedCostYard(g *game.Game, p *game.Player, name, typeLine, cost, oracle string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost,
			Layout: "normal", Owner: p.ID, Controller: p.ID, KnownBy: map[uuid.UUID]bool{p.ID: true}})
	})
	return id
}

func TestAncestralVisionIsNotCastThroughAGrantedFlashbackOrEscape(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle, alt string }{
		{"Lier, Disciple of the Drowned", "Legendary Creature — Human Wizard", "f224db3d-cdd2-43f2-b625-4b861efa6449", "flashback"},
		{"Underworld Breach", "Enchantment", "27e0948b-9916-473b-8d8c-a51bdfbc7457", "escape"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[0]
			effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
			effectstest.DcMana(t, g, me.ID, "{U}{U}{U}")
			cast := func(id uuid.UUID, targets []game.TargetRef) error {
				p := game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: tc.alt, Targets: targets}
				if tc.alt == "escape" {
					for i := 0; i < 3; i++ {
						p.AltCostIDs = append(p.AltCostIDs, grantedCostYard(g, me, "Fodder", "Creature — Bear", "{G}", ""))
					}
				}
				return g.CastSpell(me.ID, id, p)
			}
			vision := grantedCostYard(g, me, "Ancestral Vision", "Sorcery", "", ancestralVisionOracle)
			if err := cast(vision, []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}); err == nil {
				t.Error("Ancestral Vision was cast from the graveyard for nothing (CR 118.6)")
			}
			// The same grant on a card that has a mana cost.
			plain := grantedCostYard(g, me, "Plain Sorcery", "Sorcery", "{U}", "")
			if err := cast(plain, nil); err != nil {
				t.Errorf("a {U} sorcery through the same grant: %v", err)
			}
		})
	}
}
