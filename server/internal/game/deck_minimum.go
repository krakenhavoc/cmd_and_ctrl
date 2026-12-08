package game

import "github.com/google/uuid"

// deck_minimum.go — "the minimum" a player's deck was held to, for a card that
// reads how far over it a starting deck was (S8-14, #6479: Witty Demon, "if
// your starting library had at least 13 cards over the minimum").
//
// Owner answer Q22 (a): the minimum is the format's deck size (CR 100.2a's
// 60, CR 903.5a's 100 in Commander) less what a face-up conspiracy of the
// player's takes off it (Advantageous Proclamation), and the starting
// library's minimum is that less the commanders. The commanders come off both
// sides, so the library's excess over its minimum is the starting deck's
// excess over the deck minimum (Player.StartingDeckSize, which holds the
// library and the commanders and never a companion or a sideboard card).

// MinimumDeckSizeOf is the smallest deck the player could have started the
// game with at this table: the format's minimum, less each face-up
// conspiracy's MinDeckSizeReduction, never below zero. A format with no
// minimum (a limited pool's 40 is still a minimum) reads its MinCards.
//
// Caller must hold g.mu.
func (g *Game) MinimumDeckSizeOf(playerID uuid.UUID) int {
	spec, ok := LookupFormat(g.Settings.EffectiveFormat())
	if !ok {
		return 0
	}
	n := spec.Deck.MinCards
	// S10-20: a commander's "your minimum deck size is N" (The Zonian
	// Brawler) is the minimum in place of the format's.
	if _, m := g.commanderRuleNumbersLocked(g.playerByIDLocked(playerID)); m > 0 {
		n = m
	}
	if p := g.playerByIDLocked(playerID); p != nil && p.Emblems != nil {
		for _, c := range p.Emblems.Cards {
			if pg := pregameOf(c); pg != nil {
				n -= pg.MinDeckSizeReduction
			}
		}
	}
	return max(0, n)
}

// StartingLibraryOverMinimumOf is how many cards the player's starting
// library held over its minimum (owner answer Q22 (a)): the starting deck's
// size less MinimumDeckSizeOf, since the commanders come off both. Negative
// for a deck under it, which a checked deck never is.
//
// Caller must hold g.mu.
func (g *Game) StartingLibraryOverMinimumOf(playerID uuid.UUID) int {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return 0
	}
	return p.StartingDeckSize - g.MinimumDeckSizeOf(playerID)
}
