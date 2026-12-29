package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blood Age Muster — Enchantment {R}{W} (Alchemy: Streets of New Capenna, Arena;
// S82 gap7 batch f212, #6479):
//
//	"Whenever one or more cards leave your graveyard, conjure a random card from
//	 Blood Age Muster's spellbook onto the battlefield. Its base power and
//	 toughness perpetually become 2/2. This ability triggers only once each
//	 turn."
//
// One trigger per batch of cards leaving the graveyard (Spirit Mascot's), once
// a turn. The card is a random one of the checked-in spellbook (S7-18,
// spellbooks.go), conjured onto the battlefield; its keyed tail records the
// perpetual base power and toughness of 2/2 (S7-04) on it.
//
// No simplification.
func init() {
	book := effects.CheckSpellbook("Blood Age Muster")
	effects.Register(effects.Spec{
		OracleID:     "1d7c3f12-3c8f-4e54-beb2-481247a6a750",
		Name:         "Blood Age Muster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.TriggersOnlyOnceEachTurn(effects.OncePerBatch(effects.OnAny(effects.LeftGraveyardEvents, effects.WhenCardsLeaveYourGraveyard,
				"Blood Age Muster — conjure a random card from Blood Age Muster's spellbook onto the battlefield; its base power and toughness perpetually become 2/2",
				effects.Do(effects.CheckConjure("Blood Age Muster", effects.Conjure{Names: effects.Spellbook(book), AtRandom: true, Zone: game.ZoneBattlefield, ThenTail: bloodAgeMusterTwoTwo})))))),
		},
	})
}

// bloodAgeMusterTwoTwo is "Its base power and toughness perpetually become
// 2/2". An on-disk key: never renamed, never reused.
var bloodAgeMusterTwoTwo = effects.PerpetualOnDuplicates("spellbook/blood-age-muster-two-two", func(_ *effects.Context) []game.Mod {
	return game.SetBasePTMods(2, 2)
})
