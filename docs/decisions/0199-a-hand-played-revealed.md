# ADR 0199 — A hand played revealed

**Status:** Accepted · 2026-10-16 · S76
**Issue:** [#3953](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3953) (split from [#3531](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3531); Revelation is from [#1997](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1997))
**Numbering:** every remote head was listed (`develop`, `main`, `cost-ledger`, `docs/issue-audit`, `feat/3868-tap-additional-cost`, `feat/3872-text-changing-readers`, `feat/3928-activate-as-though-haste`, `feat/750-conditional-block-restrictions`, `feat/playmats`, `fix/2947-resolution-copy-casts`, `fix/2950-darkness-replacement-continuation`, `fix/3870-movecost-mill`, `fix/caddy-reload-admin-off`, `screenshots/3934-playmat`, `wip/836-one-click-default`, `pr/2326`). The highest in use is **0198**; 0190 is a gap ADR 0197 already left alone, so this is **0199**.
**Builds on:** [ADR 0066](0066-granted-cast-and-play-permissions.md) decision 5 (the top of a library, visible by a rule derived per frame), [ADR 0028](0028-admin-context-menu.md)'s 2026-10-13 amendment (`KnownBy` and `known_by_seats` on a hand card), [ADR 0063](0063-durations-and-control.md) (the CR 611.2 duration model) and the player statics of [ADR 0072](0072-protection.md)'s 2026-09-22 amendment.

---

## Context

Three cards make a player play with their hand revealed:

- Telepathy: "Your opponents play with their hands revealed."
- Revelation (a world enchantment): "Players play with their hands revealed."
- Stromgald Spy: "Whenever this creature attacks and isn't blocked, you may have defending player play with their hand revealed for as long as this creature remains on the battlefield. If you do, this creature assigns no combat damage this turn."

The engine had one kind of hand reveal: a one-time CR 701.20a reveal, which stamps each revealed card's `KnownBy` with every seat. That is the wrong shape for these cards. Their effect covers whatever is in the hand at any moment while it lasts, including a card drawn later (CR 611.3a for the two statics; the Spy's "for as long as" is CR 611.2b), and it ends: once Telepathy leaves or the Spy leaves, the hand is hidden again. CR 400.2 keeps the hand a hidden zone throughout ("even if all the cards in one such zone happen to be revealed"), so nothing about the zone itself changes, only who may see its cards. CR 701.20c's example uses Telepathy: a card already revealed this way may still be revealed again to pay a cost.

## Decision

### 1. A revealed hand is a per-player state, derived where it is read

`Game.HandRevealedLocked(player)` (`game/hand_revealed.go`) answers "does this player play with their hand revealed right now, and why", as a list of source names. Nothing is written into `Card.KnownBy`. A stamp per card would have to be added as each card enters the hand, removed as it leaves, and removed from every card when the effect ends, which is the argument ADR 0066 decision 5 made for the top of a library. Deriving it means a card drawn while the effect lasts is shown, and the hand is hidden again the moment the effect ends, with nothing to invalidate.

Revealed means revealed to every player (CR 701.20a), so the state has no per-viewer half. Telepathy reveals each opponent's hand to all players, including the other opponents, not just to its controller.

### 2. Two sources, as every player-level state has

- **Derived**: a permanent's static, declared as `Spec.HandsRevealed` (`CardDef.HandsRevealed`, read through `CatalogHandsRevealed`): `HandRevealOpponents` for Telepathy, `HandRevealEachPlayer` for Revelation. It is read off the permanent's ability key, so a Telepathy that has lost its abilities reveals nothing. Every other player is an opponent; the engine has no teams.
- **Granted**: `PlayerStatic.HandRevealed`, stored on the player whose hand is revealed, with a CR 611.2 `Duration` (`Game.GrantHandRevealedForEffect`). Stromgald Spy grants it with `DurationWhileSourceRemains`, so a Spy that left before its trigger resolved never starts the duration (CR 611.2b) and reveals nothing. The reader tests the duration live, as `playerAbilityTokensLocked` does, so the hand is hidden again the instant the Spy leaves, between sweeps.

### 3. The view makes every card in the hand known to every seat

