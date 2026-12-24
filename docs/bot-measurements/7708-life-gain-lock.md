# A life-gain payoff under a "can't gain life" lock (#7708), and judged51

## The round: judged51 (#3615, S75)

judged50's method on develop `ff31426c5`, precon decks only: 48
all-heuristic four-seat games on 6 new lineups of four precons, each from a
different Commander set. The lineups were drawn with Python's
`random.Random(7830000)`, weighted toward the decks judged44–judged50 played
least, and checked against those rounds' lineups and the six `--tables
precon` lineups. Table *t* (1–6) played 8 games at seeds 7830000 + 100·*t* +
*g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all`, turn budget 60, `GOMAXPROCS=1` per table, #7387).
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped.
0 stalls, 0 draws.

T5's run stopped at its fourth game, seed 7830503, on #7690's panic
(`feedsTheTable` reads a nil card's rows). Seeds 7830503–7830507 were
replayed, as one run starting at 7830503, on a build of `ff31426c5` with
only a nil check added there. So their chair rotation starts again from 0.

| table | decks |
|---|---|
| T1 | mkc-deadly-disguise, otc-grand-larceny, dsc-jump-scare, lcc-blood-rites |
| T2 | lcc-explorers-of-the-deep, otc-desert-bloom, blc-animated-army, mkc-deep-clue-sea |
| T3 | dsc-endless-punishment, blc-animated-army, otc-quick-draw, lcc-ahoy-mateys |
| T4 | lcc-blood-rites, mkc-revenant-recon, dsc-endless-punishment, m3c-eldrazi-incursion |
| T5 | dsc-miracle-worker, otc-desert-bloom, mkc-deep-clue-sea, lcc-ahoy-mateys |
| T6 | blc-family-matters, lcc-blood-rites, m3c-graveyard-overdrive, otc-most-wanted |

**The sample** is judged46's quota (4 target, 3 activate, 3 cast, 2 block,
2 attack, 1 pass/hold, 1 choice, and on odd tables 1 land), drawn with
`random.Random(7830022 + t)`: 99 windows. It has one deviation. The
decision log's `turn` is the round, and the sampling script read it as the
game turn, so the ×3 weight went to rounds 13 and later instead of rounds
4–10. The windows still lean mid-game (70 of 99 are in rounds 4–10), but
late rounds are over-represented against judged46–50. `suite run`
reproduced the in-game pick on all 99.

**The judging.** Six blind passes, one table each, saw the board, the
hands, graveyards, the stack and any pending choice, the last 30 log lines,
the moves without mana taps (a target move annotated with its card's
controller), and the oracle text of every card in view. They called 46
windows clear, 48 arguable and 5 trivial, with 11 clear misses. A second
review against the log of the rest of the turn kept 6. Two were judge
errors: Shapeshifter's attack at another seat while two attackers already
killed the seat on 2 life, and a Merrow Reejerey "tap or untap" on an
opponent's tapped Yuma that untapped nothing. Three moved to arguable: the
Room door order, Unexplained Absence in an upkeep, and Viscera Seer's
attack for Clavileño's Demon.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 12 (7, 1) | 4 of 4 (100%, 51–100) | 0 | 4 |
| block | 12 (7, 1) | 4 of 4 (100%, 51–100) | 0 | 4 |
| target | 24 (17, 1) | 4 of 6 (67%, 30–90) | 2 | 3 |
| cast | 18 (10, 1) | 7 of 7 (100%, 65–100) | 0 | 4 |
| activate | 18 (10, 0) | 7 of 8 (88%, 53–98) | 1 | 5 |
| choice | 6 (2, 0) | 2 of 4 (50%, 15–85) | 2 | 2 |
| pass / hold | 6 (0, 1) | 4 of 5 (80%, 38–96) | 1 | 4 |
| land | 3 (0, 0) | 3 of 3 (100%, 44–100) | 0 | 3 |
| **all** | **99 (53, 5)** | **35 of 41 (85%, 72–93)** | **6 (6.1%, 3–13)** | **29** |

