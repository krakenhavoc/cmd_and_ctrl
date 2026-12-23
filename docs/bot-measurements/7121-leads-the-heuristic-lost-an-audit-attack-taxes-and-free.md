# Leads the heuristic lost: an audit, attack taxes and free saves (#7121, #7123, S75)

#3615's `closeout1` lane audited 240 all-heuristic four-seat games for
leads that slipped. Develop `ae5257a38`, 2026-12-21 UTC, 24 mixed tables
(a curated or wide deck, a precon, a curated or wide deck and a precon,
drawn by a throwaway driver over `botarena.Play` with Go's `math/rand`
seeded 124000; the lineups are in #3615's closeout1 report), 10 games a
table at seeds 124000 + 100·*t* + *g*,
lockstep, turn budget 60, `BlockGrace` off, decks from the `work/s82-cards`
dump with its `reversible_card` printings flattened.

**The definition, written before any game was read.** At the start of each
of its own turns from round 4, a seat is *clearly ahead* when, against every
live opponent, it has at least 20 life and the most life (under 5 poison
and 11 commander damage), at least 8 creature power and 1.5× the largest
opponent's, the most nonland permanents, and the most cards in hand plus
nonland permanents. A *clear lead* is that at two of its turns in a row. A
lead is *lost* when the seat did not win, and *slow* when it won 5 or more
rounds after the median lead-to-win time (2 rounds).

| | seats | share |
|---|---:|---|
| clear leads | 63 (in 60 games) | 26% of games |
| won | 52 | 83% (71–90%) |
| lost | 11 | 17% (10–29%) |
| won slowly (7+ rounds after the lead) | 5 | 8% (3–17%) |

**Lost leads by cause** (the first decision that let the lead slip, read
from the logs): 5 to an opponent's wipe the leader could not play around
(luck: weenie with 0–5 cards in hand, tokens, Esper Control's Farewell,
Austere Command and Olivia's Wrath); 5 to decking, all simic-ramp, at
40–142 life (#7124), two of them after a kill the bot could have made was
dropped behind an attack tax or Orzhov Advokist (#7121); 1 to the leader's
own Blasphemous Act into an opponent's untapped Selfless Spirit (#7123).
Slow wins: 2 behind attack taxes (group hug, Baird), 2 behind the keep-home
price (#6652's decision, not retested), 1 to a countered lethal line and a
wipe.

Of the 117 lethal-line casts in the games, 14 killed nobody that turn: 8 at
the group-hug deck's tables (#7121), the rest on #6610.

## The kill checks and attack taxes (#7121)

Seed 124803, round 10: simic-ramp on 124 life cast Overrun ("lethal line:
Overrun kills heuristic#33 (92 to spare)") and declared no attacker with 25
untapped tramplers. `lethalPush` said yes for the seat on 45 and for the
group-hug seat on 15, which the bot could not attack: it had taken Orzhov
Advokist's counters, and Windborn Muse taxed {2} a creature. The trim kept
the seat with the least life left, and nothing was offered at it.

`Config.KillPaysAttackTax` (`kill_tax.go`, `heuristic-killfreetax` without
it): in a window that offers attacks, an all-in swing at a seat counts only
the creatures offered an attack at it; at a taxed seat, only as many as the
untapped mana pays the tax for, most power first. Before combat the tax is
read off the seat's permanents (a fixed {N}, Sphere of Safety's {X}), and
the kill search pays it from what its line leaves.

## A wipe into a free save (#7123)

Seed 125105, round 9: mardu-vampires on 134 life cast Blasphemous Act
against the last opponent, whose Selfless Spirit made its board
indestructible; only the bot's 7 creatures died, and the lead was gone.

`Config.SweepSeesFreeSaves` (`sweep_saves.go`, `heuristic-sweepsfreesaves`
without it): a destroy or damage sweep the bot casts takes nothing of an
opponent's permanent when that opponent controls a free save row
(`freeSaveRow`, as `block_saves.go` reads it) whose Saves class covers it,
half for a partial save.

## Measured

Measured 2026-12-21 UTC on the closeout1 tables (lineups in #3615's
report), lockstep, rotation, both seatings of every deal, Wilson 95%
intervals, no stalls in any run:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-killfreetax` (develop `ae5257a38` plus #7121), 12 tables, 6 of them with the group-hug, Baird, Propaganda or Orzhov Advokist decks | 127000–127008 | 216 | 110 / 106, 50.9% (44.3–57.5), Elo +6 (−40 to +53) | 2 / 0, 106 split |
| head to head against `heuristic-sweepsfreesaves`, 12 tables, 7 of them with a Selfless Spirit deck (mono-white-weenie, orzhov-aristocrats) | 129000–129008 | 216 | 108 / 108, 50.0% (43.4–56.6), Elo +0 | 0 / 0, 108 split |
| against the pin, both switches on | 128000–128003 | 96 | 54 / 42, 56.2% (46.3–65.7), Elo +44 (−26 to +113) | 11 / 5, 32 split |
| against the pin, develop `0835b749f`, same deals | 128000–128003 | 96 | the same: every game the same winner, 3 end on another turn | 11 / 5, 32 split |
| strength suite, both switches on | | 1,134 positions | 997 (develop 997); judged 636 / 773, no new misses | |

Both head to heads are noise on their own. The two deals the tax switch
won in both seatings are at group-hug tables, and the save switch changed
no winner: its window is rare. Both are kept because each removes a
clearly wrong decision (no attack with a 92-damage kill on the table; a
wipe that kills only the bot's own board), with no regression in games or
the suite. #7124 (the ramp seat decking itself while ahead) is left open.
