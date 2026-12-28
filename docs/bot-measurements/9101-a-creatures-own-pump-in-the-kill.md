# A creature's own pump in the kill and the crack-back (#9101, S75)

`Config.ActivatedSelfPumps` (`heuristic/self_pumps.go`; the switch is in
`config_lethal.go`; off = `heuristic-without:ActivatedSelfPumps`). On in
`DefaultConfig`, off in `BaselineConfig`.

**What it does.** The all-in kill check (`lethalPushAs`) and the declared
attackers' kill (`committedPower`) also try each of the bot's attackers with a
self pump (`Purpose.Pump`, paid with mana alone: Shivan Dragon's {R}: +1/+0) as
if it took every activation the untapped noncreature sources pay for, with a
source of each colour the cost names. The swing kills when any one of those
does. That is a lower bound, because the pump is activated after blocks
(`unblocked_pump.go`, #7797) on whichever attacker got through. The window is
#7058's (beginning of combat to declare blockers), and a team pump on offer
takes the mana first. In the crack-back, an opposing creature's self pump is a
growth row in `activatedGrown` (#7546), priced at times × power for that one
creature. The best row wins, as before.

**Where it came from.** bot251's heads-up Standard audit, seed 25100007, round
9. Goblin Rush was on 4 with an untapped Shivan Dragon and three open Mountains.
Overgrowth was on 6 with no flier or reach blocker. The kill check read 5 power,
and the bot kept the Dragon home. A round earlier Overgrowth had raced into that
Dragon on "crack-back 5 < my 6", with six lands behind it.

All games: develop `c0f503768`, `--format standard --starting-life 20`, the two
curated Standard decks, lockstep, `--block-grace 0`, `--oracle-text`, turn
budget 40, `GOMAXPROCS=1`.

| run | games | result |
|---|---:|---|
| Head to head, the switch on against `heuristic-without:ActivatedSelfPumps`, each deal played in both seatings (Goblin Rush v Overgrowth, Overgrowth v Goblin Rush, and both mirrors; 64 deals each, seeds 25200000–25200363) | 512 | 256 / 512, 50.0% (95% CI 45.7%–54.3%). Pairs: on won both seatings 0, off 0, split 256 |
| The same, by pairing | 128 each | 64 / 128 at all four, 50.0% (41.5%–58.5%), all split |
| Games played differently, on against off | 512 | 6 deals of 256, all in the Goblin Rush mirror (25200208, 227, 251, 253, 260, 263). The winner is the same in each, and 25200227 and 25200263 end a round sooner |
| Audit replay, branch against develop (both seats each; 16 games per pairing, rotated, seeds 25100000–25100315) | 64 | 3 differ. 25100007: Goblin Rush wins in round 9, not 10 ("all-in for the kill", then three firebreaths). 25100110 and 25100204: the same winner and length, with the loser on lower life |
| `boteval strength --seeds 4` against the pin, develop and branch | 24 + 24 | Identical: 14 / 24, 58.3% (38.8%–75.5%), Elo +58. The same table rows, and suite 2768 / 2959 with 0 new misses on both |

Unit tests: `self_pumps_test.go` (the seed 25100007 board: on attacks for the
kill, off doesn't; Forests can't pay {R}; three Mountains are not 9; a reach
blocker stops it; the main phase is outside the window) and
`self_pumps_internal_test.go` (activations by colour, which rows count, and
the crack-back growing the Dragon alone or taking a bigger team row).

**What these can't show.** Of the 24 different cards that reached the
battlefield in the audit games, Shivan Dragon (a 2-of in Goblin Rush) is the only
one with a self pump. So the games change rarely and couldn't show a small gain.
The change is kept because it removes a clearly wrong read with no regression:
a lethal attack kept home, and a race read as safe against a firebreathing
Dragon. Commander decks hold more such rows (shades, firebreathers). The
four-seat strength tables didn't move.
