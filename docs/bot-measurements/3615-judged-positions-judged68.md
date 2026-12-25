# Judged positions, judged68 (#3615, S75)

judged46's method, on develop `9f717eed6` (roll-up 74, #8014). 24
all-heuristic four-seat games on 3 new lineups. Each lineup is four precons
from four different Commander sets, chosen from the decks the measurement
docs name least, in combinations no earlier round played. Table *t* (1–3)
played 8 games at seeds 6868000 + 100·*t* + *g*, *g* = 0–7 (`--rotate
--lockstep --block-grace 0 --decision-log --decision-log-mode all`, turn
budget 40, `GOMAXPROCS=1`). Decks come from the `work/s82-cards` dump,
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped. There were 0 stalls and 0 draws. One game's
decision log (T3) hit the 256 MiB cap in its last rounds.

| table | decks |
|---|---|
| T1 | dsc-endless-punishment, m3c-eldrazi-incursion, otc-desert-bloom, lcc-explorers-of-the-deep |
| T2 | otc-grand-larceny, lcc-veloci-ramp-tor, dsc-miracle-worker, blc-squirreled-away |
| T3 | m3c-tricky-terrain, mkc-blame-game, blc-peace-offering, dsc-jump-scare |

**The sample.** This round used judged46's weights and quota, drawn with
`random.Random(6868022 + t)`, which gave 50 windows. A window qualifies
when it has two or more distinct non-mana moves. The weights are:

- ×4 for a seat that lost;
- ×3 for rounds 4–10;
- ×1.5 for three or more non-mana moves.

At most one window per game and kind is drawn. Mulligans and trigger
orders are left out. One window, a land drop that Layer A had already
absorbed ("same-land"), was dropped as trivial before judging, which left
49.

**The judging.** Three blind passes judged the sheets, one per table. Each
sheet held:

- the board, the seat's hand and the graveyards;
- commander damage, by commander name;
- combat state and the stack;
- the last 30 log lines;
- the moves, without mana taps;
- the oracle text of every card in view.

It did not show the bot's pick. Each disagreement was then reviewed against
the log of the rest of the turn.

- **Result:** 19 clear windows, 27 arguable and 3 trivial. There are **5
  misses: 10.2% of all windows (Wilson 4.4–21.8). The bot agreed on 14 of
  19 clear windows (73.7%, 51.2–88.2).**
- **The review** kept 5 of the 13 blind clear disagreements and set 8
  aside as arguable:
  - a mana sink spent with the kill already on board;
  - Walking Ballista for X=1 on turn 2 with nothing else to cast;
  - Grist's −2 at an opposing creature;
  - Stroke of Midnight in response to the bot's own Cemetery Tampering;
  - a Food cracked under Gourmand's Talent at 6 life;
  - Courageous Resolve's protection on the attacking commander;
  - Ms. Bumbleflower's second-spell draw;
  - Unexplained Absence in the bot's own upkeep.
- **One kept miss has a different reason.** `judged-befd992a-1557-s1`'s
  judge accepted only the land drop. The review found the bot's move wrong
  for a bigger reason, and kept it as a miss: Will of the Sultai's counters
  went on an opponent's 9/9 Valgavoth while the bot had no creature.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-506f1cd3-1633-s3` | cast | 6868101, T1, round 10 (otc-desert-bloom) | #8034 (new; fixed on `feat/bot-r11-judged68-1`) |
| `judged-257c4622-761-s3` | target | 6868107, T1, round 5 (dsc-endless-punishment) | #8035 (new; fixed on `feat/bot-r11-judged68-2`) |
| `judged-befd992a-1557-s1` | land | 6868106, T1, round 8 (lcc-explorers-of-the-deep) | evidence on #7788 (claimed) |
| `judged-b4bb497c-1751-s3` | attack | 6868304, T3, round 9 (m3c-tricky-terrain) | evidence on #6610 |
| `judged-1224a34a-1630-s1` | target | 6868300, T3, round 8 (mkc-blame-game) | listed on #8035, not fixed |

The misses, one by one:

- **#8034 is new.** On 2 life, heads-up against Hideous Taskmaster 7/2
  and Eldrazi Displacer 3/3 (neither flying), the bot had Earth for X=3
  in its graveyard. It was priced +3.00 "cast spell", and the bot cast
  Genesis Hydra (+3.70) instead and died to the board Earth wipes.
  `castFaceOf` drops the front face's purpose, and the view shipped none
  for another face.
- **#8035 is new.** The bot cast Abrade in response to its own Thran
  Dynamo. That spent the Swamp and Commander's Sphere, which with the
  Dynamo were the 5 mana for The Lord of Pain. #6696's own-stack wait
  reads abilities that add mana, but not a rock that is a spell.
- **#7788.** The counter bullet is still undeclared on develop, since
  `feat/bot-r11-judged55-1` was returned for the regex ratchet.
- **#6610.** A kill at a seat on 8 needed combat plus Walking Ballista's 5
  pings. The swing went at that seat's Nissa instead.
- **Laser Screwdriver's {3} goad**, activated above the bot's own Summon:
  Yojimbo, spent the mana Havoc Eater needed once it resolved. It's an
  activation, which #6696 leaves alone on purpose.

**Also scanned:** every card offered 12 or more times and never taken.
Most are correct or already filed:

- Temple Bell (#7764).
- Thrill of Possibility (#7242's class).
- Riot Control, a fog held as intended.
- Magus of the Candelabra, Turntimber Sower and World Breaker, which had
  nothing worth doing.

Two are flat-priced casts, left for a later round:

- **Panoptic Projektor:** 58 offers at a flat +1.70 "cast permanent".
- **Skysovereign, Consul Flagship:** 52 offers at a flat +1.90. Its
  enters trigger's 3 damage to a creature or planeswalker isn't counted.
  It was a single window in judged31.

**In the suite.** judged68 adds 2 `judged` positions: the #8034 miss on
`feat/bot-r11-judged68-1`, and the #8035 miss on `feat/bot-r11-judged68-2`.
Both pass with their fix. The #7788 and #6610 windows are not added, so the
lanes that own those issues can add them with their fixes.

**Not done this round:** the pin's agreement on the clear windows, and a
third fix.
