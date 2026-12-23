# A plus loyalty ability in the end step (#6681, S75)

From round 8's 48 decision-logged games (see the flash-creature section
of #6680): Teferi, Master of Time, who may activate on any player's turn,
was used in an opponent's end step 0 times in 18 windows. Re-deciding
the 274 logged windows that offered one of his abilities changed 18
decisions, every one an end-step pass turned into the +1
(`Config.LoyaltyInEndStep`, bot.md [A plus loyalty ability in the end
step](../bot.md#a-plus-loyalty-ability-in-the-end-step-6681-s75)). The judged
position `judged-6c81a6ee-1281-s3` now passes.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noloyaltyeot`, table A and wide table E (the two with Teferi) | 1000–1023 | 96 | 46 / 50, 47.9% (38.2–57.8), Elo −14 (−84 to +55) | 0 / 2, 46 split |
| `boteval strength` against the pin, curated, on develop `73bfa7575` plus this change | 1000–1023 | 144 | 81 / 63, 56.2% (48.1–64.1), Elo +44 (−13 to +101) | 20 / 11 |

The games cannot tell it from noise; it takes an activation the bot
otherwise threw away every turn.
