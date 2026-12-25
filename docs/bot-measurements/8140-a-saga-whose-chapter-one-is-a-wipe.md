# A Saga whose chapter I is a wipe (#8140, data88)

data88 (#3615) played 24 all-heuristic four-seat precon games on develop
`49b0a01a8` (roll-up 85), seeds 8888000 + 100·t + g. **In seed 8888103,
round 10, the bot cast The Night of the Doctor ("I — Destroy all
creatures") heads-up against a seat at 3 life with two 2/2s, over its own
Patron of the Vein (21/21) and two Vampire Demons.** It then sacrificed
all ten creatures to Viscera Seer, made no attack, and won only on
round 12, after it had dropped from 25 to 14.

**The cause.** A Saga's chapter I triggers as it enters (CR 714.3a,
714.2b), and the row declares its sweep on the wire. But the cast price
read only the card's own purpose, so the Saga was a +3.00 enchantment
body. `own_sweep_drains.go`'s `heldSweeps` already read the chapter for
the drain side.

**The change.** `Config.PriceSagaChapterSweep` (`saga_chapter_sweep.go`,
one call in `moves.go`'s `valueOfCast` after `castPurpose`; off is
`heuristic-without:PriceSagaChapterSweep`) adds a noncreature Saga's
chapter I sweep to the cast's purpose when the card declares no sweep of
its own. The Saga is then priced as a sorcery wipe: `sweepValue`, the
wipe reserve and the drains.

| measurement | result |
|---|---|
| unit test (`saga_chapter_sweep_internal_test.go`) on the new position `judged-53862e72-1459-s0` | on: Cast Clavileño, First of the Blessed. Off: Cast The Night of the Doctor |
| head to head, on vs off, `lcc-blood-rites, lcc-blood-rites, otc-most-wanted, mkc-deadly-disguise` (the only precon with the Saga, on both sides), seeds 8140000–015, both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 16 / 32, 50.0% (Wilson 33.6–66.4). Every pair split, and 15 of 16 deals played out the same in both seatings (same winning deck and turn). Noise: one card in one deck |
| `boteval strength --seeds 4` (curated tables, flattened `work/s82-cards` dump) against the pin | identical to develop (roll-up 85, `49b0a01a8`) game for game: 14 / 24 (58.3%, 38.8–75.5%), Elo +58, pairs 6 (current 4, pin 2) / 6 split, 0 stalls |
| strength suite (on roll-up 85; rerun green on roll-up 86) | 2828 → 2829 positions: the new position passes, 0 new misses |

Kept because it removes a clearly wrong decision with no regression in
games or the suite. Chapter I's other purposes (draws, tokens) are not
read on the cast.
