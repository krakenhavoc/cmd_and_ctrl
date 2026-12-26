# A held flash creature blocks at the size its X buys (#8455, S75)

`Config.FlashReleaseReadsEntryCounters` (`flash_block_release.go`'s
`heldCastBody`, on; off in `BaselineConfig` and the arena's
`heuristic-without:FlashReleaseReadsEntryCounters`).

#7791's release (`Config.FlashReleaseNeedsABlock`, same file) lets an opponent's attack free a held flash creature only for a block that
kills an attacker or survives it. It read the card in hand, at its printed
size. Wan Shi Tong, Librarian is a 1/1 there. Cast for X=8, it enters as a
9/9 flier, because its enters trigger puts X +1/+1 counters on it. Read as a
1/1, it could kill or survive none of the five attackers at seed 17300000,
turn 12 (bot173's table). The bot held it for an end-step cast it never
reached and died at 15 life with 8 lands open.

Two changes fix it:

- **The counters are declared.** A trigger's counters aren't an "enters
  with" clause (CR 614.1c), so neither `Replacements` nor
  `EntersWithCountersFromCast` projected them. A card now declares
  `Purpose.EntersTriggerXCounters` on its own slot. The registry refuses
  it off the card or on a card with no enters trigger. `CardPurposeOfPtr`
  projects it onto `entry_counters` as `{"kind":"+1/+1","amount_is_x":true}`.
  Wan Shi Tong, Librarian and The Master of Keys declare it. The other
  catalog cards that read `CastX()` for +1/+1 counters are ravenous (already
  declared), distribute their counters (Stumpsquall Hydra) or roll dice
  (Clown Car), so they stay undeclared. Every reader of `entry_counters`
  now sees the body, including the cast price (`resolvedValueFor`) and the
  pinned heuristic.
- **The release reads the move's X.** `heldCastBody` gives a private copy
  of the held card its declared entry counters at the move's `x_value`.
  `flashReleasedByAttack` reads that copy.

`TestHeldWanShiTongBlocksAtItsX` is the seed 17300000 board: it fails with
the switch off and passes with it on. `TestEntryCountersComeOnlyFromReliableCatalogShapes`
pins the wire field.
