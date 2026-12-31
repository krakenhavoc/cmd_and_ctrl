# Judged positions, judged164 (#3615, S75)

I played 24 all-heuristic **four-seat** Commander games on develop
`0d3a5a3fd` (roll-up 209). Every table ran `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. I flattened the
dump's 35 `reversible_card` printings to their front face, dropped its
2,411 art-series rows, and cut its 27 doubled `X // X` names to one. I dealt
the six tables from the 32 precon and wide decks with a seeded shuffle
(seed 164). No earlier round used seeds 1641xxxx–1646xxxx. All 24 games
ended `last_standing`, with 0 stalls, 0 rejected moves and 0 fallbacks
across 55,576 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| T1 | 16410000–003 | lcc-explorers-of-the-deep, otc-quick-draw, golgari-reanimator, lcc-veloci-ramp-tor | golgari-reanimator 3, lcc-veloci-ramp-tor 1 | 12–15 |
| T2 | 16420000–003 | mardu-vampires, mkc-deep-clue-sea, otc-desert-bloom, m3c-tricky-terrain | mardu-vampires 3, m3c-tricky-terrain 1 | 10–17 |
| T3 | 16430000–003 | otc-grand-larceny, m3c-graveyard-overdrive, mkc-revenant-recon, dsc-death-toll | dsc-death-toll 2, mkc-revenant-recon 1, m3c-graveyard-overdrive 1 | 10–17 |
| T4 | 16440000–003 | azorius-counters, dsc-miracle-worker, blc-squirreled-away, otc-most-wanted | azorius-counters 2, otc-most-wanted 1, dsc-miracle-worker 1 | 12–19 |
| T5 | 16450000–003 | blc-peace-offering, selesnya-tokens, m3c-creative-energy, atraxa-superfriends | blc-peace-offering 3, atraxa-superfriends 1 | 12–15 |
| T6 | 16460000–003 | mkc-deadly-disguise, jund-landfall, blc-animated-army, blc-family-matters | jund-landfall 2, blc-family-matters 2 | 9–14 |

## Method: decisive turns

As in judged157–163, the decisive turns are each losing seat's last two
rounds and the winner's last round. I scanned them, and a wider ring (the
losers' last eight rounds and the winner's last four), with three scans:

1. a pass while a real move was priced above +4, with no hold, wait, plan,
   keep or kill as the reason;
2. a pick more than 4 below the window's top price, with the same
   exemptions;
3. every block window where the defender's unblocked attackers' power was
   at least its life.

The first two flagged 28 windows in the wide ring (8 in the narrow one),
and I read each one in full, with the deciding seat's next windows in the
same turn to see whether the higher-priced move came after it. The third
found 173 windows. Every one chumped to survive or had only "Done
blocking" left. Beside them, I read the last two rounds of all 72 seat
deaths: every window where the dying seat passed with a cast or an
activation priced above +0.5 on offer. `boteval redecide` replayed the
window below, and each replay matched its log.

## The miss

| issue | position | outcome |
|---|---|---|
| **#10427** (new, tier 2): a permanent cast into the bot's own ready Nevinyrral's Disk | `judged-5026760c-938-s0`. Seed 16410003 (T1, game 4), round 6, seqs 938 and 943. otc-quick-draw, on 20 life with 9 commander damage from Hakbal, had its Disk untapped (+3.86). It cast Dragon Tempest ("hold up: 2 mana for Resculpt … Dragon Tempest first"), then five windows later used the Disk (+2.89), which destroyed the Tempest it had just paid for | **fixed**, `judged164-1` |

That's **1 wrong window from 1 cause in 24 games (0.04 a game)**. It
didn't change who won. The replays found two more windows of the same
cause, which the branch also changes (below).

