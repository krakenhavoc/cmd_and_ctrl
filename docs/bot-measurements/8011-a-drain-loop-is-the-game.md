# An opponent's Sanguine Bond loop is the game (#8011, S75)

`Config.DrainLoopLethal` (`drain_loop.go`). With the switch off the arena seat is `heuristic-without:DrainLoopLethal`. Measured on develop `0af10d778`.

## The audit that found it

The bot76 combo audit (#3615 round 11) played 48 all-heuristic four-seat games (`--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log `all`). Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened. Every table seated `mono-black-aristocrats`, the one bot deck with a two-card loop. Tables A–F used seeds 7610100–7610607, eight games each; #8011 lists the lineups.

- The loop assembled in one game, seed 7610607. On turn 12 esper-control, at 12 life, cast Day of Judgment into Syr Konrad, Exquisite Blood and Sanguine Bond. Konrad's 1 damage for the bot's Y'shtola started the loop, and the bot went from 14 to 0.
- In seed 7610501, turn 6, dimir-ninjas countered Exquisite Blood with Sanguine Bond already out (Swan Song, +4.05). That was right, but it was priced like any enchantment.

The unit tests reproduce the 7610607 window: `TestAWipeIntoAnAssembledDrainLoopIsRefused` and `TestASweepIntoAnAssembledLoopIsRefused`. With the switch off the bot casts the wipe, and with it on it passes. With Exquisite Blood gone the wipe is cast at 12 life.

## Head to head

The change ran against the switch off. Each side had two seats, rotated, and each table was played in both seatings on the same seeds. Both runs used `--lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`.

| table | seeds | change wins / decided | pairs change / off / split | stalls |
|---|---|---|---|---|
| A: `mono-black-aristocrats, esper-control, mono-black-aristocrats, azorius-counters` | 7611100–115 | 16 / 32 | 0 / 0 / 16 | 0 |
| B: `esper-control, mono-black-aristocrats, azorius-counters, orzhov-aristocrats` | 7611200–215 | 16 / 32 | 0 / 0 / 16 | 0 |
| **both** | | **32 / 64 (50.0%, Wilson 38.1–61.9)** | **0 / 0 / 32** | **0** |

No deal changed its winner: the loop did not assemble against a bot holding a wipe in these 32 deals. The switch removes a clearly wrong decision and leaves ordinary play alone.

## Strength against the pin

`boteval strength --seeds 4` against `heuristic-pinned` (`7f9090ce8b6f`): 16 / 24 (66.7%, 46.7–82.0), Elo +120, pairs 5 / 1 / 6. Suite: 2547 / 2775, 0 new misses (pin 837).
