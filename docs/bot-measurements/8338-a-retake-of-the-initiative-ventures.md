# A retake of the initiative ventures into Undercity (#8338)

`Config.PriceInitiativeRetakes`, bot190, develop `2c55579e7` (roll-up 116) plus the
branch, 2026-12-26 UTC, with the `work/s82-cards` dump and its 35 `reversible_card`
printings flattened, `GOMAXPROCS=1`.

No arena deck plays a card that takes the initiative, so no game can show the
switch. `initiative_retake_test.go`'s positions are the evidence.

`boteval strength --seeds 4 --parallel 1` against the pin `7f9090ce8b6f`: 13 / 24,
54.2% (35.1–72.1), Elo +29, pairs 3 / 2, 7 split, 0 stalls. That is identical to
develop `2c55579e7` game for game (24 of 24: the same winner on the same turn). The
strength suite is 2731 / 2928 on both, with 0 new misses.
