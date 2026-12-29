# Floating mana cracks a one-shot (#10089, S75)

bot323, round 11. Branch `feat/bot-r11-bot323-1`, one commit on develop
`697af8a12` (roll-up 158).

## The change

`floating_crack.go`: mana already in the pool empties at the end of the step
(CR 500.4). A one-shot source (Wayfarer's Bauble) whose row the pool's
emptying, unrestricted mana pays entirely is cracked for free (`crackedFree`)
when the stack is empty, no land drop is left with a land in hand, and nothing
else could spend the pool: no card castable in this window and no other
activated row whose cost the pool and the untapped sources together pay. Mana
a static keeps (`ManaPoolRun.Keeps`) doesn't count.

It reads `Config.IdleManaNow` for now. The dedicated switch
(`FloatingManaIsFree`) is in `config_mana.go`, which bot320 holds this round;
the exact change is posted on #10089 with the issue's second case (Thieving
Skydiver's X, which needs `enter_steal_x.go`).

## Tests

`floating_crack_test.go`, both fixed positions, `-count=20`:

- `TestBaubleIsCrackedWithFloatingManaNothingElseUses`: seed 11210101's T5
  board (Thran Dynamo tapped, `{C}{C}` floating, Shark Typhoon, a Mountain with
  the land drop made, Pollywog Prodigy `{1}{U}`). Develop passes (Bauble
  −0.20); the branch cracks it. With `IdleManaNow` off it passes.
- `TestBaubleWaitsWhenTheFloatingManaHasAUse`: one `{C}` floating, `{C}{C}`
  a static keeps, and an untapped Island that makes Pollywog castable. Each
  passes.

## Measurements

Lockstep replays, develop `697af8a12` binary against the branch's, the same
seeds and settings (`--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text`, `GOMAXPROCS=2`), tap112's table t1 (`otc-quick-draw,
lcc-explorers-of-the-deep, mono-blue-artifacts, dsc-jump-scare`, seeds
11210100–109), the `work/s82-cards` dump with its `reversible_card` printings
flattened:

| seeds | games | the same (turns, winner, each seat's decisions and life) | different |
|---|---:|---:|---|
| 11210100–109 | 10 | 9 | **11210101**: at seq 867 develop passes with `{C}{C}` floating (*nothing worth doing*); the branch cracks the Bauble (+1.00, *mana sink last*). The same seat won, on the same turn (11) |

`boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`:

| build | games | strength | suite |
|---|---|---|---|
| develop `697af8a12` | 24 | 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 5 / 0 / 7 | 2819 / 3006, 0 new misses |
| this branch | **the same 24 games**, same winners on the same turns | 17 / 24, Elo +154 | 2819 / 3006, 0 new misses |
