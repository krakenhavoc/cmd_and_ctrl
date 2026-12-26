# A card chumps before the seats that swing before it untaps (#8175, S75)

`Config.BlockChumpNow` reads the attacking player's next swing, so it holds
only with one opponent left. With two or more, `Config.BlockChumpBeforeUntap`
(`block_chump_before_untap.go`, owner decision 2026-12-25) reads instead the
swings of the opponents who take a turn after this one and before the bot's.
Each is weighted by its #8135 chance of attacking the bot (`crackFocusChance`:
1/len(opps), more when the bot is the lowest seat). Each is met only by the
bot's untapped creatures, because a creature tapped now stays tapped until
the bot untaps. A creature card chumps now when, kept home, the expected
life after those swings is at `BlockChumpLife` or less, and chumping leaves
more. A commander stays home, and so does a creature the bot's next attack
needs to kill an opponent.

In bot109's seed 10900502 (round 8) the bot was on 34, took 24 from a 14/14
and a 10/10 with Angelic Aberration home, and died to the next seat's 17
before it untapped. Chumping the 14/14 leaves it on 7 after that seat.
`judged-23fddf44-1781-s2` still keeps Syr Konrad home. `BaselineConfig()`
turns it off; `heuristic-without:BlockChumpBeforeUntap` seats today's
heuristic without it.
