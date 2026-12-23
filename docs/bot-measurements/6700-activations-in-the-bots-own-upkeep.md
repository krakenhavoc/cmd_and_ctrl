# Activations in the bot's own upkeep (#6700, S75)

`Config.ActivationsWaitForMain` extends the owner's `WaitForMain` gate (see
[bot.md](../bot.md)) to an instant-speed activated ability with a mana cost.
Found by #3615's round-9 judged windows: Treasure Vault for X=3
(`judged-2915d823-1525-s3`) and Academy Ruins on an Ornithopter
(`judged-858fa79b-587-s2`), both in the bot's own upkeep. Both pass, and so
do four #6714 windows where Folio of Fancies drew for the whole table in the
bot's upkeep (`judged-51c50c95-1335-s1`, `judged-51c50c95-1630-s1`,
`judged-51f47ea7-2429-s1`, `judged-ffca1b8d-1726-s2`; the judges' reason was
the main phase's mana). On develop `92e2f6c21` the suite goes from 665 to
671 of 829 (with the stale #6699 known-miss line for
`judged-640ed4c9-1720-s0`, which develop already passes, deleted); the pin
stays at 414.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-upkeepactivations`, curated | 1000–1023 | 144 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66) | 3 / 1, 68 split |

By table +0 (A), +29 (B), +0 (C). The build also carried #6717's and
#6696's changes, on for both sides. The games cannot tell it from noise; it
is kept for the six windows it fixes, with no regression.
