# Pings toward a kill (#6610, S75)

Walking Ballista's ping was offered in 99 windows of 24 logged games on
table C and used in none, and the kill search counted casts only. With
`Config.PingKills` the bot pings out an opponent its free pings reach
(after blocks, with its unblocked attack), the kill search counts the
pings for the seat closest to dead, and a drain line counts a pinging
sacrifice outlet's damage per sacrifice
(see [bot.md](../bot.md#pings-toward-a-kill-6610-s75)). Mystic Confluence's
bounce mode declares that it answers a creature, so returning the bot's
own creature is priced as a loss: it was 3.00 against drawing three's
2.40 (`TestConfluenceDoesNotBounceTheBotsOwnCreature`). The strength
suite's frozen views carry the mode's purpose (6 position files,
additive). `heuristic-nopings` seats the pings off; the Confluence fix is
catalog data, so both sides of the head to head have it.

Measured on develop `3b2996c94` plus this change, 2026-12-16 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `boteval strength --baseline heuristic-nopings` | 1000–1031 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0 (−49 to +49); no deal pair won both ways, 96 split |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); pairs 14 current, 6 pinned, 52 split |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106); pairs 16 current, 6 pinned, 50 split |

No stall in any run. Against the pin the change is two games below
develop on the same deals, inside the noise the head to head measures
directly. The suite is 323 of 355 (judged 64 of 96) for both, with no
new miss, the pin 222. In the head to head every deal pair split and
each deck won as often in either policy's hands: pings that reach a
seat's life are a rare finishing move, so the gate is the unit tests
(`pinger_test.go`: a Ballista at a seat within reach, a blocked Ballista
with the unblocked attack, a Bolt plus pings in the kill search, a
Goblin Bombardment drain) and no regression in games or the suite.
