# A draw that untaps its lands, and a fetch for the end step's draw (#7150, S75)

Two of #7150's judged windows, each behind a switch that is on in
`DefaultConfig` and off in `BaselineConfig`.

- `RefundedDrawNow` (`refunded_draw.go`): a draw instant whose untapped lands
  cover its cost is cast in the bot's own main phase and counts its cast
  triggers (Frantic Search with Talrand and Veyran out).
  `judged-f4392d75-2282-s3` stays a known miss: its frozen view declares
  neither `refunds_lands` nor Talrand's `you_cast` row. On a copy that carries
  both, the bot casts Frantic Search with the switch on and passes with it off
  (`TestFranticSearchForTalrandsDrakes7150`).
- `FetchForEndStepDraw` (`fetch_for_draw.go`): in the end step before the bot's
  turn, a fetch is worth the held draw its untapped land pays for.
  `judged-bf0ae8c7-1323-s3` (Flooded Strand for Fact or Fiction) now passes. The
  Strand was priced -1.82, and +1.44 with the switch, on a base before #7907.

Measured on develop `30cde900da` plus the change, lockstep, Wilson 95%
intervals. The head to head is two chairs with both switches on against two with
both off, every deal in both seatings.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:RefundedDrawNow+FetchForEndStepDraw`: izzet-spellslinger, esper-control, mono-blue-artifacts, otc-quick-draw | 7156000-7156015 | 32 | 17 / 32, 53.1% (36.4-69.1), Elo +22 |
| the same: esper-control, izzet-spellslinger, dimir-ninjas, wubrg-dragons | 7156000-7156015 | 32 | 16 / 32, 50.0% (33.6-66.4), Elo 0 |
| both tables | | 64 | 33 / 64, 51.6% (39.6-63.4), Elo +11; pairs 1 / 0 / 31 split |
| `boteval strength --seeds 8` against the pin | 1000-1007 | 48 | 32 / 48, 66.7% (52.5-78.3), Elo +120; pairs 9 / 1 / 14 split |
| the same on develop | 1000-1007 | 48 | 32 / 48; all 48 games the same winner on the same turn |

Strength suite: 2485 of 2752 on develop, 2486 on the branch, the pin 825.
After a rebase onto `c5efa0d517` the suite was run again: 2503 of 2766 on develop,
2504 on the branch; the games were not. Both times `judged-bf0ae8c7-1323-s3` is
the only position that changed.

The games show no difference in strength, and can't: both plays are rare. In 16
logged games of the first table on an earlier build (seeds 7157000-7157015) no
fetch was cracked for a draw. The switches are kept for the two windows, which
the tests cover.
