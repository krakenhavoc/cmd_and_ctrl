package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// may_draw.go — #6920: a "you may draw" prompt is answered by what the
// draw costs, like a draw the bot casts or activates.
//
// draw_punisher.go charged a draw spell, a draw row and a payoff's draw
// the life an opponent's Sheoldred, the Apocalypse makes the bot lose.
// The bot's "you may draw" prompts were still taken at a flat yes: every
// Rhystic Study offer and Solemn Simulacrum's death draw under current3's
// Sheoldred in A-13004-sw R8 (about 6 of the 23 life it lost that round).
// The prompt now says how many cards its yes draws (AcceptDraws, on a
// MayChoice's confirm and on an optional trigger whose row declares a
// draw), and the answer reads it:
//
//   - under Config.PriceDrawPunishers, each card costs the life the
//     opponents' declared per-draw punishers take (drawPunishCost), at
//     the bot's life price, and a draw whose life is all it has left is
//     declined;
//   - under Config.PriceLibraryClock, a draw its library can't cover is
//     declined (CR 704.5b), and a card dug under the clock's floor is
//     worth nothing (libraryDraws).
//
// A yes still worth more than it costs is taken as before. With neither
// switch on, or with nothing charged, the prompt falls through to the
// answer it always had.

// mayDrawAnswer scores one answer to a "you may draw" prompt: ok is
// false when the prompt declares no draw or nothing on the board charges
// it, and the caller answers it as before.
func (p *Policy) mayDrawAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if ch == nil || ch.AcceptDraws <= 0 {
		return 0, "", false
	}
	// #7574: Academy Loremaster's draw that makes this turn's spells
	// cost more (draw_tax.go).
	if v, why, ok := p.drawTaxAnswer(st, ch, yes); ok {
		return v, why, true
	}
	n := float64(ch.AcceptDraws)
	punish, dies := st.drawPunishCost(p.cfg, n)
	kept, decks := p.libraryDraws(st, n)
	var why string
	switch {
	case dies:
		why = "may draw: the punisher's life is all I have"
	case decks:
		why = "may draw: the library can't cover it"
	case punish <= 0 && kept >= n:
		return 0, "", false
	case kept*st.w.Hand-punish <= 0:
		why = "may draw: the cards are worth less than they cost"
	default:
		if yes {
			return 1, "may draw: worth its cost", true
		}
		return 0.5, "may draw: decline", true
	}
	if yes {
		return 0.25, why, true
	}
	return 1, why, true
}
