# #9480: a token-only death payoff is counted for tokens alone (trig124, S75)

First built on `feat/bot-r11-trig124-1`, stacked on `feat/bot-r11-bot262-2`
(#9296, `edictPayoffCost`) and `feat/bot-r11-judged112-1`'s commit (#9118,
`keptPayoffCost`). Those were RETURNED and never merged, so stale2 rebuilt it
standalone on develop `6a22a272c` as `feat/bot-r11-stale2-4`: the two readers
that only exist on those branches (`keptPayoffCost`, `edictPayoffCost`) and
their test are left out. Whichever of #9118 and #9296 lands later should split a payoff's rows
by `DeathPayoffTokensOnly` (trig124-1's `payoffRowsOf`, dropped here as
unused) so a token-only row counts the tokens that stay.

## What changed

Nadier's Nightblade ("whenever a token you control leaves the battlefield")
and Mirkwood Bats ("whenever you … sacrifice a token") declared only
`death_payoff`. Every heuristic reader counted them for each of the bot's
creature deaths. Their rows now declare `Purpose.DeathPayoffTokensOnly`,
which is on the wire as `PurposeView.death_payoff_tokens_only`. It is
additive and computed, so no snapshot change, and it is refused without
`DeathPayoff`.

The catalog grep the issue asked for (`IsToken` in a death or LTB trigger
beside `DeathPayoff`) finds those two. The other hits are nontoken-only
rows (Midnight Reaper, Grim Haruspex and others), which are the opposite
filter and left as they are. Slimefoot's "Saproling" can be a nontoken
card, so it is not token-only.

`Config.DeathPayoffTokensOnly` (`death_payoff_tokens.go`) reads the flag
in these places:

| reader | what a token-only row now counts |
|---|---|
| `sacrificeCost`, `sacrificePickPayoffs` (#7241) via `deathPayoffRowsOn` | a token's death only |
| `drainRun` (the death count), `drain_win`, `sacrificeGain` blocks | a token body's death and the tokens a death makes |
| `deathDrainsAimed` (sweeps, edicts), `killDrainLoss` | an opponent's token deaths |
| `deathDrainYield`, `deathLifeGain` (a drain's cast value) | the expected token deaths (`expectedTokenDeaths`) |

It is on in the defaults and off in the baseline and
`heuristic-without:DeathPayoffTokensOnly`. The block-growth readers
(`block_growth.go`, `block_early_growth.go`) read team-counter payoffs,
and the catalog has no token-only one, so they are untouched.

## Measurement

The first measurement below was taken on trig124-1, with the two stacked
readers. The standalone rebuild's is in the section after it.

Local Go 1.27.5, card data from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to the front face. The arena binary
also carries #9603's fix (`feat/bot-r11-trig124-3`). Without it, seed
94800509 killed the process with a stack overflow (Old Stickfingers).

| run | result |
|---|---|
| head to head, `heuristic` against `heuristic-without:DeathPayoffTokensOnly`, two chairs each, both seatings (`--seats a,a,b,b` and `b,b,a,a`, same seeds), rotated, `--lockstep --block-grace 0 --turn-budget 40 --oracle-text`, T3 `dsc-death-toll, orzhov-aristocrats, mono-black-aristocrats, blc-peace-offering` seeds 94800500–531 and T1 `mono-black-aristocrats, orzhov-aristocrats, mardu-vampires, lcc-blood-rites` seeds 94800600–631 | **64 / 128, 50.0% (Wilson 41.5–58.5%)**. T3 32 / 64, T1 32 / 64. Same policy won both seatings: on 0, off 0, split 64. 0 stalls |
| `boteval strength --tables curated --seeds 8` against pin `7f9090ce8b6f` | on: **31 / 48 (64.6%, 50.4–76.6%, Elo +104)**, pairs 8 / 1 / 15 split. `--current heuristic-without:DeathPayoffTokensOnly`: 31 / 48, identical |
| strength suite | 2779 / 2968 on and off, judged 2369 / 2558, 0 new misses |

Every deal of the head to head was won by the same seat in both seatings,
so the switch moved no game result. That is what you'd expect from two cards in
a few aristocrats decks: the row has to be on the bot's board beside a
choice that weighs it. The change is kept as a clearly wrong count removed
with no regression. The unit positions in
`death_payoff_tokens_internal_test.go` show each reader changing with the
switch.

## Measurement of the standalone rebuild (stale2)

On `feat/bot-r11-stale2-4`, develop `6a22a272c` (roll-up 170), the same dump.

| run | result |
|---|---|
| `boteval strength --current heuristic --baseline heuristic-without:DeathPayoffTokensOnly`, seeds 94810000–011, both seatings, on `dsc-death-toll, orzhov-aristocrats, mono-black-aristocrats, blc-peace-offering` and `mono-black-aristocrats, orzhov-aristocrats, mardu-vampires, lcc-blood-rites` | **25 / 48, 52.1% (Wilson 38.3–65.5%), Elo +14**. Same policy won both seatings: on 1, off 0, split 23 |
| strength suite | 2841 / 3028, judged 2417 / 2604, 0 new misses (develop: 2841 / 3028) |
