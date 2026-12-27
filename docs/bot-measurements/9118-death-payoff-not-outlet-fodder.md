# #9118: a death payoff is not its own outlet's fodder (judged112, S75)

`Config.KeepDeathPayoff` (`keep_payoff.go`) charges a sacrifice of a
permanent with `death_payoff` rows the deaths it would still turn into
drains. It's `last_outlet.go`'s charge (bot192, `KeepLastOutlet`) seen
from the payoff's side.

## The windows

`sacrificeCost` priced a sacrificed permanent at its board value, and a
payoff's board value is its body. Blood Artist, a 0/1, was 1.05, and a 1/1
flying Spirit token was 4.09.

- **Seed 11200102, round 5, seat 3** (orzhov-aristocrats): Teysa Karlov,
  Blood Artist, three Spirit tokens and a fresh Carrion Feeder. The Feeder's
  +1/+1 counter was bought with Blood Artist (+0.40). A Spirit was −2.04.
  The same happened at rounds 10 and 11, after Blood Artist came back.
- **Seed 11200105, round 4, seat 2**: Blood Artist and Teysa were the
  Feeder's only other creatures. Blood Artist went for the counter (+0.50).

With the switch on, sacrificing such a permanent, while another free
sacrifice outlet of the bot's stays, also costs `DeathPayoff` (0.60) for
each of its `death_payoff` rows. That's multiplied by each death's triggers
(one, plus `DeathExtraTriggers` of the permanents that stay, so Teysa makes
it two) and by each creature that stays, up to `outletFodderCap` (3).
`sacrificeCost` scales the charge by the chance the bot keeps the payoff,
so a payoff that is dying anyway (a chump blocker, a removal target) costs
nothing more. In the first window, Blood Artist now costs 4.65 against a
Spirit's 3.49, and the bot passes.

## Measured

| run | result |
|---|---|
| head to head, `heuristic` × 2 against `heuristic-without:KeepDeathPayoff` × 2, 2 tables × 12 deals × both seatings (A: orzhov-aristocrats, mono-black-aristocrats, lcc-blood-rites, blc-family-matters, seeds 91120000–011; B: mono-black-aristocrats, selesnya-tokens, orzhov-aristocrats, blc-squirreled-away, seeds 91121000–011) | 24 / 48, 50.0% (Wilson 36.4–63.6%). Deals won by the switch in both seatings 0, by the old policy 0, split 24. 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, develop `c0f503768` and the branch | 14 / 24 on both (58.3%, 38.8–75.5%, Elo +58). **The same 24 games** |
| strength suite | 2768 / 2959 on both (judged 2362 / 2553), 0 new misses |
| replay of judged112's T1 and T2 (seeds 11200100–107, 11200200–207) | Carrion Feeder eating a death payoff it wasn't losing anyway: 5 windows on develop (4 on T1, 1 on T2), 0 on the branch. 13 of 16 games have the same winner |

Tests (`keep_payoff_internal_test.go`): `TestFeederKeepsBloodArtist`
replays both logged windows with the switch on and off.
`TestKeptPayoffCost` checks the charge: twice with Teysa, once without
her, and nothing for a token, without an outlet that stays, or with the
switch off.
