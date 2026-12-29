# Judged positions, judged134 (#3615, S75)

judged134 played 20 all-heuristic **four-seat** Commander games (free for all) on develop
`b5ca92bf4` (roll-up 156). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally` with `GOMAXPROCS=1`. The decks came from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their
front face. No earlier round used seeds 1341xxxx. No four-seat round from
judged130 to judged133 used curated tables 2 and 3, and T3 and T4 mix precons
from different sets.

There were 0 stalls, 0 rejected moves and 0 fallbacks, and every game ended with
one seat left. Three games hit the decision log's 256 MiB cap and dropped their
last records: 13410203 lost 198, 13410303 lost 1163 and 13410304 lost 867. Their
last eliminations weren't read.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (curated table 2) | 13410100–104 | boros-voltron 2, mono-green-stompy 1, mono-white-weenie 1, wubrg-dragons 1 | 8–11 |
| T2 (curated table 3) | 13410200–204 | mono-blue-artifacts 2, orzhov-aristocrats 2, izzet-spellslinger 1, gruul-counters 0 | 9–15 |
| T3 (mixed precons) | 13410300–304 | blc-squirreled-away 3, m3c-tricky-terrain 1, mkc-deep-clue-sea 1, group-hug 0 | 13–23 |
| T4 (mixed) | 13410400–404 | mono-black-aristocrats 3, simic-ramp 2, mkc-deadly-disguise 0, blc-animated-army 0 | 8–16 |

## The suite on develop

`boteval strength --no-games` on develop `b5ca92bf4` gave **2817 / 3004 with
0 new misses** (187 known). With this round's position added, develop scores
2817 / 3005 with 1 new miss, the new position. The branch passes it: **2818 /
3005, 0 new misses**.

## The random sample: 60 decisions, 0 clear misses

A sampler seeded 134 drew 3 windows per game from rounds 5–9 where the deciding
seat had at least two real moves (not passes, mana or waits). Each window was
judged against the board, the hand and the candidates the heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 0 |
| T2 | 15 | 0 | 1 (seed 13410201, round 7, seq 1187: Swords to Plowshares held for Ledger Shredder (9.63) over Veyran (3.63) beside Thousand-Year Storm. This is #10033's cause, an opposing cast engine priced as a bare body, already fixed in a queued branch) |
| T3 | 15 | 0 | 1 (seed 13410301, round 8, seq 1347: Vandalblast was priced +2.68 at Spine of Ish Sah, which returns to its owner's hand and destroys again. Garruk's Uprising was cast, so the price didn't decide anything) |
| T4 | 15 | 0 | 0 |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 2 |

The windows covered:

- held instants: Path to Exile, Swords to Plowshares, Naturalize, Krosan Grip, Abrade, Pongify, Mortify, Infernal Grasp and Lightning Bolt
- Walking Ballista pings, scry and Frantic Search choices, Bristly Bill's counter target, trigger orders, attacks, chump blocks and land drops.

## The scans

- **Stalls and refused moves.** None.
- **The last windows of each eliminated seat** (60 seats). For 29 of them,
  mostly each game's last loser, the elimination came after the last decision
  record, so their windows were read up to the end of the log. For each
  eliminated seat I read every pass in its last two rounds where a move was
  priced at 1.0 or more, plus its last block before elimination.
  - **#10079** (new, fixed, below): seed 13410401, round 9, seq 1724.
    heuristic0 (blc-animated-army) was at 8 life with Ape 5/5 and Trailtracker
    Scout 1/3 untapped. It cast Starstorm for 8 at begin combat (+29.90, "it
    stops the attack that kills me next"). The wipe took heuristic3's 13 power
    and both of its own creatures. heuristic1's Carrion Feeder (9/9) survived
    the 8 damage, attacked an empty board next turn, and **eliminated
    heuristic0**.
  - **Not a miss.** At seed 13410103, round 5, heuristic1 (boros-voltron, 12
    life) held Path to Exile for Archangel of Thune through its own turn, then
    sent it at Dragonlord Atarka in the next main phase. That seat died to a
    later attack it couldn't have stopped.
  - **Not a miss.** At seed 13410102, round 5, heuristic1 (wubrg-dragons, 12
    life) held Mortify, then cast Dragonlord Atarka and won the race it set up:
    its all-in attack killed heuristic0 the same turn.
  - **Not a miss.** At seed 13410203, round 12, heuristic0 (izzet-spellslinger)
    at 4, then 2, then 1 life sent Lightning Strike at Zulaport Cutthroat. The
    aristocrats drain killed it anyway.
  - **Not read.** At seed 13410304, round 12, heuristic0 held Ancient Stone
    Idol (flash). Its elimination is in the records the cap dropped.
- **Last blocks.** These were mostly chumps that bought nothing against
  overwhelming boards. None was wrong.

## Against judged130–133

| | judged130 | judged131 | judged132 | judged133 | judged134 |
|---|---|---|---|---|---|
| games | 20 four-seat + 8 2HG | 20 heads-up | 20 four-seat | 20 four-seat | 20 four-seat |
| random sample | 47 windows, 0 clear (0–7.6%) | 80 windows, 2 clear (0.7–8.7%) | 60 windows, 0 clear (0–6.0%) | 60 windows, 0 clear (0–6.0%) | **60 windows, 0 clear (0–6.0%)** |
| targeted scans | 1 wrong window, 1 cause, 0.04 a game | 6 wrong windows, 6 causes, 0.30 a game | 2 wrong windows, 2 causes, 0.10 a game | 2 wrong windows, 2 causes, 0.10 a game | **1 wrong window, 1 cause, 0.05 a game** |

The miss rate is the same as judged132–133 at four-seat tables. All five
intervals overlap.

## #10079: a wipe that takes the bot's own blockers opens an earlier kill

`SweepStopsNextKill` (#8077, `sweep_stops_kill.go`) gives a sweep LethalBonus
when it stops the next lethal swing at the bot. `stopsNextKill`
(`low_life_picks.go`) walks the seats in turn order to the first one whose swing
kills the bot against today's blockers, and reads only that seat against the
blockers the sweep leaves. For #7500's destroy or stun picks that is enough,
because `gone` holds only an opponent's creature. A sweep also takes the bot's
own creatures, so a seat before the killing one, held off today, can become
lethal.

`Config.SweepStopsKillKeepsBlockers` (`sweep_kill_blockers.go`) reads every
seat the walk passes against the blockers the sweep leaves:

- If a seat then kills the bot, the walk ends with nothing stopped, so the sweep gets no bonus.
- If today's blockers hold that seat off, the sweep is what opens the kill. It is
  charged LethalBonus through `sweepBreaksKillCost`, the cost the cast's price
  already subtracts.

Without the charge, Starstorm's own price for that board was still +4.90.
The switch is on in DefaultConfig and off in BaselineConfig.

Tests: `sweep_kill_blockers_test.go`. At 8 life with two walls, an
indestructible 9/9 at the next seat and five 3/3s at the seat after:

- With the switch on, Wrath of God isn't cast. With it off, it is cast for the bonus.
- When the wrath takes every attacker, it's cast both ways.

The strength position is `judged-ffb82045-1724-s0`. The pin misses it too.

### Measurements

| measurement | develop `b5ca92bf4` | branch |
|---|---|---|
| strength suite | 2817 / 3005, 1 new miss (`judged-ffb82045-1724-s0`) | **2818 / 3005, 0 new misses** |
| head to head, `heuristic` vs `heuristic-without:SweepStopsKillKeepsBlockers` | | **24 / 48, 50.0% (Wilson 36.4–63.6%)**: 0 deals won by the switch in both seatings, 0 by off, 24 split. All 24 deals played the same in both seatings (winning deck, rounds, final life totals and decision counts), so the rule never acted |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 5 / 0 / 7 | 17 / 24, 70.8% (50.8–85.1%), Elo +154: the same 24 games |
| seed 13410401 replayed | heuristic0 is eliminated in round 9, and mono-black-aristocrats wins in round 10 | heuristic0 holds Starstorm in round 9 (−20.10) and survives that round. heuristic1 is eliminated in round 10, when heuristic0 casts the wipe. mkc-deadly-disguise wins in round 13, and heuristic0 still loses |
| seed 13410400 replayed | simic-ramp wins in round 9 | the same |

The head to head used T4's decks (`blc-animated-army, mono-black-aristocrats,
simic-ramp, mkc-deadly-disguise`) on seeds 13420000–023. Each deal was played
twice: first with the switch in chairs 0 and 2, then in chairs 1 and 3. The
settings were `--lockstep --block-grace 0 --turn-budget 40 --oracle-text`, and
there were 0 stalls.

The window is rare. It came up once in this round's 20 games, and never in the
48 head to head games or the 24 against the pin. The fix is kept because it
removes a clearly wrong decision and changes nothing else that was measured.

Games in all: 20 judged, 48 head to head, 2 replays and 2 × 24 against the pin,
for 118. Every arena run used `--no-tally`.
