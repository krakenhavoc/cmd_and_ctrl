# ADR 0045 — A restriction vocabulary for declarations and activations

**Status:** Accepted · 2026-09-14 · Sprint S24 · Relates to [#76](https://github.com/krakenhavoc/cmd_and_ctrl/issues/76), [#544](https://github.com/krakenhavoc/cmd_and_ctrl/issues/544), [#546](https://github.com/krakenhavoc/cmd_and_ctrl/pull/546), [ADR 0036](0036-attachments.md), [ADR 0038](0038-protection-style-keywords.md)
**Addendum (Accepted, 2026-09-17):** [game-aware block legality](#addendum-2026-09-17-game-aware-block-legality--landwalk-conditional-restrictions-and-block-counts-705-750) for [#705](https://github.com/krakenhavoc/cmd_and_ctrl/issues/705) and [#750](https://github.com/krakenhavoc/cmd_and_ctrl/issues/750). §1–§6 below stand, except where the addendum's header says it supersedes them.

## Context

Every continuous effect the catalog could express before this change
either changed a characteristic (P/T, types, colours, name) or granted
a keyword. There was no way to say **"can't"**.

That is one sentence, and it was the entire reason five catalogued and
uncatalogued cards were wrong:

- **Whispersilk Cloak** shipped granting shroud and not "can't be
  blocked", with the caveat naming the cause: *"Evasion that is not a
  keyword ability lives in the declare-blockers legality check, and the
  engine has no restriction vocabulary there."*
- **Carrion Feeder** shipped with its printed drawback unenforced —
  *"'This creature can't block' isn't enforced — the Feeder can
  block."* A card strictly **stronger** than printed, which inverts
  this repo's standing convention.
- **Pacifism, Arrest and Faith's Fetters** were not in the catalog at
  all. The S24 status comment on #76 listed the gap as *"the cleanest
  next sub-PR in this seam"*.

`CanBlock` read the CR 702 evasion keywords and nothing else;
`DeclareAttacker` checked tapped, summoning sickness and defender and
nothing else; `ActivateCatalogAbility` had no concept of a permanent
whose abilities are switched off.

## Decisions

### 1. A restriction is a field, not a keyword string

`Characteristic.Restrictions` is a `game.Restriction` bitmask, written
by ordinary `StaticAbility.Apply` funcs and OR-accumulated.

The alternative — appending `"can't attack"` to
`Characteristic.Abilities`, which would have needed no new field and no
new wire key — is wrong three times over:

1. **It is not an ability the creature has.** Pacifism's restriction
   belongs to the *Aura*. CR 613 gives restrictions no layer at all for
   exactly this reason: they are not characteristics.
2. **It would render as a keyword badge**, which is the one failure
   mode [ADR 0038](0038-protection-style-keywords.md) exists to
   prevent, in reverse — a badge for something that is not a keyword.
3. **"Enchanted creature loses all abilities" would switch Pacifism
   off.** Darksteel Mutation and Song of the Dryads are the next cards
   in this seam (#76's open list) and they clear
   `Characteristic.Abilities` in layer 6. A creature that is both
   Mutated and Pacified can still not attack, and a string in the
   abilities list would have silently got that backwards.
   `TestLosingAllAbilitiesDoesNotClearRestrictions` pins it ahead of
   the card landing.

Because the field is only ever OR'd into and nothing clears it, the
layer a restriction is written in is unobservable and so is its
timestamp. The primitives use layer 6 because that is where the text
sits on the card; nothing depends on that choice.

### 2. Five bits, and the taxonomy is the point

| Text | Bit | Restricts |
|---|---|---|
| "~ can't attack" | `CantAttack` | the creature |
| "~ can't block" | `CantBlock` | the creature |
| "~ can't be blocked" | `CantBeBlocked` | the **defender's** options |
| "activated abilities can't be activated" | `CantActivate` | non-mana activations |
| "…unless they're mana abilities" | `CantActivateMana` | mana activations |

The shapes are not interchangeable, and the difference is *who* is
restricted rather than what the text says. `CantBeBlocked` is carried
on the attacker because that is the permanent the effect is attached
to, and read inside `CanBlock` because that is the one predicate that
sees both cards.

The activation pair is two bits rather than one because **Faith's
Fetters prints the difference** — Arrest stops mana abilities, Fetters
explicitly does not. Two bits also map one-to-one onto the engine's two
activation entry points, so neither gate needs to know the other's card
text.

### 3. One predicate per declaration, shared with the enumerator

This is the decision that matters most, and it is a direct consequence
of [#544](https://github.com/krakenhavoc/cmd_and_ctrl/issues/544).

`internal/legal` must never enumerate a move the engine refuses. When
it does, and the seat is a bot, the result is not a bad move: a seat
that owes a decision is enumerated that decision's answers and nothing
else, so a deterministic policy re-picks the same rejected move
forever and the table stops. That happened on a live game against a
human on 2026-09-14.

So the restriction is not checked in two places that agree by
inspection. There is **one function per declaration**, and both sides
call it:

- `game.AttackerEligible(card, seat)` — the whole attacker-side list
  (creature, controlled by seat, untapped, not already declared, no
  defender, not summoning sick, no "can't attack"). The engine's bulk
  `DeclareAttackers` runs it; `legal.combatMoves` runs it. It is
  modelled on `BlockerEligible`, which #328 introduced for the same
  reason.
- `game.CanBlock(attacker, blocker)` — evasion keywords plus both
  block-side restriction bits. `DeclareBlocker` runs it,
  `legal.combatMoves` runs it, and `seatOwesBlockDecisionLocked` (the
  #328 auto-pass guard) runs it.
- `game.CanActivateAbilities` / `game.CanActivateManaAbilities` — the
  activation pair, run by the three engine activation paths and by
  both enumerator sites.

`internal/legal/restrictions_test.go` asserts the invariant with
`dispatchAll` — every enumerated move is accepted by the dispatcher —
*and* asserts that the engine really does refuse the withheld move, so
a future enumerator cannot satisfy the test by going silent on both
sides.

### 4. The auto-tapper is a planner and has to agree too

`gatherTapSources` skips a permanent whose mana abilities can't be
activated. It plans a payment that `ActivateManaAbility` then executes,
so a source the executor will refuse must never be planned — the
failure mode is a half-paid cost with earlier permanents already
tapped. Same argument #352 made for condition-gated abilities.

### 5. Restrictions are checked at declaration, and only there

CR 508.1c / 509.1b/c: a declaration that violates a restriction is
illegal when it is made. Nothing is undone afterwards. CR 506.4 lists
what removes a permanent from combat — leaving the battlefield,
changing control, ceasing to be a creature — and "acquired a
restriction" is not on it, so a creature pacified mid-combat keeps
attacking and deals its damage. Pinned by
`TestRestrictionIsCheckedOnlyAtDeclaration`.

### 6. The client reads the restriction set; it does not derive it

`CardView.restrictions` is a `[]string` of stable snake_case tokens,
separate from `abilities` because the two render differently: a keyword
gets a badge, a restriction disables a control and supplies the reason.
`attackAll.ts` uses it so the "attack with all N" count is honest, and
the ability menu uses it so an Arrested permanent's rows grey with a
reason instead of opening a rejection toast.

Nothing in the client re-derives who can attack. #429 spent a PR
deleting client-side rules duplication and this does not start a new
one.

## What this deliberately does not express

Stated here because the shapes are named on the roadmap and the next
person needs to know they were considered, not overlooked.

- **"Can't attack unless its controller pays {2}"** — Propaganda,
  Ghostly Prison, Norn's Annex. This is a *cost* to attack, not a
  prohibition, and a bit cannot carry a cost. It wants an attack-cost
  pipeline shaped like the cast-cost one and keyed on the **defending
  player** rather than on the attacker. Nothing here blocks it; it is
  simply a different mechanism.
- **Count restrictions** — **Silent Arbiter** ("no more than one
  creature can attack each combat and no more than one creature can
  block each combat") and **Crawlspace** ("no more than two creatures
  can attack you each combat"), both named on the roadmap as blocked
  on this seam. They are **reachable now and this design does not
  preclude them**, but they are not bits: a count is a property of the
  whole declaration, not of one permanent. The seam is already there —
  `DeclareBlockers` receives an entire block declaration in one call
  and refuses an illegal COUNT before storing any of it
  (`blockerBoundsLocked`, the addendum's Decisions 12-13), and
  `DeclareAttackers` receives the entire attacking set in one call. A
  count limit belongs beside `blockerBoundsLocked` as a set-shaped
  predicate — one more entry in `checkBlockDeclarationLocked` — with
  the per-permanent bits in this ADR left alone. The enumerator
  agreement is harder for those than for these, because a per-move
  enumerator has to reason about a set — which is the open question to answer before writing
  them, not after.
- **Goad** ("can't attack you or a planeswalker you control") and
  **landwalk** ("can't be blocked as long as defending player controls
  an Island") are *conditional on the other side of the pairing*.
  Neither is a property of one permanent. Goad's home is
  `canAttackTargetLocked`, which already takes (attacker's controller,
  target) and is already shared with `AttackTargetsForEffect`;
  landwalk's is `CanBlock`, once `CanBlock` can see the game, which
  today it cannot. Lord of Atlantis's islandwalk caveat stays declared
  for that reason.

## Consequences

- Five cards ship or are completed: Pacifism, Arrest, Faith's Fetters,
  Rogue's Passage, plus Whispersilk Cloak and Carrion Feeder promoted
  to `CompletenessFull` with their caveats retired.
- `Characteristic` grows one field, which `snapshot.go` carries by
  value and `TestEmbeddedDomainTypesStayPureData` already guards.
- The wire grows one additive, omitempty `CardView` field.
- A restriction is now the cheapest possible thing to add to a card:
  `RestrictAttached(game.CantAttackOrBlock)` on an Aura,
  `RestrictSelf(...)` on a creature, `RestrictUntilEOT{...}` from a
  spell or ability.

## Addendum (2026-09-17): game-aware block legality — landwalk, conditional restrictions and block counts (#705, #750)

**Status:** Accepted · 2026-09-17 · Wave 2 of the card-coverage audit ·
tracked on [#705](https://github.com/krakenhavoc/cmd_and_ctrl/issues/705)
(landwalk) and [#750](https://github.com/krakenhavoc/cmd_and_ctrl/issues/750)
(conditional restrictions and block counts). This status covers this
section only.
**Numbering:** an addendum, not a new ADR, so no number is taken. On
2026-09-17 all 208 remote branches were checked (after
`git fetch origin '+refs/heads/*:refs/remotes/origin/*' --prune`), and
none changes this file.
**Supersedes:** [ADR 0014](0014-combat-keywords.md) §9
("Menace enforced at `DeclareBlocker` close-out, not per-decl"), and the
"Count restrictions" and "landwalk" bullets of *What this deliberately
does not express* above.
**Leaves a slot for:** protection's blocking check, CR 702.16f
([#662](https://github.com/krakenhavoc/cmd_and_ctrl/issues/662)),
in the same function ([Decision 9](#9-one-order-of-checks-with-a-reserved-slot-for-protection)).
**Overlaps:** [#715](https://github.com/krakenhavoc/cmd_and_ctrl/issues/715)'s
menace item ([Decision 13](#13-the-stored-declaration-is-always-legal-and-the-menace-close-out-is-deleted)).
**Coordinates with:** [ADR 0059](https://github.com/krakenhavoc/cmd_and_ctrl/pull/824)
(turn machinery): `TurnScopedBlockRules` is swept inside its
`sweepTurnEndLocked` ([Decision 11](#11-rules-with-a-parameter-are-block-rules-read-from-their-sources-at-check-time)).
**Owner decisions:** answered 2026-09-17 and recorded under
[Decided (2026-09-17)](#decided-2026-09-17). Multi-blocker blocks are
staged on the board, attackers the selected blocker can't block are
dimmed, and the first wave is option (b), with fear, intimidate,
shadow, horsemanship and skulk moved to
[#825](https://github.com/krakenhavoc/cmd_and_ctrl/issues/825).

Line references are to `origin/develop` at `684f2786`. CR citations are
to the Aug 7, 2026 edition. Oracle text was read from the local Scryfall
dump.

### Context

#### Block legality can't see the game

`CanBlock(attacker, blocker *Card)` (`server/internal/game/keywords.go:310-330`)
reads the two restriction bits on the two cards and flying against
flying or reach. Nothing else. It has no `*Game`, so anything that
depends on the rest of the table has nowhere to go:

- **Landwalk** (CR 702.14c): "can't be blocked as long as the defending
  player controls at least one land with the specified land type". The
  defending player's lands aren't one of the two cards.
  `restrictions.go:76-83` and §"What this deliberately does not express"
  above both put landwalk's home in `CanBlock` "once `CanBlock` can see
  the game".
- **Rules with a parameter**: "can't be blocked except by Walls"
  (Prowler's Helm), "can't be blocked by creatures with power 2 or less"
  (Legolas Greenleaf), "creatures with power less than this creature's
  power can't block creatures you control" (Champion of Lambholt, which
  reads a third card live). `Restriction` is a `uint8` of five bits
  with no parameters (`restrictions.go:99-129`).
- **Rules that read the attacker's own layer-7 values**: Thieves'
  Tools' "can't be blocked as long as its power is 3 or less". A
  restriction is written in layer 6 (`effects/restrictions.go:47-67`),
  before power exists, so it can't be a conditional bit either.

Three callers must always agree (§3): `DeclareBlocker`
(`mutations.go:4362`, check at `:4398`), the move enumerator
(`legal/combat.go:94-116`, check at `:104`) and the #328 auto-pass
signal `seatOwesBlockDecisionLocked` (`blockers.go:99-141`, check at
`:135`). All three already run with the game lock held and layers
fresh: `DeclareBlocker` under the write lock after
`RecomputeLayersIfStaleLocked` (`mutations.go:4374`), the other two
inside `ReadSnapshot`.

#### Menace is enforced by silently undoing the block at damage

`BlockerCountValid` (`keywords.go:332-356`) knows one count rule, menace's
minimum of two, and **only `keywords_test.go` calls it**. Menace is
really enforced at the top of `assignAndDealCombatDamageLocked`
(`mutations.go:4570-4605`): any menace attacker with exactly one live
blocker has that blocker's `BlockingTarget` cleared, with no log line
and no warning. ADR 0014 §9 chose this on purpose, so that a player
halfway through a two-creature block doesn't see an error.

What that costs, checked on `684f2786`:

1. **The illegal block has effects before it's undone.** `DeclareBlocker`
   accepts the lone block, emits `EventBlock` (`mutations.go:4406-4418`),
   logs it and draws the arrow. It holds through the whole declare
   blockers priority window, and "whenever this blocks" triggers fire on
   it (Savvy Hunter, `effects/savvy_hunter.go:31-34`). CR 509.1 and
   733.1 say an illegal declaration is reversed and "no abilities
   trigger … as a result of an undone action".
2. **A legal block is undone too.** The close-out reads the live
   battlefield, so a menace attacker blocked by two creatures, one of
   which is destroyed before damage, loses its remaining block
   (#715's third probe). CR 509.1b: a change after a legal block
   "doesn't affect that block".
3. **The enumerator and the bots offer the lone block**
   (`legal/combat.go:103-115` has no count check), and the #328 signal
   says so openly (`blockers.go:74-80`).
4. **A maximum has no home.** Hungering Hydra, Vorrac Battlehorns and
   Alpha Authority print "can't be blocked by more than one creature".
5. **ADR 0045's own text is wrong about it.** Lines 170-173 above,
   `restrictions.go:69-71`, `blockers.go:76`, `keywords.go:334` (which
   also cites CR 702.110; menace is 702.111), `indestructible.go:13`,
   `effects/boggart_brute.go:5-8` and `AGENTS.md:1003-1007` all say
   `BlockerCountValid` runs at the declare-blockers close-out.

§"What this deliberately does not express" left one question open:
"the enumerator agreement for a set … is the open question to answer
before writing them". [Decision 14](#14-one-option-generator-shared-by-the-enumerator-and-the-328-signal)
answers it.

#### Blocking is incremental in this engine

CR 509.1 makes the declaration one turn-based action. Here, blocking is
a per-pair verb any defending seat may send while the declare blockers
priority window is open (`blockers.go:5-27`), with no "done" step. The
enumerator offers per-creature moves and a bot composes a declaration
by re-enumerating after each one (`aiseat/heuristic/combat.go:13-22`).
The client's two-click flow sends one `declare_blocker` per pair
(`client/src/routes/Game.svelte:700-708`). Any count rule has to work
with that, or change it.

Two throwaway probe tests on `684f2786`, deleted afterwards, showed
how lax the per-pair verb is:

| probe | rules | engine |
|---|---|---|
| a creature is declared blocking attacker A, then re-pointed at attacker B | "whenever this blocks" triggers once (CR 509.3a) | two `EventBlock` events for the same blocker |
| 3 players; seat 2's creature blocks an attacker aimed at seat 1 | illegal (CR 509.1a: the defending player's creatures) | accepted |
| a tapped creature blocks | illegal (CR 509.1a) | accepted |

The client reaches all three: the context menu offers "Re-declare
blocker" and lists every attacker not controlled by the card's
controller (`client/src/lib/contextMenu.logic.ts:788-805`), and the
two-click flow lets a tapped creature be selected
(`PlayerPanel.svelte:286-293`).

#### The client can't say why

A refused block comes back as `bad_request` with the generic
`ErrIllegalBlock` text, "blocker cannot legally block this attacker"
(`errors.go:302`, `ws/hub.go:925-990`), in the `lastError` banner
(`Game.svelte:1307-1312`). Nothing on the board shows which attackers a
selected creature can block before the click.

### Decisions

Decisions are numbered on from §6.

#### 7. Block legality is a method on `Game`, lock-held and read-only

```go
// Caller holds g.mu (read or write) and layers are fresh.
// Never recomputes layers, never writes.
func (g *Game) BlockPairRefusalLocked(attacker, blocker *Card) BlockRefusal
func (g *Game) CanBlockLocked(attacker, blocker *Card) bool // == BlockOK
```

The free function `CanBlock(attacker, blocker)` is **deleted**, not kept
as a wrapper. A second entry point that can't see the game is exactly
the drifting copy §3 exists to prevent, and `unused` would flag it
anyway. All three callers, the tests and the card-file comments move in
PR 1.

- **The defending player is derived, not passed.** It is
  `defendingPlayerForAttackLocked(attacker.AttackingTarget)`
  (`attack_target.go:102`): the attacked player, a planeswalker's
  controller, or a battle's protector, one attacker at a time
  (CR 506.2, 509.1a). An attacker that isn't attacking has no defending
  player, and [Decision 13](#13-the-stored-declaration-is-always-legal-and-the-menace-close-out-is-deleted)
  refuses the block for that reason before any rule reads it.
- **Read-only is a contract with a test**, not a hope. The enumerator
  and the view projection call it from inside `ReadSnapshot`, and
  `RecomputeLayersIfStaleLocked` is a write. PR 1 adds
  `TestBlockLegalityDoesNotMutate`: encode a snapshot, run the pair
  function, the set validator and the option generator over every pair
  on a busy board, encode again, and compare the bytes.
- **Card code gets the same `*Game`** that `StaticAbility.AppliesTo`
  already receives. A rule that writes through it is a bug that the
  test above catches on the cards it covers.

#### 8. A refusal carries a reason, and the reason reaches the player

```go
type BlockRefusal struct {
	Reason BlockReason // "" means legal
	Source uuid.UUID   // the permanent whose text refuses it, when there is one
	N      int         // the bound, for count reasons
}
```

`BlockReason` values are stable snake_case tokens, like
`Restriction.Names()`: `cant_block`, `cant_be_blocked`, `flying`,
`landwalk`, `cant_be_blocked_by`, `cant_be_blocked_except_by`,
`cant_block_attacker`, `too_few_blockers`, `too_many_blockers`,
`declaration_limit`, `not_defending` (claimed by #1339, Decision 34), `tapped`, and a reserved
`protection`.

The engine returns a `*BlockRefusedError` that wraps `ErrIllegalBlock`,
so `errors.Is` callers keep working. `classifyActionError` turns it into
a new error code, `illegal_block`, with a sentence built server-side
("Cold-Eyed Selkie has islandwalk and you control an Island"), plus two
additive omitempty `ErrorPayload` fields: `reason` (the token) and the
existing `card_id` (the blocker). The client never builds the sentence,
so it never re-derives a rule (§6).

#### 9. One order of checks, with a reserved slot for protection

`BlockPairRefusalLocked` runs these in order and returns the first
refusal. The order decides only which reason is reported, never whether
the pair is legal.

| # | check | reads | rule |
|---|---|---|---|
| 1 | the restriction bits: `CantBlock` on the blocker, `CantBeBlocked` on the attacker | both cards | CR 509.1b (§2) |
| 2 | evasion keywords: flying, then landwalk ([Decision 10](#10-landwalk-is-a-closed-token-set-read-from-effective-characteristics)). Fear, intimidate, shadow, horsemanship and skulk join this slot in [#825](https://github.com/krakenhavoc/cmd_and_ctrl/issues/825) (owner question 3) | both cards, the defending player's lands | CR 702.9b, 702.14c |
| 3 | **protection, reserved for #662**: an attacker with protection from a quality the blocker has | both cards | CR 702.16f |
| 4 | block rules from permanents and from until-end-of-turn effects ([Decision 11](#11-rules-with-a-parameter-are-block-rules-read-from-their-sources-at-check-time)) | the pair, the rule's source, anything else | CR 509.1b |

Slot 3 is an empty, commented case in PR 1, so #662 adds one call in a
known place and doesn't re-open the ordering. Protection reads the
blocker's effective colours, types and controller, all of which this
function already has, so the blocking half of #662 needs nothing more
from this addendum. Its targeting half is a different refactor (#662's
table).

Count rules are not in this function. They belong to a set of blocks,
not a pair ([Decision 12](#12-block-counts-are-bounds-on-a-declaration-not-pair-checks)).

#### 10. Landwalk is a closed token set, read from effective characteristics

- **Tokens.** `islandwalk`, `swampwalk`, `forestwalk`, `mountainwalk`,
  `plainswalk` and `nonbasic landwalk` join `canonicalKeywords`. The
  rarer variants (CR 702.14a/c: `legendary landwalk`, `snow swampwalk`,
  `desertwalk`, `artifact landwalk`) join with their first card, as the
  table's closedness requires (`keywords.go:44-53`).
- **One reader.** `landwalkRequirement(token) (landwalkSpec, bool)`
  parses the token into a land subtype and/or a supertype and whether
  it is negated ("nonbasic" is "without the basic supertype",
  CR 205.4c). The pair check asks: does the defending player control at
  least one land, by effective characteristics, that matches? Several
  landwalk abilities are checked separately and don't cancel
  (CR 702.14d).
- **Effective, both sides.** A granted islandwalk (Lord of Atlantis,
  layer 6) is read through `HasKeyword`. A land's types are read
  through `Card.IsLand` / `HasSubtype`, which are post-layer-4, so
  Urborg, Tomb of Yawgmoth ("each land is a Swamp in addition to its
  other land types", already in the catalog) turns on swampwalk, and a
  Blood Moon Mountain turns on mountainwalk. `Card` has no supertype
  reader today, so PR 3 adds `Card.HasSupertype` over
  `Characteristic.Supertypes`.
- **The importer needs no change.** It keeps Scryfall keywords that are
  in the table after lower-casing, so Cold-Eyed Selkie's
  `["Landwalk", "Islandwalk"]` imports as `islandwalk`. An uncatalogued
  card that prints landwalk starts being enforced in the same PR, which
  is the table's rule.
- **The badge already works.** `KeywordBadgeRow.svelte` shows an
  unknown token as a three-letter text badge with the full name as its
  tooltip ("ISL"). An icon is optional polish.

#### 11. Rules with a parameter are block rules, read from their sources at check time

A rule like "can't be blocked except by Walls" isn't a characteristic of
the attacker, so it doesn't go into `Characteristic`. The engine derives
it when it checks a block, the way ADR 0048 §1 derives cost modifiers:

```go
type BlockRule struct {
	// Exactly one of these is set.
	Pair  func(g *Game, attacker, blocker, source *Card) bool // true refuses the pair
	Count func(g *Game, attacker, source *Card) (min, max int) // 0 means no bound
	Limit func(g *Game, source *Card) (maxBlockers int)        // whole declaration; built with its first card (Decision 12)

	Reason BlockReason
	Label  string
}
```

- **Where they come from.** `Spec.BlockRules []game.BlockRule`, wired
  through a new `CatalogBlockRules` hook and read by walking the
  battlefield with `CatalogAbilityKey` (AGENTS.md §7 (now docs/adding-cards.md): new readers of a
  "what does this permanent do" hook use that key). Until-end-of-turn
  rules (Gingerbrute) go in a new `Game.TurnScopedBlockRules`, next to
  `TurnScopedStatics`.
- **Swept at turn end, inside ADR 0059's `sweepTurnEndLocked`.**
  `ClearTurnScopedBlockRulesLocked` empties the registry wholesale (a
  fresh slice, as `ClearTurnScopedReplacementsLocked` does) and joins
  the non-interactive cleanup sweep that
  [ADR 0059](https://github.com/krakenhavoc/cmd_and_ctrl/pull/824)
  Decision 6 moves out of the `StepCleanup` case. So a rule also ends
  when a departed active player's turn ends through the rotation seam,
  and when the sandbox's `PassTurn` ends a turn. The registry carries no
  turn stamp, so it needs no entry in ADR 0059 Decision 10's conversion
  list. If this addendum's PR 4 lands before ADR 0059's sub-PR 1, the
  call sits beside `ClearExpiredTurnScopedStaticsLocked` in cleanup, and
  ADR 0059's sub-PR 1 moves it with the others.
- **#755 is not expected to fold it in.** #755 gives
  `TurnScopedStatics` and `TurnScopedReplacements` durations longer than
  a turn. No card in this wave, and none found while drafting, prints a
  block rule that outlasts the turn, so `TurnScopedBlockRules` stays an
  until-end-of-turn registry. #755 extends it only if such a card
  arrives, and it would use #755's duration model rather than a second
  one.
- **Losing abilities works without extra code.** Legolas Greenleaf's
  rule is Legolas's own ability. If Legolas loses all abilities,
  `CatalogAbilityKey` returns `""` and the rule is gone. Prowler's
  Helm's rule is the Equipment's ability. The equipped creature losing
  its abilities doesn't touch it, as §1's third argument requires for
  Pacifism.
- **Scopes are builders, not fields.** `effects/block_rules.go` provides
  the attacker scopes `OnSelf`, `OnAttached` and `OnMatching(pred)`,
  the blocker scope `BlockerMatching(pred)` and the controller scope
  `ControlledBySourceController`. On top of those sit the rule
  builders: `CantBeBlockedExceptBy(pred)`, `CantBeBlockedBy(pred)`,
  `CantBlockAttackers(pred)` (Gornog's shape), `MaxBlockers(n)`,
  `MinBlockers(n)`, `CantBeBlockedWhile(pred)` (Thieves' Tools), and
  `…UntilEOT` twins that register a turn-scoped rule for a snapshotted
  set (CR 611.2c), as `RestrictUntilEOT` does.
- **A builder ships with its first card** (owner policy, 2026-09-17:
  every new seam path ships with at least one real card). The first
  wave uses `CantBeBlockedExceptBy`, `CantBeBlockedBy`, `MaxBlockers`,
  `CantBeBlockedWhile`, one `…UntilEOT` twin (Gingerbrute's) and the
  scopes they need. `CantBlockAttackers` (Gornog) and `MinBlockers`
  (Pathrazer of Ulamog) are not built until their cards ship. Each
  builder lands in the PR that ships its first card: PR 4 for
  `CantBeBlockedExceptBy` on `OnAttached` (Prowler's Helm),
  `MaxBlockers` (Hungering Hydra) and Gingerbrute's `…UntilEOT` twin,
  PR 6+ for the rest.
- **Everything is read live at declaration.** Predicates read effective
  characteristics after layer 7: the blocker's power for Legolas,
  Champion of Lambholt's own power for its threshold. A pump after the
  block is declared changes nothing (§5, CR 509.1b).
- **Persistence.** `TurnScopedBlockRules` holds closures. It is counted
  in `ContinuationCensus` and marked `dropped` in the drift test,
  exactly like `TurnScopedStatics` (`snapshot_drift_test.go:124`).
  `Spec.BlockRules` is catalog data and needs nothing.

The `Restriction` bits stay as they are. They are the cheap, common
case, and the client reads them (§6).

#### 12. Block counts are bounds on a declaration, not pair checks

`BlockerCountValid` is deleted. In its place:

```go
// min 0 = no minimum; max 0 = no maximum.
func (g *Game) blockerBoundsLocked(attacker *Card) (min, max int, src uuid.UUID)
```

- **Menace** is built in as a minimum of 2 (CR 702.111b). Rules add their
  own bounds: Pathrazer of Ulamog's minimum of 3, Hungering Hydra's
  maximum of 1. The effective minimum is the largest minimum and the
  effective maximum is the smallest maximum.
- **A minimum greater than the maximum makes the attacker unblockable**
  (a menace creature wearing Vorrac Battlehorns). The option generator
  offers nothing for it, and every block is refused: one blocker as
  `too_few_blockers`, two or more as `too_many_blockers`.
- **Whole-declaration limits** (Silent Arbiter: "no more than one
  creature can block each combat") are `BlockRule.Limit`, checked
  against every stored block in the combat. No first-wave card uses it,
  so under the owner's policy the `Limit` field and its check are
  **not built in PR 4**. They land with Silent Arbiter, which also needs
  the attack-side count limit that Decision 18 leaves out. The validator
  in Decision 13 is written as a list of set checks, so the limit is one
  more entry there. *(Built by [#1507](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1507):
  [Decision 43](#decision-43-blockrulelimit-is-a-third-set-check-in-the-block-validator).)*

#### 13. The stored declaration is always legal, and the menace close-out is deleted

The engine never holds a block it would refuse. Count rules can be
checked before a block is stored because a block that needs several
creatures is declared in one action:

```go
type BlockDeclaration struct{ Blocker, Attacker uuid.UUID }
func (g *Game) DeclareBlockers(decls []BlockDeclaration) error
```

- **The new wire action is `declare_blockers`**, with params
  `{blocks: [{blocker, attacker}, …]}`. `declare_blocker` becomes
  exactly a one-entry `declare_blockers`. Both are one `room.Apply`,
  so one undo takes the whole action back, as with `declare_attackers`.
- **The set is validated as it will be after the action.** The engine
  starts from the blocks already stored, applies the new entries (an
  entry for a creature that is already blocking re-points it), and
  checks: CR 509.1a for each entry (the blocker is an untapped creature
  controlled by the attacker's defending player, and the attacker is
  attacking), the pair function for each new or changed pair, the
  bounds for **every attacker whose set of blockers changed** (including
  one that loses a re-pointed blocker), and the whole-declaration
  limits once they exist (Decision 12).
- **All or nothing.** If anything is refused, nothing is stored, no
  event is emitted, and the first refusal is returned. This is
  different from `DeclareAttackers`, which skips ineligible entries,
  because a two-creature menace block is legal only as a pair.
- **Events come after the commit**, one `EventBlock` per new pairing in
  entry order. A re-point emits no second `EventBlock`: a creature
  blocks once per combat for "whenever this blocks" (CR 509.3a). A
  wrong "becomes blocked" trigger on the attacker the creature left is
  a separate bug (see [Stale comments and follow-ups](#stale-comments-and-follow-ups)).
- **CR 509.1a is now enforced by the rules verb.** Until now the verb was
  lax, as the attacker side still is for sandbox hand-forcing (§3). A
  count rule needs the stored set to be the real declaration, though:
  a tapped creature or another player's creature would count as one
  of menace's two, and as Silent Arbiter's one. Pre-emptive blocks
  against a creature that isn't attacking (the sandbox note on
  `DeclareBlocker`, `mutations.go:4360-4361`) are refused too. The
  sandbox keeps `clear_combat` and undo.
- **What isn't re-checked.** Attackers that the action doesn't touch are
  not re-checked. An attacker that gains menace after one legal block
  keeps that block (CR 509.1b), and so does one whose second blocker
  dies (CR 509.1h, #715).
- **The menace close-out in `assignAndDealCombatDamageLocked`
  (`mutations.go:4573-4605`) is deleted in the same PR** that makes
  declaration refuse the lone block. It can't go earlier, because
  without the declaration check a lone block would stand, and a card
  would play stronger than printed for the defender. #715 keeps its
  "blocked" flag and damage work, drops its menace item, and sets the
  flag in the same commit function this decision adds. Whichever of
  the two PRs lands second rebases onto the other.
- **Nothing is checked at step exit**, so ADR 0014 §9's close-out has
  no successor. ADR 0014 §9's reason ("they're halfway through choosing
  blockers and get a red error") is answered in the client by
  [Decision 16](#16-the-client-shows-server-data-and-never-derives-a-block-rule).

#### 14. One option generator, shared by the enumerator and the #328 signal

This answers §"What this deliberately does not express"'s open question.

```go
type BlockOption struct{ Blocks []BlockDeclaration }
// Every option passes the same validator DeclareBlockers runs.
func (g *Game) BlockOptionsLocked(seat uuid.UUID, perAttackerCap int) []BlockOption
```

- **Singles**: one entry for each eligible blocker and each attacker it
  may join alone. That means the pair is legal, the attacker's maximum
  isn't reached, and the minimum is at most 1 or the attacker is already
  blocked by at least its minimum.
- **Minimum groups**: for an unblocked attacker whose minimum is `m ≥ 2`,
  combinations of exactly `m` pair-legal eligible blockers, in
  battlefield order, lexicographic, capped at `perAttackerCap`. Blockers
  beyond the minimum join later as singles. Before an option is
  returned, the validator from Decision 13 runs on it, so a
  whole-declaration limit or a maximum can never produce an option the
  engine refuses.
- **The enumerator** maps a single to `declare_blocker` and a group to
  `declare_blockers`, both `KindBlock`, with `perAttackerCap` =
  `Options.MaxExpansionPerSource` (12). `dispatchAll` holds soundness.
  Completeness is not promised (`legal.go:9-18`): on a wide board, a
  bot may not be offered the best pair. That trade is recorded under
  Consequences.
- **The #328 signal** becomes `len(g.BlockOptionsLocked(seat, 1)) > 0`.
  A defender whose only creature faces a lone menace attacker no longer
  owes a decision, and the note at `blockers.go:74-80` is deleted rather
  than corrected. `aiseat.Runner.shouldHoldForBlockers` already asks the
  enumerator, so it agrees automatically.
- **The heuristic** scores a group move as one block by `m` creatures.
  It kills the attacker if their total power reaches its toughness, and
  it loses the blockers the attacker's power can kill, cheapest first.
  The random tier needs nothing. The model tier's escalation already
  groups `KindBlock`.

#### 15. Requirements (CR 509.1c): a slot and a checkpoint, built with their first card

No first-wave card prints a blocking requirement. Lure ("all creatures
able to block enchanted creature do so"), "blocks each combat if able"
and Tromokratis are all out of scope. The design is fixed now so that
Decisions 12-14 don't rule it out:

- **Requirements are counted over a complete declaration, never per
  pair.** A partial declaration always obeys fewer requirements, so no
  per-pair refusal can express them.
- **The validator is a pure function of a hypothetical set**
  (Decision 13 builds the proposed set before it checks anything). CR
  509.1c's "maximum possible number of requirements that could be obeyed
  without disobeying any restrictions" is a search over
  restriction-legal sets, and that search needs to evaluate sets
  without storing them.
- **The checkpoint is the defending seat's `pass_priority` in declare
  blockers.** Every step exit requires every seat's pass, so it is the
  one moment the engine knows that the seat is done. A pass that obeys
  fewer requirements than the maximum is refused with a reason. The
  search returns a witness set, the enumerator offers the missing
  blocks as one `declare_blockers` move, and it withholds `pass` until
  the maximum is met, so a bot can always make progress (#544). Blocks
  aren't priority-gated, so a `declare_blockers` from a seat that has
  already passed in this round is checked against the same maximum.
- **Blocking costs (CR 509.1d)** don't count toward the maximum
  (509.1c), and nothing in the engine models them.

#### 16. The client shows server data and never derives a block rule

§6 applies unchanged. Everything the client needs is stamped by the
server:

- `CardView.blockable_attackers []string`: for each creature that
  `BlockerEligible` passes during declare blockers, the attackers
  `CanBlockLocked` allows. It holds pair legality only, with no counts.
  It is public, because both the attackers and the blockers are on the
  board.
- `CardView.blockers_min` / `blockers_max` on each attacking creature,
  omitted when 0.
- The `illegal_block` error from Decision 8 for anything the client
  still gets wrong.

How the board uses these (owner-decided, [questions 1 and 2](#decided-2026-09-17)):

- **Multi-blocker blocks are staged on the board.** Clicking a blocker
  and then an attacker whose `blockers_min` is 2 or more (menace), and
  which isn't already blocked by at least that many, stages the pair
  instead of sending it: a dashed arrow is drawn, and the
  combat-hint banner reads "needs N more blocker(s)". Each further
  blocker clicked onto that attacker stages another dashed arrow. When
  the staged count reaches the minimum, the client sends **one**
  `declare_blockers` with the whole group, and the arrows become the
  server's solid ones. Clicking a staged blocker again unstages it, and
  leaving declare blockers (or the attacker leaving combat) discards
  the staging. Staging is client state only: nothing is sent, logged or
  undone until the group is complete, so the player never sees an error
  for a block they haven't finished choosing.
- **Attackers the selected blocker can't block are dimmed.** In block
  mode, once a blocker is selected, attackers not in its
  `blockable_attackers` are dimmed. A click on a dimmed attacker is
  still sent, and the banner explains it with the server's
  `illegal_block` sentence, so the reason always comes from the server.
  The same banner carries the selection and staging instructions.
  Attackers with a minimum show "needs N blockers" on hover.
- **No per-pair reason on the wire** (option (c) was not chosen), no log
  line beyond today's block entries, and no reveal-strip cue.

The staging and dimming rules are one pure client module
(`client/src/lib/blockStaging.ts`) reading only the three stamps, so §6
holds: the client never re-derives a block rule.

#### 17. The bot's attack-side estimate stays an estimate

`heuristic.couldBlock` (`aiseat/heuristic/combat.go:299-307`) guesses,
while planning attacks, who could block. No declaration exists yet, so
there is no move list to read. It may approximate, because it only
ranks moves the enumerator has already made legal. PR 3 teaches it
landwalk from the public view (the defender's lands). PR 2 fixes its
restriction read: it looks for `"can't block"` in `abilities`, which
never contains that string. The restriction is in `restrictions` as
`cant_block`.

#### 18. Out of scope, stated

- Tromokratis's "can't be blocked unless all creatures defending player
  controls block it". This is a set rule that counts non-blockers, and
  it follows the requirements slot.
- "Can't attack or block alone". No attributed card. *(The attack half,
  "can't attack alone", built by
  [#4973](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4973) for Pet
  Sehlat: the attack-limit scope `AttackLimitNotAlone`, judged on the whole
  declaration at its checkpoint; see `game/attack_not_alone.go`.)*
- Blocking an additional creature (Brave the Sands, whose caveat stays),
  since `BlockingTarget` is a single ID. *(Built by
  [#1706](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1706): Decisions 60–63.)*
- Attack-side count limits (Crawlspace, Silent Arbiter's first line).
  `DeclareAttackers` already receives the set, and the same all-or-nothing
  shape would work, but no card in this wave needs it. *(Built by
  [#1507](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1507):
  [Decision 44](#decision-44-the-attack-side-twin-is-gameattacklimit-a-scope-and-a-number).)*
- Creatures put onto the battlefield blocking (CR 509.4b) and "becomes
  blocked" by an effect.
- Goad (§"What this deliberately does not express" still applies).
- Protection itself (#662). This addendum only reserves its slot.
- Flanking (Sidar Kondo of Jamuraa) and Gornog's Coward type change.

### Consequences

- **A lone block on a menace attacker is refused when it's made**, with a
  reason, and never fires a trigger. Tests that relied on the silent
  revert are rewritten: `TestCombatMenaceRevertsSingleBlocker`
  (`combat_test.go:189`) becomes a declaration-time refusal test.
- **Blocking gets stricter at the rules verb.** Tapped blockers, blocks by
  a player who isn't the defending player, and pre-emptive blocks are
  refused. Any test or sandbox flow that used them has to change. The
  enumerator was already this strict, so bots don't change.
- **The wire grows**: one action (`declare_blockers`), one error code
  (`illegal_block`) with an omitempty `reason`, and three omitempty
  `CardView` fields. `docs/protocol.md` and `protocol.ts` are updated in
  the PRs that add them.
- **The engine and the bots always agree on blocks.** Singles and
  minimum groups come from one generator that runs the engine's own
  validator.
- **A bot may miss the best group on a wide board**, because groups are
  capped at 12 per attacker in battlefield order. The alternative is
  either an uncapped combinatorial move list or strategy inside the
  engine.
- **Landwalk turns on for imported cards** in the same PR as the lords, per
  the closed-table rule.
- **`docs/engine-seams.md`**: the "Conditional blocking restrictions" row
  (line 116) closes with PR 4. The landwalk half of the "Landwalk, fear,
  intimidate …" row (line 120) closes with PR 3, and the rest of that
  row stays open, tracked on
  [#825](https://github.com/krakenhavoc/cmd_and_ctrl/issues/825)
  (PR 3 adds it to the row's Tracked column).
- **Two card caveats change.** Lord of Atlantis's islandwalk caveat goes.
  Its first caveat ("Only Merfolk YOU control get +1/+1") is already
  wrong on develop: `tribal_test.go:90` asserts that the opponent's
  Merfolk is pumped. It goes in the same PR.

### Alternatives considered

- **Keep the step-exit close-out, add a log line.** Rejected. Triggers
  have already fired on the block by then (CR 733.1), and the
  close-out undoes legal blocks too (#715).
- **Refuse the lone menace block in `DeclareBlocker` without a group
  action.** Rejected. A per-pair client or bot could then never block
  a menace creature, which plays stronger than printed for the attacker.
- **Provisional blocks** that the server accepts but doesn't count until
  the minimum is met, dropped at step exit if still short. Rejected.
  The engine would need a third block state that the view, the arrows,
  the log, #715's flag and the triggers all have to understand. It also
  keeps a silent step-exit drop for a defender who blocks again after
  passing, while the active player still holds priority.
- **`declare_blockers` replaces the seat's whole set** (so removals are
  expressible). Rejected. Taking back a block that was already announced
  would leave its triggers on the stack. Undo already exists for that,
  and it restores the triggers too.
- **A `Characteristic.BlockRules` field written in the layer pass.**
  Rejected. It would hold closures, which breaks
  `TestEmbeddedDomainTypesStayPureData` and the by-value snapshot of
  `Characteristic`. It would also make a rule the attacker's ability,
  so "loses all abilities" would strip Prowler's Helm's effect, which
  §1 rejects for Pacifism.
- **A precomputed `BlockContext` passed to a pure two-card function.**
  Rejected. The rules read arbitrary state (the defending player's
  lands, a third card's live power, whole-declaration counts), so the
  context would be the game under another name, and every caller would
  have to build it the same way.
- **Pass the defending player explicitly.** Rejected for the engine
  callers, because the attacker already names it and a second source
  could disagree. The bot's attack planner is the one place without a
  declaration, and Decision 17 keeps it an estimate.
- **Enforce requirements per pair.** Impossible (Decision 15).

### PR split

**PR 1 — engine: the game-aware signature. No behaviour change.**
- `BlockPairRefusalLocked`, `CanBlockLocked`, `BlockRefusal`,
  `BlockReason`, `BlockRefusedError`. Delete `CanBlock`. Move the three
  callers and all tests. Leave the protection slot as a commented empty
  case.
- `classifyActionError` → `illegal_block` with the sentence, and
  `ErrorPayload.reason`.
- `TestBlockLegalityDoesNotMutate`.
- Fix-list items 1-4 below.
- Checks: `go test ./internal/game/... ./internal/legal/... ./internal/ws/... ./internal/aiseat/...`,
  then `go test ./...` and `make lint`.

**PR 2 — block declarations as sets; menace at declaration.** Depends on PR 1.
- `DeclareBlockers`, the `declare_blockers` action, `DeclareBlocker` as a
  one-entry call, the CR 509.1a checks, the post-commit events, and no
  re-announce on a re-point.
- `blockerBoundsLocked` with menace built in. Delete `BlockerCountValid`
  and its test.
- `BlockOptionsLocked`, the enumerator's singles and groups, and the #328
  signal on top of it.
- Delete the menace close-out. Rewrite `TestCombatMenaceRevertsSingleBlocker`.
- Heuristic group scoring and the `couldBlock` restriction read.
- The `declare_blockers` entry in `docs/protocol.md` and `protocol.ts`.
- Fix-list items 5-9 below.

**PR 3 — landwalk (#705).** Depends on PR 1. Can run in parallel with PR 2.
- Tokens, `landwalkRequirement`, `Card.HasSupertype`, slot 2 of the pair
  function.
- Cards: the landwalk group of the first wave (owner question 3, option
  (b)): Lord of Atlantis, Elvish Champion, Goblin King, Master of the
  Pearl Trident, Cold-Eyed Selkie and Trailblazer's Boots. Lord of
  Atlantis loses both caveats. Every landwalk path (a basic land type,
  a granted keyword, nonbasic landwalk) ships with a real card here.
- `couldBlock` learns landwalk. Update the engine-seams row.
- Fix-list item 10.

**PR 4 — block rules (#750, engine).** Depends on PR 2.
- `game.BlockRule` (`Pair` and `Count`; no `Limit`, Decision 12),
  `Spec.BlockRules`, `CatalogBlockRules`, `TurnScopedBlockRules` with its
  census entry, drift-test row and `ClearTurnScopedBlockRulesLocked` in
  the turn-end sweep (Decision 11), pair slot 4, and bounds read from
  rules.
- `effects/block_rules.go` with the scopes, and **one reference card per
  path** so none lands without a real card: Prowler's Helm (a catalog
  pair rule, `CantBeBlockedExceptBy` on `OnAttached`), Hungering Hydra
  (a count rule, `MaxBlockers(1)`) and Gingerbrute (the turn-scoped
  registry, through its `…UntilEOT` twin). The other builders land with
  their first cards in PR 6+.
- Agreement tests in `legal/restrictions_test.go`.

**PR 5 — client.** Depends on PR 2. The max stamp is live after PR 4.
- The `blockable_attackers`, `blockers_min` and `blockers_max` stamps
  (server side).
- The board behaviour decided in owner questions 1 and 2 (Decision 16):
  staged multi-blocker blocks with dashed arrows and "needs N more
  blocker(s)", one `declare_blockers` when the minimum is met, dimmed
  attackers for the selected blocker, and the `illegal_block` banner
  text.
- The context menu offers only attackers in `blockable_attackers`.

**PR 6+ — cards (#750's first wave).** The rest of the pair and count
cards listed under [Card first wave](#card-first-wave). The other evasion
keywords are not here: they are
[#825](https://github.com/krakenhavoc/cmd_and_ctrl/issues/825), with its
own PR and soak run. Each card follows AGENTS.md §7 (now docs/adding-cards.md): declared
completeness, caveats only ever weaker than printed, and a re-check of
every other clause.

### Test plan

Engine (`internal/game`):

1. **Pair function parity.** Every case in today's `TestCanBlock`
   (`keywords_test.go:205`) gives the same answer through
   `CanBlockLocked`.
2. **Read-only.** `TestBlockLegalityDoesNotMutate` (Decision 7).
3. **Landwalk.** For each basic type: blocked with no land of the type,
   unblockable with one. Nonbasic landwalk against a basic Island (legal
   to block) and a nonbasic land (not). Urborg makes swampwalk bite.
   A granted islandwalk (Lord of Atlantis) is enforced, and it stops when
   the Lord leaves. Two landwalk abilities are checked separately.
   Landwalk against a planeswalker attack reads the planeswalker
   controller's lands, and against a battle, the protector's.
4. **Menace at declaration.** A lone block is refused with
   `too_few_blockers`, emits no `EventBlock`, and doesn't trigger Savvy
   Hunter. A two-creature `declare_blockers` is accepted. A third
   blocker then joins as a single. Re-pointing one of the two away is
   refused.
5. **No step-exit revert.** Menace blocked by two, one destroyed before
   damage: the survivor keeps the block and takes the damage. Coordinate
   with #715's version of this test.
6. **Counts.** Maximum 1: the second single is refused. Minimum 3:
   only groups of 3 are offered. Menace plus maximum 1: no option, and
   every block is refused.
7. **CR 509.1a.** A tapped blocker, another player's blocker, and a
   block against a creature that isn't attacking are each refused.
8. **No double announce.** A re-point emits no second `EventBlock`.
9. **Block rules** (PR 4): one test per rule kind with a stubbed
   rule, and one per builder in the PR that ships it. A threshold changed by
   a pump after declaration leaves the block standing (§5). A rule from
   a source that loses all abilities stops applying. An Equipment's rule
   survives the host losing its abilities. An until-end-of-turn rule
   ends at cleanup and is counted in `ContinuationCensus`, and (once
   ADR 0059's seam exists) it also ends when the active player leaves
   mid-turn.
10. **All or nothing.** One refused entry among three stores none of
    them.

Enumerator and bots:

11. `legal/restrictions_test.go`: every enumerated block move is accepted by
    `dispatchAll`, and the engine really refuses each withheld move, for
    landwalk, menace, a minimum of 3, a maximum of 1 and each pair
    builder.
12. The #328 signal and `BlockOptionsLocked(seat, 1)` agree on every
    fixture above. A lone creature against a lone menace attacker owes
    no decision.
13. The group cap: 8 eligible blockers against a menace attacker give
    at most 12 group moves, all dispatchable.
14. `aiseat`: the heuristic picks a group move when the pair kills the
    attacker, and the random tier answers group moves. The catalog soak
    (#601) with the first-wave cards added has no stalls in declare
    blockers.

Wire and client:

15. `ws`: `classifyActionError` maps each `BlockReason` to
    `illegal_block` with a non-empty sentence.
16. `protocol`: the three `CardView` stamps are present only during
    declare blockers and match `CanBlockLocked` and `blockerBoundsLocked`.
17. Client: `blockStaging.ts` (Decision 16) is a pure module with
    vitest coverage: staging and unstaging, the "needs N more" count, one
    `declare_blockers` payload exactly when the minimum is met, discard on
    leaving the step, and the dimmed set for a selected blocker. The
    dashed arrows and dimming are checked by hand until #689.

### Card first wave

Oracle text below was checked against the dump. Catalog status is
`origin/develop` at `684f2786`. Each card PR re-checks the card for gaps
outside this seam. The list is owner question 3's option (b), decided
2026-09-17.

**Landwalk (PR 3), all unblocked by this seam alone:**

| card | oracle text (the relevant clause) | today |
|---|---|---|
| Lord of Atlantis | "Other Merfolk get +1/+1 and have islandwalk." | in catalog, `CompletenessCaveats`, with two caveats: islandwalk inert, and a stale anthem caveat |
| Elvish Champion | "Other Elf creatures get +1/+1 and have forestwalk." | in catalog (`tribal_lords.go:56-60`), forestwalk omitted, completeness unreviewed |
| Goblin King | "Other Goblins get +1/+1 and have mountainwalk." | in catalog (`tribal_lords.go:63-66`), mountainwalk omitted, completeness unreviewed |
| Master of the Pearl Trident | "Other Merfolk creatures you control get +1/+1 and have islandwalk." | not in catalog |
| Cold-Eyed Selkie | "Islandwalk … Whenever this creature deals combat damage to a player, you may draw that many cards." | not in catalog |
| Trailblazer's Boots | "Equipped creature has nonbasic landwalk. … Equip {2}" | not in catalog |

**Pair rules (Prowler's Helm and Gingerbrute in PR 4, the rest in PR 6+):** Legolas Greenleaf ("can't be blocked by creatures
with power 2 or less"), Prowler's Helm ("Equipped creature can't be
blocked except by Walls"), Shifting Sliver ("Slivers can't be blocked
except by Slivers"), Champion of Lambholt ("Creatures with power less
than this creature's power can't block creatures you control", plus its
+1/+1 counter trigger), Gingerbrute ("{1}: This creature can't be
blocked this turn except by creatures with haste"), Thieves' Tools
("Equipped creature can't be blocked as long as its power is 3 or
less", plus its Treasure on entering), Wrecking Ball Arm ("base power
and toughness 7/7 and can't be blocked by creatures with power 2 or
less"; "Equip legendary creature {3}" already exists on Blackblade
Reforged).

**Counts (Hungering Hydra in PR 4, the rest in PR 6+):** Hungering Hydra ("can't be blocked by more than one
creature"), Vorrac Battlehorns ("has trample and can't be blocked by
more than one creature"), Alpha Authority ("has hexproof and can't be
blocked by more than one creature"), Goblin War Drums ("Creatures you
control have menace", the one card whose whole text is a group-block
test).

**Not in the wave:** fear, intimidate, shadow, horsemanship and skulk
cards ([#825](https://github.com/krakenhavoc/cmd_and_ctrl/issues/825)).
Pathrazer of Ulamog (annihilator 3) and Signal Pest
(battle cry) need card-side attack triggers first. Tromokratis, Silent
Arbiter, Crawlspace, Lure, Sidar Kondo of Jamuraa and Gornog, the Red
Reaper are excluded by Decision 18.

### Stale comments and follow-ups

Fix-list. Each item names the PR that fixes it.

1. `keywords.go:283-296`: the `CanBlock` doc lists "menace, fear, shadow"
   as enforced evasion and points at `BlockerCountValid`. PR 1.
2. `keywords.go:332-344`: "Called at the declare-blockers step close-out,
   per CR 702.110". The citation is wrong (menace is CR 702.111) and so
   is the claim. The comment is deleted with the function in PR 2, and
   the citation is fixed in PR 1 in case PR 2 slips.
3. `errors.go:295-301`: the `ErrIllegalBlock` doc names menace, fear and
   shadow. PR 1.
4. `mutations.go:4393-4397`: "evasion keywords (flying, menace, fear,
   shadow, …)". PR 1.
5. `restrictions.go:64-83`: the count-restriction and landwalk bullets.
   Rewritten to point here in PR 2 (counts) and PR 3 (landwalk).
6. `blockers.go:74-80`: the menace note is deleted (Decision 14). PR 2.
7. `indestructible.go:13`: "read by `CanBlock` / `BlockerCountValid`". PR 2.
8. `effects/boggart_brute.go:5-8`: "the combat close-out validator silently
   reverts the block". PR 2.
9. `AGENTS.md:1003-1007`, ADR 0045 lines 170-173 above, `mutations.go:4564-4567`
   (the menace paragraph of the damage doc), and a "Superseded by ADR 0045
   addendum" note under ADR 0014 §9 and its summary bullet (0014 lines
   212-228 and 318-320). PR 2.
10. `effects/tribal.go:24-34`, `effects/tribal_lords.go:22-28` and
    `effects/lord_of_atlantis.go:21-26`: "landwalk is not modelled". PR 3.

Bugs found while writing this, all fixed by the PRs above unless noted:

- The rules verb accepts a tapped blocker and a block by a player who
  isn't the defending player (probed; Decision 13, PR 2). The context
  menu offers the second in multiplayer (`contextMenu.logic.ts:788-790`),
  and the two-click flow offers the first.
- Re-pointing a blocker emits a second `EventBlock`, so "whenever this
  blocks" triggers twice (probed; Decision 13, PR 2). An attacker that
  loses its only blocker to a re-point has already fired any "becomes
  blocked" trigger, and once #715's flag exists it would stay marked as
  blocked. That half is **not** fixed here and needs its own issue.
- `heuristic.couldBlock` reads `"can't block"` from `abilities`, where
  it never appears (Decision 17, PR 2).
- Lord of Atlantis's first caveat describes a limitation the card no
  longer has (PR 3).

### Decided (2026-09-17)

Answered by the owner on 2026-09-17. The options are kept, the chosen one
is marked **(chosen)**, and the recommendation text is kept for the
record.

1. **How does a player declare a block that needs two or more creatures**
   (menace, Pathrazer)?
   - (a) **(chosen)** **Stage it on the board.** Clicking a blocker and then a menace
     attacker draws a dashed arrow and "needs 1 more blocker" on the
     attention strip. When the minimum is reached, the client sends one
     `declare_blockers`. Clicking the staged blocker again removes it,
     and leaving the step discards the staging.
   - (b) **Context menu only.** "Block with…" on the attacker opens a
     checklist of the defender's creatures whose `blockable_attackers`
     include it, and confirms at the minimum. The two-click flow keeps refusing a lone menace
     block with the `illegal_block` reason.
   - (c) **Both.**

   **Recommendation: (a).** It keeps the two-click flow players already
   use, and it answers ADR 0014 §9's objection directly: nothing is sent
   until the block is complete, so no error appears mid-choice. (b) is a
   fallback that PR 5 can add cheaply later.

   **Decision: (a).** Multi-blocker blocks (menace) are staged on the
   board: dashed arrows, "needs N more blocker(s)" in the combat-hint
   banner, and one `declare_blockers` when the minimum is met. Applied in
   Decision 16 and PR 5.

2. **What does the board show before a block is refused?**
   - (a) **Nothing new.** A refused click shows the `illegal_block`
     banner with its reason.
   - (b) **(chosen)** **Dim what can't be blocked.** In block mode, once a blocker is
     selected, attackers not in its `blockable_attackers` are dimmed. A
     click on a dimmed attacker still shows the reason banner. Menace
     attackers show "needs 2 blockers" on hover.
   - (c) (b), plus a small reason label on each dimmed attacker, which
     needs a per-pair reason stamp on the wire.

   **Recommendation: (b).** Landwalk makes "why can't I block that?"
   common in a lords deck. Dimming comes from the stamp at no extra wire
   cost, and the banner still explains any click. (c) multiplies the view
   by blockers × attackers for text the banner already gives.

   **Decision: (b).** Attackers the selected blocker can't block are
   dimmed, and the banner explains clicks. Applied in Decision 16.

3. **What is in the first card wave?**
   - (a) **#705 exactly.** Lord of Atlantis, Elvish Champion and Goblin
     King, then #750's pair and count cards as listed above.
   - (b) **(chosen)** (a) plus Master of the Pearl Trident, Cold-Eyed Selkie and
     Trailblazer's Boots, which this seam alone unblocks.
   - (c) (b) plus **fear, intimidate, shadow, horsemanship and skulk** as
     canonical tokens (CR 702.36b, 702.13b, 702.28b, 702.31b, 702.118b).
     Each is a two-card check in slot 2. Imported cards that print
     them start being enforced, which closes the whole "Landwalk, fear,
     intimidate …" seam row. Those tokens have no tracker today.

   **Recommendation: (b), with (c)'s keywords as a follow-up issue.** (b)
   costs three card files on top of the engine work. (c) turns on five
   evasion rules for every imported card that prints them in one PR.
   That is correct, but it is a large change in behaviour on real decks,
   and it deserves its own PR and soak run rather than riding along with
   landwalk.

   **Decision: (b).** Fear, intimidate, shadow, horsemanship and skulk
   go to a separate follow-up issue,
   [#825](https://github.com/krakenhavoc/cmd_and_ctrl/issues/825)
   (filed 2026-09-17, unscheduled). Applied in Decision 9, the PR split
   and the card first wave.


### Evasion follow-up implementation — #825 (2026-09-17)

Fear, intimidate, shadow, horsemanship and skulk now occupy slot 2 after
flying and landwalk. Each has a stable refusal token and a server-built
explanation; restrictions combine, so a blocker must satisfy every applicable
rule. The shared check reads effective characteristics and remains read-only.

The importer and keyword-only coverage scan use the canonical table, while
the legal move list and block-decision signal use the shared pair check.
The bot's attack estimate handles the five keywords from public characteristics.
This follow-up includes one real catalog consumer per keyword; #750's
parameterized rules and block-count work remain separate.

Measured against the local Scryfall dump on 2026-09-17, the canonical-table
change also makes 28 Commander-legal, single-faced keyword-only creatures
fully automatic by import: six with fear, five with intimidate, three with
shadow, ten with horsemanship and four with skulk. This is a dated measurement,
not a count of new catalog entries; Bladetusk Boar and Furtive Homunculus are
both keyword-only creatures and explicit catalog representatives.

The public card view now carries effective colors so the bot's fear and
intimidate estimates can distinguish a color-changing effect from the printed
mana cost. Empty colors means colorless, and unknown-card redaction removes
the field with the other identifying characteristics.

---

## Amendment (2026-09-17): the block declaration is announced at its lock-in (#830)

Amends the addendum's [Decision 13](#13-the-stored-declaration-is-always-legal-and-the-menace-close-out-is-deleted),
which said "events come after the commit … a re-point emits no second
`EventBlock`" and left the other half of the re-point to its own issue.
That issue is [#830](https://github.com/krakenhavoc/cmd_and_ctrl/issues/830),
and this is its answer. Decision 13's own PR had not landed when this
amendment was written (it since has, in #750's engine PR); this
amendment is written against the per-pair `DeclareBlocker` that is
still the only block verb, and Decision 13's bulk `DeclareBlockers`
inherits it unchanged — the lock-in is where the events are emitted,
whichever verb stages the pairings.

### The bug

The defender could re-point a blocker from attacker A to attacker B
before the declaration was complete (the client's "Re-declare
blocker", `contextMenu.logic.ts:794`). The first click had already
emitted `EventBlock` naming A, so A's "becomes blocked" trigger was
already harvested, and nothing withdrew it. A ended the declaration
**unblocked** and its trigger still resolved: Cyberman Patrol's
afflict 3 fired for an attacker nobody blocked, and Grazilaxx offered
to bounce an unblocked creature.

The per-attacker readers deduplicated by walking the event log back
to the attacker's own `EventAttack` (`b18AttackerAlreadyBlocked`), so
a withdrawn block also suppressed a later real one: block A with X,
re-point X to B, then block A with Y, and Y's block was declined as
"not the first".

### Decision 19. Nothing is announced until the declaration is locked in

CR 509.1 declares blockers as ONE turn-based action and CR 509.2a puts
its triggers on the stack when the declaration is complete, before
anyone receives priority. `DeclareBlocker` therefore **stages** the
pairing on `Card.BlockingTarget` and emits nothing.
`commitBlockDeclarationLocked` (`blockers.go`) is the single place the
declaration is announced, and the single place block-declaration
triggers are harvested from — through the ordinary event harvester,
which is still keyed by event kind. There is no second harvester and
no per-card special case.

The lock-in runs at the first point play moves on inside the step:

- `runStateChecksLocked`, which is the engine's "a player would
  receive priority" boundary (a trick cast during the step, a
  resolution), and
- the two places the cursor can leave the step — `AdvanceStep` and
  `PassPriority`'s wrap — both of which call `runStateChecksLocked`
  themselves when a declaration is still staged, so the lock-in always
  happens INSIDE `declare_blockers` and never a step late.

`PassPriority`'s wrap locks in **before** choosing between advancing
and resolving: if the declaration put anything on the stack or queued
a trigger prompt, priority returns to the active player (CR 509.2a)
and the step does not advance on that pass. `AdvanceStep` locks in
above the #730 prompt gate, so an optional block trigger's yes/no
holds the cursor rather than being walked past.

**Alternative rejected: withdraw on re-point** (#830's option (b) —
delete A's not-yet-resolved instances from `PendingTriggers` and the
open prompts when a blocker leaves it). It keeps the per-click
announcement and then unpicks it, which means every trigger sink
(pending queue, prompts, the stack, the log) needs a retraction path,
and a trigger that had already resolved cannot be retracted at all. A
declaration that is never announced until it is final has nothing to
retract.

### Decision 20. Two events: one per blocker, one per blocked attacker

The old single `EventBlock` had to serve both readings, which is why
every "becomes blocked" card carried a log-walking dedupe. The lock-in
emits both, in one event batch:

- **`EventBlock`**, one per (blocker, attacker) pair of the final
  declaration. "Whenever this creature blocks" (CR 509.3a), "becomes
  blocked by a creature", and the public game log's block entry.
  Actor is the blocker's controller, CardID the blocker, Target the
  attacker — unchanged fields, so Savvy Hunter and Brimaz read it
  exactly as before.
- **`EventBecomesBlocked`**, one per blocked attacker, however many
  creatures block it (CR 506.4 — an attacking creature is blocked
  once, at the moment the declaration is complete). Actor is the
  defending player; Source, CardID and Target are all the attacker,
  the way `EventBattleDefeated` names the battle three ways. Cyberman
  Patrol (afflict, CR 702.130) and Grazilaxx watch this and need no
  dedupe; `b18AttackerAlreadyBlocked` is deleted.

Not logged: `EventBecomesBlocked` has no `protocol.LogEvent`
projection, because the per-pair `EventBlock` entries already say who
blocked what and a second line per attacker would only repeat them.

**One batch.** Nothing in the lock-in opens an event batch, so the
whole declaration carries one `Event.Batch` and a `OncePerBatch`
ability collapses it — the same property `DeclareAttacker` relies on
for Adeline (#854, ADR 0049's batch amendment).

### Decision 21. The announcements are combat-scoped state

`Game.announcedBlocks` (blocker → the attacker its `EventBlock` named)
and `Game.announcedBecameBlocked` (attackers that have had their one
`EventBecomesBlocked`) are what makes the commit idempotent and
incremental: the sandbox lets the defender keep clicking after the
lock-in, and a second blocker added to an already-blocked attacker
announces its own block and no second "becomes blocked". Both are
cleared by `clearCombatLocked`, alongside the `BlockingTarget` wipe
they describe, and both are carried by `Clone` / `RestoreFrom` and the
persisted snapshot — an undo that rewound the declaration but kept the
announcements would swallow the re-done trigger, and the reverse would
double-fire it.

### What this fixes, and what it leaves

Fixed: the attacker a blocker left never becomes blocked; a blocker
re-pointed back to where it started is one declaration; a double block
is one "becomes blocked" and one "blocks" per blocker; a later real
block of an attacker is no longer suppressed by a withdrawn one.

Narrowed but not closed, #388: the lock-in drains block triggers onto
the stack inside `declare_blockers`, so under ordinary priority play
afflict resolves before combat damage — which it did not before. A
seat that clicks `advance_step` straight out of the step still walks
past the trigger on the stack and takes the damage first. Cyberman
Patrol's caveat now says exactly that. **(Closed 2026-09-18, #914:
`advance_step` passes priority until the step ends, so the skip-ahead
route resolves the afflict inside `declare_blockers` too. The caveat
is gone and the card is `CompletenessFull`.)**

Unchanged: the attack side. `DeclareAttacker` announces per creature
as it is declared and drains immediately, which is what Adeline and
the rest of the attack triggers depend on; a re-pointed attacker's
`EventAttack` keeps naming the defender it was first declared against.
That is a stale FIELD on a trigger that is legitimately owed, not a
trigger that should not exist, so it is a different fix and is not
made here.

---

## Amendment (2026-09-17): the attack declaration is announced at its lock-in too (#859)

Amends the 2026-09-17 block-declaration amendment's closing paragraph,
which said the attack side was "unchanged" and left the stale defender
to its own issue. That issue is
[#859](https://github.com/krakenhavoc/cmd_and_ctrl/issues/859), and
this is its answer. Decisions 19-21 stand exactly as written; this is
their attack-side twin.

### The bug

The active player could re-point an attacker from one defender to
another before the declaration was complete (the client's "Re-declare
attacker", `contextMenu.logic.ts:727`). `DeclareAttacker` emitted
`EventAttack` on the FIRST click and skipped re-emission on the
re-point, so the one event the creature is owed kept naming the
defender it had already left.

The trigger itself was legitimately owed — the creature did attack
(CR 508.1) — but everything downstream read the wrong player:

- **Bodies**, which put the effect somewhere: Brimaz's Cat Soldier
  entered attacking the wrong player, Hellrider pinged the wrong seat,
  Parhelion II's Angels and General Kreat's Goblin landed on the
  wrong defender.
- **Conditions**, which decide whether the trigger exists at all:
  Curse of Opulence paid its controller for an attack that left the
  enchanted player and paid nothing for one that arrived on them;
  Kazuul and Revenge of Ravens fired for a player nobody ended up
  attacking; Guild Artisan's and Horizon Explorer's "attacked a
  player" read the first classification, so a planeswalker → player
  re-point (and the reverse) was judged on the wrong one.

The second group is why a late, live read of the defender at trigger
RESOLUTION — the shape #859 sketched — was not enough: by resolution
the harvest has already happened, and a condition evaluated against
the stale defender has produced the wrong SET of triggers, not merely
a wrong field on the right ones.

### Decision 22. `DeclareAttacker` stages; the lock-in announces

CR 508.1 declares attackers as ONE turn-based action and CR 508.2
gives the active player priority afterwards, which is where the
triggers it produced go on the stack. `DeclareAttacker` therefore
**stages** the attack on `Card.AttackingTarget` (and still taps it,
CR 508.1f) and emits nothing. `commitAttackDeclarationLocked`
(`server/internal/game/attackers.go`) is the single place an attack
declaration is announced, and therefore the single place attack
triggers are harvested from — through the ordinary kind-keyed
harvester, with no second harvester, no per-card special case, and no
change to the card constructors (`WheneverThisAttacks`,
`ThisAttacked`, `attackDeclared`, …).

It runs at the same three points Decision 19 named for blocks, and
for the same reason:

- `runStateChecksLocked`, the engine's "a player would receive
  priority" boundary, where it sits immediately after
  `commitBlockDeclarationLocked`; and
- `AdvanceStep` and `PassPriority`'s wrap, which both call it when a
  declaration is still staged, so the lock-in always happens INSIDE
  `declare_attackers` and never a step late — still ahead of blockers,
  which is the S22 contract that mattered.

The bulk `DeclareAttackers` (#318) is now a pure staging loop followed
by the same single `runStateChecksLocked`. Its observable behaviour is
unchanged — one event per declared creature, one batch, one drain —
but there is now exactly ONE place an attack declaration is announced,
whichever verb staged it.

**What the S22 contract actually promised.** "One `EventAttack` per
declared attacker", not "one per click at click time". The lock-in
keeps the first and drops the second, so Adeline still makes one batch
of Humans for a three-creature attack
(`TestAdelineStillMakesOneBatchOfHumansPerAttack`), and nothing that
reads the event needed changing. Nothing on the client reads the
per-click event either: attack arrows come from `attacking_target` on
the card view (`CombatArrows.svelte`), the attack sound is played
locally on the click (`Game.svelte:650`, `:681`), and
`combatBeats.ts` reads the damage entries. **No client change.**

**Alternative rejected: resolve the defender late** (#859's own
suggestion — keep the click-time event and have one helper resolve the
defender from the attacker's current `AttackingTarget` at trigger
resolution, CR 508.4-style). It fixes the bodies and not the
conditions, as above; it would have needed a second, defender-shaped
read in every `AppliesTo` that gates on the defender, which is the
per-card special-casing this engine avoids; and it leaves the public
game log naming a defender the attacker never attacked unless the
already-emitted record is rewritten in place.

### Decision 23. `announcedAttacks` is presence, not a pairing

`Game.announcedAttacks` (the creatures that have had their one
`EventAttack` this combat) is keyed on PRESENCE rather than on the
defender the event named, because CR 508.1 declares a creature as an
attacker ONCE: an attacker that has been announced is never announced
again this combat, however often it is re-pointed afterwards. That is
the attack side's one real difference from `announcedBlocks`, which
compares the pairing because `EventBlock` is per (blocker, attacker)
pair.

The same map is how a permanent PUT onto the battlefield attacking
stays out of the declaration (CR 506.3c — Parhelion II's Angels,
Adeline's Humans, Legion Loyalty's myriad copies): the two token entry
points mark it as announced so the lock-in's battlefield scan does not
mistake its `AttackingTarget` for a staged declaration and hand it an
attack trigger it must not have.

`announcedAttacks` is cleared by `clearCombatLocked` alongside the
`AttackingTarget` wipe it describes, and is carried by `Clone` /
`RestoreFrom` and the persisted snapshot, classified `carried` in
`clone.go`, `snapshot.go` and `snapshot_drift_test.go` next to
`announcedBlocks` — an undo across a re-point that kept it would
swallow the re-done attack trigger, and one that dropped it would
double-fire it.

### What this fixes, and what it leaves

Fixed: a re-pointed attacker announces once, naming the defender it
ends on; a re-point back to where it started is still one declaration;
a planeswalker → player re-point (and the reverse) is classified on
the final target; the public game log's "attacks" line names the
player that was actually attacked.

Changed as a side effect, and closer to CR 508.2: the whole
declaration's triggers are now harvested together, so several
differing attack triggers from one controller reach the CR 603.3b
ordering prompt as one group instead of one at a time — which is what
the bulk `DeclareAttackers` already did. An attacker staged and then
un-declared by `ClearCombat` before any priority boundary now
announces nothing at all, which it should not have before either.

Unchanged: everything about blocks, and the client.

---

## Amendment (2026-09-18): two combat damage steps with a priority window between them (#717, #716)

Amends nothing above — Decisions 1-23 are about which declarations are
legal and when they are announced, and none of them moves. This adds
the step AFTER the declarations: CR 510.4's second combat damage step,
tracked on [#717](https://github.com/krakenhavoc/cmd_and_ctrl/issues/717),
and the participation rule that goes with it,
[#716](https://github.com/krakenhavoc/cmd_and_ctrl/issues/716). It is
the answer [ADR 0053](0053-combat-damage-beats.md) Decision 5 deferred
when #187 shipped presentation-only.

Sprint S37 (combat correctness), tracked on
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rules

CR 506.1: "there are two combat damage steps" in a combat where a
creature has first strike or double strike. CR 510.4: if at least one
attacking or blocking creature has first strike or double strike **as
the combat damage step begins**, the phase gets an extra combat damage
step, the first one for those creatures, and the second for the
creatures that had NEITHER keyword then plus the ones that have double
strike now (CR 702.4b, 702.7b, 702.7c). CR 510.3 / 510.3a give the
active player priority after each step, with the damage triggers put on
the stack first.

The engine had one `combat_damage` step running two passes back to
back, so a "whenever this deals combat damage" trigger from first-strike
damage resolved after regular damage, and nobody could respond in
between.

### Decision 24. The first-strike damage step is a step, and a turn may not have it

`StepFirstStrikeDamage` (`first_strike_damage`) is a thirteenth entry in
`turnSequence`, between `declare_blockers` and `combat_damage`, in
`PhaseCombat`. `StepCombatDamage` keeps its name, its wire value and its
meaning: it is the regular damage step, the second one when the first
happened and the only one when it did not. Every combat has it.

**It is skipped by the mechanism the engine already had for a step it
does not need.** `finishStepEntryLocked` already handles a step
cancelled by a CR 614 replacement (Stasis, Necropotence) by advancing
past it and recursing into the next step's entry — a skipped step
(CR 500.11). `runStepEntryHooksLocked` now asks `stepExistsLocked`
first and makes exactly that move for a step this turn does not have:
nothing announces, no turn-based action runs, and no player gets
priority in it. The check is ahead of the replacement window on purpose
— a step that does not exist is not a step anything can replace.

`stepExistsLocked` answers false for one step today: `first_strike_damage`
when no attacking or blocking creature has first strike or double strike.
It is a live board read, not a flag set at declare-blockers, because
CR 510.4 asks the question as the damage step begins and a creature can
gain or lose first strike in the declare-blockers priority window.

**No client special case.** The client's step list gains one entry and
its phase strip one icon; nothing on the client decides whether the step
happens.

**Rejected: a `Sub` tag on a spliced second `combat_damage`**, which is
what [ADR 0059](0059-turn-machinery.md) Decision 12 sketched. That design
belongs to ADR 0059's `TurnPlan` — a planned list of steps with
insertion — and none of that machinery exists yet; building it here would
have made #717 the vehicle for extra turns and extra phases. A step that
a turn has or does not have is the same idea one layer down, and it is
the shape the plan can absorb: when the plan lands, `first_strike_damage`
is a plan entry that is present or absent, and `stepExistsLocked` is the
predicate that decides. ADR 0059 Decision 12 is superseded on the SHAPE
and stands on everything else (both steps count for `combat_damage`'s
ordinal; no card reads it; the client's stops treat the pair as one).

### Decision 25. One participation record, taken as the first step begins

`Game.firstStrikeStepParticipants` (unexported, `map[uuid.UUID]bool`) is
the combatants that had first strike or double strike as the FIRST
combat damage step began. `firstStrikeStepParticipantSetLocked` is the
one scan that produces it, and it answers both questions CR 510.4 asks
at that instant: whether the step exists (the set is non-empty) and who
deals damage in it.

`participatesInStepLocked` reads only that record:

- first step — the creatures in the record;
- second step — the creatures NOT in the record, plus any that have
  double strike now.

That second line is #716. The old `participatesInSubstep` re-read
`HasKeyword` after the layer recompute between the passes, so a creature
whose granted first strike died with its lord looked like a
non-first-striker and dealt its damage a second time; one that gained
first strike in between was skipped by a step it had never dealt damage
in. With a real priority window between the steps those are no longer
edge cases — the window is exactly where a lord dies and a pump lands.
The live keyword read that remains is the one CR 702.7c asks for:
"plus the ones that have double strike now".

**It is combat-scoped state**, cleared by `clearCombatLocked` with the
declarations it describes, and carried by `Clone` / `RestoreFrom` and the
persisted snapshot — classified `carried` in `clone.go`, `snapshot.go`
and `snapshot_drift_test.go` next to `announcedBlocks` and
`announcedAttacks`. It is carried for one more reason than they are: the
window between the steps is a priority window, so an undo or a deploy
restore can land inside it, and a record dropped there would let every
first-striker hit twice. An older snapshot restores with an empty
record, which reads as "there was no first-strike step" — right for
every file written before the steps existed.

### What this fixes along the way

**[#702](https://github.com/krakenhavoc/cmd_and_ctrl/issues/702) — the
regular pass no longer overtakes a first-strike assignment prompt.** A
CR 510.1c multi-blocker damage-assignment prompt blocks the table
(`choice_gate.go`), and the cursor cannot leave a step while a blocking
prompt is open (#730). With the two passes in two steps, that gate is
the fix: the regular step cannot begin until the first step's assignment
is answered. `TestCombatStepFirstStrikeAssignmentPromptOrder` loses its
skip. `DamageAssignmentFrame.FirstStrike` keeps its meaning as the
frame's record of which step queued it.

**The hand-rolled event batch between the passes is gone.** #784 opened
a batch by hand in `resolveCombatDamageLocked` because the rules split a
step the cursor did not. The cursor splits it now, so the ordinary "the
cursor enters a new step" boundary produces both batches and
[ADR 0049](0049-card-engine-seam-review.md)'s boundary rule is one
sentence with nothing named beside it. Professional Face-Breaker still
makes three Treasures for (first strike, A) / (regular, A) /
(regular, B).

### What it leaves

**[#914](https://github.com/krakenhavoc/cmd_and_ctrl/issues/914) is not
fixed here**, and the new step widens it by one case: `advance_step`
walks past a non-empty stack, so a seat that clicks it in the
first-strike damage step takes regular damage before the first-strike
damage triggers resolve — the same shape as the `declare_blockers`
caveat #914 already records. Ordinary priority play is correct, because
passing priority resolves the stack. The fix is a turn-structure
decision (#914 lists three options), and the version scoped to this
amendment's steps is not a one-liner: gating `advance_step` on "the
stack is not empty" in `declare_blockers` and the two damage steps was
tried on this branch and refuses the advance in **11 existing tests**
in `internal/cards/effects` — attack and upkeep triggers that are still
on the stack when the test walks the cursor into combat damage, plus
`TestB492AdvanceStepOutOfDeclareBlockersStillTakesDamageFirst`, which
pins today's behaviour on purpose. That is a change to what the verb
MEANS, and it needs the sentinel error, the `internal/legal` rule and
the client message #914 asks for. It stays #914's call.

> **Closed (2026-09-18, #914).** The call went the other way and cost
> no sentinel, no `internal/legal` rule and no client message:
> `advance_step` now means "pass priority until the step ends" (CR
> 117.4), so it RESOLVES what the step owes instead of refusing to
> move. The 11 tests the refusal broke are not broken by the drive —
> they reach the same board, because passing is what they would have
> done by hand. Three expectations did change, all in
> `internal/cards/effects`, and each to the rules answer rather than
> to silence: Drana, Liberator of Malakir (her first-strike trigger
> grows the attackers before regular damage: 2 + 3, not 2 + 2),
> Professional Face-Breaker (the (first strike, A) Treasure is already
> made when the cursor reaches the regular step — still three), and
> `TestB492…`, flipped to "afflict, then damage" and renamed. See
> [ADR 0018 §6](0018-triggers-on-the-stack.md)'s 2026-09-18 amendment.

**[#715](https://github.com/krakenhavoc/cmd_and_ctrl/issues/715) is
unchanged**: a blocked attacker whose blockers have all left combat is
still treated as unblocked in the second step. Its test keeps its skip.
*(Fixed on 2026-09-18 by Decision 26 below, and the skip came off with
it.)*

**The beat animation is not rebuilt.** [ADR 0053](0053-combat-damage-beats.md) Decision 5 now carries a note saying what #717 changed for the client beat sequencer: it keys a combat's beats on the first damage step entry, keeps the arrow cache through the new step, and keeps everything else.

---

## Amendment (2026-09-18): an attacker stays blocked when its blockers leave (#715)

Amends the addendum's [Decision 13](#13-the-stored-declaration-is-always-legal-and-the-menace-close-out-is-deleted)
on WHERE the menace close-out lives, and adds the state the combat
damage steps had been doing without. Decisions 1-25 stand.

Sprint S37 (combat correctness), tracked on
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rules

CR 509.1h: "a creature remains blocked even if all the creatures
blocking it are removed from combat." CR 506.4 removes a creature from
combat when it leaves the battlefield, phases out, or an effect says
so. CR 510.1c: a blocked creature with no creatures blocking it
assigns no combat damage. CR 702.19d/e: trample is the exception — a
blocked trampler with nothing blocking it assigns all its damage to
the player or planeswalker it is attacking. CR 509.1b makes block
legality a property of the declaration, checked as it is made.

The engine kept no blocked state. Both combat damage passes rebuilt
`blockersByAttacker` from the live battlefield, so "no live blocker"
and "not blocked" were the same question, and the menace close-out ran
on that same live map at damage time. Three wrong boards, all the same
bug: a chump blocker that died in the first-strike step let the
attacker hit the player in the second; a blocker destroyed in the
declare-blockers window let a blocked attacker through; and a menace
attacker that lost one of its two blockers had its whole block
reverted and hit the player for full.

### Decision 26. One blocked record, written at the lock-in and read at damage

`Game.blockedAttackers` (unexported, `map[uuid.UUID]bool`) is the set
of attackers that are BLOCKED this combat. It is the field #830's
`announcedBecameBlocked` already was, under the name the rules give
it: an attacker becomes blocked exactly once (CR 506.4) and stays
blocked (CR 509.1h), so the set that has had its `EventBecomesBlocked`
and the set that is blocked are the same set, and keeping two would be
two things to get out of step.

**Written in one place.** `commitBlockDeclarationLocked` (`blockers.go`),
the block declaration's lock-in — Decision 19's "the declaration is
complete" point. Nothing else writes it. `clearCombatLocked` drops it
with the `BlockingTarget` wipe it describes, `removeFromCombatLocked`
(#921) drops one attacker's row when an effect takes that attacker out
of combat, and the battlefield exit (#935) drops it when the attacker
leaves the battlefield. A row keyed by the ATTACKER is never touched by
anything that happens to a BLOCKER, which is CR 509.1h expressed as a
map key.

**Read in one place.** `attackerBlockedLocked`, called by
`assignAndDealCombatDamageLocked` for an attacker with no live
blockers: blocked and no blockers left → no damage at all (CR 510.1c);
blocked, no blockers left and trample → all of it to what it is
attacking (CR 702.19d/e); never blocked → the unblocked path it always
took. Both damage steps run that one function, so first strike and
double strike need nothing of their own — which is what takes the skip
off `TestCombatStepDoubleStrikeBlockerDiesInFirstStep`.

**No "becomes unblocked" event.** There is no such rules concept: the
attacker's state never changes, so there is nothing to announce.

**The menace close-out moves with it**, from the top of
`assignAndDealCombatDamageLocked` to `revertIllegalBlockCountsLocked`,
called by the lock-in before it announces anything. Same rule
(`BlockerCountValid`, CR 702.111b), asked at the moment CR 509.1b asks
it: the declaration is complete, so a COUNT can be judged. An attacker
already in `blockedAttackers` is skipped — its declaration was legal
when it was made, and legality is never re-evaluated. Three things
fall out. An illegal lone block against a menace attacker is reverted
INSIDE `declare_blockers`, where the defender can see it and block
again, instead of silently at damage. The reverted blocker's
`EventBlock` is never emitted, so "whenever this creature blocks" no
longer fires for a block the engine is about to undo. And the damage
steps no longer read `HasKeyword(atk, "menace")` at all. This is the
half of Decision 13 that does not need the bulk `DeclareBlockers`
verb: the close-out is not deleted yet, but it is no longer at damage
time, and when the set-shaped declaration lands it is
`revertIllegalBlockCountsLocked` that it replaces.

**It is combat-scoped state**, classified `carried` in `clone.go`,
`snapshot.go` and `snapshot_drift_test.go` beside `announcedBlocks`,
`announcedAttacks` and `firstStrikeStepParticipants`. An undo that
rewound the removal but dropped the blocked state, or a deploy restore
that landed between the damage steps without it, would hand the
defending player damage they had blocked. The persisted key keeps its
#830 spelling (`announcedBecameBlocked`) — identical contents and
identical lifetime, so a file written before the rename restores a
mid-combat blocked state rather than losing it.

### What this fixes, and what it leaves

Fixed: the three boards above, on both damage steps, for a blocker
that died, was bounced, or was removed from combat by an effect; and a
blocked trampler whose blockers are gone now tramples over for its
full power (CR 702.19d/e).

Unchanged: the multi-blocker CR 510.1c assignment prompt. An attacker
with two or more live blockers still queues it, and a blocker that
dies while the prompt is open is the prompt's own validation problem,
not this record's.

Not attempted: "removed from combat" as a card-facing verb (#672), and
the CR 509.1c blocking REQUIREMENTS that Decision 15 sketches. Both
read this state when they land; neither writes it.

---

## Amendment (2026-09-18): combat lasts through the end of combat step (#785)

Adds the other end of the combat's lifetime. Decisions 1-26 stand;
this one moves a single call site.

Sprint S37 (combat correctness), tracked on
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rules

CR 511.1: the end of combat step has no turn-based action, and the
active player receives priority in it. CR 511.2: "at end of combat"
abilities trigger as the step BEGINS. CR 511.3: "as soon as the end of
combat step ends, all creatures, battles, and planeswalkers are
removed from combat."

`runStepEntryHooksLocked` called `clearCombatLocked` on ENTRY to
`end_combat`, so every attacker and blocker stopped being in combat
for the whole of the step the rules keep them in. The comment there
showed the clear had already been deferred once — from `combat_damage`,
to keep the client's arrows up through the damage step — and it had
stopped one step short of where the rules put it.

The cost was that **no creature was attacking during the end of combat
step at all**. Aetherize, Settle the Wreckage and Aetherspouts cast
there found nothing and did nothing. Desert ("{T}: this land deals 1
damage to target attacking creature. Activate only during the end of
combat step") had no legal target in the only step it can be
activated, which is why it was left out of #743. Goro-Goro, Disciple
of Ryusei's "activate only if you control an attacking modified
creature" was false there, against the printed card, and carried a
declared caveat saying so.

### Decision 27. The clear happens as the cursor LEAVES end_combat

`advanceCursorLocked` — the one seam every step transition goes
through — clears combat when the step it is leaving is
`StepEndCombat`, and `runStepEntryHooksLocked` loses its
`StepEndCombat` case entirely (the step has no turn-based action,
CR 511.1). One call site moves; nothing else about the clear changes.

**What still happens at the step's entry** is the step announcement,
so "at end of combat" triggers are harvested from `EventStepBegan`
with the creatures still in combat (CR 511.2 fires them as the step
begins, and CR 511.3 removes the creatures after). Legion Loyalty's
delayed trigger, scheduled `At: StepEndCombat`, is in the same
position and now exiles its myriad tokens while they are still
attacking — which is what a token exiled at end of combat is.

**The verbs keep their own clears.** `ClearCombat` (the sandbox verb),
`PassTurn` and the eliminated-seat rotation end a turn without the
cursor ever leaving `end_combat`, so each still calls
`clearCombatLocked` itself. #672's "remove from combat" verb and
#921's `removeFromCombatLocked` are per-permanent and untouched.

**No client change.** The combat arrows are drawn from the server's
`attacking_target` / `blocking_target` with no step gate
(`CombatArrows.svelte`), so they now come down when the cursor reaches
`postcombat_main` — which is the rules answer and the same behaviour
the deferral was protecting. [ADR 0053](0053-combat-damage-beats.md)'s
`keepArrowCache` is untouched: it governs the geometry cache of tiles
that have LEFT the battlefield, kept while a beat cue is still
playing, which is a different question from whether a live card's
arrow is drawn.

### What this fixes, and what it leaves

Fixed: every "attacking creature" reader in the catalog works in the
end of combat step — Aetherize (tested), Settle the Wreckage,
Aetherspouts, `b13AttackingCreaturesYouControl`, `b26AttackingCreatures`,
`AttackingCreature()`.

Two cards lose a caveat and become `full`, neither needing a line of
card code changed — which is the Darksteel Citadel posture paying off.
**Goro-Goro, Disciple of Ryusei**'s Dragon ability is activatable in
the step, as printed. **Desert** (#450) is the worked example: "{T}:
this land deals 1 damage to target attacking creature. Activate only
during the end of combat step" landed in roadmap batch 43 declared as
printed and unusable, because the one window the ability allows had no
attacking creature in it. It has one now, and batch 43's
`TestB43DesertPingsAnAttackerInTheEndOfCombatStep` is the assertion
that batch said was waiting for this fix.

Unchanged: the two combat damage steps, the blocked state (Decision 26)
and the declarations' announcements. They are all cleared by the same
`clearCombatLocked`, so they all now last exactly as long as the
combat does.

---

## Amendment (2026-09-23, [#1227](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1227)): an entry that puts a CARD onto the battlefield attacking, and an exported "unblocked attacker"

Ninjutsu (CR 702.49) is a hand activation, and [ADR 0020](0020-activated-abilities.md)'s
2026-09-23 amendment carries that half. The two halves that are COMBAT's are
here, because both are facts this ADR already owns — `announcedAttacks`
(Decision 25) and `blockedAttackers` (Decision 26).

### Context

Decision 25 named `announcedAttacks` as the record that keeps a permanent PUT
onto the battlefield attacking out of the declaration (CR 506.3c), and named
the two token entry points as the only things that could mint one. That was
true: `ZoneEntryOptions` carried `Controller`, `Tapped` and `FaceDown` and had
nowhere to say "attacking", so a CARD moved from a real zone took
`executeEntryToBattlefieldLocked`'s `default:` branch and arrived with
`AttackingTarget == uuid.Nil`. The CR 506.3c marking lived in the minted-token
branch alone.

Decision 26's `blockedAttackers` had the mirror-image gap: one reader
(`attackerBlockedLocked`), unexported, consulted by the combat damage steps and
by nothing in `internal/cards/effects`. A cost clause could not ask whether an
attacker was blocked, so "Return an unblocked attacker you control to hand"
could not be written at all.

### Decision 29: the attack rides the ENTRY EVENT, and both doors read it

`ZoneEntryOptions.Attacking uuid.UUID` is seeded onto
`ReplacementEvent.EntersAttacking` by `putOntoBattlefieldFromZoneLocked`,
exactly as `Tapped` is seeded onto `EntersTapped` and `FaceDown` onto
`FaceDown`. The reason is the one those two already give: the entry's ONE
settled record carries the fact, a replacement effect inspecting the entry can
see it, and a CR 616 resume that holds only the event still knows what the
entry was for.

The token door now carries the same field. `enterCreatedTokensLocked` copies the
minted token's own `AttackingTarget` onto the entry event it builds, so
`executeEntryToBattlefieldLocked` reads `ev.EntersAttacking` for a token and a
card alike and the minted-token branch has no combat code left in it. The token
object keeps its own `AttackingTarget` — that is what a replacement inspecting
the staged token reads, and what the copy is taken from — but the RULE is now
stated once.

**`DeclareAttackerWith` is not the route, and this is the load-bearing half.**
It refuses outside `StepDeclareAttackers`, it taps, it checks summoning sickness
and it emits `EventAttack`. CR 506.3c is explicit that a permanent put onto the
battlefield attacking was never declared as an attacker, so all four would be
wrong — and the fourth is the one that would be invisible until an Adeline
trigger fired off a ninja.

### Decision 30: one marking function, three facts, and #1218's fourth exit

`stampEntryAttackerLocked(id, defender)` (attackers.go) is that one place. It
stamps `Card.AttackingTarget`, marks the permanent announced
(`noteAttackAnnouncedLocked` — CR 506.3c itself), and drops the layer cache.

The third is new and it was a real hole. #1218 gave
`StaticAbility.DependsOnAttackingStatus` three bumps: the `EventAttack` arm in
the layer listener, plus `invalidateLayersForAttackChangeLocked` at the two
exits that have no event of their own (a control change removing a permanent
from combat, and combat ending). An ENTRY is the fourth, and neither door had
it — a Parhelion II Angel became an attacking creature with no event naming it,
so an Ohran Frostfang reading "attacking creature" kept the stale answer until
something unrelated invalidated. Making the marking one function is what makes
that a one-line fix for both doors instead of two.

A `defender` that is no longer attackable (an eliminated seat, a planeswalker
that died while the ability was on the stack) leaves the permanent on the
battlefield NOT attacking rather than erroring. That is
`CreateTokensAttackingForEffect`'s existing posture — the effect has resolved
and the body is the part that can still be delivered — said once for both doors.

### Decision 31: `UnblockedAttackerForEffect` is CR 509.1h plus the step plus the staged block

The exported reader is not a getter on `blockedAttackers`. It answers the
question a cost clause actually asks, and it takes three facts to answer:

1. **Attacking** — `Card.AttackingTarget` is set. Removal from combat and the
   end of combat both clear it.
2. **The cursor is at declare blockers or later in this combat.** "Unblocked"
   is not a property an attacker has beforehand: CR 509.1h decides it as PART
   of the declaration, which is why the Gatherer ruling on Ninja of the Deep
   Hours says a ninjutsu ability can be activated only once blockers have been
   declared. Without this clause the blocked record is simply empty in the
   declare-attackers step and every attacker would read as unblocked — ninjutsu
   would become a "swing and always get the best creature back" ability.
3. **Nothing is blocking it**, which is two reads rather than one. The blocked
   RECORD (Decision 26 — the fact that outlives a blocker that has since died),
   AND a block that is staged and not yet announced. The second matters because
   `DeclareBlocker` only stages the pairing and the lock-in runs at the next
   priority boundary (Decision 27): in that window the record is still empty,
   and an attacker with a blocker already pointed at it must not read as
   unblocked.

**The sandbox simplification is inherited whole and is named rather than
papered over.** Nothing in this engine's step machinery marks the
declare-blockers turn-based action COMPLETE — `blockers.go`'s file header has
said so since #328 — so an attacker at the top of the step, before the
defending seat has clicked anything, reads as unblocked. That is a window in
which ninjutsu is available a beat early. It is never a window in which it is
available after the defender has blocked, which is the direction that would
matter. *Closed by #1279 (Decision 38): the declaration now has a completion
point per defending player, and the reader waits for it.*

### What this does NOT decide

- **A generic "put onto the battlefield blocking".** CR 509.1 has no such
  entry and no printed card asks for one; `TokenEntryOptions` has no blocking
  field either. Brimaz's Cat is created attacking on one branch and created
  plain on the other.
- **Commander ninjutsu** (CR 702.49c), whose entry may also come from the
  COMMAND ZONE. `putOntoBattlefieldFromZoneLocked` is generic in its source
  zone, so the entry itself would work; what is unexamined is the commander
  bookkeeping around a command-zone exit that is not a cast. See ADR 0020's
  amendment. *Shipped by #1278 (ADR 0020's 2026-09-24 amendment): the entry
  above is used unchanged, from the command zone.*

---

## Amendment (2026-09-23, [#1317](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1317), [#1329](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1329)): ending the combat phase, and reselecting an attack

Two effects that reach into a combat already under way, both found by the
*Aang is so flashy* deck triage (tracker
[#1306](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1306)). Decisions
1-31 stand. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880); the phase
skip is turn machinery too, tracker
[#884](https://github.com/krakenhavoc/cmd_and_ctrl/issues/884). CR numbers
checked against the pinned edition (`MagicCompRules 20260819.txt`).

### Decision 32: `EndCombatPhaseForEffect` is CR 724.2 in order, and 724.2c is folded

`server/internal/game/end_combat.go`. One printed card does this (CR 724.2
names it: Mandate of Peace), and the rule is a fixed procedure, so the verb
is the procedure:

1. **724.2g first:** outside the combat phase (`PhaseOf(step) != PhaseCombat`)
   it returns having done nothing.
2. **724.2a:** `PendingTriggers` is emptied. That queue *is* "triggered but
   not yet put onto the stack". A trigger that fires during the steps below
   lands on it afresh and is drained in the postcombat main phase, which is
   724.2f.
3. **724.2b:** every object on the stack is exiled, the resolving one
   included. Spells go through the shared stack-exit door,
   `exitSpellFromStackLocked(id, nil, ZoneExile, false)`, which retires the
   `StackMeta` record with the card (`DropStackMeta`). That is the door
   [#1318](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1318) is about:
   a plain exile route leaves the record behind and wedges the table. #1318's
   exported "exile target spell" had not merged when this landed, so this
   uses the same unexported door directly; the two are one door and do not
   conflict. The **resolving** spell has no `StackMeta` entry any more (the
   resolution frame took it before `OnResolve`), so it is found through the
   #920 resolving slot and routed with the same zone route; the frame then
   finds it gone and routes nothing (#489's `spellMovedItselfLocked`). A
   **copy** ceases to exist at once — 724.2b says an object "not represented
   by a card" ceases to exist at the next SBA check, and no zone this engine
   has can hold one. **Ability items** are deleted, exactly as CR 800.4a's
   stack cleanup deletes them: exiled, not countered, so no
   `EventCounterSpell` and nothing watching counters fires. A commander's exit
   can pause on the CR 903.9 prompt; it then sits on the stack under its
   prompt exactly as a paused counter does, and the prompt gates the table.
4. **724.2c is folded into the check that follows.** The verb only runs inside
   a resolution, and the resolution frame runs the SBA + trigger loop the
   moment it returns, with nobody having received priority in between. A
   check here would need an SBA pass that neither drains triggers nor moves a
   departed active player's turn on, and what it would buy is SBAs taken
   before the phase jump rather than after it — observable only as a
   trigger's slot in one APNAP drain that happens either way.
5. **724.2d:** `clearCombatLocked`, then the cursor walks forward through
   `advanceCursorLocked` — the seam every transition takes (Decision 27) —
   **without** running the entry hooks of the steps it passes, and the
   postcombat main phase is entered through `runStepEntryHooksLocked` like any
   other step. The engine has no "until end of combat" duration (a grep finds
   none), so that clause has nothing to expire today.
6. **724.2e falls out of 5:** the end of combat step is never entered, so it
   is never announced and nothing harvested off `EventStepBegan{end_combat}`
   fires. A CR 603.7 delayed trigger scheduled `At: StepEndCombat` is not
   drained either; it stays queued for the next end of combat step that
   begins.

It must be the **last** instruction of the effect that calls it, because it
exiles that effect's own object. On Mandate of Peace it is.

The resolution frame needed no change. `passPriorityLocked` resolves, runs
state checks and gives the active player priority — in whatever step the
cursor is now in, which is the postcombat main phase. `AdvanceStep`'s CR 117.4
drive sees the step change and stops (`driveStepEnded`).

### Decision 33: reselecting an attack writes `AttackingTarget` and nothing else

`server/internal/game/attack_reselect.go`. CR 508.7 has four clauses that
matter here; three of them are about what does **not** happen, and they are
the reason this is not `DeclareAttackerWith`:

- **508.7a** — not removed from combat, not "attacked a second time". No
  `EventAttack`, so no "whenever ~ attacks" trigger and no second Adeline
  batch; `announcedAttacks` (Decision 23) keeps the creature, so a later
  lock-in has nothing to announce; `blockedAttackers` (Decision 26) is
  untouched, so a blocked creature stays blocked by the same blockers. The
  second sentence — "still considered to have attacked the player … chosen as
  it was declared" — holds for free: the declaration's triggers were harvested
  at the lock-in, off the defender it was declared against.
- **508.7b** — no requirements or restrictions: no summoning-sickness,
  defender or tapped check, no tap, and no Propaganda tax (ADR 0080 charges
  the DECLARATION, which this is not).
- **508.7c** — the new target is checked with `canAttackTargetLocked`
  against the **attacking creature's** controller — the same function the
  declaration uses, because 508.7c and CR 506.2 name the same set. A
  defending player flashing in Misleading Signpost can push the attack onto
  any other opponent of the attacker, never back onto the attacker's side.
- **508.7d** does not apply: CR 903.2 makes Commander's default multiplayer
  setup Free-for-All with the attack multiple players option, which is the
  only setup this engine plays.

A creature that is only **staged** (declared by click, not yet locked in) is
refused with `ErrNotAttacking`: the declaration is still the active player's
to change, and a reselection landing before the lock-in would make the lock-in
announce the reselected defender, which 508.7a forbids. No effect can resolve
in that window, so the refusal only reaches a caller that is not one.

Everything downstream reads `AttackingTarget` live and follows with no change:
the new defender's creatures are the ones the block option generator
(Decision 14) offers, and an unblocked creature's damage goes to the new
target (CR 510.1b). The layer cache is dropped, as #1218 does at every
attack-status change with no event of its own.

**The prompt is the engine's**, `QueueReselectAttackForEffect`, and it is an
ordinary `option_pick`: "Keep attacking <current>" first — the "you may", and
the branch the enumerator marks always-legal — then every other legal target,
a seat as a seat option and a planeswalker or battle as a card option. Its
answer is read off the **option picked**, not an index into a captured list,
through a third continuation beside #994's `thenSeat`: `thenSubject` hands the
frame the option's seat, else its first card, else `uuid.Nil`. #994's hazard is
real here — a seat that concedes while the question is open is pruned off it
and renumbers the options after it — and an index frame would move the attack
onto the wrong player. The picked target is re-validated by the verb, so an
answer the board has since made illegal changes nothing. No wire change:
`option_pick` already carries `Player` and `Cards` per option.

The trigger condition ("when this enters during the declare attackers step")
and the per-creature chaining (Windshaper Planetar) are catalog-side, in
`effects/attack_reselect.go`.

### What this does NOT decide

- **"Your opponents can't cast spells this turn"**, Mandate of Peace's other
  sentence, is a cast restriction created by a resolving spell with a
  duration — [#1316](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1316),
  a separate PR. The card ships `caveats` until it lands.
- **Extra combat phases.** "The next phase, usually the postcombat main phase"
  is always the postcombat main phase here, because the turn has one combat
  (the "Extra combat and main phases" seam row).
- **A trigger already parked on a prompt** — a "you may" yes/no or a
  pick_target queued by the harvester during the same resolution, before the
  process began — is not withdrawn by 724.2a. It cannot exist in practice (an
  open prompt stops priority, so nothing resolves under one), and the only
  way to reach it is a trigger off Mandate of Peace's own resolution event.
- **Capricopian** ("only the player this creature is attacking may activate
  this ability") needs an activator that is not the controller, which
  `ActivatedAbility` has no shape for. Its reselect half would work unchanged.

## Amendment (2026-09-23, [#1339](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1339)): a creature blocks only what its controller is defending against

Found while testing #1329's reselect. `DeclareBlockers` took a pairing whose
blocker belonged to a player who was **not** defending against that attacker:
at a four-seat table, seat 1's 1/1 could block the 3/3 attacking seat 2, and
seat 2 took nothing. Decisions 1-33 stand. Sprint S37 (combat correctness),
tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880). CR
numbers checked against the pinned edition (`MagicCompRules 20260819.txt`).

The rule is CR 802.4a — "A defending player can block only with creatures
they control. Those creatures can block only creatures attacking that player,
a planeswalker that player controls, or a battle that player protects" — with
CR 509.1a saying the same thing for one defending player. Commander plays the
attack multiple players option (CR 903.2), so there are up to three defending
players in every combat this engine runs.

### Decision 34: the declaration checks the defending player, and the generator was already right

**The check.** `checkBlockDeclarationLocked` (Decision 13's validator) gains
one per-entry check, `blockDefenderRefusalLocked`
(`server/internal/game/block_declaration.go`), run before the CR 509.1b pair
check: the blocker's controller must equal
`defendingPlayerForAttackLocked(attacker.AttackingTarget)` — the player
attacked, the planeswalker's **controller**, or the battle's **protector**
(CR 310.9d). That is the same function `blockOptionsLocked` has always used
to decide which attackers a seat is offered (Decision 14), so the verb, the
enumerator and the #328 auto-pass signal now give one answer, which is
Decision 13's "the engine never holds a block it would refuse" restored in the
one direction it had been broken.

**Not in `BlockPairRefusalLocked`.** That function is the per-pair CR 509.1b
question about two creatures, and its contract already says "who controls the
blocker" is the declaration's business. Its other callers restrict the blocker
set to the defending seat before they ask it. Putting the defender check there
would make the enumerator ask it twice and change nothing.

**The refusal** is the reserved token `not_defending` (Decision 8's list),
claimed here: `BlockReasonNotDefending`, returned only by the declaration
verbs, never by a pair query — the same shape as the two count reasons. The
sentence says where the attacker **is** pointed, because that is what tells
the player whose creatures could block it: "Grizzly Bears is attacking P3, so
only P3 can block it", "…is attacking Jace, a planeswalker P4 controls, …",
"…is attacking Invasion of Ixalan, a battle P3 protects, …". `BlockRefusedError`
gains `TargetKind` and `TargetName` to carry the permanent.

**An attacker with no defending player cannot be blocked.** Two shapes reach
that: a creature not attacking at all, and one attacking a planeswalker or
battle that has left the battlefield (CR 506.4c). The generator never offered
either; the verb now refuses both with `not_defending` ("… isn't attacking
anything, so no one can block it."). The first ends the sandbox's
"pre-emptive block", which the old doc comment on `DeclareBlockers` promised
and one test (`TestClearCombatForgetsBlockAnnouncements`) leaned on — it now
re-points the attacker before its second block, which is what "next combat"
means. The second is **weaker than printed** for the defender: CR 506.4c says
such a creature "may be blocked", and in a multiplayer game the natural reading
(CR 802.2a's last-known defender) is the walker's former controller. The engine
keeps no record of that player once the walker is gone, so nobody may block it
— the answer the generator gave before this change too. Filed as
[#1364](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1364) rather than widened here.

**A standing pairing is not re-judged.** The check is skipped when the pairing
is already in the declaration's `base`. CR 508.7a and 509.1h: an attacker
reselected onto another player after it was blocked (#1329, Decision 33) stays
blocked by the same creatures, and a declaration that repeats that pairing —
alone, or inside a set beside a new pairing — must not be refused for a block
the rules say is still standing. A **new** pairing from the old defender is
refused; the new defender's is accepted.

**The wire and the client.** The view stamps `defending_player` on every
attacking card (`stampCombatTargets`, `server/internal/protocol/view.go`),
from the same function, and omits it when there is none. The client's block
pickers — the card menu's "Declare blocker" rows, the panel and seat-summary
click-to-block, and the canvas's block-mode gate — read it through
`defendingPlayerOf` / `attackersDefendedBy` (`client/src/lib/attackTargets.ts`),
so none of them offers a block the server refuses, and the click paths now
offer the attacks on a planeswalker the viewer controls or a battle they
protect, which they missed before. The client does not re-derive who defends a
battle (ADR 0045 §6's posture, applied to the defender): a frame that predates
the field falls back to a player attack's target and to nothing otherwise.

### What this does NOT decide

- **CR 506.4c's "it may be blocked"** for an attacker whose planeswalker or
  battle has left: see above. It needs the last-known defending player
  recorded when the permanent leaves ([#1364](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1364)).
  *Closed by the amendment below, Decision 35.*
- **CR 506.3e**, a creature put onto the battlefield blocking an attacker that
  is not attacking its controller: the engine has no "enters blocking" path
  yet, so there is nothing to gate.
- **CR 802.4's APNAP order of declarations** — each defending player declaring
  all of their blocks in turn — is still not modelled: every defending seat
  declares during the one declare-blockers window, and the lock-in (Decision
  19) announces the whole table's blocks at once. Legality does not depend on
  the order (CR 802.4b: a defending player's blocks are judged ignoring the
  attackers aimed at other players), which is why this check is enough.

## Amendment (2026-09-23, [#1364](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1364)): an attacker whose planeswalker or battle has left may still be blocked

Decision 34 left one shape weaker than printed on purpose: a creature attacking
a planeswalker or battle that has left combat could be blocked by nobody,
because the engine could not say who had been defending it. This closes it.
Decisions 1-34 stand. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880). CR numbers
checked against the pinned edition (`MagicCompRules 20260819.txt`).

### The rules

- **CR 506.4c** — "If a creature is attacking a planeswalker or battle,
  removing that planeswalker or battle from combat doesn't remove that
  creature from combat. It continues to be an attacking creature, although it
  is not attacking any player, planeswalker, or battle. It may be blocked. If
  it is unblocked, it will deal no combat damage."
- **CR 802.2a** — the defending player of such a creature is the player it was
  attacking, the controller of the planeswalker, or the protector of the battle
  it was attacking **before that permanent was removed from combat**.
- **CR 802.4a** (Decision 34) — only that player's creatures may block it.

### Decision 35: the defending player is recorded when the attack is pointed, and only the block path reads it

**The record.** `Game.attackDefenders`, attacker → defending player, written
by one helper, `setAttackTargetLocked` (`server/internal/game/attack_target.go`),
which every write that makes a creature attack something now goes through:
the two declaration verbs (`DeclareAttackerWith`, `DeclareAttackersWith`), the
CR 506.3c entry door (`stampEntryAttackerLocked` — ninjutsu, tokens created
attacking) and the CR 508.7 reselect (`ReselectAttackTargetForEffect`, #1343).
It stores `defendingPlayerForAttackLocked(target)` as it resolves at that
moment. A target with no defending player drops the row rather than keeping an
older one, so the record always describes the attack the creature is making.

**Why at pointing time, not when the permanent leaves.** CR 802.2a wants the
defender "before it was removed from combat", and CR 506.4 removes an attacked
planeswalker or battle from combat on every change that could alter that
answer — leaving the battlefield, phasing out, a control change, ceasing to be
a planeswalker or battle. So the defender at the last pointing IS the defender
at removal, and there is no exit hook to keep in sync with every door a
permanent can leave through (the battlefield exit, phasing, a type change that
is only a layer result). The one engine gap this leans on is noted below.

**The read.** `defendingPlayerForAttackerLocked(attacker)` returns the live
`defendingPlayerForAttackLocked` answer while the target resolves and the
recorded player once it does not — unless that player has left the game
(CR 800.4a). It replaces the live read at **every block-side caller and no
other**:

| Caller | File |
|---|---|
| the one option generator (Decision 14), and so the #328 signal | `block_declaration.go` `blockOptionsLocked` |
| the declaration's defender check (Decision 34) | `block_declaration.go` `blockDefenderRefusalLocked` |
| the refusal's `Defender` | `block_legality.go` `blockRefusedErrorLocked` |
| landwalk's "defending player controls a land" (CR 702.14c) | `landwalk.go` `landwalkBlockingLandLocked` |
| the enumerator's pre-filter | `legal/combat.go`, via `DefendingPlayerForAttackerForEffect` |
| the wire's `defending_player` | `protocol/view.go` `stampCombatTargets` |

Combat damage keeps its live read (`dealCombatDamageToAttackTargetLocked`), so
an unblocked creature whose target left still deals its damage to nothing
(CR 506.4c, 510.1b). The card-side "is this creature attacking you" readers
(`b17AttackersAllAvoid`, Horn of the Mark, the opponent-politics helpers) keep
theirs too: such a creature "is not attacking any player", and the fallback
would make it one.

**The refusal sentence.** `not_defending` for such an attacker says why the
player may be surprised: "Grizzly Bears is still attacking, though what it
attacked is gone, so only P3 can block it." (`TargetKind` is
`AttackTargetNone` with a `Defender` set — the new shape.)

**Lifetime.** Combat-scoped, like `announcedAttacks` (Decision 23): cleared by
`clearCombatLocked`, dropped per object by `removeFromCombatLocked`,
`forgetCombatRecordLocked` (phasing) and `forgetPerObjectTurnStateLocked` (the
battlefield exit), and carried by `Clone` / `RestoreFrom` and the persisted
snapshot (`attackDefenders`, omitempty — a file written before it restores
empty, which is the old behaviour until combat ends; no schema bump).

**The wire and the client.** No new field. `defending_player` is now present
on such an attacker, with `attacking_target_kind` absent; the client's block
pickers already read `defending_player` first (`defendingPlayerOf`), so they
offer the block with no code change beyond the comments and a test.

### What this does NOT decide

- **A control change of an attacked planeswalker** (or a protector change of
  a battle) mid-combat. CR 506.4 removes that permanent from combat, but the
  engine does not: the live read keeps resolving it, now to the new
  controller. That is a separate gap in removal-from-combat, not in this
  record, and the record would give the right answer the day the removal is
  modelled ([#1376](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1376)).
  *Closed by the amendment below, Decision 36* (the control-change half; the
  engine has no path that changes a battle's protector mid-game).
- **A planeswalker that phases back in** in the same combat still resolves
  live as the attack's target — the same removal-from-combat gap (#1376).
  *Closed by the amendment below, Decision 36.*
- **The bot's pressure estimate** (`aiseat/heuristic` `decideBlock`) counts
  only attacks aimed at its seat as incoming damage, which is right for such a
  creature (it deals none). The block moves themselves come from the
  enumerator, so a bot is offered and may take the block.

## Amendment (2026-09-24, [#1376](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1376)): an attacked planeswalker or battle that changes control or phases out leaves combat

Decision 35 recorded who was defending an attack so that the block path could
name that player once the attacked permanent had gone. It left the other half
of CR 506.4 open: an attacked planeswalker or battle that is removed from
combat **without leaving the battlefield** stayed in combat, because nothing
touched the creatures attacking it. This closes it. Decisions 1-35 stand.
Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880). CR numbers
checked against the pinned edition (`MagicCompRules 20260819.txt`).

### The rules

- **CR 506.4** — a permanent is removed from combat if it leaves the
  battlefield, **if its controller changes, if it phases out**, if an effect
  specifically removes it from combat, if it is a planeswalker that stops being
  a planeswalker or a battle that stops being a battle, or if it is an
  attacking or blocking creature that regenerates or stops being a creature.
  A planeswalker or battle removed from combat stops being attacked.
- **CR 506.4c** (Decision 35) — the creatures attacking it keep attacking,
  attack nothing, may be blocked, and deal no combat damage if unblocked.
- **CR 802.2a** (Decision 35) — the player who may block them is the one
  defending before the removal.
- **CR 701.19a** — a regenerating permanent is removed from combat only "if
  it's an attacking or blocking creature".

### Decision 36: the attackers are re-pointed at a reserved id that names nothing

**The shape.** When an attacked planeswalker or battle is removed from combat
and stays on the battlefield, every ANNOUNCED creature attacking it has its
`Card.AttackingTarget` rewritten to `game.AttackingNothing`, the reserved id
`00000000-0000-0000-0000-000000000506`. One helper does it,
`removeAttackedFromCombatLocked` (`server/internal/game/attack_target.go`),
called from the two removal doors that keep the permanent on the battlefield:

| Door | Call site |
|---|---|
| a control change (layer 2 materialised, CR 613.1b) | `materialiseControlLocked` (`layers.go`), right after the stolen permanent's own `removeFromCombatLocked` |
| phasing out (CR 702.26b) | `phaseOutLocked` (`phasing.go`), after the batch has moved and before the events |

The attackers change in nothing else. They stay announced (they attacked),
stay blocked or unblocked (Decision 26), and keep their
`Game.attackDefenders` row — which is why the helper writes the field directly
rather than through `setAttackTargetLocked`, whose nil-defender arm would drop
the row Decision 35 exists to keep.

**Why a sentinel rather than a flag beside the walker's id.** A creature
attacking nothing has to satisfy two families of readers at once:

- every "is this creature attacking" test, `AttackingTarget != uuid.Nil` —
  the bulk of the field's ~140 non-test reads, across the engine, the enumerator, the view, the
  bots and the catalog — must still say yes (CR 506.4c: "it continues to be an
  attacking creature");
- every reader that RESOLVES the target — combat damage
  (`dealCombatDamageToAttackTargetLocked`), the card-side "attacking you"
  readers, the view's `attacking_target_kind`, the reselect label, the bot's
  per-defender tallies — must find nothing.

An id that names no seat and no card satisfies both with no edit at any
reader. It is also exactly the state a creature whose walker DIED has been in
since S27 (its target is an instance id no longer on the battlefield), which is
the state Decision 35's block fallback already handles — so blocking needed no
change at all: the live read resolves nothing, and
`defendingPlayerForAttackerLocked` falls back to the recorded defender. A flag
beside a still-live walker id would have had to be consulted by every
resolving reader, and one that forgot would deal the damage — the failure this
issue is about. The value is a version-0 uuid, so it cannot collide with a
seat or instance id (both `uuid.New`, version 4).

**Why not the walker's id left as it was.** It still resolves: under a control
change to the new controller (who is then "being attacked" and takes the
walker's damage), and after a phase-in to the walker again. Phasing out alone
already stopped the damage while the walker was out of the battlefield slice
(ADR 0084); the rewrite is what stops it resuming.

**Only announced attackers.** A creature merely staged in the
declare-attackers step (Decision 22) is not in combat yet, and its declaration
is still the active player's to change — the reselect verb refuses it for the
same reason (Decision 33). A staged attack on a walker that changes control
keeps naming the walker.

**Not inside `removeFromCombatLocked`.** Its other caller is regeneration,
and CR 701.19a removes a regenerating permanent from combat only if it is an
attacking or blocking creature. An attacked planeswalker that is also a
creature (an animated Gideon) and regenerates stays attacked, and still takes
the damage.

**Lifetime, undo and restore.** Nothing new to carry: the sentinel is an
ordinary value of a field that `Clone`, `RestoreFrom` and the persisted
snapshot already carry, and `clearCombatLocked` wipes it with every other
`AttackingTarget` when combat ends.

**The wire.** No new field. Such an attacker ships `attacking_target` set to
the reserved id (so every client check for "is attacking" still holds), no
`attacking_target_kind`, and `defending_player` naming the seat that was
defending before the removal. The client's combat arrows find no seat for the
id and draw nothing, as they already did for a walker that died.

### Tests

`server/internal/game/attacked_leaves_combat_test.go`: a walker stolen by the
attacking player (blocks by the former controller; bystander refused; no
damage), a walker stolen by a third player (no loyalty lost, no life lost), a
battle stolen mid-combat (the protector blocks; the old and new controllers
are refused; no defense lost), a walker that phases out and back in (blocks,
no damage), a staged attack left alone, a regenerating walker-creature that
stays attacked, and the clone / undo (`RestoreFrom`) / persisted-snapshot
round trip. `legal/block_defender_lki_test.go`
`TestBlockMovesOfferAnAttackerWhoseWalkerWasStolen` (the enumerator and
`actions.Dispatch` agree); `protocol/defender_lki_view_test.go`
`TestAttackerWhoseWalkerWasStolenAttacksNothingOnTheWire`.

### What this does NOT decide

- **A planeswalker or battle that stops being one and becomes one again
  inside one combat** (CR 506.4's type clause). While it is not a planeswalker
  the live read already resolves it to nothing; only the return is wrong,
  and no catalogued card produces it. It would need a type-delta hook in the
  layer pass. Filed as [#1387](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1387).
  *Closed by the amendment below, Decision 37.*
- **A battle's protector changing mid-combat.** The engine sets
  `ProtectorPlayerID` only when the battle enters (`battle.go`), so there is
  no path to hook.
- **Ninjutsu from an attacker that attacks nothing.** `stampEntryAttackerLocked`
  hands the ninja the returned creature's target; a target that resolves to
  nothing leaves the ninja on the battlefield not attacking, as it already did
  for a walker that died. Unchanged here.

## Amendment (2026-09-24, [#1387](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1387)): an attacked planeswalker or battle that stops being one leaves combat for good

Decision 36 closed the control-change and phasing clauses of CR 506.4 and left
the type clause open. This closes it. Decisions 1-36 stand. Sprint S37 (combat
correctness), tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).
CR numbers checked against the pinned edition (`MagicCompRules 20260819.txt`).

### The rules

- **CR 506.4** — a permanent is removed from combat "if it is a planeswalker
  that stops being a planeswalker or a battle that stops being a battle".
- **CR 506.4c** (Decisions 35-36) — its attackers keep attacking, attack
  nothing, may be blocked by the player defending before the removal
  (CR 802.2a), and deal no combat damage if unblocked.

The removal is a one-way event. Nothing in CR 506 puts a permanent back into
combat when its type comes back, so a walker that is a planeswalker again later
in the same combat is not attacked.

### What was wrong

`classifyAttackTargetLocked` reads effective types, so while the permanent was
not a planeswalker or battle its attackers already resolved to nothing. The
wrong part was the return: when the type-changing effect ended inside the same
combat (an "until end of turn" effect cannot end before cleanup, but a "for as
long as" one can, CR 611.2b), the attackers still named the permanent, resolved
to it again, and dealt it their damage.

### Decision 37: the layer recompute is the type-change door

**The shape.** `recomputeLayersLocked` (`server/internal/game/layers.go`) calls
`removeTypeLostAttackTargetsLocked` (`server/internal/game/attack_target.go`)
once per pass. It walks the announced attackers, takes each distinct target
that resolves to a battlefield permanent, and hands any that the pass left as
neither a planeswalker nor a battle to `removeAttackedFromCombatLocked`, the
Decision 36 helper. The attackers are re-pointed at `game.AttackingNothing` at
the moment of loss, so a later pass that restores the type finds nothing
naming the permanent. The third row of Decision 36's door table:

| Door | Call site |
|---|---|
| the permanent stopped being a planeswalker or battle (layer 4, CR 613.1d) | `recomputeLayersLocked` (`layers.go`), after the layer pass and the `lastResolvedVersion` store |

**Why the recompute, and not a before/after type diff.** The layer pass is the
only place an effective type changes, and every type change bumps the layer
version, so the recompute is guaranteed to run between a loss and any reader
that could see it. What the check needs is the post-pass state and nothing
else: an attacked permanent that is not a planeswalker or battle NOW was one
when it was attacked (the declaration verbs refuse anything else), so it has
stopped being one. No "before" snapshot of the types is kept, which is one
fewer thing to carry through `Clone`.

**Why this is cheap.** Outside combat `announcedAttacks` is empty and the call
returns at once. Inside combat it looks only at what announced attackers name:
a seat, the sentinel, or an id that no longer resolves costs a lookup and
nothing else, and each attacked permanent is classified once however many
creatures attack it. No per-card work is added to the pass itself.

**After the store, unlike the control-change door.** The rewrite bumps the
layer version when an attacking-status static is live
(`invalidateLayersForAttackChangeLocked`). A bump made before
`lastResolvedVersion.Store` would be swallowed by it; made after, it asks for
one more pass, which rewrites nothing (the rewrite changes no type) and
settles. `materialiseControlLocked` still calls the helper before the store;
no attacking-status static reads the attack's target today (Ohran Frostfang
reads only "is attacking"), so that ordering is harmless there.

**What a permanent that merely GAINS a type does.** Nothing. An animated
walker (Planeswalker Creature) or an artifact battle is still a planeswalker or
battle and stays attacked.

**Only announced attackers**, as in Decision 36: a staged declaration at a
walker that loses its type is still the active player's to change.

**A pass that never sees the loss.** The check reads the state each pass
produces. A type removed and restored between two recomputes, with no reader
in between, is never observed as lost — but then no reader ever saw the
permanent as anything but a planeswalker either, so no player could have acted
on the loss. Any board read in between (a snapshot, a legality check, combat
damage) forces the pass that sees it.

**Lifetime, undo and restore.** Nothing new to carry, for the reasons in
Decision 36: the rewrite is an ordinary value of `AttackingTarget`. A clone
taken before the loss restores the original attack.

**The wire.** Unchanged from Decision 36.

### Tests

`server/internal/game/attacked_loses_type_test.go`: a walker that loses its
type and gets it back before damage (both attackers attack nothing; the
walker's controller blocks and a bystander is refused; no loyalty or life
lost), the same for a battle (its protector blocks, the controller is refused,
no defense lost), a walker that gains the creature type and a battle that
gains the artifact type (both stay attacked and take the damage), a staged
attack left alone, and the undo round trip (a clone from before the loss
restores the attack and the walker takes the damage; a clone, undo and
persisted restore from after it keep the attackers attacking nothing).

### What this does NOT decide

- **A card that produces this.** No catalogued card removes the planeswalker
  or battle type from a permanent, so the tests build the effect from a
  floating layer-4 static. No proof cards.
- **The control-change door's ordering** relative to the store, discussed
  above. Left as it is.

---

## Amendment (2026-09-24, [#1279](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1279)): the block declaration gets a completion point

Decisions 1-37 stand; Decision 31's declared simplification is closed by this
one. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### Context

CR 509.1 makes declaring blockers one turn-based action, taken as the step
begins and before anyone receives priority. This engine has always kept the
sandbox's shape instead: entering `declare_blockers` hands the ACTIVE player
priority, and a defender's `declare_blocker(s)` is a verb accepted while that
window is open (#328). #830 moved the announcement to a lock-in at the first
priority boundary, and Decisions 26 and 31 built on it.

What none of that had was a moment at which a defender's declaration is
DONE. `Game.blockedAttackers` was empty at the top of the step for two
reasons that look the same — the defender decided not to block, or has not
been asked — so every reader that cared had to guess:

- **Ninjutsu** (Decision 31) read an attacker as unblocked the instant the step
  began, before the defender had clicked anything — "a beat early".
- **"Becomes blocked"** was announced at whichever priority boundary came first
  after the click, so a trick the active player cast in the step locked in a
  defender's half-made declaration.
- **"Whenever ~ attacks and isn't blocked"** (CR 509.3) had no moment to fire
  on at all, so every card printing it was left out.
- **The #328 auto-pass guard** (`block_decision_seats`) kept stopping a
  defender who had already declared, every time priority came back to them in
  the step, for as long as they had an untapped creature at home.
- **The bot's block grace** held the active bot's pass while any defender
  "still had a legal block", which a defender keeping a creature home always
  does, so it sat out the whole grace.
- **The client** had no way for a defender to say "done" without holding
  priority.

### Decision 38: a completion point per defending player

**State.** `Game.blocksDeclared map[uuid.UUID]bool` — the defending players
whose declaration is complete this combat (`server/internal/game/block_completion.go`).
Cleared by `clearBlockStateLocked` with the rest of combat; carried by
Clone / RestoreFrom and the persisted snapshot (`blocksDeclared`, additive, no
schema bump — a file written before it restores every defender as pending,
which is the conservative direction).

**Status.** `BlockDeclarationStatusOf(seat)` answers `none` (not defending, or
not in the combat steps from declare blockers on), `pending` or `declared`. A
defending player is one some attacker's attack is defended by, through the
same `defendingPlayerForAttackerLocked` read the verb and the option generator
use (Decisions 34-35), so "who declares blockers" has one answer.

**The four completion points.** A defender's declaration completes:

1. **as the step begins, when they have no legal block** —
   `autoCompleteBlockDeclarationsLocked`, a new `StepDeclareBlockers` case in
   the step-entry hook. "Declared, none", with nothing to ask;
2. **when they send `finish_blocks`** (`Game.FinishBlocks`, player-scoped, NOT
   priority-gated — a defender does not hold priority while the active player
   does, the reason `declare_blocker` is not either);
3. **when they pass priority in the step** — how a table that blocks by hand
   has always said "done", and still does;
4. **as the cursor leaves the step** with them still pending — the priority
   wrap and `AdvanceStep` complete everyone left, as whatever is staged, because
   the step cannot end on an unfinished turn-based action.

**Completing announces.** `completeBlockDeclarationLocked` marks the defender,
runs the #830 lock-in — which now announces only blocks whose controller's
declaration is complete — and then emits **`EventBlockersDeclared`** (Actor =
the defender, Amount = how many creatures they blocked with, 0 for "declared,
none"). One per defender per combat, after their `EventBlock` /
`EventBecomesBlocked` in the same batch, so the blocked record is written
before anything reading the new event asks it.

**The active player gets priority back.** When a completion by (2) or (3) is
the LAST one pending, the whole CR 509.1 action is over: state-based actions
and the trigger drain run and the ACTIVE player receives priority
(CR 509.2 / 117.3a). Concretely, a two-player step now runs: active player
passes (before blocks — the sandbox still allows it), defender blocks and
passes, **active player has priority again**, both pass, the step ends. Before,
the defender's pass wrapped and ended the step, and the attacker never had a
window after blockers — the window ninjutsu is activated in. Completion points
(1) and (4) do not move priority: at (1) the active player already holds it,
and (4) is the step ending.

**What stays permissive.** `declare_blocker(s)` is NOT refused after the
seat's declaration completes. A table that blocks by hand and passed a beat
early can still put the block down (it is announced at the next boundary,
#830's "a late block announces its own block"), and every test and client that
blocks without finishing keeps working. What changes is that nothing OFFERS a
block after completion: `blockOptionsLocked` answers empty for a declared
defender, so the enumerator, the bot and the #328 signal stop asking. This is
a sandbox allowance, not a rule, and a manual late block on a ninja that
entered attacking after the declaration is exactly as possible as it was.

### Decision 39: which consumers change

| Consumer | Before | After |
|---|---|---|
| `UnblockedAttackerForEffect` (ninjutsu's cost, Decision 31) | attacking, step, nothing blocking | the same **plus the attacker's defending player has declared**; while they are pending the attacker is neither blocked nor unblocked |
| "becomes blocked" / "blocks" (`EventBecomesBlocked`, `EventBlock` — afflict, Cyberman Patrol, Grazilaxx) | announced at the first priority boundary after the click | announced when the blocking player's declaration completes; a staged block by a pending defender waits through unrelated boundaries |
| "attacks and isn't blocked" (CR 509.3) | could not be written | `effects.WhenAttacksAndIsNotBlocked` watches `EventBlockersDeclared` and asks `UnblockedAttackerForEffect` of a creature attacking the event's Actor |
| #328 auto-pass (`block_decision_seats`, `SeatOwesBlockDecision`) | "under attack and has a legal block" | "still declaring and has a legal block" — a declared defender drops out even with a creature at home |
| Legal-move enumerator (block moves) | offered while any legal block remained | offered only while the seat is still declaring |
| Bot block grace (`aiseat.Runner.shouldHoldForBlockers`) | enumerated every other seat's moves for a `KindBlock` | reads `block_decision_seats` off the frame; the hold ends when the defender finishes. No longer a correctness guard — the engine returns priority to the active player after the last declaration — only a saving of the extra round |
| Client (`Game.svelte`, `priority.ts`) | no way to finish without priority | a "Done blocking" / "No blocks" control while the viewer's seat is in `block_pending_seats`, sending `finish_blocks` |

**The wire.** `TurnView` gains `block_pending_seats` and
`blocks_declared_seats` (public, omitted outside the step); a defending seat is
in exactly one. `block_decision_seats` keeps its key with the narrowed meaning
above. New action `finish_blocks`; new event kind `blockers_declared`, a
deliberate silence in the public log (its blocks are the `block` lines, its
completion is on the turn cursor) — a "declares no blockers" line is a
reasonable follow-up that needs a log kind and client copy.

### Proof cards

Four, all `full`: **Swamp Mosquito** and **Guiltfeeder** (poison / life loss to
the defending player), **Abyssal Nightstalker** (the defender's chosen discard),
and **Eternal of Harsh Truths**, whose afflict and "isn't blocked" draw are the
two answers one completed declaration gives — exactly one of them fires.

### Tests

`server/internal/game/block_completion_test.go`: declared-none at step start
for a defender with no legal block (and the event's Amount 0); pending for one
who has not acted (attacker neither blocked nor unblocked, listed pending);
`finish_blocks` with nothing staged; a staged block announced at completion and
not at an unrelated boundary, the declaration event after the block events;
the defender's pass completing and returning priority to the active player;
`AdvanceStep` completing a pending declaration; two defenders, where only the
second completion moves priority; a declared defender offered no blocks but
still able to block by hand; the refusals; undo and snapshot round trips;
combat end forgetting who declared. `declare_blockers_test.go` and the legal
package's evasion test now pin that a creature arriving after a no-legal-block
declaration does not reopen it. Card tests in `attacks_unblocked_test.go` and
`ninjutsu_test.go` (ninjutsu refused while the defender is declaring, paid once
they finish); the wire in `blockers_view_test.go`; dispatch in
`actions/declare_blockers_test.go`; the bot grace in
`aiseat/runner_test.go`; the client helper in `priority.test.ts`.

### What this does NOT decide

- **Refusing a late block.** Decision 38 keeps the verb permissive. Refusing a
  block after the seat's declaration is complete would be the rules-exact
  posture and would make "a ninja cannot be blocked" an engine fact rather
  than a table convention; it is a one-line gate in `declareBlockersLocked`
  when someone wants it, and it would retire #830's late-block paths.
  *Closed by #1501 (Decision 68, amendment of 2026-10-03).*
- **Priority at the step's start.** The active player still receives priority
  on entry, before any declaration, which CR 509.1 does not give them. Parking
  priority (`NoPriority`) until every defender has declared would be exact, but
  it would make `pass_priority` unavailable to the defenders who use it to
  finish and would need a bot move kind for `finish_blocks`; the priority
  return above gives the active player the window that matters without either.
  *Closed by #1501 (Decisions 69-70, amendment of 2026-10-03).*
- **A log line for "declares no blockers"**, above. *Closed by #1500: a
  `no_blocks` log kind, narrated from `EventBlockersDeclared` only when
  `Amount == 0` — the declaration's blocks stay on the `block` lines, which
  is the reasoning this amendment already gave.*

---

## Amendment (2026-09-24, [#750](https://github.com/krakenhavoc/cmd_and_ctrl/issues/750)): the card half of block rules

Decisions 11-13 built the engine half of block rules: slot 4 of
`BlockPairRefusalLocked`, the bounds `blockerBoundsLocked` combines, the
whole-declaration refusal in `DeclareBlockers`, and the two registries
(`CatalogBlockRules`, `Game.TurnScopedBlockRules`). No card could declare a
rule, because nothing set `CatalogBlockRules`. This amendment is the card half
Decision 11 and the PR split's PR 4 and PR 6+ describe. Decisions 1-39 stand.
Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880). The deck that
asked for it is *Aang is so flashy*
([#1306](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1306)): Avatar
Kuruk's Spirit token prints "can't block or be blocked by non-Spirit
creatures".

### Decision 40: one slot on the Spec, one on the token template, one on `CardDef`

- **`effects.Spec.BlockRules []game.BlockRule`**, projected by `buildDef` onto
  **`game.CardDef.BlockRules`**, which carddef.go publishes through
  `CatalogBlockRules`. The hook was always keyed by `CatalogAbilityKey`, so a
  permanent that loses all abilities imposes nothing (Decision 11's "losing
  abilities works without extra code" holds with no new code).
- **A token template has the same slot** (`tokenTemplate.BlockRules`,
  `effects/token_catalog.go`), registered under the token's key like its
  triggers and statics (ADR 0083). #1249 already made `forEachBlockRuleLocked`
  skip on an empty key rather than an empty oracle ID, so a token's rule is
  found exactly as a card's is. A template whose only ability is a block rule
  is registrable: `checkTokenTemplate` counts the slot.
- **Kuruk's Spirit is its own template** (`spirit-only-spirits`), not the plain
  `"1/1 colorless Spirit"` row Forbidden Orchard makes. The Orchard's Spirit
  prints nothing, and a shared row would either give it a restriction or take
  Kuruk's away.

### Decision 41: a rule is a scope plus a rule, and the scope is never optional

Every rule is read off every permanent on the battlefield for every pair the
engine checks. A `Pair` closure that forgets to ask "is this attacker mine?"
binds every attacker at the table. So `effects/block_rules.go` builds every
rule from a **scope** that says whose creatures it binds relative to its source,
and takes the scope as an argument:

| Scope | Printed as |
|---|---|
| `OnSelf()` | "this creature", "Legolas" |
| `OnAttached()` | "equipped creature", "enchanted creature" |
| `ControlledBySourceController()` | "creatures you control" |
| `OnMatching(pred)` | "Slivers", "non-Spirit creatures" — either side of the pair |
| `PowerLessThanSource()` | "creatures with power less than this creature's power" |

| Rule | Reason on the wire | First card |
|---|---|---|
| `CantBeBlockedExceptBy(scope, allowed, label)` | `cant_be_blocked_except_by` | Prowler's Helm, Departed Deckhand, Canopy Cover |
| `CantBeBlockedBy(scope, forbidden, label)` | `cant_be_blocked_by` | Legolas Greenleaf |
| `CantBeBlockedWhile(scope, cond)` | `cant_be_blocked` | Thieves' Tools |
| `CantBlockAttackers(blockers, attackers, label)` | `cant_block_attacker` | Champion of Lambholt |
| `CantBlockOrBeBlockedBy(scope, other, label)` — both of the above, one per side | both | Avatar Kuruk's Spirit token |
| `MaxBlockers(scope, n)` | `too_many_blockers` | Vorrac Battlehorns |
| `MinBlockers(scope, n)` | `too_few_blockers` | Rampaging Ceratops |

Decision 11 named the blocker-side scope `BlockerMatching(pred)`. It is
`OnMatching(pred)`, because a scope is a predicate on a creature and does not
care which side of the pair it is asked about. `CantBlockOrBeBlockedBy` uses the
same one on both sides.

Predicates are the targeting vocabulary (`CardPredicate`), evaluated with the
rule source's controller as the caster, so `YouControl()` in a rule means "the
controller of the permanent that prints it". Everything reads effective
characteristics live when the block is checked (§5, CR 509.1b).

`CantBeBlockedWhile` is a block rule and not a `Restriction` bit behind a
layer-6 condition, because Thieves' Tools' condition is the equipped creature's
power. Power is finished in layer 7, after a layer-6 static has already run. A
block rule reads it after every layer.

### Decision 42: the until-end-of-turn twin is one applier, not one per rule

Decision 11 foresaw an `…UntilEOT` twin per builder. There is one,
`BlockRuleUntilEOT{Target | Match, Rule}`: it snapshots the affected set exactly
as `RestrictUntilEOT` does (CR 611.2c: the instance ID plus its entry stamp, so
a creature that leaves and returns is a new object and is not covered), hands
`Rule` a scope for that set, and registers the result in
`Game.TurnScopedBlockRules`. Gingerbrute's `{1}` and Departed Deckhand's `{3}{U}`
are each one line with it. A turn-scoped rule has no source permanent (the
effect outlives the ability that made it, CR 611.2b), so predicates inside it
see no caster. No printed turn-scoped rule needs one.

### What this does NOT decide

- **`BlockRule.Limit`** (Silent Arbiter's "no more than one creature can block
  each combat") is still unbuilt, as Decision 12 left it, and so is the
  attack-side twin Decision 18 puts out of scope (Crawlspace). Silent Arbiter
  needs both, so they ship together: [#1507](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1507),
  its own seam row.
- **PR 5's per-card stamps** (`blockable_attackers`, `blockers_min`,
  `blockers_max`, Decision 16) are not added. The wire already carries every
  refusal's reason and label in the `illegal_block` frame, and
  `block_decision_seats` is computed from the same option generator the
  enumerator uses, so the three agree without them.
- **Hungering Hydra and Alpha Authority** are not in this change. Both are one
  `MaxBlockers` line; the Hydra also needs "whenever this creature is dealt
  damage, put that many +1/+1 counters on it", which is a card-side trigger,
  not this seam.

### Tests

`server/internal/cards/effects/block_rules_test.go`: for each rule shape, a
legal block accepted and an illegal one refused with its reason, label and
source; the legal-move enumerator never offers a refused block and
`SeatOwesBlockDecision` agrees; the token carries its rule both ways; the
turn-scoped rule binds for the turn, is swept at its end, and does not follow a
creature that left and came back; a creature that loses its abilities loses
its rule.

---

## Amendment (2026-09-24, [#1507](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1507)): combat-wide attack and block limits

Builds what Decision 12 reserved (`BlockRule.Limit`) and what Decision 18 put
out of scope (the attack-side count limit), together, because their first card
needs both. Decisions 1-42 stand. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880). ADR 0080 §8
pointed here for the same two cards.

### The rules

- **CR 509.1b** lets a restriction bound the number of creatures that block.
  Silent Arbiter's "No more than one creature can block each combat" bounds
  the WHOLE combat rather than one attacker (Hungering Hydra's bound is per
  attacker, and is `Count`, Decision 12).
- **CR 508.1c** does the same for attacks: "No more than one creature can
  attack each combat" (Silent Arbiter, Dueling Grounds), "No more than two
  creatures can attack you each combat" (Crawlspace). The declaration as a
  whole must obey it. No single creature is forbidden to attack.
- A restriction is checked when attackers or blockers are declared, and only
  then (§5). A limit that arrives afterwards unmakes nothing.

### Decision 43: `BlockRule.Limit` is a third set check in the block validator

```go
// Limit returns the bound `blocker` counts toward, or 0 when this rule
// does not count it.
Limit func(g *Game, blocker, source *Card) int
```

- **Where it is judged.** `checkBlockDeclarationLocked` builds the
  assignment the action would leave behind (`after`) and checks it after the
  per-pair checks and the per-attacker bounds. The Limit check is the third
  entry in that list of set checks (`blockLimitRefusalLocked`,
  `game/block_rules.go`). It counts every blocker in the combat, whichever
  attacker it blocks and whichever defender declared it.
- **When it refuses.** A rule refuses only when it counts more blockers in
  `after` than its bound **and** more than it counts in the assignment the
  action starts from. The second half follows the same idea as the
  "attackers the action does not touch are not re-judged" rule in the
  per-attacker bounds. A Silent Arbiter flashed in after two blocks leaves
  both blocks standing, and re-pointing one of them is not refused for a
  count it does not raise.
- **The reason** is `declaration_limit`. Decision 8 reserved the token, and
  this is the first change to send it. `BlockRefusal.N` is the bound and
  `Source` is the permanent that prints it. The refusal also carries a new
  `SourceName`, because the limit is printed on a third card that the
  player has to answer. The sentence is "No more than one creature can
  block each combat (Silent Arbiter)." A rule's `Label`, when set, replaces
  the clause.
- **Several limits.** Each rule is judged on its own, so the tightest bound
  wins: a Caverns of Despair beside a Silent Arbiter allows one blocker. All
  the blockers one rule counts share one bound, the smallest any of them
  reported.
- **Multiplayer.** This engine stages each defender's declaration separately
  (Decision 38). Under a combat-wide limit, the first defender to block uses
  it up, and a later defender's block is refused. In the rules, all
  defending players declare at once and have to agree. When declarations are
  staged one at a time, first-come is the only order the engine can give.
  The option generator runs every candidate through the validator
  (Decision 14), so it stops offering the second defender anything, and the
  #328 signal releases them.
- **The constructor** is `effects.NoMoreThanNCanBlockEachCombat(n)`. It takes
  no scope, unlike every other rule constructor (Decision 41), because the
  printed line has none: it binds every creature at the table, including
  those of the permanent's own controller.

### Decision 44: the attack-side twin is `game.AttackLimit`, a scope and a number

```go
type AttackLimit struct {
	Scope AttackLimitScope // AttackLimitAttackingYou (zero value) | AttackLimitEachCombat
	Max   int
}
```

It is not a `BlockRule`, for two reasons. An attack has no blocker to hand a
rule. And the "you" family is scoped by the DEFENDING SEAT, which is the axis
`AttackTax` already keys on (ADR 0080). So the struct follows `AttackTax`:

- **The "you" is structural.** `AttackLimitAttackingYou` counts attacks on the
  limit's controller, and "you" means the PLAYER. An attack on a planeswalker
  they control does not count. This is ADR 0080's reading of Propaganda's
  same word, and the reading of every printed card in the family.
- **The zero value is the narrower scope**, so a card file that forgets to
  choose limits less than printed, never more.
- **Collection.** Limits come from `CardDef.AttackLimits` and reach the engine
  through `CatalogAttackLimits`, keyed by `CatalogAbilityKey`. A permanent
  that has lost all its abilities (CR 613.1f) therefore limits nothing.
  `Spec.AttackLimits` is built with `NoMoreThanNCanAttackEachCombat(n)` /
  `NoMoreThanNCanAttackYouEachCombat(n)`.
- **The one check** is `attackLimitRefusalLocked` (`game/attack_limits.go`).
  It applies the declaration on top of every creature attacking now and uses
  the same raise-the-count rule as Decision 43. Re-pointing an attacker from
  one opponent to a Crawlspace player counts against the Crawlspace player,
  and moving one away is never refused.
- **Both verbs enforce it,** before the CR 508.1h tax is priced, so a refused
  declaration owes nothing:
  - `DeclareAttackerWith` refuses the one creature. The verb is lax about
    eligibility for the sandbox's hand-forcing, but a limit is not
    eligibility. It is the card doing its whole job, the same reason "can't
    attack" is not relaxed.
  - `DeclareAttackersWith` refuses **all or nothing**. The verb skips
    INELIGIBLE entries, but an over-full swing has none: each creature is
    fine on its own. Which creatures stay home is the attacking player's
    choice, as ADR 0080 has it for a tax the seat can only partly afford.
- **The enumerator** asks the same function of every candidate
  (attacker, target) move and withholds the refused ones (#544). Its attacks
  are one creature at a time, so under Silent Arbiter a seat is offered
  attacks until one creature is attacking, and then none. Under Crawlspace it
  is offered attacks at that player until two creatures are attacking them,
  and it keeps being offered attacks at everyone else.
- **What counts as attacking.** Every creature with an `AttackingTarget`
  counts, including one put onto the battlefield attacking, which CR 506.3c
  says was never declared. That cannot matter to any declaration the rules
  allow: such a creature can only arrive after the lock-in, when the rules'
  declaration is already over. It can only refuse a sandbox LATE
  declaration, which is the weaker direction.

### Decision 45: the wire

- A refused block is `illegal_block` / `declaration_limit`, as in
  Decision 8, with `card_id` set to the first blocker in the declaration that
  the limit counts.
- A refused attack gets a new code, **`illegal_attack`**, with `reason`
  **`attack_limit`** and `card_id` set to the first attacker in the refused
  declaration that the limit counts. The sentence is built by the engine and
  addressed to the reader: the protected seat reads "No more than two
  creatures can attack you each combat (Crawlspace)", and anyone else reads
  that seat's name. It is a new code rather than `bad_request` so that a
  client can tell an attack the rules refuse from a malformed request. The
  client needs no change: it shows any error frame's message.

### Proof cards

**Silent Arbiter**, **Dueling Grounds** (both halves, one), **Crawlspace**
(attacking you, two) and **Judoon Enforcers** (attacking you, one, beside
trample and suspend) ship `full`. **Caverns of Despair** (both halves, two)
ships with the world-rule caveat Concordant Crossroads already declares.

### Tests

- `game/combat_limits_test.go` covers the engine with the hooks stubbed. The
  second attacker is refused, with nothing staged. The bulk verb is all or
  nothing. "Attacking you" is per defender in a four-seat game, re-pointing
  onto the Crawlspace player is refused and re-pointing off it is allowed,
  and planeswalker attacks are not counted. A late limit unmakes nothing, on
  both sides. On the block side: a block is limited across attackers and
  across defenders (the generator and the #328 signal agree), menace under a
  one-blocker combat is unblockable, and the tightest bound wins.
- `cards/effects/combat_limits_test.go` runs one test per proof card. Each
  checks that the enumerator offers EXACTLY what the verb accepts, by trying
  every candidate on a clone. It also covers a Silent Arbiter that has lost
  its abilities and a Crawlspace that does not limit its own controller.
- `aiseat/combat_limits_test.go` drives one combat move by move with the
  heuristic and with a scripted policy that attacks and blocks with
  everything, under Silent Arbiter (two seats) and Crawlspace (four seats).
  The combat ends, every enumerated move is accepted, and the limits hold.
- `ws/attack_limit_error_test.go` covers the `illegal_attack` frame and the
  classifier. `ws/block_refusal_error_test.go` picks up `declaration_limit`
  through `BlockReasons()`.

### What this does NOT decide

- **Conditional and per-player variants.** Mirri, Weatherlight Duelist
  ("as long as Mirri is tapped, no more than one creature can attack you";
  "each opponent can't block with more than one creature this combat") would
  need a `While` gate on `AttackLimit` and a per-player group on
  `BlockRule.Limit`. The Eternal Wanderer ("no more than one creature can
  attack The Eternal Wanderer") would need a third `AttackLimitScope`. Each
  is one field, and none of them is built without its card:
  [#1534](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1534).
  **Built** with both cards, Decision 47 below.
- **Turn-scoped attack limits.** No printed card needs one, so there is no
  `TurnScopedAttackLimits` registry.
- **Reselection** (CR 508.7, `game/attack_reselect.go`) does not go through
  the declaration verbs and does not consult the limits.
- **The client's "attack with all"** under a limit is refused whole with the
  sentence. It does not offer the tax picker's "choose attackers…" flow:
  [#1533](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1533). *Since
  closed by the amendment below (Decision 46).*

## Amendment (2026-09-24, [#1533](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1533)): the attack limit's room on the wire

Decisions 1-45 stand. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880); the client half
rides tracker [#891](https://github.com/krakenhavoc/cmd_and_ctrl/issues/891).

### Context

Decision 44 makes the bulk verb refuse an over-full swing whole, and leaves the
choice of which creatures stay home to the attacking player. The client's answer
to the same refusal for a tax (ADR 0080, #1162) is a subset picker. A limit
needs the same picker, but capped, and the cap is a count only the engine can
make: which limits are on the battlefield, which of them count an attack on
this seat ("you" is the player, not their planeswalkers), and how many
creatures are already attacking. §6 forbids the client from re-deriving any of
that.

### Decision 46: `attack_targets[].attack_limit` is the room left, per target

- **The field.** `AttackTargetView.AttackLimit *int`, `attack_limit` on the
  wire, omitempty. It is how many MORE creatures may be declared attacking that
  target this combat. It is absent when no limit counts an attack on it, and it
  is sent as `0` when a limit is used up. It is a pointer so omitempty does not
  drop the 0 and let a client read it as "unlimited".
- **The number** is `game.AttackLimitRoomForEffect(target)`
  (`game/attack_limits.go`): the smallest `Max - count(now)` among the limits
  that count an attack on the target, floored at 0. It is
  `attackLimitRefusalLocked`'s arithmetic for creatures that are not attacking
  yet, and it shares that function's "attacking now" map and counter. So `k` new
  attackers at the target are accepted exactly when `k <= room`, and a limit
  that arrived late (over its Max) leaves room 0.
- **Remaining, not Max.** The picker needs the remainder. Publishing `Max` would
  make the client count the creatures already attacking under each limit's
  scope, which is the re-derivation §6 rules out.
- **Per target, beside `tax`.** A limit's scope is a defending seat or the
  whole combat, and the attack-all control is per seat. An each-combat limit
  therefore puts the same number on every row, and a Crawlspace puts it on its
  controller's row alone.
- **Re-pointing** a creature that is already attacking is not covered by the
  number. The client's "attack with all" never re-points, because declared
  creatures are left alone (#318). The verbs stay the only authority there.

### The client

- `illegal_attack` / `attack_limit` in answer to the "attack with all" frame
  opens a toast offering "Choose up to N…". It is correlated by the frame's id,
  which the server echoes on its error frame, so a refused single-creature
  declaration stays the plain toast. The toast opens `AttackDeclarationModal`
  (#1162's picker). The picker caps its selection at `attack_limit`, opens at
  the first N, disables rows past the cap, and shows the server's refusal
  sentence as the reason. With room 0 the toast explains and offers no picker.
- A seat whose room is smaller than the eligible set gets the "choose
  attackers…" control up front, as a taxed seat already does. The lock-a-land
  rows show only when a tax applies, because a limit alone charges nothing.
- `protocol.ts` gains `ErrorCode.IllegalAttack`, the `attack_limit` reason and
  the `declaration_limit` block reason. `refusalTokens.test.ts` diffs all three
  lists against the Go constants.

### Tests

- `game/attack_limit_room_test.go` checks the room against the bulk verb:
  `room` new attackers are accepted and `room + 1` refused. It covers each
  combat, "attacking you" per defender in four seats (including planeswalkers),
  the tightest of two limits, a late limit (room 0) and no limit.
- `protocol/attack_limit_view_test.go` checks the room on the Crawlspace row
  only, `0` sent under a used-up Silent Arbiter, and the field absent with no
  limit.
- `client/src/lib/attackLimit.test.ts` covers the helpers and the frame-id
  correlation through a real `GameClient`.
  `client/src/lib/attackLimitPicker.render.test.ts` covers the capped picker.

### What this does NOT decide

- **Capping the "attack with all" button itself.** It still sends every
  eligible creature, and a limit that binds is answered by the refusal and the
  picker. A seat that knows beforehand uses the up-front control.
- **Spreading one swing across seats.** The picker aims at one seat, as
  attack-with-all always has (#318).

## Amendment (2026-09-24, [#1534](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1534)): conditional, per-player and per-planeswalker combat limits

Builds the three variants the #1507 amendment listed under "What this does NOT
decide", each with its card. Decisions 1-46 stand, and Decisions 43-44's
raise-the-count rule and single check are unchanged. Sprint S37 (combat
correctness), tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The cards

- **Mirri, Weatherlight Duelist**: "Whenever Mirri attacks, each opponent
  can't block with more than one creature this combat. As long as Mirri is
  tapped, no more than one creature can attack you each combat."
- **The Eternal Wanderer**: "No more than one creature can attack The Eternal
  Wanderer each combat."

### Decision 47: one field per variant, read by the existing checks

**`AttackLimit.While func(g *Game, source *Card) bool`** is the condition gate.
`activeAttackLimitsLocked` skips a limit whose `While` reports false, so a
gated limit simply does not exist while its condition is false. It is read
live at every check, like the rest of the limit, and never cached. A condition
that turns true after attackers are declared is a limit that arrives late,
and Decision 44's raise-the-count rule means it unmakes nothing. Nil means
"always", which is every card before Mirri. The card side is
`effects.AsLongAs(ThisIsTapped, NoMoreThanNCanAttackYouEachCombat(1))`.

**`AttackLimitAttackingThis`** is the third `AttackLimitScope`. It counts only
attacks whose target is the limit's own SOURCE PERMANENT (by `InstanceID`). An
attack on the controller, or on another planeswalker they control, does not
count. It is appended after the other two scopes, so the zero value is still
Decision 44's narrower "attacking you". A Wanderer that leaves and returns is
a new object (CR 400.7) with a fresh count. The refusal sentence names the
permanent and reads the same for every viewer: "No more than one creature can
attack The Eternal Wanderer each combat." `AttackLimitError.Defender` is
`uuid.Nil` for this scope, because the protected object is `Source`. The
constructor is `effects.NoMoreThanNCanAttackThisEachCombat(n)`.

**`BlockRule.LimitPerDefender bool`** splits a `Limit` rule's count by
defending player. `blockLimitRefusalLocked` groups the counted blockers by
their controller (`uuid.Nil` for every blocker when the flag is off, which is
Decision 43 unchanged) and judges each group on its own: over its bound AND
over its count before the action. One opponent's block therefore never uses
up another's, and the Decision 38 staging order stops mattering for this
rule. The blocker's controller is the right key because the declaration's
`not_defending` check (#1339) has already made it the defending player whose
block it is. The refusal names the first entry in the declaration that falls
in a broken group.

Mirri's trigger registers the rule through
`effects.EachOpponentCantBlockWithMoreThanN{N, Label}` into
`Game.TurnScopedBlockRules`, the registry `BlockRuleUntilEOT` uses:

- **No snapshot.** The line is a rule about players, not a change to any
  creature's characteristics, so CR 611.2c does not lock the affected set.
  A creature an opponent flashes in after the trigger resolves is bound too,
  which a `BlockRuleUntilEOT` snapshot would miss.
- **"Each opponent"** is read at resolution against the ability's
  controller: the rule's `Limit` returns 0 for that player's blockers. It
  outlives Mirri (CR 611.2b).
- **"This combat"** is the turn's combat, because the engine has no extra
  combats yet ([#753](https://github.com/krakenhavoc/cmd_and_ctrl/issues/753)).
  When extra combats land, this rule must end at the end of combat, or it will
  bind the next combat too. The primitive's comment says so.
- **The sentence is the rule's `Label`**, card name included, because a
  turn-scoped rule has no source permanent to name: "Each opponent can't
  block with more than one creature this combat (Mirri, Weatherlight
  Duelist)."

**The enumerator needs no change.** It asks `AttackLimitRefusalForEffect` of
every candidate (attacker, target) move, and planeswalker targets are already
among them. The block option generator, the enumerator and the #328 signal all
run the block validator (Decision 14). So all three follow the new scope, the
new gate and the new grouping with no new code, and a bot is never offered a
refused move.

**The room on the wire (Decision 46) follows too.**
`AttackLimitRoomForEffect` reads the same active-limit list and the same
counter. So The Eternal Wanderer's own `attack_targets` row carries
`attack_limit` (and her controller's row does not), and Mirri's limit puts a
number on her controller's row only while she is tapped.

**The wire** is unchanged: the same `illegal_attack` / `attack_limit` and
`illegal_block` / `declaration_limit` tokens, with new sentences.

### Proof cards

- **Mirri, Weatherlight Duelist** ships `full`.
- **The Eternal Wanderer** ships with one caveat, on the +1 only. "Return that
  card … at the beginning of that player's next end step" needs a CR 603.7
  delayed trigger bound to a THIRD player's turn. `DelayedTrigger` can wait
  for its own controller's turn (`ControllerTurnOnly`) but not for another
  player's. Making the owner the trigger's controller would get around that,
  but it would misstate CR 603.7d. So the card returns the exiled card at the
  next end step: weaker than printed for an opponent's card, and exact for the
  controller's own. The 0 (a double-strike Samurai) and the −4 (Tragic
  Arrogance's `ChoosePermanents` shape, one pick per player, the rest
  sacrificed as one event) are exact.

### Tests

- `game/conditional_combat_limits_test.go` tests the engine with the hooks
  stubbed:
  - The `While` gate switches on and off live, and a gate that switches on
    late unmakes nothing.
  - The per-permanent scope refuses only a second attack on the permanent,
    with its controller and another planeswalker left open, a re-point onto
    the permanent refused and one off it allowed, and the same sentence for
    every viewer.
  - The per-defender block limit gives each of two defenders in a four-seat
    game their own one, and the generator and the #328 signal agree per seat.
  - A late per-defender limit unmakes nothing.
  - Decision 46's room follows both attack shapes: the Wanderer's row has a
    room and her controller's does not, and a gated limit has a room only
    while its condition holds.
- `cards/effects/conditional_combat_limits_test.go` runs the proof cards and
  checks at each step that the enumerator offers exactly what the verb
  accepts. The planeswalker variant also tries every planeswalker target.
  - Mirri's trigger limits each opponent to one blocker, counted on their
    own, in a four-seat game.
  - Mirri's rule is gone on the next player's turn.
  - Tapped Mirri limits attacks on her controller, and untapped Mirri does
    not.
  - The Wanderer's static, 0, +1 (with and without a target) and −4.
- `aiseat/conditional_combat_limits_test.go` drives one combat under Mirri
  and one under the Wanderer, with the heuristic, the aggressive scripted
  policy and a policy that aims every attack at the Wanderer first. The
  combat ends, every enumerated move is accepted, and the limits hold.

### What this does NOT decide

- **A delayed trigger on a named player's turn** (the Wanderer's +1). That is
  a `DelayedTrigger` field, not a combat-limit shape.
- **Tomik, Orzhov Lawmage** grants the Wanderer's line to other planeswalkers.
  It needs the granted-abilities seam as well, and it is not Commander-legal.
  *Built by #2821: an ADR 0093 bundle carries the limit (ADR 0093 amendment
  of 2026-10-09).*
- **Extra combats.** See "This combat" above.

## Amendment (2026-09-24, [#1571](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1571)): attack requirements (CR 508.1d)

Builds the attack-side twin of [Decision 15](#15-requirements-cr-5091c-a-slot-and-a-checkpoint-built-with-their-first-card),
which sketched requirements for blocking. Decisions 1-47 stand; the goad
paragraph of §"What this deliberately does not express" is superseded (goad is
a requirement, not a restriction: CR 701.15b says "attacks … if able"). Sprint
S37 (combat correctness), tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880);
found while building the Edea deck ([#1565](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1565)).

### The rule

CR 508.1d: the active player checks every requirement on the creatures that
could attack, and the declaration must obey the **maximum number of
requirements that can be obeyed without disobeying a restriction**. A cost is
never forced: "if a creature can't attack unless a cost is paid, that player
isn't required to pay that cost". So the count is over a complete declaration
and over **free** attacks only. Under Silent Arbiter two creatures that must
attack cannot both, and either alone is legal; a goaded creature (two
requirements) wins a slot over one with a single requirement.

### Decision 48: a requirement is an entry on the characteristic; goad is read off its marker

`Characteristic.AttackRequirements []AttackRequirement` is `Restrictions`'
twin, for §1's reasons: written by ordinary layer statics, only ever appended
to, never cleared by a layer-6 ability removal. There is one entry per
requirement, because CR 508.1d counts them. An entry is
`{Source, SourceName, GoadedBy, OtherThan}`. With `OtherThan` unset it is
"attacks each combat if able", obeyed by any attack. With it set it is "attacks
a player other than P if able", obeyed only by an attack on a **player** who is
not P; an attack on a planeswalker obeys only the plain half.

Goad's pair is not on the characteristic. `Card.GoadedBy` is a per-object
marker with its own lifetime (CR 701.15a), and `attackRequirementsOfLocked`
adds `{GoadedBy}` and `{GoadedBy, OtherThan: goader}` from it. The marker holds
one goader, so a creature goaded by two players keeps only the latest goad and
CR 701.15c's second set of requirements is lost. That is weaker than printed,
and it is declared as a caveat on the goad card.

### Decision 49: the verbs refuse a drop in reach; the pass is the checkpoint

The declaration here is incremental (Decision 22), so the rule is split the way
Decision 15 split the block side:

- **reach(D)** is the requirements the staged declaration D obeys plus the best
  free, restriction-legal addition of the active player's other eligible
  creatures (`attackRequirementReachLocked`). An empty declaration's reach is
  CR 508.1d's maximum.
- **`DeclareAttackerWith` and `DeclareAttackersWith`** refuse a declaration
  that lowers reach: a goaded creature at its goader while another opponent is
  open, a creature with no requirement in the one slot a required creature
  needs, a re-point that obeys less. It is judged after the limit and before
  the tax, so a refusal stages, taps and charges nothing. The bulk verb is
  all-or-nothing, like the limit and the tax.
- **The checkpoint** is the active player's `pass_priority` in
  declare_attackers, and `AdvanceStep` leaving the step. It is refused while a
  free addition would obey another requirement. Every accepted verb keeps
  reach, so a declaration that passes the checkpoint obeys the maximum.
  Declaring nothing is refused **only when a requirement can actually be met**.
- The checkpoint runs **once per combat** (`Game.attacksDeclared`, carried by
  Clone / RestoreFrom / the snapshot, cleared with combat). A creature that
  arrives, or is goaded, after the declaration is over is never asked to
  attack late.

Judging reach rather than recomputing the maximum from scratch keeps the
sandbox from wedging. A board that changes under a half-made declaration can
only ask for more additions, never demand that something staged be unwound.

### Decision 50: the search is a min-cost flow over the limit capacities

With no attack limit every creature is independent. With one, creatures compete
for slots. Every limit counts either every attack or the attacks on one target
(Decisions 44, 47), so the capacities have two levels, and
`maxRequirementAssignment` solves the maximum-weight assignment exactly as a
small min-cost flow: source → creature (1) → target (1, cost −weight) →
target's room → combat-wide room → sink. Only creatures that carry a
requirement take part, and only free (untaxed) pairs that obey something. Every
caller takes `anyAttackRequirementLocked`'s fast path first, which is false at
nearly every table.

### Decision 51: the enumerator, the bot and the wire

- **Enumerator** (`legal/combat.go`, `legal/legal.go`): an attack the verb
  would refuse is not offered (the same `AttackRequirementRefusalForEffect`).
  The active player's `pass` is withheld while the checkpoint would refuse it.
  The attacks that answer an owed requirement are **`AlwaysLegal`**: nothing
  else can act in that priority window, so they are the declaration's
  unconditional answer.
- **Bot**: a decline with no pass on offer takes the always-legal answer
  (`FallbackDeclineAlwaysLegal` in the runner; the heuristic does the same
  itself), so a seat holding priority never sleeps on an owed attack.
- **Wire**: one additive, public, omitempty field, `CardView.must_attack`. It
  is true on a creature the active player owes an attack with right now
  (`MustAttackForEffect`, which is the enumerator's own set of answers). Under
  a limit that lets only one of two such creatures attack, both are marked
  until one does. A refusal is the existing `illegal_attack` frame with the new
  reason **`attack_requirement`**, `card_id` the creature, and a server-built
  sentence ("Grizzly Bears is goaded by you and must attack a player other than
  you if able."). The client badges the creature and holds autopass
  (`owesAttackRequirement`). It derives nothing.

### Decision 52: floating requirements are data, and their set is a live rule

A requirement from a resolving ability (Bident of Thassa, The Akroan War) is an
ADR 0041 data record with a new mod kind, **`addAttackRequirement`** (layer 6;
`Player` is the "other than" player). CR 611.2c locks the affected set only for
an effect that changes characteristics or control. A requirement "modifies the
rules of the game", so "creatures your opponents control" must reach a creature
an opponent casts later. `ScopedEffect.Scope` (**`opponentsCreatures`**) is
that set as a rule read at every layer pass, used instead of `Affected`. Both
are closed vocabularies: a restore point naming an unknown kind or scope is
refused (`ErrUnknownEffectKey`). A requirement on one permanent (a token that
"attacks this combat if able") is an ordinary pinned record. On the card side,
`effects.AttacksEachCombat()` and `AttacksEachCombatWhere(…)` build statics,
and `effects.OpponentsCreaturesAttackIfAble{OtherThanYou, Duration}` builds the
floating form.

### Proof cards

- **Bident of Thassa**: the `{1}{U}, {T}` ability ships; the caveat is removed
  and the card is `full`.
- **The Akroan War**: new and `full`. Chapter I is Sower of Temptation's control
  shape, II is the requirement until your next turn, and III has each tapped
  creature damage itself.
- **Alela, Cunning Conqueror**: goad is enforced; its caveat narrows to the
  one-goader marker (Decision 48).

### Tests

- `game/attack_requirements_test.go`:
  - A single requirement: the pass and `AdvanceStep` are refused, and declaring
    the creature answers it. The requirement is judged once per combat.
  - A requirement against a restriction, and a tapped creature: nothing is owed.
  - Multiple requirements under Silent Arbiter: the creature with more
    requirements wins the slot, and a creature with none is refused the slot.
  - Requirement plus attack tax: the player is never forced to pay but may, and
    a goaded creature whose only free target is its goader must attack it.
  - Goad in four seats: an attack on the goader is refused, a bulk swing at the
    goader is refused whole, a re-point back is refused, and another opponent
    is accepted. Goad in two seats.
  - `MustAttackForEffect` under a limit, and the flow on its own.
  - `scoped_effects_test.go` covers the new mod kind.
- `legal/attack_requirements_test.go`: the enumerator and the verb agree
  (`dispatchAll`), the pass is withheld exactly while the engine refuses it,
  the withheld moves really are refused, the answers are `AlwaysLegal`, and an
  unaffected table is unchanged.
- `aiseat/attack_requirements_test.go`: the heuristic and an aggressive policy
  finish a four-seat combat with a goaded 1/1, which attacks and does not
  attack its goader. `attack_requirements_internal_test.go`: a declining
  policy takes the owed attack.
- `cards/effects/attack_requirement_cards_test.go` covers Bident and The Akroan
  War; `batch33_test.go` covers Alela's goad being enforced.
- Client: `priority.test.ts`, `autopassDecision.test.ts`.

### What this does NOT decide

- **Blocking requirements** (Grand Melee's second line, Lure). Decision 15's
  sketch stands, and the block completion point (Decision 38) is its
  checkpoint. *Superseded 2026-09-28: built by the #1597 amendment below
  (Decisions 55–58).*
- **More than one goader per creature** (CR 701.15c): `GoadedBy` is one ID.
- **Zurgo Helmsmasher, Goblin Rabblemaster, Legion Warboss, Grand Melee,
  Kardur, Disrupt Decorum.** Each is now a constructor call away
  (`AttacksEachCombat`, `AttacksEachCombatWhere`, a pinned
  `addAttackRequirement` record, `OpponentsCreaturesAttackIfAble{OtherThanYou}`)
  and is left for a card batch.

## Amendment (2026-09-28, [#1598](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1598)): goad remembers every goader (CR 701.15c)

Closes the one-goader gap Decision 48 declared. Decisions 48–52 stand; the
last paragraph of Decision 48 ("The marker holds one goader…") and the
"More than one goader per creature" bullet of the #1571 amendment's "What this
does NOT decide" are superseded. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rule

CR 701.15a: goading a creature makes it goaded by that player **until that
player's next turn**. CR 701.15b: a goaded creature attacks each combat if able
and attacks a player other than the goading player if able. CR 701.15c: a
creature can be goaded by more than one player, and then it carries each
goader's requirements, so it must attack a player who didn't goad it if able.
If every opponent has goaded it, it must still attack one of them.

### Decision 53: the marker is a set with one end per goader

`Card.GoadedBy uuid.UUID` becomes `Card.Goads []Goad`, where
`Goad{By, ExpiresAtTurnsBegun}` is one player's goad (`game/goad.go`).

- **One entry per goader.** `goadLocked` adds an entry, and a player who has
  already goaded the creature refreshes their entry rather than adding a second:
  the entry is restamped and moves to the end. Two goads by one player are one
  set of CR 701.15b requirements. `SetGoaded(card, by)` (the sandbox verb) and
  the card-side `b33Goad` both go through it; `GoadForEffect` is the locked
  entry point for effects. `SetGoaded(card, uuid.Nil)` still clears every goad.
- **Each goad ends on its own goader's turn.** `ExpiresAtTurnsBegun` is the
  goader's `Player.TurnsBegun + 1` when the goad is made. That is the counter
  and the stamp an `UntilYourNextTurn` `Duration` uses (ADR 0063), so a goad
  made on the goader's own turn and one made on somebody else's both end as the
  goader's next turn begins. A goader who has left ends it when that turn would
  have begun (CR 800.4m), for free. `sweepExpiredGoadsLocked` runs from
  `onTurnBeganLocked`, next to the scoped-effect and cast-permission sweeps, and
  drops only the expired entries. It covers `Game.PhasedOut` too: CR 702.26d
  keeps a phased-out permanent's state, but its durations still run out.
- **The requirements read the whole set.** `attackRequirementsOfLocked` adds
  goad's pair **per entry**. No new rule is needed: CR 508.1d's counting already
  gives CR 701.15c. Goaded by A and B, an attack on C obeys all four
  requirements and one on A or B obeys three. So Decision 49's reach refuses A
  and B while C is open. Goaded by every opponent, every attack on a player obeys
  the same number, so the creature must attack and may attack any of them. The
  refusal sentence names the one "other than" requirement the refused target
  breaks ("… is goaded by B and must attack a player other than B if able.").

**The engine owns the end, and the delayed trigger stays.** Every goad card
still schedules the "the goad ends" delayed trigger for the goader's next
upkeep (`clearListedGoadsBody`). In this binary its body only runs the expiry
sweep, which by then has nothing left to end. It must never clear a goad the
same player made in that upkeep before it resolved, because that goad is
stamped for their **next** turn (`TestGoadEndsTriggerSparesARefreshedGoad`). It
is kept for the snapshot reason below. Its body key must stay registered anyway,
because restore points already carry it.

### Snapshot and wire

- **Snapshot: additive, no bump.** The card mirror gains
  `goads: [{by, expiresAtTurnsBegun}]` (omitempty) and keeps writing
  `goadedBy`, which now holds the latest goader (`Card.LatestGoader`).
  - A file from before #1598 has only `goadedBy`. It restores as a one-entry
    set, and `backfillLegacyGoadsLocked` stamps it `TurnsBegun + 1` once the
    seats are restored. That is exactly what the goad would have been stamped
    with, because the goader's count as the file was written is the turn the
    goad was made in or after.
  - A binary from before #1598, reading a new file, drops `goads`. It keeps the
    latest goader, which is the one goad it can represent, and the delayed
    trigger ends that goad as it always did.
  - The corpus fixtures' `goadedBy` key is written back unchanged.
  - `testdata/snapshot_shape/v7.txt` records the new paths.
- **Wire: additive.** `CardView.goaders` lists every goader, oldest first, and
  is omitted when the creature is not goaded. `goaded_by` keeps its S10 shape
  and is the latest goader, always the last entry of `goaders`. Both are public
  and survive the face-down redaction.
- **Client.** The context menu offers "Goad (by you)" whenever the viewer is not
  already a goader, beside "Clear goad(s)". It reads `goaders` and falls back to
  `goaded_by` for a server from before #1598. The badge is unchanged.

### Proof card

- **Alela, Cunning Conqueror**: her last caveat ("A creature goaded by two
  different players only remembers the most recent goad.") is removed, and she
  ships `full`.

### Tests

- `game/goad_test.go` runs at a four-seat table, where `me` controls X, A and B
  goad it, and C did not:
  - Goaded by A then B, X must attack C. A and B are refused, each naming its
    own "other than" requirement.
  - Once A's turn begins, A's goad is over and B's is not: an attack on A weighs
    what one on C does, and more than one on B. B's goad ends on B's turn. After
    a fresh goad by B, X may attack A and not B.
  - Goaded by all three opponents, X must attack and may attack any of them.
  - A re-goad refreshes the entry: it is restamped, moves last, and still ends
    on the goader's turn.
  - Clone and `RestoreFrom` (undo) do not alias the set.
  - The snapshot round trip keeps the set and still enforces it.
  - A `goadedBy`-only (pre-#1598) restore point comes back stamped, and ends on
    the goader's next turn.
  - `SetGoaded(nil)` clears every goad.
- `legal/attack_requirements_test.go`: the enumerator offers only the attack at
  the player who goaded X neither time, marked `AlwaysLegal`, and withholds the
  pass. Goaded by everyone, it offers all three attacks.
- `aiseat/attack_requirements_test.go`: under the heuristic and an aggressive
  policy, a twice-goaded creature attacks the non-goader and the combat ends.
- `cards/effects/goad_multi_test.go`: Alela's goad keeps another player's goad.
  The legacy trigger spares a goad refreshed in the goader's upkeep.
- Client: `contextMenu.test.ts`.

### What this does NOT decide

- **Goad as a trigger event.** Nothing emits "whenever a creature becomes
  goaded", and no catalog card needs it yet.
- **Retiring the legacy delayed trigger.** Retiring it is a snapshot-schema
  bump. It becomes possible once no restore point from before #1598 can be
  handed to this binary's predecessor.

## Amendment (2026-09-28, [#1650](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1650)): a mass "can't block / can't be blocked this turn" reads a live set

Corrects how `RestrictUntilEOT`'s mass form chooses what it affects. Decisions
1-53 stand. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880). This settles the
rules question [ADR 0041](0041-game-persistence.md)'s tier-3a amendment recorded
and left open ("`RestrictUntilEOT`'s mass form pins its affected set"). It also
unblocks Glaring Spotlight, which [ADR 0038](0038-protection-style-keywords.md)'s
2026-09-27 amendment left out.

Decision 53 is #1598's goad amendment above, so this one is Decision 54.

### The rule

CR 611.2c: a continuous effect from a resolving spell or ability that **modifies
the characteristics or changes the controller** of objects affects only the
objects there when it began. An effect that does neither "modifies the rules of
the game" and can affect objects that weren't affected when it began. A
restriction is not a characteristic (§1: CR 613 gives it no layer). So "creatures
without flying can't block this turn" also stops a creature flashed in after
Falter resolved, and Glaring Spotlight's "creatures you control … can't be blocked
this turn" also covers the creature you cast next. The cards' rulings say the
same.

The old doc comment cited CR 611.2c for the opposite conclusion. The mass form
snapshotted its set exactly as `BoostUntilEOT` does. No shipped card used it:
all six callers (Access Tunnel, Artful Dodge, Lost Jitte, Merfolk Sovereign,
Rogue's Passage, Untimely Malfunction) pin one target.

### Decision 54: the mass form is a live-rule record, folded in after the last layer

- **`RestrictUntilEOT{Scope}` replaces `RestrictUntilEOT{Match}`.** A
  `CardPredicate` is a closure, and a closure cannot be carried by undo or a
  restore point. It would have to be re-read on every pass until cleanup. So the
  mass form takes a `game.AffectedScope` and registers the
  [#1571](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1571) live-rule
  record (`RegisterScopedRuleEffectForEffect`: `addRestrictions`, until end of
  turn, the resolving controller as the scope's "you"). Two scopes join the
  closed vocabulary: **`yourCreatures`** and **`creaturesWithoutFlying`**.
  `opponentsCreatures` already existed. A printed set no scope names needs a new
  scope, which is an on-disk identity like a mod kind.
- **The `Target` form is unchanged.** "Target creature can't block this turn" is
  a different effect. It follows one object, and a creature that leaves and
  returns is a new object (CR 400.7) that it no longer covers.
- **Live-rule restrictions are applied after layer 7, not in layer 6.** The
  adapter skips an `addRestrictions` mod on a record with a `Scope`, and
  `foldRuleScopedRestrictionsLocked` ORs its bits in once every layer has run.
  "Without flying" is a layer-6 result. Inside the layer-6 bucket, sorted by
  timestamp, a flying grant made after Falter would apply after the scope had
  already asked, and the creature would stay unable to block. §1 already says a
  restriction's layer is unobservable, because the bits are only ever OR'd in
  and nothing reads them mid-pass. So moving them to the end changes nothing
  except when the question is asked. Registration refuses any mod other than
  `addRestrictions` on `creaturesWithoutFlying`, because a layer mod there would
  ask it half-way through the pass.
- **A ratchet.** `ScopedEffectFor` refuses a `Match` together with an
  `addRestrictions` mod, and the error names `RestrictUntilEOT{Scope}`. The
  snapshot this amendment removes cannot come back through the general
  builder.

### What keeps its snapshot, correctly

`BoostUntilEOT`, `GrantKeywordUntilEOT`, and every other `ScopedEffectFor{Match}`
mod that changes a characteristic (P/T, types, colours, abilities, control). Those
are exactly the effects CR 611.2c locks. Overrun does not pump the creature cast
after it. Glaring Spotlight shows both at once: its "gain hexproof until end of
turn" is `GrantKeywordUntilEOT{Match}` and locks, while its "can't be blocked this
turn" is live.

### Proof cards

All six are new and `full`:

- **Glaring Spotlight**: the hexproof waiver is #1560's `HexproofBypasses`, with
  `BySpellsAndAbilitiesYouControl`. The ability locks the hexproof and reads
  `yourCreatures` live.
- **Falter**, **Magmatic Chasm**, **Seismic Stomp**: `creaturesWithoutFlying`.
- **Cosmotronic Wave**, **Hazardous Blast**: one-shot damage, then a live
  `opponentsCreatures`.

### Tests

- `game/scoped_restrictions_test.go`:
  - Each scope matches what it names and reaches a late arrival.
  - The layer adapter builds nothing for a live-rule restriction, and the fold
    applies it.
  - `creaturesWithoutFlying` refuses a layer mod.
- `cards/effects/live_mass_restriction_test.go`:
  - Falter stops a creature that arrives after it resolved, both on the bit and
    through a refused `DeclareBlocker`. A flyer still blocks.
  - A later flying grant lifts the restriction, and a later flying loss brings
    it on.
  - The effect ends at cleanup.
  - The single-`Target` form covers only its target.
  - The live scope survives undo (Clone / RestoreFrom) and a capture → JSON →
    `RestoreStrict` round trip.
  - Each card's own behaviour and one refusal.
  - `ScopedEffectFor` refuses a mass restriction.
- The snapshot corpus gains `v7/falter.json`, so the scope's on-disk string is
  frozen.

### What this does NOT decide

- **Other durations.** `RestrictUntilEOT` is until end of turn. A mass "until
  your next turn, creatures your opponents control can't block" is
  `RegisterScopedRuleEffectForEffect` with another `Duration`, and has no
  card-facing builder until a card needs one.
- **More scopes.** Awe for the Guilds ("monocolored creatures"), Flash of
  Defiance ("green creatures and white creatures"), Ruthless Invasion
  ("nonartifact creatures"), Goblin Locksmith ("creatures with defender"), Hero
  of Oxid Ridge ("creatures with power 1 or less") and Venser, the Sojourner's
  −1 ("creatures") each need one more scope. None is built here.
- **`addAttackRequirement` under a `Match`.** A requirement is also a rules
  effect. It already has its live scope (Decision 52), and nothing builds it
  through `ScopedEffectFor{Match}` today, so the ratchet covers restrictions
  only.

## Amendment (2026-09-28, [#1597](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1597)): blocking requirements (CR 509.1c)

Builds [Decision 15](#15-requirements-cr-5091c-a-slot-and-a-checkpoint-built-with-their-first-card)
as the blocking twin of #1571's attack requirements (Decisions 48–52).
Decisions 1–54 stand. The "Blocking requirements" bullet of the #1571
amendment's "What this does NOT decide" is superseded. Sprint S37 (combat
correctness), tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rule

CR 509.1c: the defending player checks each requirement on the creatures they
control and on the attacking creatures, and the declaration must obey the
**maximum number of requirements that can be obeyed without disobeying a
restriction**. A blocking cost (CR 509.1d) is never forced, and the engine
models none. Four texts are requirements:

- "blocks each combat if able" (Watchdog, Razorgrass Screen, Grand Melee's
  second line). This is one requirement on the creature that must block, and
  blocking anything obeys it.
- "all creatures able to block this creature do so" (Lure, Prized Unicorn).
  This is one requirement on **each** creature able to block the attacker, and
  it is obeyed only by that creature blocking that attacker.
- "must be blocked if able" (Gaea's Protector, Irresistible Prey). One
  requirement on the attacker, obeyed by at least one blocker.
- "must be blocked by exactly one creature if able" (Nacatl War-Pride). One
  requirement on the attacker, obeyed by exactly one blocker.

Because a requirement never beats a restriction, a Lure'd menace attacker with
one potential blocker asks nothing, since the lone block is illegal
(CR 702.111b). With two potential blockers it asks for both.

### Decision 55: a requirement is an entry on the characteristic, whichever side it sits on

`Characteristic.BlockRequirements []BlockRequirement` is `AttackRequirements`'
twin (Decision 48), for §1's reasons. Layer statics and data records write it.
It is only ever appended to, and a layer-6 ability removal never clears it, so a
creature under Grand Melee that loses all abilities still has to block. Each
entry is `{Kind, Source, SourceName}`, where `Kind` is one of the closed
vocabulary `blocks`, `lure`, `mustBeBlocked` and `exactlyOne`.

A `blocks` entry sits on the creature that must block. The other three sit on
the **attacker**, and the engine reads them there whenever that creature is
attacking. One slot holds both sides, because the layer pass already decides
who an effect reaches, and a second slot would be a second vocabulary.

Floating requirements are ADR 0041 data. The new mod kind
**`addBlockRequirement`** is layer 6, and its `Text` names the kind.
Registration panics on an unknown kind, and restore refuses one
(`ErrUnknownEffectKey`). A `ScopedEffect.Scope` works as it does for attacks,
though no card here needs one.

On the card side, `effects.BlockRequirementWhere(kind, appliesTo)` builds a
static, with the shorthands `BlocksEachCombat`, `BlocksEachCombatWhere`,
`AllAbleToBlockDoSo` and `MustBeBlocked`. `effects.BlockRequirementUntilEOT{Target, Kind}`
builds the pinned "this turn" record.

### Decision 56: reach, per defending player; the verb refuses a drop; three checkpoints

This is Decision 49's split, made **per defending player**, because each
defending player declares on their own (Decision 38):

- **reach(D)** is the requirements the staged block assignment obeys, plus the
  best legal **addition** of the defending player's untapped, unassigned
  creatures (`blockRequirementReachLocked`). The requirements are counted
  exactly (`blockRequirementHitsLocked`).
- **The verb.** `checkBlockDeclarationLocked` gets one more set check after the
  pair, count and limit checks (`blockRequirementRefusalLocked`). It refuses a
  declaration that lowers the reach of any pending defender it touches. Two
  examples are a creature sent to block something else while Lure asks for it,
  and a second blocker on an "exactly one" attacker. `DeclareBlocker` is the
  one-entry form of the same verb, so it gets the check too.
- **The checkpoint** is where a defender says their declaration is done. That is
  their `pass_priority` in the step, `finish_blocks`, and `AdvanceStep` leaving
  the step (for every pending defender). Each one is refused while an addition
  would obey another requirement, and the refusal names that requirement.
  `blockCheckpointLocked` runs before the completion (Decision 38), so a refused
  pass completes nothing, announces nothing and moves no priority.
- **Only a pending declaration is judged.** Once a defender has completed, a
  Lure cast afterwards asks nothing of them. The sandbox's late block by hand
  (Decision 38) is also not judged.

The refusal is the existing `illegal_block` frame with a new reason,
**`block_requirement`** (`BlockRefusedError.Requirement` and `SourceName`).
`card_id` is the creature that could obey it. The sentence is built by the
server:

- "Wall One must block Bear if able (Lure)."
- "Their Wall must block this combat if able (Grand Melee)."
- "Gaea's Protector must be blocked if able."
- "… must be blocked by exactly one creature if able."

### Decision 57: the search is a min-cost flow per combination of modes, and its witness is re-checked

Blockers compete for attackers under the count bounds (menace's minimum,
Hungering Hydra's maximum) and the whole-combat limits (Silent Arbiter,
Mirri). A maximum is a capacity, but a **minimum is not**: an attacker takes 0
blockers or at least *m*. So each attacker with a live minimum of two or more,
and each attacker with an "exactly one" requirement, gets a small set of
**modes**: closed, exactly one, or at least *lo*. The search solves one min-cost
flow for each combination of modes (`bestBlockRequirementAdditionLocked`,
capped at 256 combinations; past the cap the rest stay closed).

The network is source → [limit room] → blocker (1) → attacker (1, cost −(the
blocker's `blocks` count + the attacker's `lure` count)) → the attacker's mode
arcs → sink. A mode's first *lo* units cost −2²⁰, so the flow fills every
minimum it can, and the fill is checked afterwards.

The flow is only a search. Each witness is **re-checked by the ordinary
validator** (`checkBlockRestrictionsLocked`, which is everything in
`checkBlockDeclarationLocked` except the requirement check, so the search never
recurses) and **counted exactly**. The refusal and the enumerator are only ever
handed a declaration the verb accepts, together with the gain it really has.
Several whole-combat limits are folded into the tightest room over every
creature any of them counts, which is stricter than the rules and never looser.
A board the search under-counts is weaker than printed, never stronger.

Every caller takes `anyBlockRequirementLocked`'s fast path first. It is false at
nearly every table, and the option generator memoises reach(base) across the
options it judges.

### Decision 58: the enumerator, the bot, the #328 signal and the wire

- **Option generator.** When a requirement is owed, `blockOptionsLocked`
  offers the whole witness first as one option, `BlockOption.Required`. The
  singles and minimum groups may not contain it in one piece, for example a
  Lure'd menace attacker's three blockers. Because the witness is an option,
  the #328 signal (`seatOwesBlockDecision`) and the step-start auto-completion
  (completion point 1) always see a legal block when one is owed. So a defender
  who owes a requirement is never auto-completed past it.
- **Enumerator.** A block the verb would refuse is not offered, because it
  runs the same validator. The defending player's `pass` is withheld while the
  checkpoint would refuse it (`blockRequirementOwed`). The required option is
  offered as one `declare_blockers` move (or `declare_blocker` for a single
  block) labelled "Block as required: …" and marked **`AlwaysLegal`**.
- **Bot.** The runner's decline-to-always-legal fallback (Decision 51) and the
  heuristic's `SafeIndex` step both reach the required move, so a defending
  seat that would rather not chump a Lure'd 4/4 still blocks, and the combat
  ends.
- **Wire.** `CardView.must_block` is one additive, public, omitempty field. It
  is true on each creature in a pending defender's witness
  (`MustBlockForEffect`) and clears once that defender's pass would be
  accepted. The client badges it "MUST BLOCK". The #328 signal already holds
  autopass for a defender with a legal block, so nothing else changes.
  `block_requirement` joins `BLOCK_REFUSAL_REASONS`.

### Proof cards

- **Grand Melee** loses its block-half caveat and ships `full`.
- New and `full`:
  - **Lure** (Aura, `BlockRequirementWhere(lure, AttachedToSource)`).
  - **Prized Unicorn**.
  - **Gaea's Protector**.
  - **Razorgrass Screen** (defender, blocks each combat).
  - **Irresistible Prey** ("must be blocked this turn" record, then a draw).
  - **Taunting Challenge** (a Lure record for the turn).

### Tests

- `game/block_requirements_test.go`:
  - Lure with three potential blockers. Blocking the other attacker is refused.
    Two of three is accepted, but the pass, `FinishBlocks` and `AdvanceStep` are
    each refused, naming the third. With the third added, the pass completes
    the declaration.
  - Lure plus menace. One blocker owes nothing (auto-completed at step start),
    and two owe the pair, while the single is still `too_few_blockers`.
  - "Blocks each combat" against a flyer, and on a tapped creature: nothing is
    owed.
  - "Can't block" beats the requirement. Under Silent Arbiter either creature
    that must block is a legal answer, and a creature with none is refused the
    slot.
  - Must-be-blocked and exactly-one: a second blocker on the exactly-one
    attacker is refused.
  - Judged only while pending.
  - Clone / `RestoreFrom` and a JSON snapshot round trip keep enforcing it.
  - An unaffected table takes the fast path.
  - The search picks the attacker with the most requirements under a limit.
- `game/scoped_effects_test.go` covers the new mod kind.
- `cards/effects/block_requirement_cards_test.go` has one test per proof card,
  through a real attack and the defender's pass. Grand Melee's test covers both
  halves.
- `legal/block_requirements_test.go`: every offered move is accepted
  (`dispatchAll`). The pass is withheld, and the one `AlwaysLegal` move is the
  three walls on the Lure'd attacker. The withheld moves are refused. An
  unaffected table is unchanged.
- `aiseat/block_requirements_test.go`: the heuristic, an aggressive policy and a
  never-blocks policy each put both 2/2s on a Lure'd 4/4, and the combat ends.
  `block_requirements_internal_test.go`: a declining policy takes the required
  block.
- `protocol/must_block_view_test.go`: the stamp appears, and clears once the
  block is made. The face-down table places `must_block` as public.
- Client: `refusalTokens.test.ts` (the token mirror).

### What this does NOT decide

- **Blocking costs** (CR 509.1d, War Cadence). Nothing models them, so nothing
  forces one.
- **Choosing how another player's creatures block** (Brutal Hordechief,
  Invasion Plans' second line). That is a control question, not a requirement.
- **"Blocks each attacking creature if able" / "can block any number"** (Blaze
  of Glory). A creature here blocks one attacker. *(The "any number" half is
  built by #1706, Decisions 60–63; "blocks each attacking creature" is still
  open.)*
- **Provoke, and "target creature blocks it this turn if able"** (Grappling
  Hook, Turntimber Basilisk). These are a requirement on one blocker to block
  one attacker, a fifth kind the `Mod`'s one `Text` cannot name. They need a
  kind that carries the attacker, and are left for a card batch.
- **Predicated Lures** ("all Walls able to block …", Marble Priest; "all
  creatures with flying …", Talruum Piper). They need a predicate on the
  requirement.
- **Watchdog, Nacatl War-Pride, Alluring Scent, Bloodscent** and the other
  "one file, same constructors" cards are left for a card batch. Watchdog also
  needs its "creatures attacking you get −1/−0" static.

## Amendment (2026-09-28, [#1684](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1684)): "blocks IT" and filtered Lures

Follows up the #1597 amendment. Decisions 1–58 stand. That amendment's "What
this does NOT decide" bullets on **Provoke / "target creature blocks it"**,
**predicated Lures** and the **one-file cards** are superseded. Sprint S37
(combat correctness), tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rule

- **Provoke** (CR 702.39a): "Whenever this creature attacks, you may have target
  creature defending player controls untap and block it if able." Grappling Hook
  ("target creature block it", "it" being the equipped creature) and Turntimber
  Basilisk ("target creature block this creature") say the same thing without
  the untap. Each is **one requirement on one creature, obeyed only by blocking
  one particular attacker.** Blocking anything else obeys nothing. A creature
  that left the battlefield and came back is a new object (CR 400.7) and is not
  "it".
- **Filtered Lures**: "All Walls able to block this creature do so" (Marble
  Priest) and "All creatures with flying able to block this creature do so"
  (Talruum Piper) are Lure, except that only the named blockers carry a
  requirement from it.

CR 509.1c is unchanged: a requirement never beats a restriction, so Provoke
aimed at a creature that can't legally block the provoker (a flyer it can't
reach, a menace attacker it can't block alone) asks nothing.

### Decision 59: a fifth kind names the attacking object, and a Lure may carry a registered filter key

**The kind.** `BlockRequirementBlocksAttacker` (`"blocksAttacker"`) joins the
closed vocabulary. Like `blocks`, it sits on the would-be **blocker**.
`BlockRequirement` gains `Attacker ObjectRef`, the instance ID and
`Card.ObjectEpoch` of the attacker it names. It is obeyed when the blocker
blocks the permanent whose instance and epoch both match. The requirement key
(`blockReqHit.key`) is the holder and index, as for `blocks`, so it is one
requirement however many attackers exist.

**The record.** A static can't write this kind, because only a resolving effect
knows which object attacked. It rides the existing `addBlockRequirement` mod
with `Text: "blocksAttacker"` and a new field, **`Mod.Objects []ObjectRef`**,
holding exactly one entry. The field is a slice rather than a pointer or a
struct:

- `TestScopedEffectIsPureData` forbids pointers.
- A struct-valued `ObjectRef` would be written on every mod, and an older
  binary would then refuse every restore point that carries a scoped effect,
  not just the ones that use the kind.
- With a slice, `omitempty` keeps every other mod byte-identical.

Registration (`blockRequirementModProblem`) panics on four things:

- a `blocksAttacker` mod without exactly one object;
- any other block-requirement kind that names an object;
- any other mod kind that names an object;
- an unknown block-requirement kind (as before).

Restore still refuses an unknown kind (`ErrUnknownEffectKey`). The snapshot
shape grows additively (`scopedEffects[].mods[].objects`, and the LKI
characteristic's `BlockRequirements[].Attacker` and `.Filter`), recorded in
`snapshot_shape/v7.txt`. There is no schema bump, because a file written
before the change has neither field. On the card side,
`effects.BlocksAttackerUntilEOT{Blocker, Attacker}` builds the pinned
until-end-of-turn record.

**The filter.** `BlockRequirement` gains `Filter string`, a key into the
engine's blocker-filter registry (`KnownBlockerFilter`,
`RegisterBlockerFilter`). Two keys are built in: `wall` (`HasSubtype("Wall")`,
so a changeling is a Wall) and `flying` (`HasKeyword`). A filter reads the
blocker's **effective** characteristics at the declaration. The filter is a
key and not a closure for two reasons:

- `BlockRequirement` lives in `Characteristic`, which is copied and compared
  with `slices.Equal` (`layer_dependency.go`), and a func field would not even
  compile there.
- ADR 0041's ratchet keeps closures out of anything that is data.

An unregistered key binds nobody, which is weaker than printed and never
stronger. `effects.FilteredLure(key)` builds the static. It and
`blockRequirementStatic` panic at catalog load on an unregistered key, on a
filter set on anything but a Lure, and on a static asked to write
`blocksAttacker`.

**The search.** Decision 57's network keeps its shape. What changes is the
blocker → attacker arc cost. It was −(the blocker's `blocks` count + the
attacker's Lure count). It is now **−`blockPairWeight(b, a)`**, which is:

- the blocker's `blocks` requirements;
- plus its `blocksAttacker` requirements that name *this* attacker;
- plus the attacker's Lures whose filter binds *this* blocker.

Every added requirement is still obeyed by exactly one pair, and each blocker
still has capacity 1. So the flow counts each one at most once, and the
witness is still **counted exactly by `blockRequirementHitsLocked` and
re-checked by the ordinary validator**. Nothing the refusal or the enumerator
is handed can be a declaration the verb refuses. `anyBlockRequirementLocked`'s
fast path now recognises any blocker-side kind.

**The refusal sentence.** The `block_requirement` reason is unchanged. The new
kind reads like a Lure: "Grizzly Bears must block Goblin Grappler if able.",
and "(Grappling Hook)" is added when the source is not the attacker. The wire
is unchanged, since the kind never crossed it. `must_block` and the enumerator's
`AlwaysLegal` required move come from the same witness, so they pick up both
additions for free.

**Provoke is a triggered ability, not a `PrintedKeywords` token.**
`effects.Provoke()` returns an optional `TriggeredAbility`. It watches
`EventAttack` for this creature, targets through
`TargetCreatureDefendingPlayerControls`, untaps the target, and registers the
record. "It" is read off `item.Trigger.Object`, the attacking object's
last-known information, with the epoch it had when it attacked. So the item
is a restore point and captures nothing. Provoke stays out of the closed
keyword table for Exalted's reason. The table is for keywords the engine
reads as a bare string and that another permanent can grant, and nothing
grants provoke. A keyword joins the table only in the change that teaches the
engine to honour it *as a token*, and this change teaches it as a trigger. Two
instances trigger separately (CR 702.39b), which two constructor calls give.

### Cards

All are `full`:

- **Goblin Grappler** (Provoke).
- **Grappling Hook**: double strike, plus `TargetBlocksTheAttacker` on the
  equipped creature.
- **Turntimber Basilisk**: deathtouch, plus a landfall
  `TargetBlocksThisCreature`. The requirement waits for the Basilisk to attack
  this turn, and asks nothing if it never does.
- **Marble Priest**: `FilteredLure(wall)`, plus a standing prevention of
  combat damage dealt to it by Walls.
- **Talruum Piper**: `FilteredLure(flying)`.
- **Alluring Scent** and **Bloodscent**: a Lure record for the turn.
- **Elvish Bard** and **Taunting Elf**: `AllAbleToBlockDoSo`.
- **Canopy Stalker**: `MustBeBlocked`, plus a dies trigger that reads
  `TurnTally.CreaturesDied` on resolution.
- **Watchdog**: `BlocksEachCombat`, plus a layer 7c −1/−0 on creatures whose
  attack target is its controller while it is untapped. The static declares
  `DependsOnAttackingStatus` and rides the tap/untap invalidation.
- **Nacatl War-Pride**: `exactlyOne`, plus X tapped-and-attacking token copies
  of itself exiled at the next end step. Each token carries the same
  requirement through the copied oracle ID.

### Tests

- `game/block_requirements_1684_test.go` covers:
  - The provoked creature must block the provoker. Blocking the other attacker
    is refused, the pass is refused until it blocks, and `must_block` stamps
    exactly that pair.
  - Against a flyer it can't reach, nothing is owed and it may block
    elsewhere.
  - A record naming another epoch of the card asks nothing.
  - The flow puts the one slot under a limit on the provoker.
  - Clone / `RestoreFrom` and a JSON round trip keep enforcing it, and the
    snapshot carries `objects`.
  - Mod validation.
  - The filtered Lure binds only Walls, or only flyers, through a stubbed
    static.
  - An unregistered key binds nobody.
  - The registry.
- `cards/effects/block_requirement_cards_1684_test.go` has one test per card:
  its main behaviour through a real attack and the defender's pass, plus one
  refusal.
- `legal/block_requirements_1684_test.go`:
  - Every offered move is accepted.
  - The pass is withheld, and the one `AlwaysLegal` move is the provoked
    creature on the provoker.
  - No offered move sends it at the other attacker.
  - The withheld moves are refused.

### What this does NOT decide

- **Blocking costs** (CR 509.1d) and **"blocks each attacking creature"**
  remain as the #1597 amendment left them.
- **A filtered Lure as a data record** ("all Walls able to block target
  creature this turn do so"). No card needs one. It would be a filter key on
  the mod, validated like the kind.

## Amendment (2026-09-28, [#1706](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1706)): a creature that blocks more than one attacker

Decision 18 put "blocking an additional creature" out of scope because
`BlockingTarget` was a single ID, and the #1597 amendment's "What this does
NOT decide" said again that "a creature here blocks one attacker". This
amendment builds it. Decisions 1–59 stand; that bullet of Decision 18, and the
"can block any number" half of the #1597 bullet, are superseded. Sprint S37
(combat correctness), tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).
CR numbers were checked against the pinned edition (`MagicCompRules 20260819.txt`).
Oracle text was read from the 2026-09-23 Scryfall dump.

### The rule

- **CR 509.1a/b.** The defending player chooses which creatures block and
  which attacker each one blocks. A creature blocks one attacker, unless an
  effect lets it block more: "can block an additional creature each combat"
  (High Ground, Two-Headed Giant of Foriys), "an additional ninety-nine"
  (a monstrous Hundred-Handed One), or "can block any number of creatures"
  (Palace Guard). The number is part of the declaration's legality, like
  menace's minimum. Several "additional" effects add up.
- **CR 510.1d.** A blocking creature assigns its combat damage to the creatures
  it is blocking. If it blocks none (they were removed from combat), it assigns
  none. If it blocks exactly one, all of the damage goes there. If it blocks two
  or more, "its controller divides it among them as they choose". There is no
  order and no lethal-first rule, and trample does nothing for a blocker.
- **CR 509.3a/b.** "Whenever this creature blocks" triggers once, however many
  attackers the creature blocks. "Whenever this creature blocks a creature"
  triggers once for each attacker.

### Decision 60: the capacity is on the characteristic, and the set rides beside the old field

**Capacity.** `Characteristic.AdditionalBlocks int` and
`Characteristic.BlocksAnyNumber bool` are written by ordinary layer statics and
are only ever added to, like `Restrictions` (§1). `game.BlockCapacity(c)` is
the one reader. It returns 1 by default, 1 + `AdditionalBlocks`, or 0 for "any
number".

- A creature's own line goes with its abilities (CR 613.1f). This happens
  because its catalog static is not applied once `CatalogAbilityKey` is empty.
- High Ground's and Echo Circlet's lines do not go, because those effects
  belong to their sources. This is §1's argument for Pacifism.
- Both fields are compared by `sameCharacteristic`. They are `omitempty`, so
  every other snapshot path is unchanged.

The card-side builders are `effects.CanBlockAdditional(applies, n)` and
`effects.CanBlockAnyNumber(applies)`. Both are layer 6, with the scope as
their argument (Decision 41's rule).

**The set.** `Card.BlockingTarget` stays as the FIRST attacker a creature
blocks. The new `Card.AlsoBlocking []uuid.UUID` holds the rest, in
declaration order.

- There are about 50 "is it blocking" reads of `BlockingTarget` across the
  engine, the view, the bots and the tests. They stay correct without being
  touched.
- `BlockedAttackers()` is the one reader of the whole set, and
  `IsBlockingAttacker(id)` is the pair test.
- `setBlockingSet` and `clearBlocking` are the only writers. Every
  `BlockingTarget = uuid.Nil` in the engine now calls `clearBlocking`, so the
  two fields cannot disagree.

**Rejected: replace `BlockingTarget` with a slice.** It is the cleaner
shape, but it would change every reader and every test, and the snapshot and
wire keys along with them. It would also buy nothing that
`BlockedAttackers()` does not already give.

### Decision 61: the declaration works on a set, and adds rather than re-points when there is room

The validator's working copy (Decision 13's `base` and `after`), the
whole-combat limit tallies (Decision 43) and the CR 509.1c search
(Decision 57) all now read a `blockAssignment`, which maps each blocker to the
attackers it blocks.

**The entry rule.** An entry `(blocker, attacker)` naming a pairing that is
already stored is idempotent, as before. Otherwise:

- **Capacity 1** re-points the blocker, exactly as the sandbox's "re-declare
  blocker" always has. The attacker it leaves is *touched*, so its count
  bounds are judged.
- **Room left** adds the attacker to the set.
- **No room left** refuses the whole declaration with the new reason
  `blocker_capacity` (`BlockRefusal.N` is the capacity). The sentence is "Two-Headed Giant of
  Foriys can't block more than two creatures each combat." A full
  multi-blocker is never silently re-pointed, because that would take back a
  block the defender chose. Undo and `clear_combat` remain the way to change
  one.

**What falls out unchanged:**

- **Counts are per attacker.** One creature blocking three attackers is one
  blocker of each. Menace still needs two creatures, and a Hungering Hydra
  still takes one.
- **Limits count creatures.** `blockLimitTallyLocked` counts the blocker keys,
  so a creature blocking two attackers is one creature under Silent Arbiter.
- **Pair legality is per pair.** Each entry is still judged by
  `BlockPairRefusalLocked` and the #1339 defender check.

**The option generator** (Decision 14) keeps a blocker with room eligible:
`BlockerEligible` now accepts "not blocking, or has room". It never offers a
blocker an attacker that blocker already blocks, because that entry would
change nothing, so singles only ever add. Every option still passes through the
validator. The enumerator, the #328 signal and the bots follow with no new
code.

**The requirement search** (Decision 57, `block_requirements.go`) keeps its
guarantee: the witness is counted exactly and re-checked by the ordinary
validator. The network changes in three places:

- **Blocker room.** A blocker with room left enters with that room, not with
  1. A creature already blocking takes part only for the room it has left,
  because an addition never re-points.
- **"Blocks each combat" is charged once.** Decision 59's pair weight
  included the blocker's `blocks` count, which would count it once per
  attacker for a multi-blocker. It now costs its weight on the blocker's
  FIRST unit (a first source arc of capacity 1), and the rest of the room is
  a second arc at cost 0. A blocker that is already blocking has obeyed it
  already, so both of its arcs cost 0. `blockRequirementHitsLocked` counts it
  once too.
- **Limits.** A blocker that is already blocking has already been counted by
  a whole-combat limit, so it bypasses the limit node. A limited blocker that
  is not blocking yet keeps a single unit through that node. "Counts once, then
  carries more" cannot be expressed as a flow, and one unit is the weaker
  answer.

Lures and "blocks that attacker" stay per pair, so a Palace Guard facing two
Lure'd attackers owes both blocks.

### Decision 62: the blocker divides its damage through the existing prompt

`assignAndDealCombatDamageLocked` builds its per-attacker blocker lists from
`BlockedAttackers()`. A blocker whose set still holds two or more **live**
attackers (on the battlefield and attacking) does not deal damage inside the
attacker loop. Instead it is handled after the loop:

- **Two or more live attackers left.** It queues the CR 510.1c
  damage-assignment prompt with the roles turned round:
  - the frame's `AttackerID` is the blocker, the damage source;
  - `BlockerIDs` are the attackers, the recipients;
  - the chooser is the blocker's controller;
  - `DamageAssignmentFrame.BlockerDivides` is set (`omitempty`).
- **One live attacker left.** It deals that attacker all of its damage, with
  no prompt.
- **None left.** It deals nothing.

`ResolveDamageAssignment` skips the lethal-first order for a `BlockerDivides`
frame, and still refuses trample, because `AllowTrample` is false. Everything
else is reused unchanged:

- the source keywords snapshotted at queue time (lifelink, deathtouch,
  infect, the LKI for protection);
- the resume path;
- the table gate (#702, #730): the step cannot end until the defender
  answers;
- the enumerator's canonical answer, which is a valid free split;
- the bots' use of that answer.

The prompt's reason is "Divide combat damage among the creatures it blocks".

### Decision 63: announcements, snapshot and wire

- **Announcements.** `Game.announcedBlocks` becomes blocker → the attackers its
  `EventBlock`s named. The lock-in announces each pair not yet announced, and
  numbers it in `EventBlock.Amount`: 1 for the blocker's first pair, 2 for its
  second, and so on. `effects.selfBlocksOnce` is "whenever this creature
  blocks" (CR 509.3a) and reads only `Amount <= 1`. Savvy Hunter, Smuggler's
  Copter and Guardian of the Gateless use it. Brimaz ("blocks a creature",
  CR 509.3b) keeps the per-pair reader. `EventBecomesBlocked` is still once
  per attacker.
- **Snapshot, additive, no bump.**
  - The card mirror gains `alsoBlocking` (`omitempty`).
  - `announcedBlocks` keeps its key and writes each blocker's FIRST
    announced attacker. The rest ride a new `announcedAlsoBlocks`
    (`omitempty`).
  - A file from before #1706 has neither new key, so it restores every block
    and announcement as the single pair it described.
  - An older binary reading a new file keeps each blocker's first attacker.
    That is the one block it can represent.
  - `testdata/snapshot_shape/v7.txt` records the new paths.
- **Wire, additive and public.**
  - `CardView.block_capacity` is set when the capacity is 2 or more, and
    `blocks_any_number` is set instead for "any number". Both are read off
    the effective characteristic. A face-down creature prints nothing of its
    own (CR 708.2), so they survive the face-down redaction.
  - `CardView.blocking_targets` lists every attacker when the card blocks two
    or more. Its first entry repeats `blocking_target`.
  - `damage_assignment.blocker_divides` marks the division prompt.
  - `blocker_capacity` joins the refusal tokens.
- **Client, kept small.**
  - The two-click flow needs no change, because the server adds rather than
    re-points for a blocker with room.
  - Combat arrows draw one arrow per blocked attacker.
  - The card menu's row reads "Also block" and offers only the attackers the
    creature is not blocking yet (`blockerHasRoom` and `blockedAttackersOf`
    read the stamps and derive nothing, §6).
  - The damage prompt says "Divide its N damage among them however you like".
- **Bot.** The heuristic's "already blocked" tally reads `blocking_targets`.
  Everything else comes from the enumerator.

### Proof cards

All are `full`:

- **Brave the Sands** and **Hundred-Handed One** lose their caveats. The
  Giant's is a `Monstrous()`-gated `CanBlockAdditional(99)`.
- **Palace Guard**, **High Ground**, **Two-Headed Giant of Foriys**, **Wall of
  Glare**, **Echo Circlet** and **Watcher in the Web** are new.
- **Guardian of the Gateless** is new. Its "+1/+1 for each creature it's
  blocking" triggers once and reads `BlockingCountForEffect` on resolution.

### Tests

- `game/multi_block_test.go` covers, with stubbed statics:
  - Capacity 2 adds a second attacker and refuses a third, alone or inside one
    declaration of three.
  - "Any number" blocks five attackers.
  - An ordinary blocker still re-points.
  - One `EventBlock` per pair, numbered, and one `EventBecomesBlocked` per
    attacker.
  - The division prompt: both attackers' damage lands on the blocker, a
    lethal-first-breaking split is accepted, and trample is refused.
  - A blocker with one live attacker left deals it everything, with no
    prompt.
  - Menace still needs two creatures.
  - Two Lure'd attackers owe both blocks from one Palace Guard, and the pass
    names the missing one.
  - "Blocks each combat" is counted once.
  - A one-creature limit counts the multi-blocker once.
  - The option generator stays legal and never repeats a pairing.
  - Clone and `RestoreFrom` (including aliasing) and a JSON round trip, with
    the announcements.
  - A pre-#1706 snapshot restores its single block.
- `legal/multi_block_test.go`: the enumerator offers the Giant each attacker it
  does not block yet, and nothing once it is full. Every offer dispatches, and
  the withheld third block is refused with `blocker_capacity`. Palace Guard is
  offered every attacker until it has blocked them all.
- `aiseat/multi_block_test.go`: the heuristic and the aggressive policy finish
  a combat against Palace Guard and the Giant. The aggressive one blocks two
  attackers with one creature and answers the division prompt.
- `protocol/multi_block_view_test.go` covers the capacity stamps, and
  `blocking_targets` only for two or more, and `blocker_divides` on the
  prompt. `face_down_view_test.go` places the three card fields as public.
- `cards/effects/multi_block_cards_test.go` has one test per proof card. It
  also covers Savvy Hunter blocking two and making one Food, and two High
  Grounds adding up. `batch16_test.go`'s Brave the Sands test now pins the
  second line.
- Client: `attackTargets.test.ts` and `contextMenu.test.ts`, plus the
  refusal-token mirror.

### What this does NOT decide

- **"Can block an additional creature this turn" and "can block any number of
  creatures this turn"** from a resolving spell or ability. Coastline Chimera,
  Mounted Archers, Anurid Swarmsnapper, Luminous Guardian, Give No Ground,
  Valor Made Real, Act of Heroism and Yare all need an ADR 0041 data-record mod
  that writes the capacity. It would be additive, like `addBlockRequirement`.
- **"Blocks each attacking creature if able"** (Blaze of Glory) is a
  requirement kind on the blocker, obeyed per attacker.
- **"Whenever this creature blocks two or more creatures"** (Lairwatch Giant)
  is a trigger condition. It is readable from `BlockingCountForEffect` and was
  left for a card batch.
- **Conditional capacity** (Kemba's Legion's per-Equipment count, Cenn's
  Tactician, Entourage of Trest, Foriysian Totem, Iona's Blessing, Vanguard's
  Shield) is one file each with the two builders, and was left for a card
  batch.
- **Re-pointing a multi-blocker away from an attacker.** The verb only adds;
  undo is the way back, as for every other staged block.

## Amendment (2026-09-28, [#1715](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1715)): capacity from a resolving effect, "blocks each attacking creature", and "blocks two or more"

The #1706 amendment's "What this does NOT decide" named three follow-ups
this amendment builds: capacity from a resolving spell or ability, Blaze of
Glory's requirement, and Lairwatch Giant's trigger. Decisions 1–63 stand.
Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880). CR numbers were
checked against the comprehensive rules effective 2026-08-07. Oracle text was
read from the 2026-09-23 Scryfall dump.

### The rule

- **CR 509.1a/b** (as in the #1706 amendment). "Can block an additional
  creature this turn" and "can block any number of creatures this turn" are
  the same capacity as the static forms, for the turn.
- **CR 509.1c.** "It blocks each attacking creature this turn if able" is a
  requirement for each attacking creature. The declaration has to obey the
  most requirements it can without breaking a restriction. A creature that
  can block only two of three attackers owes two blocks, and a flyer it can't
  reach asks nothing.
- **CR 509.3e.** An ability that triggers when a creature blocks "a particular
  number of creatures" triggers if it blocks that many when blockers are
  declared, and an effect that adds blockers can also make it trigger.
- **CR 802.2** (attack multiple players, which Commander uses). "As the combat
  phase starts ... all the attacking player's opponents are defending players
  during the combat phase." CR 506.2 says the same of a two-player game's
  nonactive player.

### Decision 64: turn-scoped capacity is two ADR 0041 layer-6 mod kinds

`addBlockCapacity` reads `Amount`, the number of ADDITIONAL attackers (at
least 1). `blockAnyNumber` reads nothing. Both are layer 6, and their `Apply`
writes the fields the #1706 statics write: `Characteristic.AdditionalBlocks +=
Amount` and `BlocksAnyNumber = true`. So records add up with each other and
with a static, "any number" beats any count, and `game.BlockCapacity` stays
the one reader. Nothing in the block validator, the requirement search, the
option generator, the view or the bot changes.

The record is pinned to the creature (CR 611.2c; a single target is the same
set either way) and lasts until cleanup (`DurationUntilEndOfTurn`). Being data,
it rides `Clone`, undo and the snapshot. A restore point naming either kind in
an older binary is refused as an unknown kind (ADR 0041 P4). An
`addBlockCapacity` with `Amount < 1` panics at registration and is refused at
restore (`ErrUnknownEffectKey`), because it would grant nothing, or take
capacity away, which no card prints.

Card side: `effects.BlockCapacityUntilEOT{Target, Additional | AnyNumber}` for
a stand-alone grant. `blockCapacityMods` lets a card fold the grant into ONE
record with a pump when the printed sentence is one effect (Give No Ground's
"+2/+6 ... and can block any number", Act of Heroism's "+2/+2 ... and can
block an additional creature"; CR 613.7).

### Decision 65: `blocksEach` is Lure said from the blocker's side

A sixth `BlockRequirementKind`, `"blocksEach"`, sits on the would-be BLOCKER.
It is counted per attacker:

- `blockPairWeight` adds one for every (blocker, attacker) pair, so the
  min-cost flow prefers every pair it can afford.
- `blockRequirementHitsLocked` records one hit per attacker blocked.
- `blockReqHit.key` keys a `blocksEach` hit on its attacker, as a Lure's is
  keyed on its blocker. That keying is what lets the refusal name the attacker
  left out.
- `blockerSideRequirement` includes it, so the fast path sees it.

The capacity bounds it for free: the search gives a blocker only the room it
has, so without "any number" the requirement is obeyed as far as capacity
allows. Blaze of Glory writes both mods in one record. The refusal sentence
is Lure's pair form ("Wall must block Bear if able (Blaze of Glory)."). There
is no wire change: the kind is not projected, and `must_block` still names
each owing blocker's first required attacker.

### Decision 66: "defending player" on a spell is every opponent, for the whole combat phase

`Game.IsDefendingPlayerForEffect(seat)` is true during the combat phase for
any live player other than the active player (CR 802.2; CR 506.2 for two
players). It is false outside combat. `effects.ControlledByDefendingPlayer()`
is the target predicate for Yare's and Blaze of Glory's "target creature
defending player controls". This is deliberately NOT the block verb's
question. Who may block a particular attacker is still
`isDefendingPlayerLocked` / `defendingPlayerForAttackerLocked`: the player
THAT attack is aimed at. An attacking creature's own trigger keeps
`TargetCreatureDefendingPlayerControls` (CR 802.2a). Blaze of Glory's "before
blockers are declared" is a `CastCondition` on the beginning of combat and
declare attackers steps. That is when every opponent is already a defending
player, before anything attacks.

### Decision 67: "blocks N or more" reads the numbered `EventBlock`

The lock-in already numbers each blocker's pairs in `EventBlock.Amount`
(#1706). The event numbered N is the one that takes the creature to N, so
`effects.selfBlocksAtLeast(ev, source, N)` is `Amount == N`. That triggers
once per declaration however many more it blocks, and never for a creature
that blocks fewer. A block added after the lock-in (the sandbox's late block)
is announced with its own number, so it takes a creature from one to two
exactly as CR 509.3e's "effects that add ... blockers" does. No new event and
no batch bookkeeping.

### Cards

All are `full`:

- **Coastline Chimera**, **Mounted Archers**, **Anurid Swarmsnapper** and
  **Luminous Guardian** activate `BlockCapacityUntilEOT` on themselves.
- **Give No Ground**, **Valor Made Real** and **Act of Heroism** are
  resolving grants.
- **Yare** targets a creature a defending player controls.
- **Blaze of Glory** is "any number" plus `blocksEach`, cast only before
  blockers.
- **Lairwatch Giant** has a static +1 and the Decision 67 trigger.

### Tests

- `game/multi_block_followups_test.go`:
  - A +1-this-turn record blocks two attackers, and the creature blocks one
    on the next turn it is attacked.
  - Records add up, and "any number" beats them.
  - A zero amount panics.
  - Clone and undo, a JSON round trip, and a malformed restore refused.
  - `blocksEach` with "any number": a companion blocker may join, the pass
    and `finish_blocks` are refused naming the wall and a missed attacker,
    and all three blocked passes (the flyer excepted).
  - `blocksEach` with capacity 2 owes exactly two.
  - `IsDefendingPlayerForEffect` in main, beginning of combat, and for an
    eliminated player.
  - `scoped_effects_test.go` has a layer case for each new kind.
- `legal/multi_block_followups_test.go`: a +1 record is offered two attackers
  and then none, with the third refused `blocker_capacity`. Under
  `blocksEach` the pass is withheld, the one `AlwaysLegal` move puts the wall
  on every attacker, every offer dispatches, and the pass returns.
- `aiseat/multi_block_followups_test.go`: the heuristic, aggressive and
  never-blocks policies all end a combat in which a blazed 2/2 blocks all
  three forced attackers and divides its damage.
- `cards/effects/block_capacity_eot_cards_test.go`: one test per card,
  including:
  - Yare refused in a main phase and on the active player's creature.
  - Blaze of Glory refused in the declare blockers step.
  - Lairwatch Giant: one trigger for two, none for one.
  - Valor Made Real through a restore point.

### What this does NOT decide

- **Re-pointing a multi-blocker away from one of its attackers.** It needs a
  new action (remove one pair), an enumerator move and a client affordance.
  Undo and `clear_combat` remain the way back.
- **Conditional capacity statics** (Kemba's Legion and similar) belong to a
  card batch, as before.
- **The bot's attack-side estimates** (`aiseat/heuristic/trample.go`,
  `unblockedPower`) still assume one attacker per blocker. That is weaker
  play, not an illegal move.

---

## Amendment (2026-10-03, [#1501](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1501)): the declaration comes before priority, and a finished declaration is finished

Decision 38's "What this does NOT decide" kept two sandbox allowances on
purpose: a defender could still block by hand after their declaration was
complete, and the active player still received priority as the declare
blockers step began, before anyone had declared. This amendment retires both.
Decisions 1–67 stand; Decision 38's "What stays permissive" paragraph and its
completion point 3 are narrowed as below. Sprint S37 (combat correctness),
tracker [#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rule

- **CR 509.1.** Declaring blockers is the turn-based action the step begins
  with. In Commander every defending player declares for themselves (CR 802.4a
  — a defending player blocks only creatures attacking them, a planeswalker
  they control or a battle they protect).
- **CR 117.3a.** The active player receives priority at the beginning of a
  step only after its turn-based actions are done. Nobody has priority while
  blockers are being declared.
- **CR 509.1h.** An attacking creature with no blockers declared for it is
  unblocked, and stays so. A creature put onto the battlefield attacking after
  the declaration (ninjutsu) was never part of it, so it can't be blocked.

### Decision 68: a finished declaration refuses a late block

`checkBlockRestrictionsLocked` refuses a NEW pairing whose blocker's controller
has already completed their declaration (`Game.blocksDeclared`), with a new
reason, **`blocks_declared`** (`BlockReasonBlocksDeclared`, `block_legality.go`).
Three details:

- **Last, not first.** The refusal is noted when the entry is checked (after
  `not_defending`, so the player it names is the attack's defending player)
  and returned only after every other check passes. A block that is illegal
  anyway reports what is wrong with it. That matters for the commonest late
  block: a defender with no legal block completes "declared, none" as the step
  begins (Decision 38's completion point 1) without doing anything, and
  "it has flying" tells them more than "you have finished declaring".
- **A standing pairing is not re-judged**, as before. Repeating a block the
  declaration already holds is still a no-op success, so a duplicated frame
  is harmless.
- **The sentence is about the player:** "You have already finished declaring
  blockers this combat." to the defender, "P2 has already finished declaring
  blockers this combat." to anyone else.

The option generator already answered empty for a declared defender
(Decision 38), so the enumerator, the bot and the #328 signal offered nothing
the verb now refuses. #830's "a late block announces its own block" has no
caller any more. The lock-in at the top of `runStateChecksLocked` stays as a
belt. "A ninja that entered attacking after the declaration can't be blocked"
is now an engine fact.

### Decision 69: priority is parked while anyone is declaring

As the step begins, after completion point 1, `beginBlockDeclarationLocked`
(`block_completion.go`, called from the step-entry hook's `StepDeclareBlockers`
case) sets `Turn.PriorityHolder = NoPriority` if any defending player is still
declaring. This is the cleanup step's discard parking (`cleanup.go`) applied to
another turn-based action. While parked:

- nobody can pass, cast, activate or take a special action. The engine's
  `PassPriority` answers `ErrNoPriority`, and the dispatcher's
  `requirePriorityHolder` refuses a seated caller with `ErrNotPriorityHolder`
  in this one parked step. It used to wave every caller through whenever
  nobody held priority; untap and cleanup keep that pass-through.
- a defender declares with the block verbs and finishes with `finish_blocks`.
  Neither was ever priority-gated.
- the last completion hands the active player priority, after state-based
  actions and the trigger drain (`closeBlockDeclarationIfCompleteLocked`,
  unchanged). That is the post-block window ninjutsu is activated in, now the
  only window the active player gets in the step before the defenders' passes.

Every path that can leave the table parked with nobody left to wait on hands
priority on:

| Path | Where |
|---|---|
| The last `finish_blocks` | `FinishBlocks` → `closeBlockDeclarationIfCompleteLocked` |
| The cursor leaving the step (completion point 4) | `completeAllBlockDeclarationsLocked` unparks before AdvanceStep's CR 117.4 drive, which passes from the active player |
| A declaring defender conceding | `Concede` → `settleBlockDeclarationLocked` |
| Anything else that removes the last pending defender (a sandbox `clear_combat`, a hand-moved attacker, a mana ability whose sacrifice took the attacker) | `actions.Dispatch` → `Game.SettleBlockDeclaration`, beside `SettleResolution` |

A defender with nothing to block with is never waited on: completion point 1
has declared none for them, and when every defender is in that position the
step does not park at all. A disconnected defender stalls the step exactly as
a disconnected priority holder stalls any other. The way out is the same:
`advance_step`, which the active player may send (any seated player could, until #4131 narrowed it to the active player and the priority holder; priority is parked here, so it is the active player), completes every pending
declaration as whatever is staged.

**Completion point 3 survives, narrowed.** A declaring defender's
`pass_priority` still completes their declaration, but a live table no longer
gives a pending defender priority. Two shapes still reach it: a restore point
written before this change mid-step (the active player holding priority with a
defender pending), and a player who became a defending player after the step
began (an attack reselected onto them). Both play as #1279 left them. The
bot's block grace (`Runner.shouldHoldForBlockers`) is kept for the same two
shapes. In the parked flow it has nothing to hold for.

Undo needs nothing new: `Turn.PriorityHolder` rides `Clone` / `RestoreFrom`
and the snapshot as it always has, so undoing a finish comes back parked with
the defender pending, and undoing past the step's start comes back with the
active player holding priority in declare attackers.

### Decision 70: `finish_blocks` is a legal move, always legal

Without priority a defender has no pass, so the enumerator offers
**`finish_blocks`** as its own kind (`legal.KindFinishBlocks`, `combat.go`
`finishBlocksMove`): to a seat whose declaration is pending and that owes no
CR 509.1c requirement. It is labelled "No blocks", or "Done blocking" once a
block is staged, carries no card and no params, and is marked **AlwaysLegal**.
FinishBlocks is idempotent, and nothing another seat can do while priority is
parked makes it refuse. AlwaysLegal is what keeps a bot defender from holding
the table: the runner turns a policy's decline into the window's always-legal
answer (#544, #1571), so a defender whose policy wants no block still finishes.
While a requirement is owed the finish is withheld, exactly as the pass was,
and the required blocks are the AlwaysLegal move (#1597).

It is a new kind, not a pass, on purpose. The wire's `legal_actions.pass` and
the client's response-window predicates read `pass` as "the viewer may pass
priority", which a declaring defender may not. The heuristic prices it as the
pass it stands in for (`payoffOf`, and `decideGeneral` falls back to it when
there is no pass). The legal-actions digest skips it, since it has no source.
The client already had the affordance: #1279's action-dock block request ("No
blocks" / "Done blocking", ADR 0111 PR 3) sends `finish_blocks`. Its one-click
"No blocks + pass" now only finishes, because the defender never holds
priority while pending. The dock's status line, which said nothing to a viewer
without priority, now names who the table is waiting on: "waiting for Bob to
declare blockers" (`dockHint.ts`).

### Tests

- `game/block_completion_test.go`:
  - Priority is parked until the defender declares: a pass before the
    declaration is `ErrNoPriority`, the finish hands the active player
    priority in the step, and that post-block window passes to the defender
    rather than ending the step.
  - Parked for two defenders (`TestSecondOfTwoDefendersClosesTheDeclaration`)
    and three (`TestThirdOfThreeDefendersClosesTheDeclaration`). Only the last
    finish moves priority.
  - A defender with nothing to block with is not waited on. Alone, there is no
    parking. Beside a defender who is declaring, only that one is waited on.
  - The legacy shape: a pending defender holding priority completes by
    passing.
  - A late block is refused with `blocks_declared`, stores and announces
    nothing, and reads correctly to both viewers. A late block that is illegal
    anyway reports its own reason (`flying`).
  - A creature put onto the battlefield attacking after the declaration
    cannot be blocked: no option, no #328 signal, the verb refuses, and it
    connects.
  - A declaring defender conceding unparks priority. `SettleBlockDeclaration`
    is a no-op while someone declares and unparks after `ClearCombat`.
  - Undo across the parked step, both ways.
- `game/block_declaration_test.go`: the lock-in happens at the defender's
  finish, and a re-point after the lock-in is refused, while undo back across
  the lock-in reopens it. `block_defender_test.go`: a set repeating a standing
  pairing beside a late new one is refused for the new one, not re-judged for
  the standing one.
- `cards/effects/ninjutsu_test.go`: Ninja of the Deep Hours, ninjutsu'd in
  after the defender declared none, cannot be blocked by an untapped Wall and
  connects.
- `legal/finish_blocks_test.go`: the move's shape and lifecycle (offered only
  while pending, AlwaysLegal, never to the active seat, gone once declared,
  dispatch hands the active player priority). At a four-seat table with a free
  defender, a Lure'd one and one with nothing, every declaring seat always
  has an AlwaysLegal move, and taking them seat by seat ends the declaration.
  The Lure, provoke and blocks-each move tests now withhold `finish_blocks`
  where they withheld the pass.
- `actions/declare_blockers_test.go`: every seated pass is refused while
  parked, the defender still blocks and finishes, and the active player then
  passes. `clear_combat` while parked is settled by `Dispatch`.
- `aiseat`: a defender bot whose policy declines everything still finishes its
  declaration (`TestDefenderBotThatDeclinesStillFinishesItsDeclaration`). The
  heuristic finishes when nothing is worth blocking and still blocks when
  something is. The combat drivers ask a declaring defender before the priority
  holder, and turn its decline into the always-legal answer the way the runner
  does. The block-grace tests build the legacy shape they cover.
- `protocol/legal_actions_test.go`: while parked, the active seat gets no
  digest, and the defender's has no pass and its moves carry `finish_blocks`.
  The two-deciders gate builds the legacy shape.
- Client: `dockHint.test.ts` (the waiting line). The regenerated
  `legal_actions_agreement.json` fixture carries the parked frame.
- e2e (`autopass-blockers-328.spec.ts`): the defender's window holds with
  priority parked, and one "No blocks" click finishes and hands the attacker
  priority.

### What this does NOT decide

- **A player who becomes a defending player after the step began** (an attack
  reselected onto them, #1343) is still asked to declare, though the
  declaration happened before they were defending. That is the legacy shape
  above. Closing it needs a "the declaration as a whole is over" record beside
  `blocksDeclared` ([#2021](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2021)).
  *Closed by #2021 (Decision 74, amendment of 2026-10-09).*
- **Triggers that wait in the parked step.** Triggers drained at the step's
  entry ("at the beginning of the declare blockers step", or one a completion
  point 1 declaration set off) go on the stack while priority is parked and
  resolve after the declaration, below the triggers the later declarations
  produce. The rules put them all on the stack together the next time a player
  would receive priority, in APNAP order (CR 603.3b). The difference is the
  order within one controller's batch, and no card in the catalog reads it.
- **A disconnected defender** still holds the step until someone sends
  `advance_step`. A per-seat timeout belongs to the table-pacing work, not to
  the rules.

## Amendment (2026-10-08, [#2050](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2050)): a Lure on only your opponents' creatures

Follows up the #1597 and #1684 amendments. Decisions 1–70 stand. The #1684
amendment's filtered Lure described the blocker; this one describes who
controls it. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rule

You Look Upon the Tarrasque's "All creatures your opponents control able to
block that creature this turn do so" is narrower than Alluring Scent's. When
the target is an opponent's creature attacking you, your own creatures are
not required to block it, and a plain Lure would force them to. That is
stronger than printed, so the card waited.

### Decisions

71. **The exemption is a player, not a characteristic filter.**
    `BlockRequirement.ExceptController` names the player whose creatures the
    Lure does not bind. Zero is an ordinary Lure. `bindsBlocker` checks it
    first: a blocker that player controls at the declaration is not bound,
    any other blocker is, and a nil blocker is not. It is read at the
    declaration like `Filter`, so a creature that changed hands since the
    effect resolved is judged by its controller now.
72. **The same record, one more field.** A resolving effect writes it with
    `game.AddLureExceptMod(controller)`, a `ModAddBlockRequirement` of kind
    `lure` whose `Mod.Player` is the exempt player. `Mod.Player` is already
    serialised, so undo, `Clone` and a restore point need nothing new.
    Registration refuses a player on any other kind (`blockRequirementModProblem`).
    `effects.BlockRequirementUntilEOT.ExceptController` is the card-side
    spelling and panics on a non-Lure kind.
73. **Every reader goes through `bindsBlocker`.** The block search, the
    CR 509.1c checkpoint, `blockPairWeight` and the enumerator already ask it,
    so the enumerator and the bots follow without a change of their own. A
    legal-package test pins that a defender whose creatures are all spared is
    offered `finish_blocks` and no required block.

### Tests

- `game/block_requirements_2050_test.go`: `bindsBlocker` spares the exempt
  player and binds others, a nil blocker, and an ordinary Lure is unchanged.
  `block_requirements_1684_test.go`'s validation table gains a Lure naming a
  player and a non-Lure naming one.
- `legal/block_requirements_2050_test.go`: the defender is offered
  `finish_blocks` and no required block.
- `cards/effects/you_look_upon_the_tarrasque_test.go`: the caster's opponent
  must block with every creature able; the caster's own creatures need not;
  the target is 7/7 and indestructible; Run and Hide prevents combat damage
  to the caster's creature and not to the opponent's, nor non-combat damage.

### What this does NOT decide

- **"Opponents" is "every player but the controller."** Commander has no
  teams, so the two coincide; a team format would need the exemption to be a
  set.
- **A Lure that spares a creature type or a keyword and a player together.**
  The two narrowings compose by both applying; no card needs it.

## Amendment (2026-10-08, [#2744](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2744)): "attacks an opponent with the most life"

Galactus, Devourer of Worlds prints "Galactus attacks an opponent with
the most life among your opponents each combat if able unless you
control a creature named Silver Surfer, Galactus's Herald." It is one
CR 508.1d requirement, but it can only be obeyed by attacking certain
players.

- **The shape.** `AttackRequirement` gains a third form,
  `MostLifeOpponentOf`: the seat whose opponents are compared, which is
  the source's controller. `obeyedBy` accepts an attack only on a player
  who is still in the game, is not that seat, and has the most life
  among that seat's opponents. Ties count each tied player.
- **When life is read.** At judgement, like every other `obeyedBy`
  read. The CR 508.1d maximisation, the verb refusals, the checkpoint,
  `MustAttackForEffect` and the enumerator all see the life totals as
  they are when the attack is declared, so nothing goes stale.
- **The sentence.** "Galactus, Devourer of Worlds must attack an
  opponent with the most life if able."
- **The exemption.** "Unless you control a creature named …" is the
  static's `AppliesTo`. It reads the card's own name and type line,
  which layer 1 has already rewritten for a copy (ADR 0043), so a Clone
  of the named creature counts.
- **Still open.** Gideon Jura's "attacks Gideon Jura if able"
  (`attack-requirement-on-a-permanent`, #2567) needs a requirement on
  one permanent. It is another target restriction of the same kind, and
  should be a sibling field next to this one rather than an overload of
  it.

## Amendment (2026-10-09, [#2021](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2021)): a player who becomes a defending player after the declaration does not declare

Closes the first item in the #1501 amendment's "What this does NOT decide".
Decisions 1–73 stand. Decision 69's paragraph on completion point 3 is
narrowed: of its two shapes, only the restore point written before #1501
remains. Sprint S37 (combat correctness), tracker
[#880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/880).

### The rule

- **CR 509.1.** "First, the defending player declares blockers." It is one
  turn-based action, taken as the declare blockers step begins. Only a player
  who is a defending player at that moment declares.
- **CR 508.5 / 802.2a.** A creature's defending player is the player it is
  attacking, the controller of the planeswalker it is attacking, or the
  protector of the battle it is attacking. That can change after the
  declaration: CR 508.7a reselects what an attacker is attacking, and CR
  508.4 puts a creature onto the battlefield attacking a player the attacking
  player chooses. A control change of an attacked planeswalker or battle does
  not, since that removes it from combat (CR 506.4, #1376), and its attackers
  keep the defending player recorded for them (CR 506.4c, #1364).
- **CR 509.1h.** An attacker with no blockers declared for it is unblocked,
  and one with blockers is blocked, until it leaves combat or an effect says
  otherwise. A player who becomes its defending player afterwards changes
  neither.

### Decision 74: the declaration as a whole closes once

`Game.blockDeclarationClosed` records that the CR 509.1 action is over. It is
set by `noteBlockDeclarationClosedIfCompleteLocked` (`block_completion.go`) the
moment every player defending at that moment has completed their declaration.
That check runs at each completion, at the step's entry once completion point 1
has run (so a step with nobody to wait for closes as it begins), when the
cursor leaves the step, and in the settle after an action. It is never cleared
within the step. `clearBlockStateLocked` clears it with the rest of combat. It
rides `Clone` / `RestoreFrom` and the snapshot (`blockDeclarationClosed`,
additive, no bump) for `blocksDeclared`'s reason.

Every "has this defender declared" question now asks
`blockDeclarationDoneLocked(seat)`, which is `blocksDeclared[seat]` or the
closed record, never `blocksDeclared` directly. So, for a player who becomes a
defending player after the declaration closed:

- `BlockDeclarationStatusLocked` answers `declared`. The wire lists them in
  `blocks_declared_seats`, not `block_pending_seats`, so the client shows no
  "No blocks" / "Done blocking" control and the dock does not wait on them.
- The option generator offers them nothing. The #328 signal
  (`block_decision_seats`), the enumerator's block moves and its
  `finish_blocks` move follow from it and from the status.
- The verb refuses their block with `blocks_declared` (Decision 68), checked
  last as before. Its sentence still reads "You have already finished
  declaring blockers this combat." It is accurate in substance (the table's
  declaration is finished) and the reason stays one wire value.
- `completeBlockDeclarationLocked` does nothing for them, so no
  `EventBlockersDeclared` is emitted for a declaration they never made, at
  `finish_blocks` (an idempotent no-op), at their pass, or as the step ends.
  Their pass is an ordinary pass in the CR 117.4 succession and does not hand
  the active player priority again.
- `allBlockDeclarationsCompleteLocked` is true once closed, so nothing waits
  on them.

A player who is defending when the step begins and is still declaring is
unaffected. While any defender is still declaring, priority is parked
(Decision 69), so nothing can resolve and make a new defending player in that
window. The closed record only matters after the active player has priority.

### Snapshot and wire

One additive game-level snapshot key, `blockDeclarationClosed`, recorded in
`snapshot_shape/v7.txt`. A file written before it restores as false. That is
the shape before this change, where such a player is asked to declare. A
binary before it drops the key with the same result. No wire field changes:
the existing `block_pending_seats` / `blocks_declared_seats` carry the answer.

### Tests

- `game/block_late_defender_test.go`: an attack reselected onto a fourth seat
  after the declaration closed. That seat reads declared on the status and the
  wire, is offered nothing and owes no decision, is refused with
  `blocks_declared`, gets a no-op `finish_blocks`, passes as an ordinary pass,
  is never announced as declaring, and takes the unblocked attacker's damage.
  The same for a creature put onto the battlefield attacking a new player. The
  record is not set while a second defender is still declaring, and is set by
  the last one. It round-trips undo and the snapshot, and clear combat
  forgets it.
- `game/block_defender_test.go`: `TestBlockAfterAReselectIsRefusedToBothDefenders`
  (formerly `…FollowsTheNewDefender`, which pinned the permissive behaviour)
  refuses the new defender's block on the reselected attacker.
- `legal/finish_blocks_test.go`: the late defender is offered neither a block
  nor `finish_blocks`.

### What this does NOT decide

- **The sentence for a late defender.** "You have already finished declaring
  blockers" is said to someone who never declared. A sentence of its own would
  need the refusal to carry which case it is. No card makes this common.
- **A sandbox move that makes a new defending player while priority is
  parked.** It can only come from a manual verb. That player is pending and is
  waited on like any other declaring defender.

## Amendment (2026-10-13, [#3172](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3172)): "attacks that player this turn if able" (encore)

Encore makes a token copy for each opponent that "attacks that opponent this turn if able". The plain requirement lets
the token attack anyone, which is stronger than printed, so the requirement gains a fourth shape: `AttackRequirement.
MustAttack` names a player, and an attack obeys it only by attacking that player themself (a planeswalker or battle they
control does not count, as for `OtherThan`). It is written by `ModAttackPlayerIfAble` (`game.AttackPlayerIfAbleMod`),
layer 6 like the plain requirement, its own mod kind so an older binary refuses a restore point that names it
(`ErrUnknownEffectKey`). The existing search that judges requirements against what a creature could attack for free
needs no change: a target that cannot be attacked (an opponent who left, an attack tax) obeys nothing, so nothing is
owed, which is the "if able" half. The refusal sentence reads "<creature> must attack <player> this turn if able."

Back-out: drop `ModAttackPlayerIfAble` and `Encore`; Impulsive Pilferer reverts to caveated.

Tests: `cards/effects/cav_b_encore_test.go` (one token per opponent, each bound to its own, a wrong declaration refused,
all sacrificed at the end step).

## Amendment (2026-10-13, [#3172](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3172)): a token put onto the battlefield blocking, and damage by toughness

**Blocking tokens (CR 506.3d, 509.5).** Brimaz's "create a 1/1 Cat Soldier creature token that's blocking that
creature" is `TokenGroup.Blocking` (`Game.CreateTokensBlockingForEffect`). After the token lands, `stampEntryBlockerLocked`
(`game/put_blocking.go`, the twin of `stampEntryAttackerLocked`) stamps `BlockingTarget`, records the pair in
`announcedBlocks` so the lock-in never emits an `EventBlock` for it (it was never declared, so no "whenever this blocks"
trigger fires), and marks the attacker blocked without an `EventBecomesBlocked`. An attacker that has left combat leaves
the token on the battlefield not blocking. Single-token entry only; a `Together` creation ignores the field.

**Damage by toughness (CR 510.1c).** `Characteristic.DamageByToughness` is set by a layer 6 static (Ghalta the Immovable)
and read by `Card.combatDamagePower`, the one place the combat damage pass snapshots each combatant's amount: the
toughness when it is greater than the power, else the power. Trample, deathtouch, lifelink and commander damage all
read that number. Doran, the Siege Tower and Assault Formation are not in the catalog and would reuse the flag.

Back-out: drop the `stampEntryBlockerLocked` call (Brimaz reverts to a token that is not blocking) and the
`combatDamagePower` call (Ghalta deals damage by power).

Tests: `cards/effects/cav_c_cards_test.go` (Ghalta), `TestB28BrimazMakesAnAttackingCatAndABlockingOne`.

## Amendment (2026-10-13, [#3172](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3172), cav-h2): "can't be attacked", and statics that read block status or this turn's events

Two small pieces of the layer and combat machinery, each added for caveated cards.

**`Characteristic.CantBeAttacked`** is the target-keyed twin of `AttackTargetRestrictions` (which is keyed on the
attacker). A layer 6 static on the permanent itself sets it; `canAttackTargetLocked` refuses a planeswalker or battle
whose effective characteristic carries it, and every caller (both declaration verbs, `AttackTargetsForEffect` and so the
view and the enumerator) goes through that function. The Aetherspark sets it while it is attached to a creature, and the
attach and unattach events already wake the layer cache.

**`StaticAbility.DependsOnEvents`** is `DependsOnHandSize`'s family for conditions that are "has this happened this
turn" or "is it blocking": a list of event kinds. While a permanent that lists a kind is in play, that kind bumps the layer
version (`layerVersionBump.OnEvent`, one arm for `EventScry`, `EventSurveil`, `EventDealDamage` and `EventBlock`). Listing
`EventBlock` also covers the exits that carry no event of their own, a block ending with combat or a blocker leaving combat,
through `invalidateLayersForAttackChangeLocked`. The turn's own advance already bumps unconditionally, which clears the
first three at end of turn. A granted static may not declare it (`GrantedStaticProblem`), like the other hints.

Cards: The Aetherspark (`CantBeAttacked`); Surveillance Phantasm (scried or surveilled this turn: `defender` is granted
unless it holds), Whiplash Wordsmith (an opponent dealt noncombat damage this turn, read through the new
`Game.WasDealtNoncombatDamageThisTurn`) and Sting, the Glinting Dagger (`first strike` while the equipped creature is
blocking or blocked by a Goblin or Orc) use `DependsOnEvents`.

Back-out: stop the listener arm and the three event-keyed cards' tests fail (the Sting, Phantasm and Whiplash tests);
drop the `CantBeAttacked` check in `canAttackTargetLocked` and `TestAethersparkCantBeAttackedOnlyWhileAttached` fails.

## Amendment (2026-10-14, [#3505](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3505)): "assigns combat damage as though its power were positive"

CR 510.1a clamps a negative power to zero in `Card.CurrentPower`, and `combatDamagePower` starts from that. Loot, the
Anomaly says "if Loot's power is negative, he assigns combat damage as though his power were positive", so
`Characteristic.DamageAsPositivePower` (set by a layer 6 static on the creature itself, beside `DamageByToughness`) makes
`combatDamagePower` answer with the absolute value of the unclamped `PowerForComparison()` when that is negative. It is
per creature: a -3/4 that is not Loot still assigns nothing, and a Loot that has lost its abilities (CR 613.1f) loses the
flag with the static. Trample, deathtouch, lifelink and commander damage read that number. The flag is an additive
snapshot key inside `Characteristic` (shape v8 recorded).

Back-out: drop the `DamageAsPositivePower` branch in `combatDamagePower` and `TestLootAssignsCombatDamageAsThoughPowerWerePositive`
fails; the plain negative creature in the same test never changes.

## Amendment (2026-10-14, [#3522](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3522)): goad for the rest of the game

Decision 53's goad ends as the goader's next turn begins (CR 701.15a). Dack Fayden, Helping Hand says "they're goaded for
the rest of the game", so `Goad.ForRestOfGame` is a goad with no end of its own. `goadExpiredLocked` answers false for it
and the backfill for a restore point with no stamp skips it. The marker still leaves with the permanent (every battlefield
exit clears `Card.Goads`, CR 400.7), and a control change does not touch it: the goad names the goader, so a creature that
changes hands is still required to attack and still may not attack the player who goaded it. A later ordinary goad by the
same player refreshes the entry but keeps the flag, since the two effects overlap and the longer stands. The door is
`Game.GoadForRestOfGameForEffect`; the flag is an additive snapshot key (`forRestOfGame`, omitted when false). The wire is
unchanged: `goaders` lists the goader as before.

**Handing N permanents to N different opponents** has no prompt of its own. Dack asks one single-pick option pick per
permanent (the same player-choice shape as Gluntch), each leaving out the opponents already chosen, through a registered
continuation so the table stays a restore point while it waits. When only one opponent is left for the last permanent the
card gives it without asking, since there is nothing to choose; at two seats that is the whole ability. Control is given as
each answer arrives, which is the printed result: nothing can happen between the picks.

Back-out: drop the `ForRestOfGame` early return in `goadExpiredLocked` and `TestGoadForRestOfGameSurvivesTurnChanges`
fails; drop the `used` exclusion in `dackFaydenAsk` and `TestDackFaydenGoadsAndHandsEachCreatureToADifferentOpponent`
fails.

Tests: `game/goad_rest_of_game_test.go`, `cards/effects/dack_fayden_helping_hand_test.go`.


## Amendment — chosen-color evasion (2026-10-19, #4126)

Skrelv, Defector Mite grants a target creature evasion against creatures
of a color chosen as its ability resolves. This is a floating blocking
restriction, separate from its hexproof and toxic grants. It uses the
existing scoped block-rule walk with a new additive mod kind,
`cantBeBlockedByColor`, whose existing `Colors` field contains one WUBRG
letter and whose `Text` is the displayed barred set.

The affected creature is pinned at resolution. Blockers' effective
colors are read when blockers are declared: a multicolored creature
matches any color it has, a colorless one matches none, and a later
color change is seen. The validator, legal-move enumerator and UI all
consume the existing `cant_be_blocked_by` refusal. The record survives
source departure and snapshots and expires with the same duration as
the keyword grants. No snapshot fields are retyped or removed.

## Amendment (2026-10-19, [#4128](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4128)): detain

Detain (CR 701.35, Lavinia of the Tenth): "Until your next turn, that permanent can't attack or block and its activated
abilities can't be activated."

**Decision.** No new restriction bit: detain is `CantAttack | CantBlock | CantActivate | CantActivateMana`, the Arrest bundle,
because "its activated abilities can't be activated" has no mana-ability exemption (Faith's Fetters prints one; detain does not)
and loyalty abilities are activated abilities. It is the `effects.Detain` primitive (`detain.go`): a scoped-effect record with a
`DurationUntilYourNextTurn` of the DETAINING player, over a set pinned at resolution as `(instance, entry stamp)` pairs.

The pin is the rule. CR 701.35a names "that permanent", so a creature that arrives later is not detained and one flickered in
response is a new object (CR 400.7). That is why this does not go through `ScopedEffectFor{Match}`, which refuses a restriction
mod on purpose (#1650: "creatures can't block this turn" prints no object and reads a live set): detain builds the pinned set
itself with the same snapshot (`eotSnapshot`) and registers a restriction record over it. `Match` is judged against the
resolving ability, so the set is decided when the trigger resolves, not when it goes on the stack.

**Card.** Lavinia of the Tenth, `full` (protection from red is the existing keyword).

**Tests.** `cards/effects/roonb_cards2_test.go`: only an opponent's nonland permanents with mana value 4 or less are detained
(five-drop, land and her controller's own are not); a later arrival is not; a detained creature can't attack; a detained Sol Ring
can't be tapped for mana; the restrictions are gone as Lavinia's controller's next turn begins.

Back-out: widen `ManaValueLE(4)` and the cheap-nonlands test fails; drop `CantActivateMana` and the Sol Ring test fails; end the
record at end of turn and the next-turn test fails.

## Amendment (2026-10-22, [#2567](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2567)): "attacks Gideon if able" during one player's next turn

Gideon Jura prints "+2: During target opponent's next turn, creatures that player controls attack Gideon Jura if able."
Gideon, Battle-Forged (Kytheon, Hero of Akros's back face) prints "+2: Up to one target creature an opponent controls attacks
Gideon during its controller's next turn if able." Both are one CR 508.1d requirement that only an attack on one permanent
obeys, in one turn. The 2026-10-08 amendment left it open as a sibling of `MostLifeOpponentOf`.

**Decision 1: the requirement.** `AttackRequirement` gains a fifth shape, `MustAttackPermanent`, an `ObjectRef`. `obeyedBy`
accepts only an attack on that instance while its `ObjectEpoch` is still the one named (CR 400.7), so an attack on the
planeswalker's controller or on another planeswalker obeys nothing, and a Gideon that left (or left and came back) is owed
nothing: the search never offers a pair that obeys nothing, so the creature may attack anything else or stay home, which is
the rulings' answer. Nothing else in the search changes; a tapped, sick or "can't attack" creature, or an attack tax, already
leaves it owing nothing. The sentence reads "<creature> must attack <permanent> if able.", the permanent's name read as the
refusal is built.

**Decision 2: its own mod kind.** `ModAttackPermanentIfAble` (`attackPermanentIfAble`, layer 6, appended like the plain
requirement) carries the permanent in `Objects[0]` and a new `Mod.AfterTurn`: the `Turn.Seq` the effect began in.
`attackRequirementsOfLocked` leaves the requirement out until a later turn, which is the "NEXT turn" half: a loyalty ability
activated at instant speed during that player's own turn (Teferi, Temporal Archmage's emblem) does not bind the rest of it.
Registration and restore refuse a mod with no permanent, a negative stamp, or `afterTurn` on any other kind; an older binary
refuses the unknown kind (`ErrUnknownEffectKey`).

**Decision 3: Gideon Jura's set and duration.** No new scope: "creatures that player controls" is `ScopeYourCreatures` with
the target opponent as the record's "you", the shape Incite War already uses, read live because a requirement changes no
characteristic (CR 611.2c; the ruling that a creature they gain later must attack too). The duration is the existing
`UntilEndOfYourNextTurnDuration(that player)`. Another opponent's creatures are never in the set, so in four seats the turns
in between ask nothing of anyone, and every combat of the target's next turn is bound (the ruling).

**Decision 4: "during its controller's next turn".** A new duration kind, `UntilEndOfItsControllersNextTurn` (the tenth,
appended), pins the creature by its entry stamp and stamps `Duration.AfterTurn`. The cleanup step of a later turn whose active
player controls the creature ends it; the pin ends it if the creature leaves. "Its controller" is read live, so a creature that
changes controllers before its chance to attack is bound during its new controller's next turn (the card's ruling). `Problem`
refuses the kind without a pin and `AfterTurn` on any other kind.

**Decision 5: Kytheon's flip.** "At end of combat, if Kytheon and at least two other creatures attacked this combat" is an
intervening if (CR 603.4) on the end of combat step (CR 511.2), read off `Game.AttackersThisCombatForEffect`: the distinct
objects declared as attackers in the current combat phase (`AttackRecord.PhaseID`), so an attacker that died still counts and
one put onto the battlefield attacking never does (the rulings). The flip is ADR 0079's `ExileAndReturnTransformed`.

**Cards.** Gideon Jura and Kytheon, Hero of Akros // Gideon, Battle-Forged, both `full`.

**Tests.** `game/attack_permanent_requirement_test.go` (obeyed only by that permanent, counted under a one-attacker limit, a
new object owed nothing, held back in the turn it was made, the duration's end, the malformed shapes);
`cards/effects/attack_this_permanent_test.go` (four seats: the opponent in between owes nothing, the target's creatures and
one gained later must attack Gideon and not his controller, the turn after asks nothing; Gideon gone; a strict restore with the
requirement live, for both cards; the requirement following a new controller; Kytheon's flip with two, one, and a dead
attacker; the +1); `legal/attack_this_permanent_test.go` (only the attack at Gideon is offered, AlwaysLegal, the pass
withheld); `aiseat/attack_this_permanent_test.go` (both policies attack Gideon with the bound creature and the combat ends).

Back-out: make `obeyedBy` accept any target for the new shape and the enumerator and attacking-his-controller tests fail;
drop the `AfterTurn` filter and the held-back test fails; widen the scope to `ScopeOpponentsCreatures` and the four-seat test
fails at the opponent in between; end the new duration at any cleanup after `AfterTurn` and the new-controller test fails.

## Amendment (2026-11-05, [#4956](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4956)): a blocking token can make its attacker "become blocked"

The #3172 amendment's "Blocking tokens" paragraph cited CR 509.5, which the pinned edition does not have, and said the
attacker is marked blocked without an `EventBecomesBlocked`. CR 509.3c says the opposite for one case: a "becomes
blocked" ability triggers when a creature put onto the battlefield as a blocker blocks an attacker that was unblocked at
that time. `stampEntryBlockerLocked` now asks `UnblockedAttackerForEffect` before the stamp and, when it holds, emits the
lock-in's `EventBecomesBlocked` (attacker in Source / CardID / Target, the blocker's controller as Actor). An attacker
already blocked (Brimaz's) or not yet blocked or unblocked (its defender has not declared) is still marked blocked
silently. The token still gets no `EventBlock` (CR 509.4: it was never declared as a blocker). The cite is now
CR 506.3d, 509.3c, 509.4.

Back-out: drop the `becomesBlocked` emission; `TestEntryBlockerOnAnUnblockedAttackerMakesItBecomeBlocked` fails.

Tests: `game/put_blocking_test.go`, `cards/effects/put_blocking_becomes_blocked_test.go`.

## Amendment (2026-11-25, [#6200](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6200)): blocks decided by piles

Owner decision on #6200: Camouflage and Raging River ship Full.

**Camouflage** replaces the CR 509.1 declaration for the turn. A `blocksByPiles` record (ScopeGame, until end of turn) is
read in three places: `beginBlockDeclarationLocked`, which asks each defending player for their piles in APNAP order
(CR 101.4) instead of completing anyone as "declared, none"; the block verbs, which refuse with `ErrBlocksDecidedByPiles`;
and the option generator, which offers no block (so `legal` and the bot never offer what the verb refuses). Priority stays
parked (Decision 38, #1501) until the last defender's piles are in. A pile is a keyed `choose_cards` leg over the creatures
the player controls; one already in as many piles as attackers it can block (`BlockCapacity`) is not offered again
(CR 700.3a, and the card's own exception for creatures that can block additional creatures; CR 700.3d, a pile may be
empty). The attackers are shuffled with the seeded pick stream (ADR 0054) and pile i goes to the i-th. Each creature in a
pile that passes `BlockPairRefusalLocked` and is untapped blocks; the set is judged by the same validator as a declared one
(`checkBlockRestrictionsLocked`), and a pile whose blocks break a count or a whole-combat limit is taken out before the
rest are judged again. The player's declaration then completes as `finish_blocks` completes one (block requirements,
CR 509.1c, are not asked: the player declares nothing).

**Raging River** needs no new gate: its label is a `cantBeBlockedExceptBy` record (Decision P8's tier 3b) whose allowed
set now also takes `Objects`, the pile's creatures as the objects they were (CR 400.7). The two legs are a keyed
`choose_cards` per defending player (the left pile; the rest is the right) and a keyed `option_pick` per attacker.

Both flows hold their state as prompt data (Carry, Nums), so a table waiting on any leg is a restore point.

Back-out: complete pending defenders before the piles (`autoCompleteBlockDeclarationsLocked` first) and
`TestCamouflagePilesBlockTheAttackerTheyAreAssignedToAtRandom` fails; drop the Objects check from the allowed set and
`TestRagingRiverLabelsLimitBlockersToTheChosenPile` fails.

Tests: `game/blocks_by_piles_test.go`.

## Amendment (2026-11-30, #5630): a player's creatures attack you during their next turn

Taunt: "During target player's next turn, creatures that player controls attack you if able." Gideon Jura's +2 (the 2026-10-22 amendment) with a player in place of the planeswalker. The record is the same: the live set "creatures that player controls" (`ScopeYourCreatures` with the target player as its "you", so a creature that player gains or casts later is bound too), lasting until the end of that player's next turn (`UntilEndOfYourNextTurnDuration`). The requirement is `ModAttackPlayerIfAble` naming the resolving ability's controller, which is obeyed only by attacking that player themself, not their planeswalkers or battles (CR 508.1d). It now reads `Mod.AfterTurn` as `ModAttackPermanentIfAble` does (`AttackPlayerIfAbleAfterTurnMod`): held back until a turn after the one it was made in, so a copy cast during the target player's own turn does not reach the rest of that turn. `attackPermanentModProblem` accepts a non-negative stamp on this kind too and still refuses one on any other. An older binary refuses a file with the stamp on this kind, which is the safe direction. No new snapshot field.

**Card.** Taunt, `full`.

## Amendment (2026-12-23, [#7550](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7550)): a comparison of power is on the wire

A "can't be blocked by creatures with power 2 or less" rule (Decision 11) reached the view only as a label, so the bot's
attack-side estimate (Decision 17) let every untapped creature block Questing Beast. In the `bot32` audit a swing of the
Beast and a Wurm at a seat on 6 life, whose creatures all had power 2 or less, was priced as "0 through".

1. **The rule declares its barred set, and the engine enforces the declaration.** `BlockRule.Bar` (`game.BlockerBar`: a kind
   and an amount) is the set as data and `BlockRule.Binds` the attackers in scope. `BlockRuleBarring` builds `Pair` from the
   two, so what the view says and what the block check refuses cannot differ. The kinds are `power_at_most`,
   `power_at_least`, `power_greater_than_own` and `power_less_than_own`. The card constructors are
   `CantBeBlockedByPowerAtMost`, `CantBeBlockedByPowerAtLeast`, `CantBeBlockedByGreaterPower` and
   `CantBeBlockedByLesserPower` (the last two replace `GreaterPowerThanAttacker` and its twin), and the scoped
   `cantBeBlockedByPower` and `cantBeBlockedByPowerAtLeast` records build theirs the same way.
2. **The view lists the rules that bind a creature.** `CardView.CantBeBlockedBy` (`cant_be_blocked_by`, battlefield creatures
   only, omitted when empty) is read off the walks the block check makes (`Game.BlockerBarsForEffect`), so it holds a printed
   rule, a granted one, an Equipment's, a lord's, the Ring's and an effect's while it lasts, and a rule lost with its ability
   is gone.
3. **It sends the rule, not the creatures it bars.** ADR 0242 lists instance IDs because an anthem's reach is a function of
   the board. These rules read two public powers, and a seat asks about creatures as they would be: after a pump, or not yet
   on the battlefield.
4. **A rule with no bar is absent, never approximated.** A colour, a creature type, artifacts, tokens and toughness have no
   kind yet, nor does Kraken of the Straits (the number of Islands you control) or Arctic Foxes (a condition on the defending
   player). A new kind is additive: a reader ignores one it does not know.
5. **Decision 16 stands.** The client reads the refusals and does not use this field. Nothing here is game state:
   `SnapshotSchemaVersion` does not move and no fixture changes.

The heuristic reads it in `couldBlock` with `Config.ReadBlockerBars` (`aiseat/heuristic/blocker_bars.go`). The arena seats it
off as `heuristic-blockbarsblind`.

## Amendment (2026-12-26, [#8392](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8392)): the blocker's side of a comparison of power is on the wire

The amendment of 2026-12-23 put the attacker's side on the wire ("can't be blocked by creatures with power 2 or less"). A
rule written from the blocker's side (Decision 11's `CantBlockAttackers`) was still a closure, so the bot's attack-side
estimate (Decision 17) let a ground creature under Sidar Kondo of Jamuraa block a 1/1. In the `bot152` audit (seed
1522000, turn 8) the Sidar seat kept thirteen 1/1 tokens home, though twelve of them could not be blocked at a seat on 13
life.

1. **The rule declares the attackers it refuses, and the engine enforces the declaration.** `BlockRule.AttackerBar`
   (`game.AttackerBar`: a kind and an amount, read off the attacker's power) is the set as data and
   `BlockRule.BindsBlocker` the blockers in scope. `BlockRuleBarringAttackers` builds `Pair` from the two, with the
   `cant_block_attacker` reason. The kinds are `power_at_most` and `power_at_least`. The card constructors are
   `CantBlockAttackersPowerAtMost` and `CantBlockAttackersPowerAtLeast`: Sidar Kondo, and the cards whose own rule is
   "it can't block creatures with power N or greater" (Ironclaw Orcs, Brassclaw Orcs, Ironclaw Buzzardiers, Zurgo
   Bellstriker, Orgg, Goblin Mutant) or "… N or less" (Cyclops Tyrant, Sunweb).
2. **The view lists the rules that bind a creature as a blocker.** `CardView.CantBlockAttackers` (`cant_block_attackers`,
   battlefield creatures only, omitted when empty) is read off the same walks (`Game.AttackerBarsForEffect`), so Sidar's
   rule is listed on each opposing creature without flying or reach, and comes off one that gains flying.
3. **Points 3 to 5 of the amendment of 2026-12-23 hold.** It sends the rule, not the attackers it refuses. A rule with no
   bar is absent: "it can block only creatures with flying", Cowards and Warriors, colours. A new kind is additive.
   Nothing here is game state.

The heuristic reads it in `couldBlock` with `Config.ReadAttackerBars` (`aiseat/heuristic/blocker_bars.go`). The arena
seats it off as `heuristic-attackbarsblind`.

## Amendment (2026-12-28, [#9654](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9654), [#9648](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9648)): the attacker's own type, and one player's goads

1. **An attacking or blocking creature that stops being a creature is removed from combat (CR 506.4).** Decision 37 made the
   layer recompute the door for the attacked side's type. `removeTypeLostCombatantsLocked` (`game/attack_target.go`) runs
   beside it for the creature itself: a Theros God whose devotion fell mid-combat had kept attacking and dealt its damage.
   The removal is the ordinary `removeFromCombatLocked`, so a creature that is one again later in the combat stays out, and
   an attacker the removed creature was blocking stays blocked (CR 509.1h). Only announced attackers and blockers are
   looked at, as in Decision 36.
2. **Decision 53's "two goads by one player are one set" holds across the marker and the continuous goads.** An Aura's goad
   and a spell's goad by the same player, or two Auras, had counted twice in the CR 508.1d search, so with a second goader
   the creature was wrongly barred from attacking the first. `attackRequirementsOfLocked` now lists one pair per goader.

Nothing here is on the wire or on disk.
