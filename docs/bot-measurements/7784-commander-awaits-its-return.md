# #7784: a commander owed a return to the battlefield is not sent home

**Switch:** `Config.CommanderAwaitsReturn` (`commander_return_owed.go`). It is
on in `DefaultConfig` and off in `BaselineConfig`. Turn it off with
`heuristic-without:CommanderAwaitsReturn`.

**What changed.** CR 903.9a's "put it into the command zone?" was answered yes
whenever the commander could not be cast where it was (ADR 0115 owner decision
2). Now it is answered no when the card is already owed a return to the
battlefield. That is either a delayed trigger whose label is a return and whose
`cards` names it (Disorder in the Court, Otherworldly Journey, Flickerwisp), or
a waiting trigger from the commander itself labelled "… — return it" or
"… — return <its name>" (Supernatural Stamina, undying). An opponent's return
that puts the card "under your control" does not count. Sent home, the card is a
new object (CR 400.7), the return finds nothing, and the commander's next cast
from the command zone costs {2} more (CR 903.8).

**Where it was found.** bot54 played 36 all-heuristic four-seat games on the
MKC precon table (`mkc-deep-clue-sea, mkc-blame-game, mkc-revenant-recon,
mkc-deadly-disguise`) on develop `4e230ca0a` (roll-up 62), seeds 544000–544011,
544100–544111 and 544200–544211, lockstep and rotated. Disorder in the Court
exiled a commander in 2 of them, and all 3 commanders it took were sent home.
In seed 544007 one Disorder in the Court for X=5 took Mirko and Nelly Borca. In
seed 544104 it took Mirko.

## Games

The games are a head to head against the same binary with the switch off, both
seatings of every deal, lockstep and rotated. Decks come from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened.

| table | seeds | games | current wins | share (95% CI) | Elo | pairs (cur / base / split) |
|---|---|---:|---:|---|---:|---|
| `mkc-deep-clue-sea, mkc-blame-game, mkc-revenant-recon, mkc-deadly-disguise` | 544000–544031 | 64 | 34 | 53.1% (41.1–64.8) | +22 | 2 / 0 / 30 |

In 23 of the 32 deals, both seatings were the same game. The window comes up
only where Disorder in the Court is dealt, so 64 games can't show a strength
change. What the change removes is a decision that is wrong every time.

**Against the pin.** `boteval strength --seeds 8` on the curated tables, develop
and the branch: 32 / 48, 66.7% (52.5–78.3%), Elo +120, pairs 12 / 4 / 8 on both.
All 48 games had the same winner on the same turn, because no curated deck holds
one of these cards. The suite is 2354 / 2751 on both (pin 821), with no new miss.

**Tests.** `commander_return_owed_test.go` covers the view:
- the Disorder in the Court return keeps the commander in exile, and with the
  switch off it is sent home;
- a goad ending, an opponent's "under your control" return and a return of other
  cards change nothing;
- Supernatural Stamina's and undying's waiting returns keep the commander in the
  graveyard;
- a commander's dies trigger that returns another card changes nothing.

`aiseat/commander_return_owed_bot_test.go` runs the real engine and catalog
cards. A commander exiled by Otherworldly Journey is back at the end step, and
one destroyed under Supernatural Stamina comes back at once. With the switch
off, both are lost.
