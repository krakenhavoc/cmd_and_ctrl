# Judged positions, judged135 (#3615, S75)

20 all-heuristic **heads-up** Commander games (40 life) on develop `b5ca92bf4`
(roll-up 156). judged131 was the last heads-up round, and judged132–134 played
four-seat tables. Every table ran `--seats heuristic,heuristic --rotate
--lockstep --block-grace 0 --turn-budget 40 --oracle-text --pressure
--decision-log --decision-log-mode all --no-tally`, `GOMAXPROCS=1`, with decks
from the `work/s82-cards` dump (its 35 `reversible_card` printings flattened
to their front face). No earlier round used seeds 1351xxxx or 1352xxxx, and no
pairing repeats judged131's. There were 0 stalls, 0 rejected moves and 0
fallbacks, every game was decided, and no decision log hit its cap.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| H1 | 13510100–103 | blc-animated-army 3, mkc-deadly-disguise 1 | 8–17 |
| H2 | 13510200–203 | m3c-creative-energy 2, dimir-ninjas 2 | 6–9 |
| H3 | 13510300–303 | jund-landfall 3, mkc-revenant-recon 1 | 8–10 |
| H4 | 13510400–403 | m3c-graveyard-overdrive 2, blc-squirreled-away 2 | 10–12 |
| H5 | 13510500–503 | m3c-tricky-terrain 3, blc-peace-offering 1 | 8–16 |

## The suite on develop

`boteval strength --no-games` on develop `b5ca92bf4`: **2817 / 3004, 0 new
misses** (187 known). With this round's two positions, develop misses both
(the logged flip). The branch passes both: **2819 / 3006, 0 new misses**.

## The random sample: 80 decisions, 1 clear miss

A seeded sample (seed 135) drew 4 windows per game from rounds 4–12 where the
deciding seat had at least two real moves (not passes or floating mana). Each
window was judged against the board, the deciding seat's hand and the priced
candidates.

| table | windows | clear misses | marginal |
|---|---|---|---|
| H1 | 16 | 0 | 0 |
| H2 | 16 | 1 (seed 13510202 seq 232: Withering Torment held for Satya at 11 commander damage, then the same combat's Higure ninjutsu spent its mana; evidence added to #6770) | 0 |
| H3 | 16 | 0 | 0 |
| H4 | 16 | 0 | 0 |
| H5 | 16 | 0 | 0 |
| **all** | **80** | **1 (Wilson 0.2–6.7%)** | 0 |

judged131's heads-up sample was 2 of 80 (0.7–8.7%). The intervals overlap.

## The scans

Targeted scans over every game: the losing seat's last three rounds (passes
with a priced move above zero, choices between two or more real moves,
blocks), attacks into a seat at low life, removal held across a turn, and
self-damage.

| issue | position | outcome |
|---|---|---|
| **#10078** (new) Ashcloud Phoenix turned face up into its own "2 damage to each player", doubled by Panoptic Projektor | seed 13510102, round 16 seq 795 (7 life to 3) and round 17 seq 858 (3 life to −1, **the game lost**) at +4.05 each | **fixed**, `Config.PriceFaceUpSelfDamage` |
| #6770 (open) a hold loses its mana to the turn | seed 13510202, round 5, seqs 222–234: Torment held for Satya (11 commander damage), Higure ninjutsu {2}{U}{U} at +5.89 tapped the seat out, and Satya's next swing made 22 | evidence added |

That's 2 wrong windows from 2 causes in 20 games, **0.10 a game**, against
judged131's 0.30 heads-up (6 in 20).

**Looked at, not filed:**
- **Seed 13510202, round 6, seq 270.** Satya's attack copied Walking Ballista as a 0/0 that died at once. The only other choice was no copy, and the energy came either way. Not a miss.
- **Seed 13510401, rounds 7–8.** Putrefy was held for Grothama "for an opponent's turn", through the opponent's upkeep and draw. Grothama's leave trigger rewards damage dealt to it, so waiting cost nothing; the opponent's Swarmyard Massacre came first. Marginal at most.
- **Seed 13510500, round 15.** At 23 life against a seat at 3, the bot didn't attack with Ms. Bumbleflower and Octomancer into four untapped blockers. No attack was lethal. Not a miss.
- **Seed 13510301.** Lord Windgrace's Plants under Avenger of Zendikar won from round 7. No block or cast changed it.

## #10078: a turn-up that damages each player

Ashcloud Phoenix's turn-up trigger ("it deals 2 damage to each player")
declared no purpose, and no purpose field said "damage to each player, its
controller among them". So `valueOfTurnFaceUp` priced the flip by the 4/1 flier
alone. The card now declares `damage_each_player: 2` inside `turned_face_up`,
and Panoptic Projektor declares `doubles_turned_face_up_triggers`. With
`Config.PriceFaceUpSelfDamage` (`face_up_self_damage.go`, a rider in
`riders.go`), the bot's own share comes off at `LifeCostValue`. Each opponent's
share is credited, and a flip that kills the bot is charged `LethalBonus`. The
read is a rider, so `moves.go` (held by bot320) is untouched. Strength positions
`judged-2d87e9f5-795-s1` and `judged-2d87e9f5-858-s1`, captured from a replay of
seed 13510102 on the branch with the switch off, which plays develop's game move
for move (the Phoenix seat dies at −1 in round 17).

## Measurements

| measurement | develop `b5ca92bf4` | branch |
|---|---|---|
| strength suite | 2817 / 3004, 0 new (the two new positions miss) | **2819 / 3006, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 5 / 0 / 7 | the same 24 games (winners, seatings and turns) |
| head to head `heuristic` vs `heuristic-without:PriceFaceUpSelfDamage`, `mkc-deadly-disguise` against `blc-animated-army` (seeds 13520000–031) and against `dimir-ninjas` (13520100–131), every deal in both seatings | | 64 / 128, 50.0% (41.5–58.5): on 0, off 0, 64 split, and all 64 deals played the same in both seatings (the window didn't come up) |
| replay of seed 13510102 | the Phoenix seat flips at 7 and at 3 and dies at −1 in round 17 | the flips at 7 and at 3 price −3.23, and the Phoenix seat **wins** in round 20 at 12 life |

**Games: 198 in all.** That's the 20 judged games, 2 × 64 head-to-head games,
2 replays of seed 13510102 (switch off and on), and 2 × 24 strength games
against the pin. An earlier branch run against the pin was cut short when the
machine ran out of memory, and it isn't counted. The arena runs used
`--no-tally`, and the strength run's tally file was not kept.
