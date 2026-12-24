# A trigger that exiles its own source is not aimed at it (#7577)

`Config.SelfExilePickSkipsSource` (`self_exile_pick.go`): a pick for the
bot's own trigger, with its source in the bot's graveyard and a label that
exiles that source before it returns the target (Greenwarden of Murasa's
dies trigger), prices the source at nothing (see
[bot.md](../bot.md#a-trigger-that-exiles-its-own-source-is-not-aimed-at-it-7577-s75)).

bot40's graveyard audit found it: 48 all-heuristic four-seat games on
develop `a5a6f1cf6`, four tables of reanimator, recursion and self-mill
decks (four audit-only 100-card lists led by Muldrotha, Karador, Chainer
and Sidisi, beside golgari-reanimator, mono-black-aristocrats,
m3c-graveyard-overdrive, lcc-blood-rites and mkc-revenant-recon), seeds
7750000 + 100 × table + game. The Greenwarden aimed its dies trigger at
itself in 4 of 11 triggers.

All runs: `--rotate --lockstep --block-grace 0`, `GOMAXPROCS=1` (#7387),
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:SelfExilePickSkipsSource`, both seatings, on the audit's T0 (aud-muldrotha, aud-karador, aud-chainer, aud-sidisi) and T2 (aud-karador, m3c-graveyard-overdrive, aud-sidisi, golgari-reanimator) | 7760000–7760015, 7760200–7760215 | 64 | 31 / 64, 48.4% (36.6–60.4); deals won in both seatings 0 / 1, 31 split |
| `boteval strength --tables precon --seeds 4` against the pin, develop `a5a6f1cf6` then the change | 7780000–7780003 | 48 | 26 / 48 on both, 54.2% (40.3–67.4), Elo +29; all 48 games the same winner on the same turn |

The suite is 2092 / 2549 on both (pin 767), with the same misses.
`TestGreenwardenDiesTriggerIsNotAimedAtItself` (the 7750011 turn 10
board) fails with the switch off. The games cannot tell it from noise: the
window is rare. It is kept because it removes a clearly wrong decision with
no regression in the games or the suite.
