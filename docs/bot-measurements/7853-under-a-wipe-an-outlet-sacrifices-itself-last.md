# Under a wipe, an outlet sacrifices itself last (#7853, S75)

`Config.OutletSacrificesLast` (`outlet_last.go`; off =
`heuristic-without:OutletSacrificesLast`). In a dying-anyway window (ADR 0126
§7), every creature the stack is about to destroy is a free sacrifice, and an
outlet whose cost is "Sacrifice a creature" can pick itself. That pick ends the
window. With equal prices the enumerator's order broke the tie, and the outlet
came first. Under its own The Night of the Doctor, Viscera Seer scried off
itself while Skeleton Pirate and Cordial Vampire died for nothing
(`judged-86748a3c-1810-s3`, judged59, seed 7990305). Under its own Fumigate it
went before a Vampire Demon (`judged-de7c7c3f-2062-s1`, seed 7990303). With the
switch on, the outlet's pick of itself is priced 0.01 under the cheapest other
doomed sacrifice the same row offers, so it goes last.

`TestVisceraSeerSacrificesItselfLast` (`internal/aiseat/suite`) passes both
windows, and fails both with the switch off.

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-without:OutletSacrificesLast` on judged59's T3 (m3c-tricky-terrain, mkc-deadly-disguise, lcc-blood-rites, blc-peace-offering: the Viscera Seer deck), both seatings, rotated, lockstep, `GOMAXPROCS=1`, seeds 7991300–7991315 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0, deal pairs 0 / 0 / 16 split, 0 stalls. No game differed between the two seatings: the window didn't come up. |
| `boteval strength --tables precon --seeds 4 --seed 7992000 --parallel 2` (`GOMAXPROCS=2`), develop `f3af525c1` then this branch | 48 | 34 / 48 on both, 70.8% (56.8–81.8), Elo +154, pairs 11 / 1 / 12; all 48 games had the same winner on the same turn |
| suite | 2756 | 2367 against develop's 2365 of 2754 (pin 821 on both): the two new positions, which the pin misses. No other position changes. |

The games can't measure this: the window is rare, and the scries are small.
It is kept because it removes a clearly wrong decision, with no regression in
the games or the suite.
