# What can be activated later leaves a held answer's mana (#6770, S75)

`Config.LaterActivationsKeepAnswer` (`later_answer.go`, described in
[bot.md](../bot.md)). `judged-53e54737-1781-s0` passes and leaves
`known-misses.txt`: after combat at 5 life the bot keeps its last land for An
Offer You Can't Refuse instead of equipping Swiftfoot Boots. Pinned by
`TestBootsLeaveAnOffersMana` and `TestLaterActivationsKeepACounterspellsMana`.

The issue's activation windows do not share a cause. The bot's own main phase
already charged an activation its mana (`HoldUpChargesRows`). The hold lost on
price:

- `judged-53e54737-1781-s0`: Boots +0.90 against the counterspell's +0.54.
- `judged-6900c381-1341-s3`, still a miss: Counterpoint costs five and the bot
  has four mana. The fifth is Millikin, whose row is not a mana ability, and the
  bot has no line that activates it in response. Keeping four lands open would
  keep mana for a card it does not cast.
- `judged-982a753d-1523-s0`, still a miss: the opposing boards are not lethal,
  so Take the Bait is worth nothing to hold, and Laser Screwdriver, the accepted
  move, is priced at -0.20.

Lockstep, turn budget 60, Wilson 95% intervals, against
`heuristic-without:LaterActivationsKeepAnswer`.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head, curated three tables | 1000–1003 | 24 | 12 / 12, every table 4 / 4 |
| arena, mono-blue-artifacts, izzet-spellslinger, mkc-revenant-recon, esper-control, chairs swapped | 677000–677007 | 16 | 8 / 8 |
| arena, mkc-revenant-recon, group-hug, dimir-ninjas, izzet-spellslinger, chairs swapped | 677000–677007 | 16 | 8 / 8 |
| arena, group-hug, azorius-counters, blc-peace-offering, otc-quick-draw, chairs swapped | 677100–677111 | 24 | 12 / 12 |
| strength suite, switch off then on | | 2637 | 2174, 2175; the window above is the only pick that changes |

The games cannot tell the change from noise: in the 56 arena games the
decision logs, which dropped some records at their cap, show it in three windows. In two of them (seed range 677100, round 10) otc-quick-draw kept
three mana from Cactus Preserve, cast Negate at Mystic Remora in the next
opponent's turn, and spent the rest in the end step before its own. The third
was a Skullclamp equip after combat. Counterspells cast by deck were about the
same either way (azorius-counters and otc-quick-draw's chairs: 60 with the
switch, 62 without).
