# A drain counted by the tribe (#8385, S75)

`Config.PriceSubtypeDrains` (`subtype_drain.go`, in `config_life.go`; off in
`BaselineConfig` and as `heuristic-without:PriceSubtypeDrains`).

**What was wrong.** Malakir Bloodwitch ("each opponent loses life equal to the
number of Vampires you control. You gain life equal to the life lost this way")
declared nothing, so its cast was a flat +8.07 beside no other Vampire or five
(bot147's seeds 1470003 T5 and 1470005 T13). The kill search never saw the
drain either.

**What it does now.** `game.Purpose.SubtypeDrain` (additive, `subtype_drain` on
the wire; refused off the card and beside `DevotionDrain` or
`LoseLifeEachOpponentX`) names the subtype a permanent's enters drain counts.
Malakir Bloodwitch declares `"Vampire"`. With the switch on, the drain is read
where Gray Merchant's devotion drain is ([#6724](6724-a-drain-by-devotion.md)):
`xDrainCastValue` prices each opponent's loss, each kill and the life it gains,
and the kill search counts the loss. The count is the bot's permanents of the
subtype, the Bloodwitch itself among them, since the trigger resolves with it on
the battlefield. In the turn plan the Bloodwitch goes after the window's other
members of the subtype, as Champion of Dusk's counted draw does
(`plan_counted_draw.go`). `PurposeView.Priced` leaves the field out, so the
cast keeps the body price it had and the drain is added beside it.

**Left on #8385.** Sanctum Seeker's per-attack drain, Deeproot Waters' per-cast
token, Champion of Dusk's X life and the strength-suite position.
