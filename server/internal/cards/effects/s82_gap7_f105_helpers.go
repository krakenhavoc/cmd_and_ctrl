package effects

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f105_helpers.go — shared pieces for GAP7 batches f105–f108, the
// Alchemy seek cards (S82, #6479, seam S7-03).

// SeekEachPlayer is "each player seeks <quality>": every player still in the
// game seeks N cards from their own library, the active player first (CR
// 101.4). Seeking is not a choice, so the order only fixes the keyed pick
// stream's draw order.
type SeekEachPlayer struct {
	N     int
	Match func(c game.Card) bool
}

// Apply seeks for each player in APNAP order.
func (s SeekEachPlayer) Apply(ctx *Context) error {
	for _, id := range ApnapPlayers(ctx.Game) {
		if err := (Seek{Player: id, N: s.N, Match: s.Match}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// SeekMostPrevalentCreatureType is "seek a creature card of the most
// prevalent creature type in your library" (Faceless Agent, Adherent's
// Heirloom). Each card of the library counts once for every creature type it
// has, a changeling for every type (CR 702.73a), and the type with the most
// cards is the one sought. Types tied for most prevalent are settled by a
// draw from the keyed pick stream; Arena's rulings are the only source of
// this keyword action and C2 reads a tie as a random one of the tied types.
// With no creature type in the library nothing is sought.
type SeekMostPrevalentCreatureType struct{}

// Apply picks the type, then seeks one creature card of it.
func (SeekMostPrevalentCreatureType) Apply(ctx *Context) error {
	me := ctx.Controller()
	p := ctx.Game.PlayerByIDForEffect(me)
	if p == nil || p.Library == nil {
		return nil
	}
	counts := map[string]int{}
	best := 0
	for i := range p.Library.Cards {
		for _, t := range game.CreatureTypesOf(&p.Library.Cards[i]) {
			counts[t]++
			if counts[t] > best {
				best = counts[t]
			}
		}
	}
	if best == 0 {
		return nil
	}
	var tied []string
	for t, n := range counts {
		if n == best {
			tied = append(tied, t)
		}
	}
	sort.Strings(tied)
	pick := tied[0]
	if len(tied) > 1 {
		pick = tied[ctx.Game.ChooseIndexAtRandomForEffect(RandomDraw(ctx), len(tied))]
	}
	return Seek{N: 1, Match: func(c game.Card) bool {
		if !c.IsCreature() {
			return false
		}
		for _, t := range game.CreatureTypesOf(&c) {
			if t == pick {
				return true
			}
		}
		return false
	}}.Apply(ctx)
}

// SeekShareCardType is the quality "a card that shares a card type with"
// the given card (Darkstar Banisher): any card type in common.
func SeekShareCardType(with game.Card) func(c game.Card) bool {
	return func(c game.Card) bool {
		for _, t := range []string{"artifact", "battle", "creature", "enchantment", "instant", "kindred", "land", "planeswalker", "sorcery"} {
			if with.HasCardType(t) && c.HasCardType(t) {
				return true
			}
		}
		return false
	}
}
