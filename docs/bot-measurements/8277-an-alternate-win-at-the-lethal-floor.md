# An alternate win at the lethal floor (#8277, altwin1)

altwin1 (#3615, round 11 A, OWNER PRIORITY) measured `Config.PriceAltWins` on
develop `f517d34bb` (roll-up 102), the fix at the branch's first commit. See
[`../bot/8277-an-alternate-win-at-the-lethal-floor.md`](../bot/8277-an-alternate-win-at-the-lethal-floor.md).

| measurement | result |
|---|---|
| unit tests (`alt_win_test.go`, `alt_win_internal_test.go`) | bot129's probe: four seats with 4 cards each, Felidar Sovereign (seat 1), Serra Angel (seat 2), Shivan Dragon (seat 3). At 44 life the removal goes at the Sovereign, 13.80 against the Dragon's 9.19 (5.44 with the switch off, and the Dragon is chosen). At 37 the Sovereign rises to 8.80, still below the Dragon. At 30 it is unchanged. Counterspell at Thassa's Oracle (devotion 4 with the Oracle) is 15.00 on a library of 3, 10.00 on 5 and 3.53 on 40 (3.53 off): it is cast on the library of 3. The grade of each kind is pinned, a second Approach is read across log windows, and the bot's own Sovereign gets no floor |
| declarations (`tests/u/wins_game_purpose_test.go`) | 18 cards declare `WinsGame`, each checked against its oracle id; a declaration without what its kind counts is refused |
| head to head, two on and two off (`heuristic-without:PriceAltWins`), both seatings, `lcc-ahoy-mateys, blc-squirreled-away, otc-most-wanted, mkc-blame-game` (Hellkite Tyrant is in `otc-most-wanted`, the only declared card on a curated table), seeds 82770000–015, `--rotate --lockstep --block-grace 0 --oracle-text`, `GOMAXPROCS=1`, flattened `work/s82-cards` dump | on 16 / 32, 50.0% (Wilson 33.6–66.4). Same side won both seatings: 0 / 0, 16 split. Each deal was won on the same turn in both seatings, and 0 stalled |
| `boteval strength --seeds 4 --parallel 2` against the pin `7f9090ce8b6f`, develop `f517d34bb` vs the branch | identical game for game: 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split, 0 stalls |
| strength suite | 2688 / 2893 on both (pinned 890), 0 new misses |

Kept because it removes a clearly wrong price, a win at the next upkeep read as
a 4/6, with no regression. The games can't show it. No curated or wide deck
plays Felidar Sovereign, Thassa's Oracle, Laboratory Maniac or Approach, and
Hellkite Tyrant's 20 artifacts were never close, so every game played out the
same. The probe positions are the evidence.
