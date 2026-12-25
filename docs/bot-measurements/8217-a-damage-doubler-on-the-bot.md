# A damage doubler on the bot (#8217, S75)

`Config.CountsDamageDoublers` (`damage_doubler.go`; one factor in
`shield_save.go`'s `combatDamageComing` and one in `declared_life.go`'s
`attackReach`; off = `heuristic-without:CountsDamageDoublers`). It's on in
`DefaultConfig` and off in `BaselineConfig`. The field is in
`config_saves.go`.

**What changes.**

- **The wire.** A permanent's chosen player is on its CardView as
  `chosen_player_id`, projected from `game.Card.ChosenPlayer` beside
  `chosen_color` and `chosen_number`. It's public: the player is chosen
  aloud as the permanent enters. The face-down / non-knower redaction
  clears it with the rest of that family.
- **The catalog.** Sawhorn Nemesis declares its replacement:
  `Purpose.DoublesDamageToChosen`, on the card slot only, refused without
  a Replacement, as `DoublesTokens` is (#7654).
- **The bot.** Damage the bot reads coming at it is doubled for each such
  permanent that chose the bot (×4 for two, capped at three). That's the
  unblocked or trampling damage a fog or shield saves once blockers are
  declared, and the reach a life payment is priced against.

**Not done** (left on #8217):

- `attackShieldSave` (#8197) is on `feat/bot-r11-bot118-1`, not on develop.
  Its reader and the seq 1903 test of the done-when (the Gift waits with
  the fog in hand) need that branch merged first.
- Salvation Colossus's attack-trigger pump on the stack isn't counted (it
  declares no `TeamPump`). So seq 1903's attack reads 18 here, not 26.
- The doubled damage to the chosen player's permanents (a blocker taking
  double) isn't read.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:CountsDamageDoublers`, two seats each, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`: `blc-peace-offering, otc-grand-larceny, m3c-creative-energy, group-hug` (bot115's table; m3c holds the Nemesis), seeds 8217100–115 | 32 | 16 | 50.0% (33.6–66.4%) | 0 / 16 | — |
| `boteval strength --seeds 4 --parallel 1` vs the pin `7f9090ce8b6f`, develop `c07379fcd` | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2644 / 2856 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2644 / 2856 |

The Nemesis was cast in 10 of the 32 games. In the head to head, the same
chair won both seatings of every deal, and each game was the same length
in both seatings. The deck decided every game, and the switch changed no
result. Against the pin, every deal pair matches develop's, the suite
score is the same, and there's no new miss. The dump is `work/s82-cards`
with its `reversible_card` printings flattened.

The change is kept because it removes a clearly wrong reading: half of the
damage a doubler adds was left out. It changes nothing else measured.

Tests:

- `aiseat/heuristic`, `damage_doubler_test.go`:
  `TestADamageDoublerOnTheBotIsReadInCombat` is seq 1903's attack (2/4 and
  7/2, unblocked) at 35 life. Doubled, the 18 coming is half the bot's life
  (#6770), and the fog is cast. With the switch off, it reads 9 and passes.
  A Nemesis that chose another player changes nothing, and neither does 18
  at 40.
- `protocol`: `TestIssue8217DamageDoublerOnTheWire` (the JSON names, and
  not a priced amount). The face-down redaction table now carries
  `ChosenPlayerID`.
