package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// God-Eternal Oketra — Legendary Creature — Zombie God {3}{W}{W}, 3/6
// (EDHREC rank 2435):
//
//	"Double strike
//	 Whenever you cast a creature spell, create a 4/4 black Zombie
//	 Warrior creature token with vigilance.
//	 When God-Eternal Oketra dies or is put into exile from the
//	 battlefield, you may put it into its owner's library third from
//	 the top."
//
// The creature deck's token engine that will not stay dead. The cast
// trigger is Lifecrafter's Bestiary's condition (the spell's type
// read off the stack) making the 4/4; cast, not resolve, so a
// countered creature still makes a Zombie. The return is one
// printed ability with two conditions — its own EventLTB bound for a
// graveyard or exile; a bounce or a library tuck is neither — with a
// "you may" prompt, and on "yes" the card is tucked to the top of
// its owner's library and slid under the top two (on the bottom when
// the library holds fewer than two, the printed ruling). The card is
// looked up as the trigger resolves: an Oketra that has since moved
// on — a commander its owner sent to the command zone at the
// CR 903.9a prompt, a graveyard exiled in response — is left where it
// is. The dies trigger fires first either way (ADR 0115).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3b03358d-f87e-4939-afc9-5ee3f044146a",
		Name:            "God-Eternal Oketra",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CreatureSpellCastByYou(ev, source, g)
			}, "God-Eternal Oketra — create a 4/4 black Zombie Warrior with vigilance", effects.Do(effects.CreateToken{Template: effects.TokenCard("4/4 black Zombie Warrior with vigilance"), N: 1})),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsCreature, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 4, CreatureTokenToughness: 4, CreatureTokenKeywords: "vigilance"}),
			effects.Optional(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B22SelfDiedOrWasExiledFromBattlefield(ev, source)
			}, "God-Eternal Oketra — put it into its owner's library third from the top", effects.TuckSelfThirdFromTop), "God-Eternal Oketra — put it into its owner's library third from the top?"),
		},
	})
}
