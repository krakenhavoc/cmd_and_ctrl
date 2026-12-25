# The bot's own Sower in combat (#8317, bot134)

`Config.PriceOwnHolders` ([../bot/8317-the-bots-own-sower-in-combat.md](../bot/8317-the-bots-own-sower-in-combat.md)),
stacked on #8307's `PriceHeldSteals`, measured on develop `7618cc77e` (#8256,
after roll-up 95) with the flattened `work/s82-cards` dump, `GOMAXPROCS=1`,
lockstep, rotation, `--block-grace 0`, turn budget 40. The audit games are
#8307's ([8307-removal-at-the-sower-that-holds-the-bots-card.md](8307-removal-at-the-sower-that-holds-the-bots-card.md)).
The window that is the test is seed 13400205, turn 11, seat 0.

## The audit table again

Table 2 (`lcc-ahoy-mateys, mardu-vampires, atraxa-superfriends,
otc-grand-larceny`, seeds 13400200–207) replayed with both switches: 6 of 8
games are the same game, with the same turns and winner. The other two are the
two audit games. In 13400203 (#8307's) the game ran 12 turns instead of 9. In
13400205 the Sower stays home at turn 11, Esper Sentinel attacks Ugin instead,
and the game runs 18 turns instead of 13. The winner is the same seat in both.

## Head to head

`heuristic` against `heuristic-without:PriceOwnHolders`, two chairs each, both
seatings, 16 deals per table on #8307's two Sower tables, at new seeds (table 1
at 13420100–115, table 2 at 13420200–215).

| measure | result |
|---|---|
| games | 64, all decided, 0 stalls |
| `heuristic` wins | 32 / 64, 50.0% (Wilson 95% 38.1–61.9) |
| deals the same policy won in both seatings | 0 for the change, 0 for develop, 32 split |
| deals played the same in both seatings (turns and winning chair) | 32 of 32 |

A Sower holding a card in a combat it can lose is rare, and these seeds don't
reach one. The change is kept because it removes a clearly wrong decision (the
audit window) and changes nothing else.

## Strength against the pin

`boteval strength --seeds 4` (curated tables) against the pin `7f9090ce8b6f`:

| measure | develop `7618cc77e` | `-1` (#8307) | this branch |
|---|---|---|---|
| games | 15 / 24 decided, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split | identical game by game (24 of 24) | identical game by game (24 of 24) |
| suite | 2666 / 2871, 0 new misses | the same | the same |
