# A trigger's and a row's destroy sees what its pick's controller keeps (#8669, S75)

`Config.DestroyRowsSeeKeptPicks` (`destroy_rows_kept.go`), on in
`DefaultConfig` and off in `BaselineConfig`. A cast's destroy pick is priced
at `keptPickPrice` (`destroy_kept_picks.go`): the cheapest free save of the
creature (#8222, Yahenni with fodder), `IndestructibleShare` of it when it
comes back by undying or persist (#8665), or when a shield counter or a
regeneration shield takes the destroy (#8667). A destroy that comes from a
trigger or an activated row read only indestructible
(`destroy_targets.go`, #6699).

With the switch, a pick that a destroy-only label (`destroyOnlyLabel`)
makes at an opposing creature loses the part of its price `keptPickPrice`
says its controller keeps. That covers Ravenous Chupacabra's trigger,
Noxious Gearhulk's and a "{T}: Destroy target creature." row. It applies in
the trigger's `pick_target` price (`choices.go`) and in the activation's
target price (`moves.go`). An exile keeps the whole price. Off:
`heuristic-without:DestroyRowsSeeKeptPicks`.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| `boteval strength --tables wide --seeds 24 --current heuristic --baseline heuristic-without:DestroyRowsSeeKeptPicks`, develop `03835e4451` plus the change | 96 | 48 | 50.0% (40.2–59.8%), Elo +0 | 0 / 48 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop `03835e4451` | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 | 2760 / 2956 |
| the same, branch (every game the same winner on the same turn) | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 | 2760 / 2956 |

The card dump is `work/s82-cards` with its `reversible_card` printings
flattened to their first face. The wide tables hold the
`golgari-reanimator` deck's Noxious Gearhulk and the `mardu-vampires`
deck's Bloodghast. In the head to head every deal split, so the deck decided
each game and the switch changed no result: no game put a destroy trigger
or row in front of a creature its controller keeps. Against the pin every
game had the same winner on the same turn as on develop, and the suite
score is the same, with no new miss. The change is kept because it removes
a clearly wrong decision, a destroy trigger spent on a creature that stays,
and changes nothing else measured.

Tests (`aiseat/heuristic`, `destroy_rows_kept_test.go`): Chupacabra's
trigger passes an undying 4/4, a Yahenni with a Vampire to sacrifice and a
4/4 with a shield counter for a 3/3 Ogre at another seat. Off, it takes the
bigger creature each time. It still takes a Yahenni with nothing to
sacrifice and an undying creature that already has its counter. An exile
trigger still takes the undying creature. A "{T}: Destroy target creature."
row goes at the Ogre over the shielded 4/4, and with the switch off it
doesn't.
