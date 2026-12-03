package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// F037CurseToken is Celestine Cave Witch's token (Mystery Booster 2 playtest,
// S82 gap7 f037, #6479): a black Aura Curse enchantment token with enchant
// player and "At the beginning of your upkeep, you lose 1 life." "Your" and
// "you" are the Curse's controller, as printed: the player who cast the Witch.
func F037CurseToken() game.Card { return TokenFromCatalog(printedF037CurseToken) }

func printedF037CurseToken() TokenTemplate {
	return TokenTemplate{
		Slug: "curse-lose-1-life",
		Card: game.Card{
			Name:     "Curse",
			TypeLine: "Token Enchantment — Aura Curse",
			Colors:   []string{"B"},
		},
		Triggered: []game.TriggeredAbility{
			AtYourUpkeep("Curse — you lose 1 life", Do(GainLife{Amount: -1})),
		},
		Text: "Enchant player\nAt the beginning of your upkeep, you lose 1 life.",
	}
}

// F037MaySacrificeOneCarrying is MaySacrificeOne with plain data riding the
// prompt: "you may sacrifice a <match>. When you do, …" where the "when you
// do" needs a fact the asking trigger knew (Celestine Cave Witch's defending
// player). `then` reads it back as RunDone.Carry (RegisterSacrificedOneRun).
func F037MaySacrificeOneCarrying(g *game.Game, item *game.StackItem, question string, match CardPredicate, then SacrificedOne, carry ...uuid.UUID) error {
	return ChoosePermanents{
		Question: question,
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			out := PermanentsControlledByMatching(g, of, match)
			if len(out) == 0 {
				return nil, 0, 0
			}
			return out, 0, 1
		},
		Keyed: then.Pick,
		Carry: carry,
	}.Apply(NewContext(g, item))
}
