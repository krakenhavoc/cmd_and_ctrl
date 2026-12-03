package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_cards.go — the catalog side of S7-11, non-token card creation
// (#6479). The engine half is game/token_card.go and ConjureSpec.TokenCard.
//
// Two shapes the playtest and Un cards print:
//
//   - "create N <name> token cards and put them into <zone>" (Bone
//     Rattler, Gunk Slug, Leech Medic, Shen's Dragonstorm Globes):
//     CreateTokenCards. A token card is a card off the battlefield and a
//     token on it (token_card.go). It is built from the same printed
//     record a conjure is (conjurable_cards.go), so the name must have one.
//   - "create a <name> token" where <name> is a real card ("Create an
//     Arrest token", "Create the appropriate Shockland token"): an
//     ordinary created token whose characteristics are that card's, from
//     the same printed record, the way CR 707.13 builds a copy of a card
//     defined by name. NamedCardToken is the template; the creation is the
//     ordinary token path, so CR 701.7b replacements see it.

// CreateTokenCards is "create N <Name> token cards and put them into
// <Zone>" for the item's controller, or "… and shuffle them into target
// opponent's library" (IntoTargetPlayer: the first player among the item's
// legal targets owns them, CR 400.3, and nothing happens without one).
// Shuffle shuffles that library afterwards.
type CreateTokenCards struct {
	Name             string
	N                int
	Zone             game.ZoneKind
	Shuffle          bool
	IntoTargetPlayer bool
	// ThenTail runs once the cards have landed, with their IDs. Zero for
	// none.
	ThenTail game.TailRef
}

func (c CreateTokenCards) Apply(ctx *Context) error {
	if c.N <= 0 {
		return nil
	}
	by := ctx.Controller()
	owner := by
	if c.IntoTargetPlayer {
		owner = uuid.Nil
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetPlayer {
				owner = t.ID
				break
			}
		}
		if owner == uuid.Nil {
			return nil
		}
	}
	var then game.KeyedTail
	if c.ThenTail != (game.TailRef{}) {
		then = ctx.Tail(c.ThenTail)
	}
	names := make([]string, c.N)
	for i := range names {
		names[i] = c.Name
	}
	if _, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
		Player:    owner,
		By:        by,
		Source:    ctx.Source(),
		Names:     names,
		Zone:      c.Zone,
		TokenCard: true,
		Then:      then,
	}); err != nil {
		return err
	}
	if c.Shuffle {
		return ctx.Game.ShuffleLibraryForEffect(owner)
	}
	return nil
}

// CheckTokenCards is the boot guard for a CreateTokenCards: the name must
// have a printed record and the zone must be a hand, a library or a
// graveyard.
func CheckTokenCards(card string, c CreateTokenCards) CreateTokenCards {
	registerConjurables()
	if c.N <= 0 {
		panic(fmt.Sprintf("effects: %s creates %d token cards", card, c.N))
	}
	if _, ok := game.ConjurableTemplate(c.Name); !ok {
		panic(fmt.Sprintf("effects: %s creates %q token cards, which has no record in conjurable_cards.go", card, c.Name))
	}
	switch c.Zone {
	case game.ZoneHand, game.ZoneLibrary, game.ZoneGraveyard:
	default:
		panic(fmt.Sprintf("effects: %s creates token cards in %q", card, c.Zone))
	}
	return c
}

// NamedCardToken is the template of "a <name> token" where <name> is a
// card: the card's printed characteristics, from its printed record, with
// the Token supertype (TokenCopyTemplateFromCard). Its oracle ID is the
// card's, so the catalog gives it the card's abilities. Panics on a name
// with no record; call CheckNamedCardTokens from the card's init.
func NamedCardToken(name string) game.Card {
	registerConjurables()
	t, ok := game.ConjurableTemplate(name)
	if !ok {
		panic(fmt.Sprintf("effects: no printed record for a %q token", name))
	}
	return TokenCopyTemplateFromCard(t)
}

// CheckNamedCardTokens is the boot guard for a card that makes tokens
// named after cards: every name must have a printed record. It returns
// names unchanged.
func CheckNamedCardTokens(card string, names ...string) []string {
	registerConjurables()
	for _, n := range names {
		if _, ok := game.ConjurableTemplate(n); !ok {
			panic(fmt.Sprintf("effects: %s makes a %q token, which has no record in conjurable_cards.go", card, n))
		}
	}
	return names
}