The miss rate over all 99 windows is 6.1% (3–13), against judged50's 11.1%
(6–19) and judged48's 2.0% (1–7). Over the 41 clear windows it is 14.6%
(7–28). The pin misses 12 of the 41, all 6 of today's misses among them, so
today's lead over the pin is 6 windows.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-79e7bcf1-1655-s3` | pass | 7830200, T2, round 9 | #7647 |
| `judged-2beb727f-1545-s2` | activate | 7830305, T3, round 9 (blc-animated-army) | #7708 (fixed below) |
| `judged-56f79285-2100-s3` | target | 7830406, T4, round 12 (mkc-revenant-recon) | #6699 |
| `judged-e37f6b36-659-s3` | choice | 7830506, T5, round 4 (dsc-miracle-worker) | #7709 (fixed on judged51-2) |
| `judged-b62ff169-441-s2` | target | 7830601, T6, round 4 | #7635 |
| `judged-c340ace4-642-s3` | choice | 7830600, T6, round 4 | #7615 |

- #7708 is new: under The Lord of Pain the bot bought Gourmand's Talent's
  level 2 (a Raccoon on each life gain) at +4.35 over a Clue's draw.
- #7709 is new: Redress Fate revealed and cast for its miracle cost with
  nothing in the graveyard to return.
- The other four are evidence on open issues. #7647: Currency Converter's
  free tap passed at the last window before the untap. #6699: Mirko's end
  step returned H.E.R.B.I.E. over Whispering Snitch, whose next surveil kills
  the opponent on 1 life. #7635: a bounty counter on turn 4 over Charismatic
  Conqueror. #7615: Necrogoyf's discard threw the only land in hand at three
  lands over an uncastable Vihaan.
- #7690 (the panic above) is filed and claimed by data58; judged51 added
  its seed there.

**In the suite.** judged51 adds 20 `judged` positions, each tagged by kind
with a third tag of `miss`, `pin-miss` or `agree`: the 6 misses, with the
bot's move as a reject and a `known-misses/` file for each unfixed one; the
6 clear windows only the pin misses; and one agreement per kind (8). On
develop `d8554028c` with the positions, today's heuristic passes 2231 of
2684 and the pin 804.

## The fix: Config.LifeGainReadsLock (`life_gain_lock.go`)

The view marks a seat that can't gain life (`PlayerView.CantGainLife`,
CR 119.7), but nothing in the heuristic read it. In
`judged-2beb727f-1545-s2` the bot sat at 13 life under heuristic1's The Lord
of Pain ("Your opponents can't gain life"). It spent {2}{G} on Gourmand's
Talent's level 2, priced at +4.35 from the lifelinkers and Foods
`expectedLifeGain` and `foodLifeGain` count. With the switch, a `Fires
life_gain` row fires never while the bot's seat can't gain life
(`firingRowYield`, `levelFirings`). A Class level whose every addition fires
on life gain is priced at half `ActivateBase` (0.25): below the Clue's flat
0.50 and over passing, since the level stays bought for when the lock ends.
`TestGourmandsLevelTwoWaitsUnderTheLordOfPain` fails with the switch off;
`TestGourmandsLevelTwoStillPricedWhenTheBotCanGainLife` is the guard.

| measurement | seeds | games | result |
|---|---|---:|---|
| `boteval strength --current heuristic --baseline heuristic-without:LifeGainReadsLock`, two chairs each, both seatings, rotated, lockstep, one process at `GOMAXPROCS=3 --parallel 3` (#7387), on T3 (dsc-endless-punishment, blc-animated-army, otc-quick-draw, lcc-ahoy-mateys) and dsc-endless-punishment, blc-peace-offering, blc-squirreled-away, m3c-creative-energy (The Lord of Pain beside Gourmand's Talent) | 7831000–7831015 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split, an exact mirror; 0 stalls |
| `boteval strength --tables precon --seeds 4` against the pin, `GOMAXPROCS=3 --parallel 3`, develop `d8554028c` then this branch | 7832000–7832003 | 48 | identical, game for game: 36 / 48, 75.0% (61.2–85.1), Elo +191; pairs 12 / 0 / 12 split |
| strength suite, develop plus judged51's positions, then this branch | | 2684 | 2231 → 2232 (pin 804); only `judged-2beb727f-1545-s2` changes |

The games cannot tell the fix from noise: the window is rare, and the head
to head played the same 64 games with and without it. It is kept because it
removes a clearly wrong decision, with no regression in the games or the
suite.
