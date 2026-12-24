package cardsst

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// SummitfestClosingCeremonyOracle is Summitfest Closing Ceremony's oracle ID.
const SummitfestClosingCeremonyOracle = "dcbe6911-0071-4305-a9f5-3396ce4f5618"

// Summitfest Closing Ceremony — Instant {3}{U}{R} (Alchemy; S82 GAP9 seam
// S9-22, #6479):
//
//	"Starting intensity 3
//	 Covercast — Whenever you cast another instant or sorcery spell, if
//	 five or more mana was spent to cast it, this card intensifies.
//	 Add X {U} and X {R}, where X is this spell's intensity.
//	 Draw a card."
//
// Covercast is the card's own trigger (the owner's Q16 (a) file), and the
// Oracle text decides where it functions: an instant's triggered ability
// works only while it is on the stack (CR 113.6), so the row is
// FromStackOnOtherCasts, harvested from the spells on the stack for each
// OTHER cast. The intervening "if" (CR 603.4) is the mana the other spell
// was cast with, a fact of its cast that cannot change, read as the
// trigger is built. "This card intensifies" is perpetual: the card keeps
// it wherever it goes (game.IntensifyForEffect). The spell adds X {U} and
// X {R} at its intensity as it resolves.
//
// No simplification.
func init() {
	const label = "Summitfest Closing Ceremony — covercast: this card intensifies"
	covercast := game.TriggeredAbility{
		Key:                   label,
		Keyword:               "covercast",
		Watches:               []game.EventKind{game.EventCast},
		FromStackOnOtherCasts: true,
		AppliesTo: func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			if !effects.YouCast(effects.Or(effects.Instant(), effects.Sorcery()))(ev, source, lki, g) || ev.CardID == source.InstanceID {
				return false
			}
			return g.StackItemPaidForEffect(ev.CardID).Spent().Total() >= 5
		},
		Effect: effects.Do(effects.IntensifyThisCard{N: 1}),
	}
	effects.Register(effects.Spec{
		OracleID:          SummitfestClosingCeremonyOracle,
		Name:              "Summitfest Closing Ceremony",
		Purpose:           game.Purpose{Draws: 1, Answers: game.AnswerValue},
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(3),
		ReadsManaSpent:    game.ReadsYourCasts,
		Triggered:         []game.TriggeredAbility{covercast},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if x := effects.SourceIntensity(ctx); x > 0 {
				produced := strings.Repeat("{U}", x) + strings.Repeat("{R}", x)
				if err := (effects.AddMana{Produced: produced}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
