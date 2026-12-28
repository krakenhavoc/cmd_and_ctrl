# A loot after the cast, and a phase-out is not removal (#6788, S75)

Two more planeswalker misuses from the same lost games.

**Cast before a loot.** Lord Windgrace's +2 ("Discard a card, then draw a
card") declares `draws: 1, discards: 1`, and the discard was the flat
`DiscardWeight` whatever it hit. On wide table E (seed 9025, turn 7) the
bot's only card was Mossborn Hydra, with the mana to cast it; the +2 (1.40)
beat the cast (1.14) and the discard took the Hydra. With
`Config.CastBeforeLoot` (`cast_before_loot.go`) a row that discards on
resolution is also charged, for each card it is forced to take that the
window offers to cast, that card's `handKeepValue` less `DiscardWeight`.
The discards come out of the cards with no cast first, so a loot with a
dead land beside the Hydra is priced as before. A card drawn before the
discard is not counted as fodder: casting first is still the better order,
since the row is there afterwards.

**A phase-out.** Teferi, Master of Time's −3 ("Target creature you don't
control phases out") declared no purpose, so its pick of an opposing
creature was priced as removed for good. On table E (seed 9014, turn 6)
Teferi on 3 loyalty took the −3 at a 6/6: the "removal" outbid the
planeswalker its last counters cost (`costValue`), Teferi died, and the
creature phased back in on its controller's next untap step (CR 702.26a).
The row now declares `TargetPurpose.PhasesOut` (`phases_out` on the wire,
`effects.PhasesOutTarget`), and with `Config.PricePhaseOut`
(`phase_out.go`) an opposing pick is worth `phaseOutShare` (a quarter) of
its removal price, the turns of one round it is gone for, plus
`CombatGrant` while it is in combat with damage to come, since a permanent
that phases out leaves combat (CR 702.26b). The bot's own pick keeps its
ordinary price. Both switches are off in `BaselineConfig` and in the
arena's `heuristic-walkermisuse`.

**A flicker that returns later (#7877).** The Eternal Wanderer's +1
("Exile up to one target artifact or creature. Return that card to the
battlefield under its owner's control at the beginning of that player's
next end step") declared no purpose, so an opposing pick was priced as
removed for good: on seed 9112 turn 9 the +1 on Elesh Norn, Grand
Cenobite was +45.69, above the Wanderer's own −4 against thirteen
creatures, and Elesh Norn came back that player's end step. The row now
declares `TargetPurpose.FlickersLater` (`flickers_later` on the wire,
`effects.FlickersLaterTarget`), apart from `Flickers`, whose card comes
back at once. With `Config.PriceDelayedFlickers` (`flicker_later.go`) an
opposing token keeps the removal price, since it never comes back
(CR 111.7), and any other opposing pick is priced as a phase-out:
`phaseOutShare` of removal, plus `CombatGrant` while it is in combat. The
bot's own pick keeps its ordinary price. Off in `BaselineConfig`;
`heuristic-without:PriceDelayedFlickers` seats today's heuristic without
it. Other delayed flickers (Flickerwisp, Glimmerpoint Stag, Galepowder
Mage, Voidwalk and the rest listed on #7877) still declare nothing.

**The bot's own pick of a delayed flicker** (#8029, bot238,
`Config.OwnDelayedFlickersPriced`, `flicker_later.go`). Venser, the
Sojourner's +2 now declares `FlickersLater` too. Its pick is always the
bot's own, and that pick kept the flat own-permanent price: on bot80's
seed 9 turn 5 the +2 at Peregrine Drake, Thraben Inspector, a Forest and
the bot's own Clue token were all +1.70. With the switch the bot's own
pick of a delayed flicker is priced as `ownFlickerValue` prices one at once
(#7274, #8029): a token costs what it is worth (CR 111.7), a pick with an
enters trigger gains what the trigger does again when it returns
(CR 400.7), and one with nothing to repeat gains nothing. Roon of the
Hidden Realm's `{2}, {T}` at the bot's own creature is priced the same way.
`heuristic-without:OwnDelayedFlickersPriced` turns it off; `BaselineConfig`
leaves it off.
