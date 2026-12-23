# A trigger's own target (#6679, S75)

`Config.PriceTriggerTargets`, described in
[bot.md](../bot.md#its-own-triggers-target-6679-s75). Found by #3615's
round-8 pass over the bot's own triggers: 56 all-heuristic four-seat
games with decision logs on develop `c988e7176`, the five strength
tables (seeds 20000–20411, `--rotate --lockstep --block-grace 0`, no
stalls), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. Of the 1,201 windows kept, the
switch changes 19 `pick_target` answers, each from a creature the
damage does not kill to one it kills or to a player: Niv-Mizzet's 1
damage at Sun Titan, Padeem and Myr Battlesphere, and Sword of Fire and
Ice's 2 at Ghalta and Lyra. Five of them are strength-suite positions,
gated on the heuristic (`trigger-target-*`, area `targeting`); the pin
fails all five. The "you may" answers in the same games were all right.
Develop `2cb92846c`, the curated tables, seeds 1000–1031, two seatings,
lockstep, rotation, 2026-12-16 UTC:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-notriggertargets` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 0 / 96 |
| this change against the pin | 192 | 109 / 83 | 56.8% (49.7–63.6) | +47 (−2 to +97) | 27 / 14 / 55 |

The head-to-head run (on `c988e7176`, before #6674 and #6675) is an
exact mirror: no deal's result moved. It is kept for the decisions it
fixes. The strength suite goes from 513 of 561 on develop `b035be9a7`
to 518 of 566 (targeting 79 of 79), the pin 352.
