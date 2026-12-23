# Trigger ordering and trigger choices (#3615 round 8, S75)

Round 8 looked at how the heuristic answers its own triggers: the order
of a simultaneous batch (CR 603.3b), "you may" prompts, and the target
of its own trigger. 56 all-heuristic four-seat games with decision logs
on develop `c988e7176`, the five strength tables (seeds 20000–20411,
`--rotate --lockstep --block-grace 0`, no stalls), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
1,201 windows were kept: every `trigger_order` prompt, every
`trigger_prompt`, and every `pick_target` the seat owed.

- **Trigger order (#6676).** Every ordering scored 0.5, so the declared
  order won. Most batches on these tables do not care (Purphoros and
  another pinger, Syr Konrad and Dictate of Erebos), but the bot drew
  before it scried and took City of Brass's damage before Y'shtola's
  life. `Config.OrderTriggers` changes 7 of the logged windows, each the
  right way round.
- **"You may" (no issue).** Consecrated Sphinx, Rhystic Study, Solemn
  Simulacrum, Sun Titan, Avenger of Zendikar, Bloodghast, Undead Butler,
  Reclamation Sage, Loran of the Third Path and World Shaper: every
  answer was yes, and every yes helped.
- **Trigger targets (#6679).** A trigger's pick ignored what its row
  declares.

## The order of the bot's own triggers (#6676)

`Config.OrderTriggers`, described in
[bot.md](../bot.md#the-order-of-its-own-triggers-6676-s75). Three
strength-suite positions from the logged windows, gated on the heuristic
(`trigger-order-*`, area `choice`): Temple of Mystery's scry against
Tatyova's landfall draw, alone, with two token makers, and twice over.
The pin fails all three. Develop `2cb92846c`, the curated tables, seeds
1000–1031, two seatings, lockstep, rotation, 2026-12-16 UTC:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-notriggerorder`, curated | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 0 / 96 |
| head to head, wide tables, seeds 1000–1015 | 64 | 32 / 32 | 50.0% (38.1–61.9) | +0 (−84 to +84) | 0 / 0 / 32 |
| this change against the pin | 192 | 108 / 84 | 56.2% (49.2–63.1) | +44 (−6 to +93) | 27 / 15 / 54 |

Both head-to-head runs are exact mirrors: no deal's result moved, so no
ordering the change makes came up in a way that decided a game (the
head-to-head runs were on `c988e7176`, before #6674 and #6675). It is
kept for the decisions it fixes. The strength suite goes from 444 of 480
on develop to 447 of 483, the pin 305.
