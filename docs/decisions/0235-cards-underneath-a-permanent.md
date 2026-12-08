# ADR 0235 — Cards underneath a permanent

**Status:** Accepted · 2026-12-08 · S82 — Card coverage: sets outside Standard, newest first (#6479, GAP10 seam S10-12).
**Numbering:** checked on 2026-12-08 after fetching every remote branch (2,050 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0234, so this is **0235**.
**Builds on:** [ADR 0145](0145-meld.md) (whole cards carried on a permanent: `MeldedFrom`), [ADR 0198](0198-outside-the-game-is-the-card-database-without-a-sideboard.md) (the container outside the game, and the card index's window for a card entering from it), ADR 0041 P3 (the closure ratchet) and #522 (snapshots additive within a version).

## Context

Two cards put cards *underneath* a permanent, a relation no rule defines:

- **Mountain Mover** (ph20): "Whenever Mountain Mover enters or attacks, put a Mountain card from outside the game underneath it. When Mountain Mover leaves the battlefield, put all cards underneath it onto the battlefield."
- **Weaponized Scrap** (cmb2): "Upgrade (This creature enters covering another artifact you control. If it can't, exile it. Ignore the artifact it's covering. Anywhere this card goes, cards underneath it also go. It has haste.)"

The cards underneath are in none of the zones CR 400.1 lists. Modelled as linked exile, they would be cards in exile (counted, searched, returned by "return all exiled cards"), which neither card says; and the client would have nowhere to show them.

## Decisions

1. **A pile on the card.** `game.Card.Underneath` holds whole cards, bottom first, as `MeldedFrom` holds a melded permanent's. The cards are in no zone: the card index does not reach them, so no search, count, target or "cards in exile" reader sees them. That is Weaponized Scrap's "ignore the artifact it's covering".
2. **It goes where the card goes.** `MoveCard` leaves the field alone, so the pile rides every zone change of the card it is under (Scrap's "Anywhere this card goes, cards underneath it also go"). Mountain Mover's leave trigger takes the pile from wherever the card now is. Only an effect that says so takes cards off.
3. **The doors** (`game/underneath.go`): `PutUnderneathFromOutsideForEffect` (from the player's container outside the game, ADR 0198's pool); `CoverWithForEffect` (a permanent leaves the battlefield for the pile with no zone change a rule sees, so no leaves-the-battlefield trigger; its battlefield state goes as a departing permanent's does; a token is not a card and ceases to exist, CR 111.8); `TakeUnderneathForEffect`; and `PutUnderneathOntoBattlefieldForEffect`, which puts each card onto the battlefield under the player who puts it (CR 110.2a) through the ordinary entry batch, one card at a time, each staged in its owner's container outside the game for the span of its entry through the card index's `outsideEntering` window (the entry batch now accepts `ZoneOutside` for that window only). A card that is not a permanent card stays outside the game (CR 110.4).
4. **Upgrade's choice is an entry replacement.** "Enters covering another artifact you control" is an as-enters choice (`effects.AsEntersChoosePermanents`, ADR 0170), so nothing can respond between the choice and the entry. With no other artifact the replacement's decline branch moves the entering card to exile ("If it can't, exile it").
5. **Snapshot and wire.** `cardSnapshot.underneath` (additive within the version, re-recorded shape). `CardView.underneath` lists the pile as `CardFaceView`s, public, cleared on the non-knower redaction; the hover panel shows "underneath: A, B" (docs/protocol.md). No `Game` field and no func is added: the closure census does not move.

## Consequences

The two cards ship Full. A paused entry of a card from the pile (a CR 614 question) resumes like a land played from outside the game; like that land, a restore taken while it waits does not carry the index window, which `Game.outsideEntering`'s doc already records. A card underneath a token copy that ceases to exist goes with it.
