package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dunbarrow Revivalist — Creature — Human Warlock {1}{B}, 3/1 (Alchemy:
// Wilds of Eldraine, S82 GAP7 f101, #6479):
//
//	"Bargain
//	 When Dunbarrow Revivalist enters, you get a one-time boon with 'When one
//	 or more creatures enter under your control, create a Wicked Role token
//	 attached to one of them.' Then if Dunbarrow Revivalist was bargained,
//	 return a creature card from your graveyard to your hand."
//
// Bargain is the shared optional cost (G2Bargain). The boon is
// EmblemSpec{Boon: true}; its trigger is one per batch of entries
// (CR 603.2c), and with several creatures in the batch the controller picks
// the host, among those still on the battlefield. The return is a choice from
// the graveyard, not a target, made after the boon is gained.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "77c58418-f08d-4324-87dd-4c4c86f32a03",
		Name:          "Dunbarrow Revivalist",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.G2Bargain()},
		Triggered: []game.TriggeredAbility{
			effects.CapturingBargained(effects.WhenThisEnters("Dunbarrow Revivalist — you get a one-time boon; then if it was bargained, return a creature card from your graveyard to your hand",
				effects.Do(effects.CreateEmblem{}, effects.If{Cond: effects.CondSourceWasBargained{}, Then: []effects.Applier{effects.ReturnChosenFromGraveyard{
					Question: "Dunbarrow Revivalist — return a creature card from your graveyard to your hand",
					Match:    func(c game.Card) bool { return c.IsCreature() },
					Min:      1,
					Max:      1,
					ToHand:   true,
				}}}))),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Dunbarrow Revivalist boon",
			Text:      "When one or more creatures enter under your control, create a Wicked Role token attached to one of them.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{effects.Gap7F101WickedRoleBoon("Dunbarrow Revivalist boon — create a Wicked Role token attached to one of them")},
		},
	})
}
