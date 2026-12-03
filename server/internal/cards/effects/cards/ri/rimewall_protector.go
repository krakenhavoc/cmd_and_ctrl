package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rimewall Protector — Creature — Giant Wizard {1}{U}{U}, 3/4 (Alchemy:
// Kaldheim; S82 GAP7 batch f126, #6479):
//
//	"Ward {1}
//	 When Rimewall Protector enters the battlefield, each other Giant or
//	 Wizard you control and each Giant or Wizard card in your hand
//	 perpetually gains ward {1}."
//
// Ward {1} is the catalog's ward trigger. The perpetual grant (S7-04) is a
// bundle this card registers (ADR 0093): the ward trigger itself, put on
// each other Giant or Wizard permanent you control and each Giant or Wizard
// card in your hand as the ability resolves, so a card in hand has it once
// it is on the battlefield. A creature type is read as the card is now (a
// changeling is both).
//
// No simplification.
const rimewallProtectorWard = "rimewall-protector/ward"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "e5349833-6187-4639-b347-76c6493b17c2",
		Name:         "Rimewall Protector",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       rimewallProtectorWard,
			Triggered: []game.TriggeredAbility{effects.Ward(effects.WardMana("{1}"), "ward {1}")},
			Text:      "Ward {1}",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{1}"), "Rimewall Protector — ward {1}"),
			effects.WhenThisEnters("Rimewall Protector — each other Giant or Wizard you control and each Giant or Wizard card in your hand perpetually gains ward {1}",
				func(g *game.Game, item *game.StackItem) error {
					isGW := func(c game.Card) bool { return c.HasSubtypeWord("Giant") || c.HasSubtypeWord("Wizard") }
					var ids []game.Card
					for _, c := range g.Battlefield.Cards {
						if c.Controller == item.Controller && c.InstanceID != item.SourceCardID && isGW(c) {
							ids = append(ids, c)
						}
					}
					if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
						for _, c := range p.Hand.Cards {
							if isGW(c) {
								ids = append(ids, c)
							}
						}
					}
					for _, c := range ids {
						if err := g.PerpetuallyModifyForEffect(c.InstanceID, "Rimewall Protector", game.GrantAbilitiesMod(rimewallProtectorWard)); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
