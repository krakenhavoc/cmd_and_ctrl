# Frozen views refreshed: Alexios's control pass (#6696, S75)

Alexios, Deimos of Kosmos declares `control_passes_each_upkeep` (#6924), but
the judged windows that hold it were frozen before that, so those positions
still read a creature that stays with the bot. As with #6655's Grumgully
refresh, the views now carry what a live view sends (additive, no other
field touched): the purpose on each Alexios on the battlefield or in a hand,
in 7 positions. A graveyard Alexios is left alone, since a live view sends a
graveyard card's purpose only when it can be cast from there, and so is
`judged-2761663f-3565-s2`'s `final_board`, which is a summary with no
`purpose` field.

This is `feat/bot-r11-removal6-2`'s Alexios half, which was returned from
#6980 and never re-queued; its `bites` half is left out, because
`judged-a8d07aa9-807-s2` passes on develop without it (#7069) and the
refresh made `judged-199558c5-1241-s3` a new miss.

- `judged-1e740b5f-1625-s0` (#6696: Beast Within at the bot's own Alexios as
  its control-change trigger waits, at 4 life) passes and leaves
  `known-misses.txt`.
- `judged-1e740b5f-1581-s0` (#6722) now passes with
  `Config.DevelopAfterKill` off too, so it leaves `TestKillTurnOrder`, as
  the kills5 lane agreed on #6980. `TestSwingBeforeTheDryad` still pins
  that switch.

Test data only, so no game plays differently. Strength suite on develop
`2fa3864fc` (roll-up 22): 1017 of 1143 against develop's 1016, the pin 477
on both, no new miss.
