package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Morphic Tide — Phenomenon (Planechase Anthology, GAP7 seam S7-01, #6479):
//
//	"When you encounter Morphic Tide, each player shuffles all permanents
//	 they own into their library, then reveals that many cards from the
//	 top of their library. Each player puts all artifact, creature, land,
//	 and planeswalker cards revealed this way onto the battlefield, then
//	 does the same for enchantment cards, then puts all cards revealed this
//	 way that weren't put onto the battlefield on the bottom of their
//	 library in any order. (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5) whose ability is Warp World's
// with planeswalker cards in the first group, built on the same three
// stages joined by keyed tails (its own keys). First every permanent goes
// to its owner's library as one simultaneous move (a token goes there and
// ceases to exist, CR 111.7; a commander its owner sends to the command
// zone instead is not shuffled in). The count per player is the
// permanents of theirs that reached a library plus their tokens, and a
// player with a count shuffles their library. Then each player in APNAP
// order reveals that many cards from the top, and the artifact, creature,
// land and planeswalker cards among them enter together under their
// owners' control (CR 603.6a); then the revealed enchantment cards still
// in a library enter together (an Aura chooses what it enchants as it
// enters, CR 303.4f, and stays behind if it has nothing to); then the rest
// of the revealed cards still in a library go on the bottom of their
// owners' libraries in the owner's choice of order. A token shuffled in
// stays in the library until the state-based actions remove it (CR
// 704.5d), so it may be among the revealed cards; it is not a card (CR
// 111.8), so it is neither put onto the battlefield nor ordered. The
// phenomenon stays face up until the last stage is done (CR 704.6f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "302e4ac2-522b-4a0a-850a-d856639ea2a4",
		Name:         "Morphic Tide",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8148: every permanent leaves for its library, declared as
			// an exile sweep of all permanents (indestructible saves none,
			// and what comes back is new cards).
			effects.TriggerWithSweep(effects.WhenYouEncounterThis("Morphic Tide — each player shuffles their permanents into their library and reveals that many cards",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var all, tokenOwners []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						p := g.PlayerByIDForEffect(c.Owner)
						if p == nil || p.Eliminated {
							continue
						}
						all = append(all, c.InstanceID)
						if c.IsToken() {
							tokenOwners = append(tokenOwners, c.Owner)
						}
					}
					return g.TuckCardsToLibraryKeyedForEffect(all, game.TuckOptions{},
						effects.WithCarry(ctx.ItemTail(morphicTideShuffled), tokenOwners...))
				}),
				game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepExile}),
		},
	})
}

// morphicTideShuffled is the permanents shuffled in: count, shuffle,
// reveal and put the artifacts, creatures, lands and planeswalkers. An
// on-disk key.
var morphicTideShuffled = effects.CardTail("tail/morphic-tide-shuffled", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	counts := map[uuid.UUID]int{}
	for _, owner := range o.Tail.Carry { // the tokens, one entry each
		counts[owner]++
	}
	for _, id := range o.IDs {
		if c, ok := g.LookupCardForEffect(id); ok {
			counts[c.Owner]++
		}
	}
	var revealed []uuid.UUID
	for _, p := range effects.ApnapPlayers(g) {
		n := counts[p]
		if n == 0 {
			continue
		}
		if err := g.ShuffleLibraryForEffect(p); err != nil {
			return err
		}
		revealed = append(revealed, g.RevealTopOfLibraryForEffect(p, ctx.Source(), n, "Morphic Tide — reveal that many cards")...)
	}
	return morphicTidePut(ctx, revealed, func(c game.Card) bool {
		return c.IsArtifact() || c.IsCreature() || c.IsLand() || c.IsPlaneswalker()
	}, morphicTideEnchantments)
})

// morphicTideEnchantments is the second stage: the enchantment cards. An
// on-disk key.
var morphicTideEnchantments = effects.CardTail("tail/morphic-tide-enchantments", func(ctx *effects.Context, o game.TailOutcome) error {
	return morphicTidePut(ctx, o.Tail.Carry, func(c game.Card) bool { return c.IsEnchantment() }, morphicTideBottom)
})

// morphicTideBottom is the last stage: what is still in a library goes to
// the bottom, each owner ordering their own cards. An on-disk key.
var morphicTideBottom = effects.CardTail("tail/morphic-tide-bottom", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	byOwner := map[uuid.UUID][]uuid.UUID{}
	for _, id := range o.Tail.Carry {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneLibrary {
			continue
		}
		if c, ok := g.LookupCardForEffect(id); ok && !c.IsToken() {
			byOwner[c.Owner] = append(byOwner[c.Owner], id)
		}
	}
	for _, p := range effects.ApnapPlayers(g) {
		ids := byOwner[p]
		if len(ids) == 0 {
			continue
		}
		if err := (effects.PutInLibraryInAnyOrder{
			Chooser:   p,
			Cards:     ids,
			From:      game.ZoneLibrary,
			Placement: game.LibraryPlaceBottom,
			Label:     "Morphic Tide — put the rest on the bottom of your library in any order",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// morphicTidePut puts the cards among `revealed` that are still in a
// library and that `match` accepts onto the battlefield as one entry,
// then runs `next` with every revealed card riding its carry.
func morphicTidePut(ctx *effects.Context, revealed []uuid.UUID, match func(game.Card) bool, next game.TailRef) error {
	g := ctx.Game
	var entries []game.BatchEntry
	for _, id := range revealed {
		z := g.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneLibrary {
			continue
		}
		// A token tucked in is still in the library until the state-based
		// actions (CR 704.5d) and may be revealed, but it is not a card
		// and can't come back (CR 111.8): it is never put.
		if c, ok := g.LookupCardForEffect(id); ok && !c.IsToken() && match(c) {
			entries = append(entries, game.BatchEntry{CardID: id, From: game.ZoneLibrary})
		}
	}
	tail := effects.WithCarry(ctx.Tail(next), revealed...)
	tail.Player, tail.Source = ctx.Controller(), ctx.Source()
	return g.PutOntoBattlefieldTogetherKeyedForEffect(entries, game.ZoneEntryOptions{}, tail)
}
