package heuristic

// sacrifice_pick.go is #7241's Config.SacrificePickPayoffs (#3615
// judged24).
//
// A sacrifice the bot pays as a cost already counts the death payoffs
// it fires: sacrificeCost (sacrifice.go) subtracts Config.DeathPayoff
// for each `death_payoff` row the bot keeps on its battlefield, leaving
// out the permanents being sacrificed. A sacrifice the bot only chooses
// (an edict, Fleshbag Marauder's "each player sacrifices a creature")
// priced each pick at sacrificeLoss alone, so the payoff went first
// whenever its body was the smallest. judged-03cd5e05-1125-s3: the
// bot's own Fleshbag Marauder resolved and it gave up Vindictive
// Vampire (2/3, "whenever another creature you control dies") rather
// than the spent 3/1 Marauder, whose death Vindictive Vampire and Syr
// Konrad would both have paid for.
//
// With the switch on, a pick of the bot's own creatures is credited
// Config.DeathPayoff for each death_payoff row that stays on its
// battlefield, per creature sacrificed: the same term sacrificeCost
// charges. A payoff sacrificed is left out of the count, since whether
// it sees its own death is printed text the wire does not always carry
// (deathPayoffRows). Off (the baseline and the arena's
// `heuristic-sacpickflat`), the pick is sacrificeLoss alone.

// sacrificePickPayoffs is the death-payoff credit for sacrificing the
// bot's own `ids` by choice. Zero with the switch off.
func (p *Policy) sacrificePickPayoffs(st *state, ids []string) float64 {
	if !p.cfg.SacrificePickPayoffs || p.cfg.DeathPayoff == 0 {
		return 0
	}
	creatures, rows := 0, 0
	for _, id := range ids {
		if c := st.bf[id]; c != nil && c.Controller == st.me && isCreature(c) {
			creatures++
			// #9480 (death_payoff_tokens.go): a token-only payoff counts
			// for a token alone.
			rows += st.deathPayoffRowsFor(ids, c)
		}
	}
	if creatures == 0 {
		return 0
	}
	// #7615: and a creature card fuels a kept dies return (dies_returns.go).
	return p.cfg.DeathPayoff*float64(rows) + st.returnFuel(p.cfg, ids)
}
