# A loyalty ability before a hold: two judged16 positions (#7060, S75)

`Config.FreeBeforeHold` (`free_before_hold.go`, described in
[bot.md](../bot.md)) now has strength-suite positions from the windows #7060
names, re-played on develop `2908e671d` (judged16's develop) with
`boteval arena --rotate --lockstep --block-grace 0` and decision logs:

- `free-before-hold-09be7838-1024-s1`: judged16's `65d743b3-1024` (T1,
  seed 81111, turn 28). esper-control holds Archivist of Oghma (+2.18) for
  the end step and passed with Elspeth, Sun's Champion's +1 (+0.90) unused.
- `free-before-hold-da8ca022-794-s1`: judged16's `3bde76d6-794` (T4, seed
  81412, turn 21). orzhov-aristocrats holds four mana up for Utter End and
  passed with Sorin, Lord of Innistrad's +1 (+0.90) unused.

Both pass with the switch and fall back to the hold's pass without it
(`TestLoyaltyAbilityBeforeTheHoldPositions`).
