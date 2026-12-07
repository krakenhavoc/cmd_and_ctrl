package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f207_helpers.go — shared pieces for the spellbook cards of GAP7
// batches f207 and f208 (S7-18, S82, #6479), beside spellbooks.go.

// ConjureRandomFromSpellbook is "conjure a random card from <Book>'s
// spellbook into <Zone>" (Goblin Influx Array, Darigaaz, Skywriter Djinn,
// Dazzling Flameweaver): one name drawn at random from the list on the
// keyed pick stream (a restore replays it), conjured through the ordinary
// conjure door. A zero Zone is the hand; ZoneExile conjures into exile.
// ThenTail runs once the card has landed, with its ID, as for
// DraftFromSpellbook; Asked carries the resolving item with it.
type ConjureRandomFromSpellbook struct {
	Book     string
	Zone     game.ZoneKind
	ThenTail game.TailRef
	Asked    bool
}

func (c ConjureRandomFromSpellbook) Apply(ctx *Context) error {
	names := DrawFromSpellbook(ctx, c.Book, 1)
	if len(names) == 0 {
		return nil
	}
	var then game.KeyedTail
	if c.ThenTail != (game.TailRef{}) {
		then = ctx.Tail(c.ThenTail)
		if c.Asked {
			then = ctx.ItemTail(c.ThenTail)
		}
	}
	_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
		Player: ctx.Controller(),
		Source: ctx.Source(),
		Names:  names,
		Zone:   spellbookPickZone(c.Zone),
		Then:   then,
	})
	return err
}

// GrantPlayDraftedFromExile is "you may play (or cast) that card" for the
// cards `ids` sitting in exile: a stored permission for the controller,
// over those objects only, lasting for duration. castOnly is "cast" (a
// land cannot be played); false is "play". The normal cost is paid, at the
// card's normal timing.
func GrantPlayDraftedFromExile(ctx *Context, ids []uuid.UUID, duration game.Duration, castOnly bool, sourceName, label string) {
	var cards []game.Card
	for _, id := range ids {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok {
			cards = append(cards, c)
		}
	}
	if len(cards) == 0 {
		return
	}
	ctx.Game.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:     ctx.Controller(),
		Zone:       game.ZoneExile,
		Duration:   duration,
		CastOnly:   castOnly,
		Source:     ctx.Source(),
		SourceName: sourceName,
		Label:      label,
	}, cards)
}
