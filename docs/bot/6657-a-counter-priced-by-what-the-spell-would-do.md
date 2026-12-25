# A counter priced by what the spell would do (#6657, S75)

`Config.PriceCounterThreat` (`counter_threat.go`) replaces the flat
`CounterValue` for an opponent's spell with what the spell would do to
the bot. A declared sweep costs what it removes from each seat, as the
fall in ScoreEval (an opponents-only sweep spares its caster), so a wipe
that takes the bot's board is worth countering and one that takes the
table leader's army is let through. A spell aimed at the bot's
permanents costs what it removes; one aimed at a spell of the bot's (a
counter war) or at the bot itself keeps `CounterValue`. A permanent
spell costs the body it puts on the table, times `LeaderBoost` for the
table's leader. Anything else costs half of `SpellPerMana` a mana of its
mana value, X included. An overloaded spell is read through the stack
card's `alternative_costs` (the protocol carries each one's purpose on
the stack since #6657) and the item's `alt_cost`.

And a counter is kept, as #6626 keeps an instant answer: while an
opponent still holds a card, a counter whose target is priced below
`KeepCounterThreat` (4.0) for each card the cast spends, shared among
the counters the bot can point at that spell and scaled by the live
opponents' mean hand over four (capped at one), is held like instant
removal (`keepsCounter`, read by `holdsRemoval`). Force of Negation's
pitched card is a second card, so it needs twice the threat. A counter
war is never held. Before it, the round-7 judged games had Mana Drain on
a Preordain, Counterspell on a Faithless Looting, An Offer You Can't
Refuse on an Arcane Signet and Force of Negation on a Night's Whisper.
`heuristic-nocounterthreat` turns it off in the arena; `BaselineConfig`
leaves it off.

Round 9 added three pieces under the same switch. Mana Drain declares
`counter_refunds_mana`, and a counter that refunds is worth half of
`SpellPerMana` a mana of the countered spell's mana value besides the
counter (`counterRefundValue`), so with Counterspell, Absorb and Mana
Drain in hand a Wurmcoil Engine gets Mana Drain. A sweep that takes the
bot's own commander charges it two `CommanderTax` beside its body (CR
903.8: it comes back two mana dearer), and a counter is never kept off a
spell that would remove the bot's commander (`takesMyCommander`).

Round 12 lowers the bar for one kind of counter (`Config.CounterBarAtMe`,
`counter_bar.go`). A counter whose every target is an opponent's spell
aimed at the bot (a declared sweep that costs it, or a spell at the bot,
its permanents or its spells) clears `PassThreshold` instead of
`InstantThreshold`. The instant bar is there because an instant held is
still on offer next turn, but the spell on the stack is not, and what
holding the counter for a later threat is worth is `keepsCounter`'s
reserve, read before any bar. Charging both counted the wait twice: in
`judged-b1ff2c1d-1510-s3` Force of Negation, pitching Counterspell,
priced 1.35 at a Damnation that took the bot's commander Y'shtola and
Baleful Strix, and the bot passed under the 1.50 bar. A counter at a
permanent spell, a draw or a ramp spell keeps the instant bar.
`heuristic-instantcounterbar` turns it off in the arena;
`BaselineConfig` leaves it off.

An opponent's edict engine is priced by what it takes
(`Config.PriceEdictEngines`, `edict_engine.go`, #6696). A permanent spell
whose triggered rows declare a death payoff with an untargeted `remove`
(Grave Pact, Dictate of Erebos: each other player sacrifices a creature
whenever one of its caster's creatures dies) costs, besides its body, the
bot's cheapest creatures, one for each edict it makes over a turn or two:
each such row, times the caster's creatures up to `edictDeathCap` (3),
times one more trigger for each `death_extra_triggers` its caster
controls (Teysa Karlov). The stack carries a card's `ability_rows` since
this change, so the counter can read them. Before it, Grave Pact cast
beside Dictate of Erebos and Teysa with twenty tokens to feed them was a
1.2 enchantment, under a pitched Force of Negation's two-card reserve, and
the bot passed (`judged-048b60bb-2057-s2`). `heuristic-noedictengines`
turns it off in the arena; `BaselineConfig` leaves it off.

The bot's own answer to an edict is "sacrifice the least" (#3664): a
`choose_cards` pick tagged `choose_destination: "sacrifice"` gives up the
permanents worth least to keep (`sacrificeLoss`, less #7498's lost grants,
plus #7241's death payoffs). Since #7551 the engine tags every
`effects.SacrificeChoice` that way, not only an "each player sacrifices"
leg, so Rootcast Apprenticeship's "target opponent sacrifices a nontoken
artifact of their choice" gives up Mind Stone, not Aetherworks Marvel
(data53, 7573501 turn 9). `Config.PriceEdictPicks` switches the rule; off
(`heuristic-edictpickflat`) takes the first listed permanent. It is on in
`BaselineConfig`, which had #3664's price before the switch existed.

Two kinds of spell that are not permanents put power on the table, and
the mana-value share priced them as a draw (#7203, `counter_puts.go`).
With `Config.CounterTeamPumps`, a team pump (Overrun, Craterhoof
Behemoth's enters pump) cast by the active player before its attack is
priced by what it adds to that player's swing at the bot: every creature
of the caster's that can attack this turn, pumped and not, against the
bot's untapped creatures (`unblockedPower`). The added damage is priced
on the life curve and shared among the caster's opponents, unless the
pumped swing kills the bot and the unpumped one does not: then it is the
whole loss and `CrackBackDeath`. With `Config.CounterReanimations`, a
spell with a declared reanimation (Dread Return, Reanimate) is priced at
no less than the body it returns, times the leader boost. In the
instant10 audit esper-control passed Counterspell on an Overrun at 23
life and took 27 (seed 170012, table A), and held Mana Drain off a Dread
Return on Sheoldred, the Apocalypse, whose caster won (170013).
`heuristic-pumpcountersflat` turns both off in the arena;
`BaselineConfig` leaves them off.
