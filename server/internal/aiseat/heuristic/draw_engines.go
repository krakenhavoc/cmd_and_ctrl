package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// draw_engines.go is Config.PriceDrawEngines (#6719): the card-draw
// engines whose yield engine_yield.go and opposing_yield.go could not
// count.
//
// #3615's judged17 study found Loran of the Third Path's destroy aimed at
// a 1/1 Thopter token (+2.12) over an opponent's Rhystic Study (+1.68),
// and at a Saga over an opponent's Guardian Project and Elemental Bond.
// None of the three declared how often it draws, so each was priced as a
// bare enchantment. The catalog now declares them (ADR 0241's amendment
// of 2026-12-21, an opponent casting a spell): Guardian Project is a
// plain `creature_enters` draw, which the rows already price; Elemental
// Bond is a `creature_enters` draw with `draws_at_power: 3` and no
// counters for a smaller creature; Rhystic Study is the new
// `opponent_cast` frequency, one card for each spell an opponent of its
// controller casts unless that player pays {1}.
//
// With the switch on:
//
//   - an `opponent_cast` row yields one firing for each opponent of its
//     controller on each of engineTurns turns (one spell each a turn
//     cycle, as cautious as opponent_draw's one card), times
//     opponentCastUnpaidShare, the share of the casts whose caster does
//     not pay; for the bot's own cast and as an opponent's removal
//     target alike;
//   - an opponent's `creature_enters` row with `draws_at_power` counts
//     its draw on drawsAtPowerShare of its firings. The bot cannot see
//     that opponent's hand, so it does not know how big the creatures
//     to come are. Its own cast still reads its hand (firingRowYield).

// opponentCastUnpaidShare is the share of an opponent_cast row's firings
// that give its controller the declared amounts: a caster with mana to
// spare pays the tax.
const opponentCastUnpaidShare = 0.5

// drawsAtPowerShare is the share of an opponent's entering creatures
// taken to have the power a draws_at_power row draws for.
const drawsAtPowerShare = 0.5

// opponentCastYield is what an opponent_cast row whose one firing is
// worth once yields over the window, with opps opponents of its
// controller casting. Zero with the switch off.
func (st *state) opponentCastYield(cfg Config, once float64, opps int) float64 {
	if !cfg.PriceDrawEngines || once <= 0 || opps <= 0 {
		return 0
	}
	return once * float64(opps*engineTurns) * opponentCastUnpaidShare
}

// opposingDrawsAtPower is what one firing of an opponent's
// creature_enters row with draws_at_power draws, priced as the bot
// prices a card. firingValue leaves such a row's draw out, since the
// bot's own cast splits it by the creatures in its hand.
func (st *state) opposingDrawsAtPower(cfg Config, pp *protocol.PurposeView) float64 {
	if !cfg.PriceDrawEngines || pp.DrawsAtPower <= 0 || pp.Draws <= 0 {
		return 0
	}
	return st.w.Hand * float64(pp.Draws) * drawsAtPowerShare
}