`stampHandRevealed` (`protocol/view.go`) runs beside `stampLibraryTop`, before the per-viewer redaction: every card in a revealed hand gets every seat in its `knowers` set. The existing opponent-hand projection (`keepKnownInHandZone`) then keeps those cards face up for each other seat, a spectator sees them because every seat knows them, and the public log names them while the effect lasts. The owner's own cards carry `known_by_seats` as they would after any reveal. Each viewer's cast stamps on those cards are stripped as before (#1166), so nothing about the owner's own options leaks.

`PlayerView.hand_revealed` names the sources ("Telepathy", "Stromgald Spy"). It is public, and the client shows it as a HAND OPEN badge on the seat with the sources in its tooltip, so the table knows why that hand is face up. The owner's per-card known-by counts are hidden while it is set, since the badge already says every card is known.

A borrowed ability's lender in a revealed hand is named to every seat (`LenderKnowersLocked`, [ADR 0155](0155-having-another-objects-activated-abilities.md) decision 10).

### 4. Snapshot

`PlayerStatic.HandRevealed` is one new `omitempty` bool on an existing snapshot struct, an additive change within the current version (#522). A binary from before it reads the grant back as an entry that says nothing, so after a rollback the hand is hidden early: a missing reveal, never an extra one. The derived half is not stored.

## Consequences

- Telepathy, Revelation and Stromgald Spy ship with no simplifications.
- Any later "play with your hand revealed" card is one `Spec.HandsRevealed` value or one `GrantHandRevealedForEffect` call.
- The bot sees a revealed hand the way it sees any revealed card: through its seat's frame.

## Out of scope

- "Look at target player's hand" is a one-time private look and keeps its existing path.
- Field of Dreams' "Players play with the top card of their libraries revealed" is about libraries; it stays on #1997.

## Amendment 2026-11-30 — "Play with your hand revealed" (S82, #5458)

Enduring Renewal's "Play with your hand revealed" is the controller's own hand, which neither scope above says. A third
scope, `game.HandRevealYou`, is appended to `HandRevealScope` (the existing values keep their numbers) and read where the
other two are (`HandRevealedLocked`): the hand of the permanent's controller, nobody else's, derived per frame. See ADR
0013's 2026-11-30 amendment for the rest of the card.

## Amendment 2026-11-30 — One card revealed in a hand and unplayable (S82, #5458)

Firestorm Phoenix: "If this creature would die, return it to its owner's hand instead. Until that player's next turn,
that player plays with that card revealed in their hand and can't play it." Neither the whole-hand reveal above nor ADR
0066's "can't play cards from your hand" says this: it is ONE card, and the two halves end together.

- **One record, two readers.** A rules-gate `ScopedEffect` of a new kind, `handCardLocked` (`game/hand_card_lock.go`,
  `Game.LockHandCardForEffect`), scope `ScopeGame`, naming the hand's owner in `Player` and the card in `Objects[0]` as
  the object it is in that hand (instance ID and `ObjectEpoch`). `CastGateLocked` refuses a cast of it from the hand and
  `LandPlayGateLocked` a land play of it (CR 305.1, CR 116.2a), so the cast path, the bot enumerator and the view's
  `cant_cast` see it; the view (`protocol.stampHandCardsRevealed`) marks it known to every seat (CR 701.20a) while the
  record is live, as decision 3 does for a whole hand, so the owner's copy carries `known_by_seats` and nothing new
  reaches the wire. The client already renders an opponent's known hand card face up.
- **Duration and identity.** The duration is CR 611.2a's stated one, `UntilYourNextTurn` for the hand's owner, asked on
  every read. The record names the object: once the card leaves the hand it is a new object (CR 400.7), so the record
  says nothing even if the card comes back, and nothing has to be swept when it moves.
- **Declared on the move, written after it.** The card has no hand epoch until it is in the hand, and a later replacement
  may still send it elsewhere. So the Phoenix's replacement declares the lock on the move event
  (`LockHandCardAfterReplacedMoveForEffect`), as ADR 0188 declares Ugin's Nexus' extra turn, and the move's tail
  (`runMoveTailLocked`) writes it only if the card landed in a hand (CR 614.6: otherwise the instruction is impossible
  and ignored). The declared list is carried by a paused keyed move (`handLocksAfterMove`) and cloned with the undo
  snapshot.
- **Snapshot.** Additive within v9: the new mod kind (an older binary refuses a restore point naming it) and the keyed
  move's `handLocksAfterMove`.
