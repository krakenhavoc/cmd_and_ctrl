package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Alien Spellslayer — Legendary Creature — Alien Perfomer {3}{Z}, 1/5
// (Unknown Event playtest, S82 gap8 g034, seam S8-19, #6479):
//
//	"({Z} is rainbow mana, one mana from any source that could add two or
//	 more colors of mana. This card is all colors.)
//	 Whenever The Alien Spellslayer enters or attacks, put a transformation
//	 counter on up to one target non-Alien creature. It becomes an Alien
//	 that's all colors.
//	 Whenever an Alien you control attacks, it can't be blocked this combat."
//
// One trigger with two events (WhenThisEntersOrAttacks). The target gets a
// transformation counter and, with no duration printed, becomes an Alien
// that's all colours for as long as it stays that object: its creature
// types become Alien (a creature type set, replacing the others) in layer
// 4 and its colours all five in layer 5. The type line's misspelling
// ("Perfomer") is Scryfall's and the deck importer keeps it.
//
// The attack trigger is Sash and Waistcoat's: the attacking Alien can't be
// blocked (RestrictUntilEOT, which outlasts the combat it is declared in
// only into later combats of the turn, where it is still attacking or no
// longer able to be blocked).
//
// No simplification.
func init() {
	const name = "The Alien Spellslayer"
	effects.Register(effects.Spec{
		OracleID:     "ffb82497-3958-4594-a152-acf0635d31a7",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEntersOrAttacks(name+" — put a transformation counter on up to one target non-Alien creature; it becomes an Alien that's all colors",
				effects.AlienSpellslayerTransform),
				effects.TargetCreature("up to one target non-Alien creature", effects.Not(effects.HasSubtype("Alien"))).WithCount(0, 1)),
			effects.On(game.EventAttack, effects.AnAlienYouControlAttacked, name+" — that Alien can't be blocked this combat", effects.AttackingCreatureCantBeBlocked(name)),
		},
	})
}
