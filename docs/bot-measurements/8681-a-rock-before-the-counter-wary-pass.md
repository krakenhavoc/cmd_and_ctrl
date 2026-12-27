# A rock before the counter-wary pass (#8681, bot216)

`Config.CounterHoldCastsRock` (`counter_wary_rock.go`). When
`WaryOfOpenCounters` holds a key spell for a later turn and passes the last
main phase of the bot's turn, the bot first casts its best idle mana rock.
`idleRock` gave up there because the held key spell cleared
`LeftoverThreshold`. The rule leaves the window's sorcery-speed key spells out
of the prices `idleRock` reads, so the rock is picked as it would be with
nothing else on offer. A precombat pass is left alone, because the postcombat
main may still spend that mana. Off: the baseline and
`heuristic-without:CounterHoldCastsRock`.

## Where it was found

The audit played 24 all-heuristic four-seat games on develop `ad95f922e`, at
seeds 21600000 + 100·*t* + *g* (*t* = 1–3, *g* = 0–7), using the judged103
tables (`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode
all --oracle-text`, turn budget 40). The counter-wary rule passed "for a later
turn" 14 times, and 4 of those passes had a castable rock in hand.

In seed 21600105, round 8, the orzhov-aristocrats seat had three lands and
Arcane Signet open in the postcombat main and held Butcher of Malakir. It
passed with Orzhov Signet (−0.2) in hand, and that mana went unused.

## Games

| run | decks | seeds | games | result |
|---|---|---|---:|---|
| head to head, `boteval strength --baseline heuristic-without:CounterHoldCastsRock --tables curated --seeds 8` | the three curated tables | 1000–1007, each deal in both seatings | 48 | 24 to 24, 50.0% (Wilson 95% 36.4%–63.6%), Elo +0 (−97 to +97); the same policy won both seatings of 0 deals, 24 split |
| against the pin, `boteval strength --tables curated --seeds 8` | the three curated tables | 1000–1007 | 48 | 31 of 48, 64.6% (50.4%–76.6%), Elo +104 (+3 to +206); the same policy won both seatings of 13 deals (current 10, pin 3) |
| fire count, the audit's 24 games replayed with the switch on | judged103 tables | as above | 24 | the rule fired in 1 window (seed 21600105, round 8: Orzhov Signet cast before the hold's pass); 0 of 24 winners changed |

## Strength suite

2760 of 2956 positions with the change. The pin passes 909. Without the change
(develop `ad95f922e` with only #8685's card fix) the suite also scores 2760. No
new misses.

## Kept, and what the games can't show

The rule fires rarely: once in 24 games, and in none of the 48 curated games
it changed an outcome. It is kept because the decision it replaces is clearly
wrong. The rock costs the hold nothing, because the held key spell waits
anyway, and it makes next turn's cast cheaper. The games can't measure that
tempo at this rate.
