# A face-down return is netted (#7894, S75)

`Config.RemovalNetsFaceDown` (`face_down_return.go`; off =
`heuristic-without:RemovalNetsFaceDown`). Reality Shift and Unwanted Remake
declare their manifest as `returns.face_down` (#6724), and `returnValue`
(`net_removal.go`) priced every other kind of return but not that one. In
judged60's `judged-9255e5cd-239-s2` (seed 8060105, round 2), develop
`bb5e82b69` cast Reality Shift at a 1/1 Pteramander for +3.42. Each
face-down return is now valued as a vanilla 2/2 of its controller's, on the
removal's scale (× `RemovalConfidence` × `LeaderBoost`).

`TestRealityShiftNetsTheTwoTwoItHandsBack` (`heuristic`) fails with the
switch off: the manifest costs the cast exactly that 2/2's price, and
Reality Shift at a 1/1 is held. On today's develop (`a430b365a`, with
#7743's removal hold), the frozen judged window already passes without the
switch. It joins the suite as a passing `judged` position.

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-without:RemovalNetsFaceDown` on judged60's T1 (dsc-miracle-worker, m3c-creative-energy, lcc-ahoy-mateys, otc-quick-draw) and T3 (m3c-creative-energy, otc-grand-larceny, blc-squirreled-away, dsc-death-toll), both holding m3c-creative-energy's Reality Shift; both seatings, rotated, lockstep, `GOMAXPROCS=1`, seeds 8061100–8061115 and 8061300–8061315 | 64 | 34 / 64 decided, 53.1% (41.1–64.8), Elo +22, deal pairs 2 / 0 / 30 split, 0 draws, 0 stalls |
| `boteval strength --tables precon --seeds 4 --seed 8062000` (`GOMAXPROCS=1`), develop `a430b365a` then this branch | 48 | develop 30 / 48, 62.5% (48.4–74.8), Elo +89, pairs 7 / 1 / 16; this branch 31 / 48, 64.6% (50.4–76.6), Elo +104, pairs 8 / 1 / 15. One game changed: seed 8062001 on the dsc table (unswapped), won by the pin on develop and by today's heuristic here. |
| suite | 2752 | 2401 against develop's 2400 of 2751 (pin 821 on both): only the new `judged-9255e5cd-239-s2`. No other position changes, and no new misses. |

The games can't tell the fix from noise. It is kept because it removes a
clearly wrong price, with no regression in the games or the suite.
