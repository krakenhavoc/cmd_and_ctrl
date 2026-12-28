package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Dogronmaster — {2}{W}{R}{G} Legendary Creature — Dragon Dog 3/2
// (Unknown Event, GAP8 batch g011, #6479):
//
//	"Flying
//	 Whenever The Dogronmaster or another Dragon or Dog enters the
//	 battlefield under your control, create a token that's a copy of the
//	 card Armadillo Cloak and attach it to that creature."
//
// One trigger: the Dogronmaster's own entry, or a Dragon or Dog entering
// under its controller's control (the two types read through the
// Dogronmaster's text, CR 612.2). It creates a token copy of the catalog's
// Armadillo Cloak (CR 707.2, seam S8-03) that enters attached to the creature
// that entered, so the Aura asks no CR 303.4f question; a creature that is no
// longer on the battlefield, or that the Aura can't legally enchant, leaves
// the token uncreated (CR 303.4i). Flying is printed. No simplification.
const theDogronmasterArmadilloCloak = "15397a59-70a8-441f-abf7-230405a1602b"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "0631a529-4af6-47a4-b913-efbe6b2aadfd",
		Name:         "The Dogronmaster",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, theDogronmasterEntered,
				"The Dogronmaster — create a token that's a copy of Armadillo Cloak attached to that creature",
				func(g *game.Game, item *game.StackItem) error {
					// An Aura with nothing to be attached to is not created (CR 303.4i).
					if item.Trigger == nil || !effects.NewContext(g, item).TriggerSubjectHere(item.Trigger.Event.CardID) {
						return nil
					}
					t, ok := game.CatalogTemplateForEffect(theDogronmasterArmadilloCloak)
					if !ok {
						return nil
					}
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: item.Controller,
						Source:     item.SourceCardID,
						Groups: []game.TokenGroup{{
							Template: effects.CopiedToken(effects.TokenCopyTemplateFromCard(t)),
							Count:    1,
							Entry:    game.TokenEntryOptions{AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: item.Trigger.Event.CardID}},
						}},
					}, game.KeyedTail{})
				}),
		},
	})
}

// theDogronmasterEntered is "The Dogronmaster or another Dragon or Dog enters
// the battlefield under your control".
func theDogronmasterEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID == source.InstanceID {
		return true
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && (c.HasSubtype(source.TextSubtype("Dragon")) || c.HasSubtype(source.TextSubtype("Dog")))
}
