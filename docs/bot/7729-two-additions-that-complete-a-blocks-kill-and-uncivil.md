# Two additions that complete a block's kill, and Uncivil Unrest's double (#7729, S75)

Blocks are declared one at a time. `Config.BlockPairKills` (#6701) prices the
first of two blockers that kill an attacker nothing blocks yet, but not two
that join a block already there: in `judged-cd78457d-2571-s1` Yargle (3/9)
blocked B'Elanna Torres (6/6), and Vizier of the Anointed (2) and Blistercoil
Weird (1) together make the 6 that kills her, while neither does alone. With
`Config.BlockGangPairKills` (`block_pair.go`), a one-creature addition that does
not complete the kill is priced as the first of two offered additions that do:
the kill, less what the two add to the block's losses and the partner's best
block elsewhere. The next window offers the partner as a gang block that kills,
which decideBlock already prices. A partner that is not on offer makes no pair.

The same window's Uncivil Unrest doubles the damage of a creature with a +1/+1
counter, and declared nothing. It now declares a `damage_bonus` of `times` 2
with the new `plus_one_counter_sources` (additive): only a creature its
controller controls with a +1/+1 counter, to any permanent or player. Every
reader that cannot see the source (a cast's price, the removal price of an
opposing amplifier) skips such a bonus. With `Config.CounterDamageDoublers`
(`damage_bonus.go`, `block_own_amps.go`), the attack's lethal count reads it on
each countered attacker, and a block reads an opponent's countered attacker at
the bot or its permanents as dealing double. The window passes either way.
`BaselineConfig()` turns both off; `heuristic-without:BlockGangPairKills` and
`heuristic-without:CounterDamageDoublers` in the arena.
[Measurement](../bot-measurements/7729-gang-pair-kills.md).
