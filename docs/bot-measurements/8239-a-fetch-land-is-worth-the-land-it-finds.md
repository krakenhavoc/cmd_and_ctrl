# A fetch land is worth the land it finds (#8239, bot124)

bot124 (#3615, round 11 A) audited utility lands and land drops. It played 16
all-heuristic four-seat games on develop `4b7e45a1b` (roll-up 90), seeds
12400000–003, 12400100–103, 12400200–203 and 12400300–303, on two tables built
from local audit decks (not committed). Those are the wide decks `jund-landfall`,
`selesnya-tokens`, `dimir-ninjas` and `mardu-vampires`, each with 10–12 basics
swapped for creature lands, Maze of Ith, Castles, fetch lands and bounce lands:

- T1: `audit-jund-lands, audit-selesnya-lands, audit-dimir-lands, audit-mardu-lands`
- T2: `audit-jund-lands, m3c-tricky-terrain, otc-desert-bloom, audit-dimir-lands`

**Uncracked fetches.** A fetch sat uncracked at the bot's own postcombat main in
11 seat-turns. Under pressure its activation priced negative in every window.
Marsh Flats at 8 life beside an 18-power board was −3.42 and was never cracked
(seed 12400003, rounds 11–13). Windswept Heath was −1.42 at 13 life and −3.42 at
9 (12400103, rounds 9–11). A Wooded Foothills was −0.22 at 16 life (12400002,
round 12).

**The change.** `Config.FetchCountsItsLand` (`fetch_own_land.go`; off is
`heuristic-without:FetchCountsItsLand`). See
[`../bot/8239-a-fetch-land-is-worth-the-land-it-finds.md`](../bot/8239-a-fetch-land-is-worth-the-land-it-finds.md).

| measurement | result |
|---|---|
| unit tests (`fetch_own_land_test.go`) | with a 10/10 of an opponent's out, at the end step before the bot's turn, the fetch goes from under the pass threshold to above it at 13 and 8 life. It stays under at 11 (the point puts the bot in reach) and at 4. A fetch with its own mana ability is priced as before |
| the 16 logged games' 506 fetch windows, replayed through `Decide` on and off | 13 change, all to cracking: the end step before the bot's turn at 16, 9 and 8 life; a fetch before the casts (#6903) at 13; and a fetch before a Lord Windgrace +2 at high life (1.50 against 1.40) |
| head to head, two on and two off, both seatings, T1, seeds 12410000–003, 12410100–103, 12410200–203 and 12410300–303, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, flattened `work/s82-cards` dump, on develop `4b7e45a1b` | on 16 / 32, 50.0% (Wilson 33.6–66.4). In all 16 deals the same chair won both seatings; 13 deals played out the same game, and 0 stalled |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `2850c6081` vs the branch | develop 15 / 24 (62.5%, 42.7–78.8%), Elo +89, pairs 5 (4 / 1) / 7 split. Branch 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 6 (5 / 1) / 6 split. 21 of 24 games are the same; the other 3 are table 1's swapped seatings of seeds 1000–1002, and the 1000 game goes from a pin win to a current win. 0 stalls |
| strength suite | 2645 / 2856 on both, with 0 new misses |

Kept because it removes a clearly wrong decision, a land left making no mana for
the rest of the game, with no regression in the games or the suite. The head to
head can't show much: a fetch at low life under pressure comes up in few deals.

On a loaded machine, the two seatings of one head-to-head deal (12410302) came
out differently, though the switch changed no decision in it. Replayed with
decision logs, the two seatings matched move for move. The strength comparison
gave the same 3 changed games in two runs, on roll-up 90 and on `2850c6081`.
