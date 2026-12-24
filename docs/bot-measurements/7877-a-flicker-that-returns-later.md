# A flicker that returns later is not removal for good (#7877, S75)

**The cause.** The Eternal Wanderer's +1 ("Exile up to one target artifact or
creature. Return that card to the battlefield under its owner's control at the
beginning of that player's next end step") declared no purpose, so the heuristic
priced an opposing pick as removed for good (`cardTargetValue`). #7877 found it
at +45.69 on Elesh Norn, Grand Cenobite, above the Wanderer's own −4 against
thirteen opposing creatures; Elesh Norn came back at her owner's end step.
#7086's `TargetPurpose.Flickers` doesn't fit: it means the card comes back at
once, and prices an opposing nontoken at nothing.

**The change.** The row declares a new additive `TargetPurpose.FlickersLater`
(`flickers_later` on the wire, `effects.FlickersLaterTarget`), beside no other
change to the pick and apart from `Flickers`, so no reader of `Flickers` sees
anything new. With `Config.PriceDelayedFlickers` (`flicker_later.go`):

- an opposing token keeps the removal price, since it never comes back (CR 111.7);
- any other opposing pick is priced as a phase-out: `phaseOutShare` (a quarter)
  of removal, plus `CombatGrant` while it is in combat;
- the bot's own pick keeps its ordinary price, as before.

`BaselineConfig()` turns it off, and `heuristic-without:PriceDelayedFlickers`
seats today's heuristic without it. `heuristic/flicker_later_test.go`: with the
+1 offered on an opposing Elesh Norn and on an opposing 3/3 Beast token, the bot
takes Elesh Norn with nothing declared or with the switch off, and the token
with it on.

## Measured

All games on develop `bb5e82b69` and the branch on it, lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, cards from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened. The
table is #7877's: `mono-white-weenie, simic-ramp, atraxa-superfriends,
gruul-counters` (the Wanderer is in `atraxa-superfriends`).

| run | games | switch on won | share | Wilson 95% | deal pairs (on both / off both / split) |
|---|---:|---:|---:|---|---|
| head to head, two seats each, both seatings, seeds 7877000–7877023 | 48 | 24 | 50.0% | 36.4–63.6 | 0 / 0 / 24 |

In every deal the same chair won in both seatings, so the switch changed no game
there. The Wanderer was cast in 2 of 24 games in each seating, and a loyalty
ability was taken 5 times in each.

**The window #7877 names.** Seed 9112, all four seats on, then all four off,
decision log `all`. On turn 9 the Wanderer's seat (seat 2):

| config | +1 on Linvala, Keeper of Silence | −4 | chose | game |
|---|---:|---:|---|---|
| switch off | +8.93 | +8.07 | the +1 on Linvala | seat 1 won, turn 13 |
| switch on | +2.26 | +8.07 | the −4 | seat 2 (the Wanderer's) won, turn 17 |

With the switch on, its later +1s went to tokens (a Phyrexian Wurm, Zombies, a
Beast) over nontoken creatures.

`boteval strength --seeds 4` (curated) against the pin: develop and the branch
are identical, 15 / 24 decided (62.5%, 42.7–78.8), Elo +89, pairs 7 / 5. The
suite is 2392 / 2751 on both (pin 821), with 0 new misses.

**Kept** because it removes a clearly wrong price, shown by the unit test and by
seed 9112's turn 9, with no change in the head to head or the suite.

What the games can't show: the Wanderer is one card in one deck and was cast in
few games, so 48 games are far too few to see a win-rate change. Other delayed
flickers (Flickerwisp, Glimmerpoint Stag, Galepowder Mage, Voidwalk and the
rest listed on #7877) still declare nothing.
