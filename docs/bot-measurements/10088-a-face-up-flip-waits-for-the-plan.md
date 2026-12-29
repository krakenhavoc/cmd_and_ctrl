# A face-up flip waits for the plan (#10088, S75)

bot323, round 11. Branch `feat/bot-r11-bot323-2`, on develop `697af8a12`
(roll-up 158).

## The change

`face_up_plan.go`: a turn-face-up paid in mana alone waits in `waitsForMain`'s
hold when all of these hold:

- it is the bot's own turn, and every item on the stack is the bot's own;
- no opponent's item threatens its permanents;
- paying it now would leave the remembered turn plan's next member unpayable.
  That is `planMemberStrandedBy`, the same test an opponent's tax gets (`tax.go`).

Priority comes back once the item resolves (CR 117.3b), and the same flip is on
offer there beside the plan's casts.

For now it reads `Config.FaceUpWaitsForMain`. The dedicated switch
(`FaceUpWaitsForPlan`) is in `config_timing.go`, which bot320 holds this round,
so the exact change is posted on #10088.

## Tests

`face_up_plan_test.go` uses `tax_test.go`'s board: the plan is Arcane Signet,
then Ornithopter of Paradise. Each test plays the plan window and then the flip
window on one policy, and passes with `-count=20`.

- `TestFaceUpWaitsWhileItWouldStrandThePlan`: with the Signet on the stack, a
  `{1}` flip would spend the Island kept for Ornithopter. The branch passes;
  develop flips (+3.40). With the switch off, it flips.
- `TestFaceUpIsTakenWhenThePlanStaysPayable`: with a spare Forest, it flips.

## Measurements

These are lockstep replays: the develop `697af8a12` binary against the
branch's, with the same seeds and settings (`--rotate --lockstep --block-grace
0 --turn-budget 40 --oracle-text`, `GOMAXPROCS=2`) and the `work/s82-cards`
dump with its `reversible_card` printings flattened.

| table | seeds | games | the same (turns, winner, each seat's decisions and life) | different |
|---|---|---:|---:|---|
| the issue's heads-up `m3c-creative-energy` vs `dsc-jump-scare` | 11010800–801 | 2 | 1 | **11010801**: at T8, seq 353, develop turns Den Protector up (+2.42) with Thought Vessel on the stack, and the plan Vessel → Deathmist Raptor loses its mana. The branch waits, and casts Raptor at seq 358 once the Vessel resolves. The same seat won, on the same turn (11). Plan misses: **1 → 0** |
| the same heads-up | 32300000–011 | 12 | 12 | none |
| `mkc-deadly-disguise, dsc-jump-scare, simic-ramp, m3c-creative-energy` | 32310000–007 | 8 | 8 | none |
| tap112's t1 (`otc-quick-draw, lcc-explorers-of-the-deep, mono-blue-artifacts, dsc-jump-scare`) | 11210100–109 | 10 | 10 | none |

The hold is rare: it fired in 1 of 32 games, and it changed the outcome of none.

`boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`:

| build | games | strength | suite |
|---|---|---|---|
| develop `697af8a12` | 24 | 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 5 / 0 / 7 | 2819 / 3006, 0 new misses |
| this branch | **the same 24 games**, with the same winners on the same turns | 17 / 24, Elo +154 | 2819 / 3006, 0 new misses |
