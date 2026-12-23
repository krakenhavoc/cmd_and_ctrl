# A cast and the bot's own stack items (#6696, S75)

`Config.CastWaitsForOwnStack` is described in
[bot.md](../bot.md) beside #6692's sink wait. Found by #3615's round-9 judged
priority windows: Dig Through Time cast before the bot's own Mana Drain
trigger added six mana (`judged-9685ef5d-1759-s3`), and Beast Within at Vile
Entomber before its own Hydroid Krasis draw trigger
(`judged-033c5c40-2011-s0`). Both pass; on develop `92e2f6c21` the suite
goes from 665 to 667 of 829 (with the stale #6699 known-miss line for
`judged-640ed4c9-1720-s0`, which develop already passes, deleted), the pin
stays at 414. A first draft held every cast over any own item
and lost `counted-sweep-5b90cd0c-1019-s1`: Havoc Eater's own counters
trigger would have made the held Showstopping Surprise kill the bot's
commander. The kept rule holds only for an own ability that adds mana or
draws.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-castonownstack`, curated | 1000–1023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61) | 1 / 0, 71 split |

The build also carried #6717's and #6700's changes, on for both sides. The
games cannot tell it from noise; it is kept for the two windows it fixes,
with no regression.
