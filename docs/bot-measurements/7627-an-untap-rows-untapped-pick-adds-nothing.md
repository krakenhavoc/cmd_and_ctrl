# An untap row's already-untapped pick adds nothing (#7627, S75)

`Config.UntapPicksSkipUntapped` (`untap_up_to.go`, one call in `moves.go`
beside #7253's `dropRegoads`; off = `heuristic-without:UntapPicksSkipUntapped`).
On in `DefaultConfig`, off in `BaselineConfig`. It reads the additive
`PurposeView.untaps_targets` (`game.Purpose.UntapsTargets`), declared on six
rows whose whole effect untaps their targets: Tezzeret the Seeker's +1, Tyvar,
Jubilant Brawler's +1, Teferi, Temporal Archmage's −1, Teferi, Timebender's +2,
Kiora, Master of the Depths' +1 and Nissa, Genesis Mage's +2. No card-text
pattern was added or edited (#7519).

**What changes.** These are "up to N" untaps, mostly loyalty abilities, so
`IdleUntapPicks`' rule (a row whose every pick is untapped is priced below
passing) does not fit: the loyalty is still worth having with no pick. Each
pick of the bot's own added `OwnPermanentTarget` whatever its state, so the
untapped picks outranked the tapped ones. With the switch, a pick that is
already untapped is dropped before the targets are priced. A tapped pick
wins, and an untapped one is priced as no pick.

**The windows** (bot68 and data69 on #7627). Seed 6810002, turn 16: no
targets +0.90, a tapped Sol Ring +0.50, an untapped Thought Vessel +1.30,
untapped Skullclamp and Thought Vessel +1.70 (the pick). 83 of 92 walker
untaps in those games untapped only untapped permanents.
`TestSeekerUntapsTheTappedSolRing` is that board: with the switch, the
Sol Ring wins and the untapped picks are priced as no pick; off, the two
untapped picks win.

| run | games | branch wins | share (95% CI) | pairs same (on/off) / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:UntapPicksSkipUntapped`, `atraxa-superfriends, blc-squirreled-away, atraxa-superfriends, blc-family-matters` (each policy holds one Atraxa deck in each seating), seeds 9595100–115, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | 32 | 17 | 53.1% (36.4–69.1%) | 1 (1/0) / 15 | — |
| `boteval strength --seeds 2` vs the pin, develop `8c583e70d` | 12 | 9 | 75.0% (46.8–91.1%), Elo +191 | 5 (4/1) / 1 | 2602 / 2820 |
| the same, the branch | 12 | 9 | 75.0% (46.8–91.1%), Elo +191 | 5 (4/1) / 1 | 2602 / 2820, 0 new misses, the same 218 known misses |

**What the switch did in the games** (decision logs, mode `all`):

| side | walker untaps | with an untapped pick | every pick untapped | no pick |
|---|---:|---:|---:|---:|
| off | 49 | 42 | 41 | 5 |
| on | 50 | 1 | 0 | 44 |

The games are noise: a walker's untap rarely decides a game. The switch is
kept because it removes a clearly wrong decision, 41 times in 16 games, and
changes nothing else measured. It does not make a walker wait to untap until
after the cast or combat that taps something (bot68's second done-when), and
it leaves Tezzeret, Cruel Captain's 0 alone, whose +1/+1 counter is more than
an untap.