**Looked at, not filed:**
- **Seed 16430000 (T3), round 9, seqs 1742–1751.** dsc-death-toll, heads-up
  on 12 against 28, cast Toxic Deluge for X=4 ("hold up: 3 mana for Beast
  Within"), then cast Guardian Project with the held mana. Watcher of Hours
  hit it for 6, and Phyrexian Arena and Black Market Connections finished
  it. Watcher has ward {3}, so the 3 mana kept never paid for Beast Within
  at it, and the seat was losing 2 a turn to its own enchantments against
  28 life. It was too tangled to call one move wrong.
- **Seed 16430001 (T3), round 13, seq 2944.** m3c-graveyard-overdrive,
  attacking, cast Putrefy at a Copy Catchers triple-blocking its 10/4
  Necrogoyf (+3.88), over Silent-Blade Oni (+9.12). That saves the
  Necrogoyf. It's defensible.
- The other flagged windows were land drops before a bigger cast in the
  same turn, removal held for an opponent's turn and cast later, plans
  ("Sage of the Maze → Garruk's Uprising → Rampant Growth"), and
  Windgrace's +2 looting a spare land. Mardu-vampires' six Yahenni
  sacrifices in seed 16420000 were a drain kill.
- Of the 72 deaths, the ones that passed with removal in hand were holding
  it for a better target or were already beaten: 161-life Edgar Markov
  boards, lethal drains, and swings no single answer stopped.

## The fix

**#10427, `feat/bot-r11-judged164-1`**, under the existing
`Config.HeldSweepChargesBody` (#8078). No new Config field: the pricing
files (`config_*`) are bot392's this round (#9917).

#6710's `PlanKeepsSweeps` orders the bodies a sweep would take after it,
and #8078 charges a body for a wipe the bot holds in hand. Both read only
cast sweeps. `held_sweep_body.go` now also reads the bot's own permanents:
`readySweepBodyCost` charges a permanent cast in the bot's main phase,
with the stack empty, the share of it that an activated sweep on offer in
this window would remove (`sweepRemoves`, so a one-sided sweep charges
nothing), times its permanent value. That applies when the activation is
priced at `readySweepWorth` (+2.5) or more. The bar is lower than the
held wipe's +4.0 because the bot uses a ready Disk at the leftover bar:
here it used the Disk at +2.89. The activation's price is worked out once
a decision, in #8078's existing memo under its own key, so no state field
is added (`heuristic.go` is held too).

Under `boteval redecide` the window now goes "activate (declared purpose)
(+3.86)": the Disk first, with the Tempest still in hand.

## Measurements

**Same-seed replays** of the round's 24 games, with the same flags less
the decision log. On develop the replays match the logged games 24 of 24.
On the branch **21 of 24 end the same** (rounds, winner and every seat's
final life). `boteval redecide` with the branch's build over the develop
logs finds exactly one changed window in each of the other three, all
this cause:

| seed | changed window | develop | branch |
|---|---|---|---|
| 16410003 (T1, game 4) | seq 938: Dragon Tempest, then the Disk five windows later | lcc-veloci-ramp-tor wins, round 12 | the Disk first. golgari-reanimator wins, round 11 |
| 16410002 (T1, game 3) | seq 820: otc-quick-draw cast its commander Stella Lee (+5.32) beside its Disk (+5.24) against nine small creatures, and the next turn it was waiting to use the Disk | golgari-reanimator wins, round 15 | the Disk first. lcc-explorers-of-the-deep wins, round 14 |
| 16450000 (T5, game 1) | seq 918: m3c-creative-energy cast Hideous Taskmaster (+7.80) beside Oblivion Stone's sweep (+5.21) on 24 life, against Atraxa, Ugin on 6 and three boards | blc-peace-offering wins, round 15 | the Stone first. atraxa-superfriends wins, round 25. creative-energy loses in both |

The branch's games had 0 stalls, 0 rejected moves and 0 fallbacks.

**`boteval strength --tables curated --seeds 4`** against pin
`7f9090ce8b6f`, with the suite including this branch's position:

| | `judged164-1` | develop `0d3a5a3fd` |
|---|---|---|
| games | 17 / 24, 70.8% (50.8%–85.1%), Elo +154, pairs 5 / 0 / 7, 0 stalls | 17 / 24, 70.8% (50.8%–85.1%), Elo +154, pairs 5 / 0 / 7, 0 stalls |
| suite | **2909 / 3094, 0 new misses** | 2908 / 3094, 1 new miss (`judged-5026760c-938-s0`) |

The curated games have the same winners on both builds. One game's length
differs (table 0, seed 1003, the pinned side wins in round 21 in place of
17). There are 185 known misses in both.

There is no head to head. The change has no switch of its own, because
the `config_*` pricing files are bot392's this round (#9917). It runs
under the existing `Config.HeldSweepChargesBody`.

**Tests.** `ready_sweep_body_test.go` has two fixed tables. With the Disk
ready against two 3/3s and a commander in hand, the Disk goes first (with
the switch off the commander is cast, so the test shows the difference).
Against one Bear, the commander is cast either way. A one-sided sweep
charges nothing, and neither does a Disk that isn't on offer. Both pass with
`-count=20`, as do #8078's two tests.
