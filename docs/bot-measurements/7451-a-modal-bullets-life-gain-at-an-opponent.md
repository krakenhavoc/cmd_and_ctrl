# A modal bullet's life gain at an opponent (#7451, S75)

data49 (seed 7490328 B, turn 3, dsc-jump-scare): Inscription of
Abundance's "Target player gains X life, where X is the greatest power
among creatures they control" declares no purpose, so its player pick was
priced as damage at that player. With no creature of its own, the bot
cast it at the opponent holding Plaguecrafter and Morska (+1.80), over
Brainstorm (+0.10). `Config.PlayerBulletHelpsPick` (`player_bullets.go`)
prices a chosen mode's player pick that is declared `Beneficial`, or whose
bullet gains its target life, by the life: a gain at the bot, a cost at an
opponent. Inscription's life clause now declares `Beneficial`.
`heuristic-playerbulletdamage` seats the switch off.

`TestPlayerBulletGainIsNotDamageAtAnOpponent` (the turn-3 board) fails
with the switch off: the life at the opponent drops from +1.80 to −0.36,
the life at the bot rises from −1.50 to 0.00 (no creature, no life), and
Brainstorm is taken. `TestPlayerBulletGainAtTheBotIsTheLife` and
`TestInscriptionOfAbundanceLifeIsBeneficial` pin the rest.

Measured on develop `4050abe0a` (roll-up 50) plus the change, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened (`ta11c-*` cube decks from `work/tapaudit11-probe`, built into
the measuring binary only), lockstep, rotation, `BlockGrace` off, turn
budget 60, Wilson 95% intervals. Head to head is two chairs with the
switch against two without, every deal in both seatings; pairs are
deals the switch won in both / lost in both / split.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-playerbulletdamage`, data49's table (blc-squirreled-away, lcc-explorers-of-the-deep, mkc-deep-clue-sea, dsc-jump-scare) and dsc-jump-scare, m3c-creative-energy, blc-family-matters, mkc-deadly-disguise | 7490320–7490335, 7510100–7510115 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11; pairs 0 / 1 / 31 split |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 5 / 4 / 15 |
| the same with `--current heuristic-playerbulletdamage` | 1000–1007 | 48 | 25 / 48; all 48 games the same winner on the same turn |

Strength suite: 1956 of 2371 on develop and on the branch, the pin 725,
no position changed. The bullet is rare; the change is kept because it
removes a clearly wrong decision with no regression.
