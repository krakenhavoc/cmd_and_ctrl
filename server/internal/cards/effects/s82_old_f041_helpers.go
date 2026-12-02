package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldF041EntersWithCountersIfNotFirst is "This creature enters with N <kind>
// counters on it if you didn't go first this game" (Patient Turtle). The
// condition is read as it enters (CR 614.1c): g.StartingSeat is the seat that
// took the game's first turn.
func OldF041EntersWithCountersIfNotFirst(kind string, n int) game.ReplacementEffect {
	return game.ReplacementEffect{
		RowLabel:  "Enters with " + counterCountPhrase(n, kind) + " on it if you didn't go first this game.",
		EntryOnly: true,
		Watches:   []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield ||
				src == nil || ev.CardID != src.InstanceID {
				return false
			}
			if g.StartingSeat < 0 || g.StartingSeat >= len(g.Seats) {
				return true
			}
			return g.Seats[g.StartingSeat].ID != src.Controller
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.AddCounterAtETB(kind, n)
			return nil
		},
	}
}

// OldF041LandshipUpkeep is "At the beginning of your upkeep, you may look at
// the top card of your library. If it's a land, you may reveal it. If you do,
// <then>." (Plane-Merge Elf). KinshipUpkeep's shape with a land in place of a
// shared creature type: a private look, a reveal offered only for a land card
// (revealing anything else changes nothing), and the consequence only once the
// card is revealed.
func OldF041LandshipUpkeep(cardName string, then game.ChooseCardsThen, effect string) game.TriggeredAbility {
	return AtYourUpkeep(cardName+" — landship: "+effect, func(g *game.Game, item *game.StackItem) error {
		player := item.Controller
		looked := g.LookAtTopOfLibraryForEffect(player, 1)
		if len(looked) == 0 {
			return nil
		}
		top, ok := g.LookupCardForEffect(looked[0])
		if !ok || !top.IsLand() {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   item.SourceCardID,
			Question: cardName + " — reveal the top card of your library?",
			Cards:    looked,
			Min:      0,
			Max:      1,
			LiveZone: game.ZoneLibrary,
			ThenKey:  then,
			Carry:    looked,
			Asked:    game.NewAskedItem(item),
		})
		return nil
	})
}

// OldF041EnteredSharesTypeWithSource reports whether the creature that entered
// shares a creature type with the source (Plane-Merge Elf's kinfall), a
// changeling sharing one with every creature that has a type (CR 702.73a).
func OldF041EnteredSharesTypeWithSource(g *game.Game, entered uuid.UUID, source *game.Card) bool {
	c, ok := g.LookupCardForEffect(entered)
	if !ok || source == nil {
		return false
	}
	return game.SharesCreatureType(&c, source)
}
