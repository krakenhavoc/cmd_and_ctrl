package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// shared_draw_engines.go is Config.PriceSharedDrawEngines (#7717): an
// opposing permanent that gives every player a card in their draw step is
// a worse removal target, because the bot loses its own card with it.
//
// Howling Mine's row declared nothing, so it was priced as any artifact
// with a trigger: 1.63, the highest target on the board of
// judged-ef3c7b62-447-s2, over the 0.80 bar keep_answers.go holds an
// instant answer to. The bot exiled it with Anguished Unmaking on turn 3
// and gave up the card it would have drawn from it every turn.
//
// The catalog declares such a row's DrawStepDraws (#7974), the cards each
// player draws from it in their own draw step. The permanent's flat price
// stands for what it gives its controller, as it does for any engine whose
// yield isn't priced, and nothing is added for the row. With the switch on,
// cardTargetValue takes the bot's own cards off that price, in the unit
// yieldFor prices an opponent's Phyrexian Arena: one firing in each of the
// bot's next engineTurns draw steps, times opposingYieldShare, and never
// below nothing.
//
// Anvil of Bogardan declares its draw but not the discard that follows, so
// it is taken for a card a turn too, which is more than it gives.
//
// The other opponents' cards aren't counted: removing the Mine takes them
// too, but no removal price counts what a third player loses.

// sharedDrawLoss is what the bot gives up when opposing permanent c
// leaves: its own cards from c's DrawStepDraws rows. Zero with the switch
// off, for a permanent that declares no such row, and while the library is
// too short for the extra cards to be a gain.
func (st *state) sharedDrawLoss(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceSharedDrawEngines || c == nil || c.Unimplemented || c.Controller == st.me || st.seat == nil {
		return 0
	}
	cards := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil {
			continue
		}
		turns := engineTurns
		if c.Tapped && !isCreature(c) {
			// Howling Mine gives nothing while it's tapped: one draw step
			// fewer when it untaps, none when it doesn't. The creatures
			// that declare such a row (Nekusar) draw tapped or not.
			if turns--; WontUntap(c) {
				turns = 0
			}
		}
		cards += r.Purpose.DrawStepDraws * turns
	}
	if cards == 0 || st.seat.Library.Count <= libraryHorizonTurns*(1+cards/engineTurns) {
		return 0
	}
	return st.w.Hand * float64(cards) * opposingYieldShare
}
