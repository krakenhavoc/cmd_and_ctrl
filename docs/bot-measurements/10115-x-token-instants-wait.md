# #10115: X-token instants wait for the end step before the bot's turn

**Switch:** `Config.HoldXTokenInstants` (`flash_hold_x_tokens.go`). It is on in
`DefaultConfig` and off in `BaselineConfig`. Turn it off with
`heuristic-without:HoldXTokenInstants`.

**What changed.** `HoldFlashCreatures` (#6680) holds an instant that makes
creature tokens for the end step before the bot's turn, since tokens made in
its own main phase are summoning sick anyway. `isFlashHold` read the cast's
`creatureTokens`, which is 0 for an "X tokens" card until the move's X is
priced (#8015). So Secure the Wastes and Grand Crescendo were never held. With
the switch on, a purpose that declares an X token body counts as a token
maker.

**Where it was found.** bot325's instant-timing audit played 44 all-heuristic
four-seat games on develop `86fd214c9` (roll-up 162), lockstep, rotated,
`--block-grace 0`, decision logs `all`. The tables were wide 1 and 2, the LCC
and OTC precons, and curated table 2 (seeds 3251100+, 3251200+, 3251300+,
3251400+, 3251500+). Every X-token instant cast in those games was cast in its
caster's own precombat main phase:

| seed | round | cast |
|---|---|---|
| 3251101 | 8 | Grand Crescendo for X=15 (+14.46) |
| 3251101 | 9 | Secure the Wastes for X=7 (+6.11) |
| 3251104 | 7 | Secure the Wastes (+7.15) |
| 3251105 | 13 | Secure the Wastes (+10.28) |

All 26 flash creatures in the same games were cast in an opponent's end step,
or as a blocker or a response in an opponent's turn, as the hold intends.

## Games

Head to head against the same binary with the switch off, on the table that
holds the cards (`selesnya-tokens, azorius-counters, golgari-reanimator,
mardu-vampires`). `boteval strength --current heuristic --baseline
heuristic-without:HoldXTokenInstants --seeds 16 --seed 3252000`: both seatings
of every deal, lockstep, rotation.

| games | current wins | share (95% CI) | Elo | pairs (cur / base / split) |
|---:|---:|---|---:|---|
| 32 | 17 | 53.1% (36.4–69.1) | +22 | 2 / 1 / 13 |

Against the pin, `boteval strength --tables curated --seeds 8 --seed 3253000`:

| build | wins | share (95% CI) | Elo | pairs (cur / pin / split) | suite |
|---|---:|---|---:|---|---|
| develop `86fd214c9` | 37 / 48 | 77.1% (63.5–86.7) | +211 | 13 / 0 / 11 | 2825 / 3012, 0 new misses |
| the branch | 37 / 48 | 77.1% (63.5–86.7) | +211 | 13 / 0 / 11 | 2825 / 3012, 0 new misses |

The curated decks hold no X-token instant, so the two builds play the same
games there.

## Why it is kept

The head to head can't separate it from noise, because the cards come up a few
times in 32 games. It is kept because it removes a clearly wrong decision that
the hold was written to prevent: flash_hold.go's own comment names Secure the
Wastes. Nothing regresses in the games or the suite.
`TestXTokenInstantWaitsInTheMainPhase` fails with the switch off.
