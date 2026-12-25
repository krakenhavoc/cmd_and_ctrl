# Elspeth's −3 destroys only power 4 or more (#6788, S75)

Elspeth, Sun's Champion's −3 ("Destroy all creatures with power 4 or
greater") and Retribution of the Meek declared a destroy sweep of every
creature, `partial`, so `sweepShare` priced them at half of every creature
on the board (`partialShare`) whatever its power. On wide table D (seed
9021, turn 6) the bot took the −3 at +1.62 with nothing of power 4 on the
board, fell to 1 loyalty and lost Elspeth the next turn. Their sweep now
matches `creatures_power_4_or_greater` (`game.SweepCreaturesPower4OrMore`,
power as it resolves), Austere Command's mana-value split's sibling:
`sweepMatches` reads it as a creature of power 4 or more, and
`legal.sweepReaches` the same. With nothing in range the −3 is worth
nothing and the +1 is taken. `Config.PricePowerSweeps` is the switch: off,
`legacyPowerSweeps` reads the class as the old declaration, which is what
`heuristic-nopowersweeps` seats in the arena and `BaselineConfig` keeps.
The pinned heuristic does not know the class and reads it as no sweep.

Ugin, the Spirit Dragon's −X ("Exile each permanent with mana value X or
less that's one or more colors") declared nothing, so every X kept the
flat activate price, which grows with X, and the bot took the largest
(#7789, judged55, seed 7855502, round 13): X=9 at +2.30 exiled its own
Atraxa, both Lilianas and Tyvar for a smaller opposing board. It now
declares an exile sweep of `colored_mana_value_x_or_less`
(`game.SweepColoredManaValueXOrLess`), which `sweepShare` reads with the
X the move names (`colored_sweep.go`): one or more colors and mana value
X or less, a token's being 0. `legal.sweepReaches` has no X and takes
every colored permanent. X=0 is priced the same way, since it takes the
colored tokens, where every other `{X}` row announced at 0 stays below
passing, and an opponent's −X on the stack is read as taking the bot's own
colored permanents (#6665). `Config.PriceColoredSweeps` is the switch; off
(`heuristic-without:PriceColoredSweeps`, and `BaselineConfig`) the class
is read as no sweep.
