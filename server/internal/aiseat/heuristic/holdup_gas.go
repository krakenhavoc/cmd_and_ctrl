package heuristic

// holdup_gas.go is Config.HoldCounterReadsGas (#8517, #8474 piece 1, ADR
// 0247 §2's own-library model): a counterspell held up (holdup.go) is
// priced by what the bot's own next draws are likely to bring.
//
// holdUp weighs a held counterspell against this turn's development and
// read nothing of the library behind it: a 30-land deck and a 42-land
// deck held the same Counterspell at the same price. A player who built
// the deck knows the difference. When the library is rich in spells, the
// cards the bot keeps in hand while it holds mana open are soon joined
// by more, so a turn's development set aside costs less than when the
// next draws are mostly lands and the hand is all the bot has to cast.
//
// So the counter hold's value is scaled by the library's nonland share
// against the base rate a drawn card is a spell (1 − drawnLandShare):
// one plus holdGasWeight times the difference, held to
// [holdGasFloor, holdGasCeil]. #8474 asked for the direction to be
// chosen by measurement: with the weight at +2 and at −2, 576 games each
// (curated and precon tables) against the switch off changed no game's
// result, so the measurement doesn't choose, and the switch is off. The
// sign here is the issue's reading (a hand that will refill costs less
// to keep open, so the hold is worth more); the record is
// docs/bot-measurements/8517-counter-held-for-gas.md.
//
// It reads the seat's own decklist only, through ownLibraryFor (ADR 0247
// §1): no other seat's library, hand or decklist reaches it. With no
// model (DrawsReadOwnLibrary off, no deck told) the factor is one.
//
// Off in DefaultConfig and BaselineConfig, where the hold keeps #6596's
// price; `heuristic-with:HoldCounterReadsGas` plays it.

const (
	// holdGasWeight is how far the counter hold's price moves per unit
	// of the library's nonland share over the base rate.
	holdGasWeight = 2.0
	holdGasFloor  = 0.7
	holdGasCeil   = 1.3
)

// counterGasFactor is the scale on a held counterspell's value: one
// unless the switch is on and the own-library model is read.
func (p *Policy) counterGasFactor(st *state) float64 {
	if !p.cfg.HoldCounterReadsGas || st.ownLib == nil || st.ownLib.lib <= 0 {
		return 1
	}
	base := 1 - drawnLandShare
	gas := st.ownLib.spellShare(-1)
	return min(max(1+holdGasWeight*(gas-base), holdGasFloor), holdGasCeil)
}
