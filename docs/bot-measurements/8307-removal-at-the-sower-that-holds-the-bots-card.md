# Removal at the Sower that holds the bot's card (#8307, bot134)

`Config.PriceHeldSteals` ([../bot/8307-removal-at-the-sower-that-holds-the-bots-card.md](../bot/8307-removal-at-the-sower-that-holds-the-bots-card.md)),
measured on develop `f7b774095` (#8296) with the flattened `work/s82-cards` dump
(its 35 `reversible_card` printings flattened), `GOMAXPROCS=1`, lockstep,
rotation, `--block-grace 0`, turn budget 40.

## The audit games

32 all-heuristic four-seat games, seeds 13400000 + 100·*t* + 0…7, decision
logs `all`, on four tables chosen for theft and control changes:

| *t* | decks |
|---|---|
| 1 | `otc-grand-larceny, otc-most-wanted, otc-quick-draw, lcc-ahoy-mateys` |
| 2 | `lcc-ahoy-mateys, mardu-vampires, atraxa-superfriends, otc-grand-larceny` |
| 3 | `m3c-eldrazi-incursion, mkc-blame-game, lcc-veloci-ramp-tor, otc-most-wanted` |
| 4 | `otc-quick-draw, mkc-deadly-disguise, group-hug, m3c-creative-energy` |

`otc-desert-bloom` (Captivating Crew, Mass Mutiny) doesn't load against this
dump (Heaven // Earth resolves to another oracle ID), so it was left out. The
three windows that are the tests came from tables 1 and 2: seed 13400103, turn
5 (Swords to Plowshares at the bot's own Kamber) and seed 13400203, turn 5
(Abrade at its own Welcoming Vampire, Oko's +1 at its own Atraxa).

## Head to head

`heuristic` against `heuristic-without:PriceHeldSteals`, two chairs each, both
seatings (`heuristic,without,heuristic,without` and the reverse), 16 deals per
table on the two Sower tables (1 at seeds 13410100–115, 2 at 13410200–215).

| measure | result |
|---|---|
| games | 64, all decided, 0 stalls |
| `heuristic` wins | 31 / 64, 48.4% (Wilson 95% 36.6–60.4) |
| deals the same policy won in both seatings | 0 for the change, 1 for develop, 31 split |
| deals played the same in both seatings (turns and winning chair) | 31 of 32 |

The one deal that changed (table 1, seed 13410104, the second seating) first
differs at turn 5. Seat 3's commander, Admiral Brass, was held by an opposing
Sower, and the bot held Commit up for the Sower instead of casting Village
Pillagers. It lost that game later. Its first seating replays develop's game
move for move (1,738 decisions). The result is noise. The change is kept because
it removes a clearly wrong decision and nothing regresses.

## Strength against the pin

`boteval strength --seeds 4` (curated tables) against the pin `7f9090ce8b6f`,
develop `f7b774095` against this branch on the same base:

| measure | develop | branch |
|---|---|---|
| games | 15 / 24 decided, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split | identical game by game (24 of 24) |
| suite | 2665 / 2870, 0 new misses | the same |
