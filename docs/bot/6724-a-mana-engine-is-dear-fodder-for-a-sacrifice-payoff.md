# A mana engine is dear fodder for a sacrifice payoff (#6724, S75)

#6984 prices an optional "you may sacrifice X. When you do, <payoff>"
prompt as the payoff less X (`sacrifice_payoff.go`), which is what
flings Ziatora, the Incinerator's end-step sacrifice into a seat it
kills. Its cost of X is the board value plus what losing the card adds,
and the board value counts a mana creature as one source. In
`judged-2a7bade5-1417-s0`, with a seat at 2, the tapped Jegantha, the
Wellspring (five mana a turn) read as cheaper fodder than Lurking Green
Dragon, a 4/4 that could not attack. With `Config.PayoffManaEngines`
(on), the fodder is also charged a mana source for each mana past the
first its tap makes, as `ownPermanentKeep` counts a karoo, scaled like the rest
of the loss when it is dying or exiled anyway. `BaselineConfig()` turns
it off; `heuristic-nopayoffmana` seats today's heuristic without it.
