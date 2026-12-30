package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Timothar, Baron of Bats — Legendary Creature — Vampire Noble {4}{B}{B},
// 4/4 (Commander, #5368):
//
//	"Ward—Discard a card.
//	 Whenever another nontoken Vampire you control dies, you may pay {1}
//	 and exile it. If you do, create a 1/1 black Bat creature token with
//	 flying. It gains "When this token deals combat damage to a player,
//	 sacrifice it and return the exiled card to the battlefield
//	 tapped.""
//
// The ward is Forum Necroscribe's, and it is Timothar's alone: the Bat
// gains only the quoted trigger (#8895). The trigger fires for each other
// nontoken Vampire (read as it last existed, CR 603.10a) that was under
// your control when it died. {1} is paid as the trigger resolves, then the
// card is exiled; only a card that reached exile makes the Bat. The Bat is
// linked to that card (CR 607.2a, Card.LinkedPermanent), and Timothar is
// not, so Bats of several deaths each return their own card. When a token
// doubler makes more than one Bat, each has the trigger and the link, as the
// ruling says: the first to connect returns the card, and a later one is
// only sacrificed. The Bat has
// the granted trigger for as long as it stays on the battlefield; when it
// deals combat damage to a player it is sacrificed and the linked card
// returns tapped. When every Bat has died or been exiled first, the card
// stays in exile for good.
//
// No simplification.
//
// The death row is effects.TimotharPayToExileForABat, so it declares its
// footprint: the {1}, the exile and the Bat (#10126, #10131). It sees only
// a creature dying, so it declares LeaveWatch.Creature (#10050).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82e03151-3990-451c-99cc-c7d386872df2",
		Name:         "Timothar, Baron of Bats",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: effects.Cmdr2B09TimotharBatKey,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisDealsCombatDamageToAPlayer("Timothar's Bat — sacrifice it and return the exiled card to the battlefield tapped",
					effects.Cmdr2B09BatReturnsTheCard),
			},
			Text: "When this token deals combat damage to a player, sacrifice it and return the exiled card to the battlefield tapped.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardDiscard(1), "Timothar, Baron of Bats — ward, discard a card"),
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				dead, ok := effects.DiedCreature(ev, g)
				return ok && dead.InstanceID != source.InstanceID && !effects.IsToken(dead) &&
					effects.LeftUnderControlOf(ev, dead) == source.Controller && effects.LeftAsSubtype(ev, dead, source.TextSubtype("Vampire"))
			}, "Timothar, Baron of Bats — you may pay {1} and exile it; if you do, create a 1/1 Bat that returns it",
				effects.Do(effects.TimotharPayToExileForABat{}))),
		},
	})
}
