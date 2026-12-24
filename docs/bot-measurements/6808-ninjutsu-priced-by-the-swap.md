# Ninjutsu priced by the swap (#6808, S75)

`Config.PriceNinjutsu` is described in [bot.md](../bot.md), beside
`SurviveSavesByThreat`. Found by #3615's round 11 self-play scan: in 40
games of wide table E, `dimir-ninjas` had a ninjutsu on offer 222 times
and took none, every row at the flat `ActivateBase` (+0.50), under every
combat window's bar. `ninjutsu-a1a9f6b8-208-s1` (area `combat`) is the
turn 2 window where Yuriko's commander ninjutsu over an unblocked Siren
Stormtamer was passed; develop and the pin miss it, this change passes it.
All runs: develop `fc6fbe719`, table E (`jund-landfall`,
`atraxa-superfriends`, `group-hug`, `dimir-ninjas`), the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, block grace 0, turn budget 60, 2026-12-18 UTC.
Intervals are Wilson 95% over decided games.

Ninjutsu offered and taken by `dimir-ninjas`, all four seats `heuristic`,
seeds 13400–13423 (24 games):

| run | offered | taken | in declare blockers, taken | after combat damage, taken | deck's wins |
|---|---:|---:|---|---|---:|
| develop | 173 | 0 | — | — | 4 of 24 |
| this change | 140 | 17 | 15 of 23 (first version, logged) | 0 of 54 (first version, logged) | 4 of 23 |

Of the 17, Yuriko's commander ninjutsu is 8 of 12 offers, mostly over an
Ornithopter, a Siren Stormtamer or a Faerie Mastermind. The first version
also returned Yuriko for a 1/1 Mistblade Shinobi, giving up her own hit,
so a returned Ninja's hit trigger is now subtracted
(`TestTheBotDoesNotTradeANinjasHitForAnotherOfTheSameSize`). The
declare-blockers offers still passed are Mistblade Shinobi and
Moon-Circuit Hacker at about +1 (under `InstantThreshold`) and two lost
to a hold for an opponent's turn; Sakashima's Student (a 0/0 in hand) and
Ingenious Infiltrator are never taken.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noninjutsu` (first version) | 13400–13447 | 96 | 48 / 47, 50.5% (40.6–60.4), Elo +4, 1 draw; `dimir-ninjas` won 10 / 9 of 48 | 2 / 2, 43 split |
| head to head against `heuristic-noninjutsu` (this change) | 13400–13447 | 96 | 48 / 47, 50.5% (40.6–60.4), Elo +4, 1 draw; `dimir-ninjas` won 9 / 9 of 48 | 2 / 2, 43 split |
| `boteval strength` against the pin, develop | 13400–13423 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; `dimir-ninjas` won 5 of 24 | 4 / 2, 18 split |
| `boteval strength` against the pin, this change | 13400–13423 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44; `dimir-ninjas` won 1 of 24 | 4 / 1, 19 split |

The games cannot separate the change from noise. Over the three runs that
seat it against develop's pricing, `dimir-ninjas` won 14 of 95 games
with the change and 18 of 96 without; the pin runs' 1 against 5 is the
largest gap, on 24 games each. It is kept for the clearly wrong decision
it removes (no ninjutsu ever taken, a labelled position) with no
regression in the suite: 749 of 915 after the rebase onto develop
`633c0de8c` (develop passes the same 748 and misses the new position; the
pin 428).
