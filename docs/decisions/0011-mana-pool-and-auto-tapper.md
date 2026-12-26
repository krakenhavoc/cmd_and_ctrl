# ADR 0011 — Mana pool, cost model, and auto-tapper (S15)

**Status:** Accepted · 2026-04-22 · Sprint S15

## Context

S14's catalog gave us 30 cards that resolve their effects without
manual intervention, but **paying for those cards stayed
sandbox**: the player typed mana in their head and clicked
`cast_spell` regardless of what was in their pool. The next step
in the rules graft is the mana economy itself — a typed mana
pool, parsed mana costs, mana-ability activation that drops mana
into the pool, and an auto-tapper that turns "cast Cyclonic Rift
overload" into one click on a 6-island Bant manabase.

S15 ships that economy as a **permissive default with an opt-in
strict mode**. Existing manual-paper-tracking flows keep working;
players who want the engine to enforce costs flip the
`gameplay.strictMana` setting and get the full pipeline:

1. Activate a mana ability → tokens land in `Player.ManaPool`.
2. Cast a spell → server parses `ManaCost`, checks the pool,
   spends the tokens or rejects with a structured
   `insufficient_mana` error frame the client renders into a
   "Cast anyway" + "Auto-tap & cast" toast.
3. Auto-tap-and-cast → server plans the tap pass with a
   backtracking solver, taps the plan, drops produced mana
   into the pool, and proceeds to the cost check — all atomic
   under one write lock.

The sprint deliberately does **not** ship snow mana, hybrid
preferences, filter-land sub-payment, Cavern of Souls tribe
locking, phyrexian self-pay, X-mid-cast sliders, or commander
identity from the layer system. Those are S17 and beyond.

## Decisions

### 1. Permissive default, opt-in `gameplay.strictMana`

The strict-mode cost gate is **off by default**. Players who
want the engine to enforce costs flip a per-client setting
(`gameplay.strictMana`) which the client auto-stamps on every
outbound `cast_spell` action as `strict: true`.

**Why:** The pre-S15 sandbox flow ("type your mana on paper, click
cast, the engine doesn't care") is the moderate posture for
rules-light tables, draft simulators, and judge-mode debugging.
Forcing strict mode on every player would break those flows.
Per-client opt-in lets a 4-player game run with two strict and
two permissive seats — the engine handles each cast on its own
terms.

**Cross-reference:** S11.5's settings system already shipped the
client-side schema + migration plumbing; S15 just adds one bool
to the gameplay tab.

### 2. `Player.ManaPool` as an ordered slice of `ManaToken`,
       not a `map[color]int` multiset

Each token is `{Color, Source, Restrictions}`; the pool is
`[]ManaToken` in tap order. Spending walks the slice and
deducts tokens that match the cost, preferring restricted
tokens first to preserve fungible mana for the next cast.

**Why:** Restrictions on real cards are per-token, not per-color
("this mana can only be spent on creatures", "this mana can only
be spent on artifact, enchantment, or land spells"). A multiset
loses that information. The slice also preserves source
attribution so the event log can render "spent {R} from
Mountain" — useful for debugging unexpected pool drains and for
future replay analysis.

**Trade:** O(n) spend instead of O(1). At realistic pool sizes
(≤20 tokens) this is irrelevant.

### 3. Empty all pools at every step boundary (CR 106.4)

`Game.advanceStepLocked` calls `emptyAllManaPoolsLocked` before
firing the new step's entry hooks. Mana that survived the
boundary is "mana burn"-style lost.

**Why:** CR 106.4 is unambiguous — pools empty between steps.
Sandbox could have skipped this, but the rule is small and
universal; keeping it lets the auto-tapper assume "what's in the
pool right now is what was tapped this step", which simplifies
the residual-cost reasoning the materializer does.

### 4. Pipe syntax `{W|U|B|R|G}` for any-color slots,
       resolved through `PendingChoiceMana`

Birds of Paradise's "add one mana of any color" is parsed as a
single produced-mana entry with `Options: ["W","U","B","R","G"]`.
At activation time, single-option slots drop straight into the
pool; multi-option slots queue a `PendingChoiceMana` choice the
controller resolves via `resolve_choice` with a `{color}` body.

**Why:** Reuses the S14 PendingChoice pipeline rather than
inventing a parallel "color picker" subsystem. The choice modal
the client already renders for Thoughtseize handles mana picks
with one branch addition. Single-option fast path keeps basic
lands one-tap-no-modal.

**Auto-tap shortcut:** when the auto-tapper plans a multi-option
slot, the materialization step picks the color greedy against
the cost requirements **without** queuing a PendingChoice — the
auto-tap contract is "no further player decisions." See
decision 8 below.

### 5. Single `activate_mana_ability` action, not a per-card
       wire shape

One action with `{instance_id, ability_idx}` covers basic lands,
Sol Ring, Arcane Signet, Birds of Paradise, and every future
mana rock. The server resolves the index against
`ManaAbilitiesForCard(card)` which returns either the catalog-
declared abilities (Sol Ring's `[{C}{C}]`) or a synthetic
basic-land shape (Forest → `[{G}]`).

**Why:** The mana-ability surface is small and uniform — tap to
add some mana with optional restrictions. A per-card wire shape
would explode the action catalog and make the dispatcher's
switch statement load-bearing. The single action also makes the
client's right-click "tap for mana" menu trivial: render one
button per `card.mana_abilities[i]`.

**Mana abilities don't use the stack** (CR 605.3) — everything
runs synchronously inside `ActivateManaAbility` under the write
lock.

### 6. Commander identity proxy via `distinctColorsInManaCost`,
       not the layer system

Arcane Signet's "add one mana of any color in your commander's
identity" needs the controller's commander identity. S15 derives
identity by parsing the commander's printed `ManaCost` and
collecting the distinct colors — sandbox proxy. The full
identity rule (per-card oracle text scan + color indicators +
hybrid + phyrexian + reminder text) is S17.

**Why:** The layer system is two sprints out. Hand-rolling the
identity from `ManaCost` covers 95% of real commanders correctly
(Atraxa is `{G}{W}{U}{B}` in cost AND identity; Edgar Markov
is `{W}{B}{R}` in cost AND identity). The misses are
double-faced commanders, color-indicator-only cards, and
"adds {U}" reminder text — all rare in practice. Documenting
the gap up front keeps S17 honest about what it has to fix.

### 7. Backtracking auto-tapper with restriction-first
       heuristic + 10k-node budget

`Game.AutoTapForCost(controller, cost, xValue)` returns a
`[]uuid.UUID` plan. Algorithm: greedy-with-backtracking,
restriction-first heuristic. Each available source contributes
slots from its parsed `ProducedMana`; for each colored
requirement the solver picks the most-restrictive un-used
source whose first matching slot can cover it; on dead-end it
backtracks to the previous requirement. After all colored
requirements land, generic recruits fill from remaining slots,
preferring colorless producers (Sol Ring) over any-color
(Birds) over plain colored (basics).

**Budget cap:** 10,000 node expansions. A pathological manabase
(12+ duals + filter lands + tri-lands) can blow the search tree;
the cap returns `(nil, false)` cleanly so the client falls back
to manual tapping. Real Commander manabases (38 lands + rocks)
resolve in microseconds.

**Why backtracking instead of LP/ILP:** the search space is
tiny (≤ 40 sources × ≤ 10 slots), the algorithm is debuggable,
and the heuristic + budget keep worst-case behavior well-bounded.
A linear-programming formulation would be more elegant but pulls
in a solver dependency for ~1 ms p99 work.

**What this does NOT do:** filter-land sub-payment (S17),
Cavern tribe-locking (later), phyrexian self-pay (S17),
hybrid-color preferences (greedy picks the first matching half),
X-mid-cast sliders with live recompute (auto-tapper consumes
the announced XValue verbatim).

### 8. Atomic auto-tap-and-cast under one write lock,
       greedy color-picking on materialization

When `cast_spell` arrives with `auto_tap: true`,
`applyAutoTapLocked` runs the planner, then immediately taps
each card in the plan and drops produced mana into the pool —
all under the same `g.mu.Lock()` the cast already holds. A
plan failure returns `*InsufficientManaError` **before** any
permanent taps, preserving all-or-nothing semantics.

For multi-option slots (Birds, Signet) the materializer
**bypasses `PendingChoiceMana`** and picks a color greedy
against the still-unsatisfied cost requirements: walk the
pending requirement list, find one whose options intersect
this slot, consume it, drop that color into the pool. When
no requirement matches, the slot drops its first option as
generic-eligible mana.

**Why bypass the choice queue:** auto-tap-and-cast's contract is
"no further player decisions." Queuing a color pick would defeat
the whole point of the affordance. The greedy pick is correct
because the planner already proved a satisfying assignment
exists; the materializer just realizes one such assignment.

**Why all under one lock:** the server's invariant is "one
mutation = one snapshot." If the auto-tap, mana drop, and cost
spend split into separate mutations, a competing action between
them could leak the auto-tapped mana to a different cast. The
single-lock atomicity also lets clients trust that an
`insufficient_mana` error after `auto_tap: true` means
"nothing changed" — no half-tapped board to clean up.

### 9. Structured `*InsufficientManaError` with `Missing []string`,
       not string parsing

The strict gate returns `*InsufficientManaError{Missing: ["{R}",
"{1}"]}` (typed, with `errors.As` round-trip preserved). The
WebSocket layer at `ws/hub.go` materializes this into an
`error` frame with `code: "insufficient_mana"`, `missing: [...]`,
`card_id: "..."`. The client renders the missing symbols
verbatim into the override toast and the auto-tap preview
modal's "missing" line.

**Why:** Parsing `err.Error()` for the missing symbols would be
fragile — a future change to error wording would silently break
the client UI. Typed structured errors make the contract
explicit. `Unwrap` returns the sentinel `ErrInsufficientMana` so
existing callers using `errors.Is` keep working.

### 10. Function-var hooks (`CatalogManaAbilities`) instead of
        method calls (cycle break)

`game/effect_hooks.go` declares `var CatalogManaAbilities
func(oracleID string) []ManaAbilityShape`. The `effects`
package's `init()` writes the function pointer. The `game`
package can't import `effects` (cycle: `game → effects → game`),
so the hook is the seam.

**Why:** Same dependency-inversion pattern as S14's `OnETB` /
`OnResolve` hooks. Tests in the `game` package install a
synthetic hook (`withCatalogHook`) so they can exercise
catalog-bound behaviour without importing the real catalog.

### 11. Sandbox simplifications kept explicit

- `commanderIdentityFor` reads from printed `ManaCost`, not the
  layer system (decision 6).
- Mana cost parsing accepts an empty `ManaCost` as costless
  rather than rejecting — Scryfall ingestion gaps don't wedge
  sandbox casts. An `EventCostWarning` fires for visibility.
- Mana abilities are tap-cost-only in S15. Sacrifice-cost
  abilities (Lotus Petal) are explicitly rejected; the spec
  exists but the activation path returns `ErrInvalidParam` so
  a future Lotus Petal entry fails loudly. *(Superseded: the
  activation path since S21 sub-PR 1, the PLANNER by the
  2026-09-22 amendment below.)*
- The auto-tap-preview lock UI is **modal-internal** — clicking
  a battlefield land before opening the modal does not pre-lock
  it. A "battlefield-level lock mode" is plausible follow-up
  work; sandbox is fine without it.

## Consequences

- **Three new mana-bearing catalog cards** ship with mana
  abilities: Sol Ring (`{C}{C}`), Arcane Signet
  (`{W|U|B|R|G}` narrowed by commander identity), and Birds of
  Paradise (`{W|U|B|R|G}` raw).
- **Strict-mode cast** rejects insufficient-mana with a
  structured frame the client renders into a toast carrying
  `Cast anyway` and `Auto-tap & cast` buttons.
- **Auto-tap-and-cast** atomically taps the planned permanents
  and casts the spell in one snapshot — Cyclonic Rift overload
  from a 6-Island Bant manabase is one keypress.
- **`AutoTapPreviewModal`** lets the player inspect the plan
  before committing, with per-row lock toggles that re-fetch
  the preview with that source excluded. Enter confirms; ESC
  cancels.
- **Manual `activate_mana_ability`** still works as a sandbox
  override — players can hand-tap a Mountain even with strict
  mode off, and the resulting mana sits in the pool until the
  next step boundary.
- **`docs/protocol.md`** documents the new wire fields:
  `PlayerView.mana_pool`, `CardView.mana_cost` +
  `mana_abilities`, `mana_pick` PendingChoice kind,
  `cast_spell` flags (`strict`, `force_cast`, `auto_tap`,
  `locked_sources`), the `insufficient_mana` error frame, and
  the `GET /games/:id/auto-tap-preview` endpoint.
- **S17 (layer system)** picks up the commander-identity
  refactor — the proxy in S15 is the explicit hand-off.
- **S19 (triggered abilities)** picks up "whenever you tap a
  land for mana" triggers — the EventManaAbilityActivated +
  EventManaAdded event log is the integration point.

---

## Amendment (2026-09-22, #1215): the planner may pay a cost that eats the source, and pays it last

Decision 11's third bullet said "sacrifice-cost abilities are explicitly
rejected". The ACTIVATION half of that stopped being true in S21 sub-PR 1,
which made a Treasure, a Lotus Petal and an Eldrazi Spawn really crack for
mana. The PLANNER half stayed, as one line at the top of `autoTapAbilityFor`:

```go
if !a.TapCost || a.SacrificeCost {
    continue
}
```

That folds two unlike clauses into one exclusion.
`ManaAbilityShape.SacrificeOther` — Ashnod's Altar's "Sacrifice a creature" —
asks WHICH permanent dies, and naming one is a decision the auto-tapper's
standing contract ("no further player decisions and no hidden costs") forbids
it to make. `ManaAbilityShape.SacrificeCost` eats the SOURCE: it names nothing,
asks nothing, and `ActivateManaAbility` pays it off the source's own ID. The
half that asks nothing was excluded with the half that asks, and the result was
the #273 failure shape on the commonest token in the format — three Treasures
and no untapped lands read as unpayable to the cast preview, to the strict cast
gate and to the legal-move enumerator, so no bot ever cracked a Treasure to
cast anything.

**What changed.**

1. **The exclusion splits.** `a.SacrificeOther != nil` still drops the source;
   `a.SacrificeCost` alone does not. `!a.TapCost` stays: a `tapPlan` is a list
   of permanents to TAP, so a sacrifice-ONLY ability (a Gold token, an Eldrazi
   Spawn or Scion) has no slot in the plan's shape yet and is still hand-
   activated. That gap is named rather than closed here.

2. **The executor pays it, in the activation's component order.**
   `materializePlanLocked` resolves the sacrifice through the same
   `validateSacrificeCostLocked` all three cost sites share, then pays it with
   `payCostSacrificesLocked` AFTER the tap and BEFORE the mana — the order
   `ActivateManaAbility` uses, and for its reasons: the tap has to happen while
   the permanent is still on the battlefield, and CR 605.3b makes the payment
   and the production one atomic step. The payment is re-validated at
   materialisation the way the gate, the summoning sickness and the counter
   cost already are, because a plan can arrive stale; and the source's
   CONTROLLER is re-checked for the first time, because CR 701.21a lets you
   sacrifice only what you control and a stale plan could otherwise have eaten
   a permanent that changed hands.

3. **The dies-triggers are NOT drained inside the executor.** Every caller
   already drains at the point a player would next receive priority —
   `CastSpell`, `ActivateCatalogAbility` and the special-action verb each end
   with `runStateChecksLocked`. That is what puts a Blood Artist trigger ABOVE
   the spell the Treasure was cracked to cast rather than under it; draining
   mid-announcement would have put it under.

4. **A self-sacrificing source is the LAST resort.** A new outermost key,
   `tapSource.Sacrifices`, sorts such a source behind every ordinary source in
   the coloured pass (`autoTapLocked`'s sort) and behind even a frozen one in
   the generic recruiter (`orderUnusedByGenericPreference`). Cracking a
   Treasure to pay a generic pip a basic could have paid spends a resource the
   player never agreed to spend, which is the bar the life-cost and
   counter-adding exclusions are held to — and a Treasure is a five-colour
   source, so without the key the any-colour generic tier would have recruited
   it AHEAD of the untapped Mountain beside it. Behind Frozen rather than in
   front of it, because a permanent that misses one untap comes back and a
   cracked Treasure does not.

Decision 8 is otherwise unchanged: a plan failure still returns
`*InsufficientManaError` before anything is tapped, and the whole pass is still
one write lock. What IS new under that lock is a battlefield exit — the
auto-tap payment can now destroy a permanent — so the undo stack's pre-mutation
clone is load-bearing for a case it never used to cover, and
`internal/ws/undo_sacrificed_mana_source_test.go` holds it.

The `/autotap` preview endpoint (`writeAutoTapPreview` →
`AutoTapForCostExcluding`) and the legal-move enumerator
(`legal.canPayExcluding` → `AutoTapForCostForEffectExcluding`) flip with the
planner and needed no code of their own, which is the point of their being one
solver with three readers.

**Still open**, named here rather than discovered later:

- ~~A mana ability whose cost is a sacrifice with NO `{T}` (Gold, Eldrazi Spawn,
  Eldrazi Scion) is still not plannable. `tapPlan` models "permanents to tap",
  and a sacrifice-only source needs the plan to say "and this one is only
  cracked" — including for a source that is already tapped, which
  `gatherTapSources` skips today.~~ **Closed by #1242** — see the 2026-09-23
  amendment for #1242, #1283 and #1285.
- ~~The ordering hint ADR 0068's 2026-09-22 amendment declares
  (`Spec.WantsManaFrom`, `tapSource.Wanted`) has to compose with the
  last-resort tier once it lands.~~ **Closed in this same PR**, which rebased
  onto #1212 — see the composition note below.

### The composition with #1212's source wish

#1212 landed first and gave the planner a SOURCE WISH: a card whose text reads
which mana paid for it (`Spec.WantsManaFrom` → `tapSource.Wanted`) prefers a
source it can read back. Its own header declared that hint **inert**, because
`autoTapAbilityFor` refused every sacrifice-cost ability and so a Treasure — the
source eighteen printed cards ask about — was never a candidate.

This PR makes it live, and the two features then meet on exactly one kind of
permanent: a Treasure is both the commonest WISHED source and a
self-sacrificing one. So the order of the two keys is the whole of the
composition, and it is:

```
Wanted → Sacrifices → Frozen → (restrictiveness | tier, slotCnt)
```

**The wish is read first**, in both comparators. Two reasons, and the first is
decisive: a wish ranked under the tier is a wish that never fires, because the
tier's whole job is to route around the exact source the wish names — the hint
would have gone straight from "inert because a Treasure cannot be planned" to
"inert because a planned Treasure is always avoided". And #1212 originally
placed `Wanted` *below* `Frozen`; raising it above is the consistent completion
rather than a second decision, since a wish allowed to beat "this permanent
will be DESTROYED" must also beat "this permanent misses one untap", which is
strictly the cheaper of the two.

One sentence for the whole order: **the card being cast gets the source it asks
for, and where it asks for nothing the planner spends the cheapest thing on the
board.** Hired Hexblade auto-taps the Treasure and draws; an ordinary creature
on the same board takes the lands and the Treasure survives.

One consequence worth naming, because #1212's code comment asserted the
opposite: `materializePlanLocked`'s `SourceKinds: manaSourceKindsOf(tappedForMana)`
used to be justified with "the auto-tapper never plans a sacrifice cost, so the
permanent is still here". It no longer is — the plan's own sacrifice runs
between the tap and the mint — so the pre-tap copy is now load-bearing on the
auto-tap path exactly as it always was on `ActivateManaAbility`'s. The code was
already right; only its reason changed.

## Amendment (2026-09-23, #1228): the planner may spend a card that is not on the battlefield

Decision 7 called the candidate set "every available mana ability on the
battlefield", and for four sprints that sentence had no exceptions worth
naming. CR 113.6 supplies two:

```
Simian Spirit Guide   Exile this card from your hand: Add {R}.
Elvish Spirit Guide   Exile this card from your hand: Add {G}.
```

CR 605.1a makes those mana abilities — they could add mana, they are not
loyalty abilities, they target nothing — so they resolve immediately, with no
stack and no priority window, and can be activated in the middle of paying for
a spell. And CR 113.6 is what lets them work at all from a hand: the ability
says where it functions, which is the saying the rule asks for. A Spirit Guide
is the ritual every deck that runs one runs it as, and to the auto-tapper it
was invisible: a hand full of them read as "missing {R}" to the cast preview,
to the strict gate and to every bot.

Five decisions.

### 1. The candidate set grows a second WALK, not a second solver

`gatherTapSources` keeps the battlefield loop it has had since S15 and gains
`gatherManaZoneSources` beside it, over `game.supportedManaAbilityZones`. Both
append to one `[]tapSource` and the solver, the budget, the backtracking and
the generic recruiter are untouched — a Spirit Guide is a source with one
`{R}` slot and nothing about the search knows where it came from.

The walk is over a declared list rather than over `p.Hand` for the reason
`legal.abilityZones` and `protocol.stampZoneAbilities` are each one list:
adding a zone should be adding it in one place. Today the list is the HAND
alone, and `effects.Register` refuses anything else at boot — a zone no
consumer walks is a declaration the engine silently ignores, and the card would
register, look complete on the catalog page and never produce a mana.

The per-card gates the hand walk does NOT apply are each a rule rather than a
shortcut: no `Tapped` check and no `{T}` (the payment is the card leaving the
zone), no `CanActivateManaAbilities` (Arrest and Cursed Totem restrict a
permanent, and layer 6 has nothing to say about a card in a hand — the same
omission `ActivateManaAbility` and `legal.activatedMoves` make on this arm), no
summoning sickness (CR 302.6 is about a permanent you control) and no `Frozen`
tier (a card about to be exiled will not miss an untap). The activation gate,
the `Condition`, the CR 903.4f narrowing and the CR 106.12b production window
are all asked exactly as the battlefield loop asks them, through the same
helpers, because none of them is a fact about the battlefield.

### 2. A third tier, below the second: `tapSource.LeavesHand`

#1215 made a sacrifice-self source the LAST thing the planner reaches for.
This is the tier below it:

```
Wanted → LeavesHand → Sacrifices → Frozen → (restrictiveness | tier, slotCnt)
```

One sentence: **a Treasure is a resource the player already put on the table
and a card in hand is a spell they have not played yet, so the planner spends
the Treasure first.** An untapped Mountain beats both, and a frozen Mountain
beats both too — missing one untap is a permanent coming back next turn.

`LeavesHand` sits ABOVE `Sacrifices` in both comparators, which is how "below"
is spelled: the keys apply in order and the first to differ decides, so testing
the hand bit first is what puts every hand source behind every Treasure.

The wish still wins, unchanged and for the unchanged reason: #1212's hint is an
explicit instruction from the card being cast and the tiers are the planner's
own thrift. No printed card wishes for mana from a card in hand today, so the
two do not yet meet; the order is stated rather than discovered later.

### 3. Two pickers, not one picker with a zone parameter

`autoTapAbilityFor` stays the battlefield picker and gains exactly one line —
the CR 113.6 predicate, so a Spirit Guide that somehow reached the battlefield
is not planned as a source there. `autoManaExileAbilityFor` is its
non-battlefield sibling, and like it is shared by the planner and the executor
so the two can never disagree about which ability index a planned card is going
to be spent for.

Two functions rather than one with a `zone` argument because the two exclude for
different reasons. The battlefield picker's seven exclusions are about a payment
the planner may not decide or may not afford. This one's demands are about what
a card in a hand even IS: the ability has to function from this zone, and it has
to pay by exiling itself — which has to be the WHOLE cost.

That last demand is stated in the picker rather than inferred from the boot
check two packages away, and it is the one line here that is really about
safety: a mana ability off the battlefield with NO cost would be a source the
planner could spend without limit. Every other component — a mana or life cost,
a rider, a discard, restricted output, a spent exhaust ability — is excluded for
exactly the reason the battlefield picker excludes it, and none of them becomes
safe because the source is in a hand. What survives the filter is "Exile this
card from your hand: Add {R}" and nothing else the catalog can express.

### 4. The executor RE-FINDS the card; the plan carries no zone

`plannedTap` is still `{CardID, OneColor}`. `materializePlanLocked` looks each
planned card up on the battlefield and, failing that, in the piles a mana
ability may function from, and takes the arm that matches where it actually is.

Carrying the zone on the plan would be a second opinion about where a card is,
and the whole discipline of this executor is that a plan can arrive stale: the
gate, the sickness, the counter cost and the sacrifice are all re-asked, and a
source that has changed drops silently rather than stranding what the plan had
already spent. A card that has left the hand since the plan was made is simply
not found, which is the same answer a permanent that left the battlefield gets.

Three things differ on the non-battlefield arm and all three are rules: the
"you" is the card's OWNER (CR 108.4), the production is not a tap for mana
(CR 106.12a) — so `produceManaLocked` is told so and no triggered mana ability
fires, because CR 605.1b wants a permanent tapped for mana and Wild Growth has
nothing to attach to a card in hand — and `producedManaPreviewLocked` is
therefore priced with `fromTap: false`, so Mana Reflection's "if you tap a
permanent for mana" does not double a Spirit Guide.

### 5. The undo stack covers a HAND exit now

#1215 made the auto-tap payment able to destroy a permanent and named the undo
stack's pre-mutation clone as load-bearing for a case it never used to cover.
This is the same sentence one zone over: the payment can now take a card out of
a player's hand, and a take-back has to put it back.
`internal/ws/undo_exiled_mana_source_test.go` holds it, beside
`undo_sacrificed_mana_source_test.go` that holds the other.

**Still open**, named here rather than discovered later:

- ~~The sacrifice-only source (Gold, Eldrazi Spawn) named in the #1215 amendment
  is unchanged and still not plannable. It is a nearer neighbour than it was —
  this amendment proves a plan entry need not be a tap — but the fix is
  `tapPlan` growing a payment kind, not another zone.~~ **Closed by #1242**,
  and not by `tapPlan` growing a payment kind after all: the executor reads the
  kind off the picked ability, as it reads the zone off where the card is.
- `AutoTapForCost*` returns `[]uuid.UUID`, so a plan containing a hand card
  reaches the `/autotap` preview and the client as an ID like any other. The
  client highlights planned permanents and simply finds nothing for a card in
  hand; showing "and this card out of your hand" in the preview is a UI
  improvement this PR did not make. **Closed by #1285** — see the next
  amendment.

## Amendment (2026-09-23, #1242, #1283, #1285): a plan entry is a source to SPEND, not a permanent to tap

Both amendments above ended on the same open item from two sides. #1215 named
the sacrifice-ONLY source (a Gold token, an Eldrazi Spawn, an Eldrazi Scion —
"Sacrifice this: Add …" and nothing else) as unplannable because "a plan is a
list of permanents to TAP"; #1228 proved a plan entry need not be a tap at all
and named the preview's bare ID list as the thing that could not show it. This
amendment closes both, plus the one cost component the Spirit Guide work found
next door.

Eight decisions.

### 1. The tap is a cost COMPONENT the executor pays, read off the picked ability

`plannedTap` stays `{CardID, OneColor}`. Whether an entry is tapped is not
carried on the plan: the planner (`gatherTapSources`) and the executor
(`materializePlanLocked`) both read it off the one ability
`autoTapAbilityFor` picks, and pay the `{T}` exactly when `ab.TapCost` says
so — the same `if ab.TapCost` `ActivateManaAbility` has always had. A bit on
the plan would be the second opinion §4 of the #1228 amendment refused for the
zone, for the same reason: the plan can arrive stale, and every gate is
re-asked.

A source that is cracked rather than tapped:

- is **not tapped** and emits **no `EventTapCard`** — a "whenever this becomes
  tapped" watcher never sees a tap that never happened;
- is **not "tapped for mana"** (CR 106.12a), so `produceManaLocked` is told
  `fromTap: false` (Mana Reflection does not double a Spawn) and **no triggered
  mana ability fires** (CR 605.1b watches a permanent tapped for mana);
- still has its `tappedForMana` snapshot taken before the sacrifice, because
  #1212's source kinds are read off it after the source has gone.

### 2. The picker's demand is "costs the source something", not "has a {T}"

`autoTapAbilityFor`'s opening line was `if !a.TapCost { continue }`. It is now
`if !a.TapCost && !a.SacrificeCost { continue }`: an ability that costs its
source neither a tap nor itself is bounded only by components the other
exclusions refuse anyway, and a battlefield mana ability with no cost at all
would be a source the planner could book without limit. Ramos's counter payout
still falls on this line, which is where it always fell.

### 3. The tapped check moves AFTER the pick and asks only of a {T}

`gatherTapSources` opened with `if c.Controller != controller || c.Tapped`, and
the executor with `if card.Tapped`. Both now pick first and then ask
`manaSourceTappedOut(card, ab)` — `ab.TapCost && card.Tapped` — one helper,
shared, in the same order, the way `manaTapBlockedBySickness` is. A Gold or a
Spawn that something else tapped (Opposition, an attack) is still a source,
because sacrificing it asks nothing about its tapped state (CR 701.21a). CR
302.6 likewise stays a `{T}` question: a Spawn made this turn is plannable this
turn. `Frozen` is set only on a source the plan TAPS; a cracked source misses
no untap.

**Named limit.** The picker takes the FIRST qualifying ability and does not
consider the permanent's tapped state while choosing, so a permanent whose
first mana ability owes a `{T}` and whose second is sacrifice-only is not a
source while tapped. Making the picker tapped-aware would let a stale plan
fire a DIFFERENT ability at execution than it was planned for (sacrificing a
permanent the plan meant to tap), which is the worse direction; no printed
card in the catalog has the shape.

### 4. The creature question: an ORDER, not an exclusion

#1242 asked whether a creature the cost eats — a Spawn kept back to chump-block
— belongs with #758's `TapOthers` bar (refused outright) rather than with a
Treasure. It does not, and the difference is whose text names the resource:
Springleaf Drum's victim is some OTHER creature the player never offered as
mana, while an Eldrazi Spawn's own printed ability says it is a mana source.
Refusing it would put the Eldrazi-ramp archetype back where #1242 found it.

So `tapSource.SacrificesCreature` is a sub-tier INSIDE the sacrifice tier, read
immediately after `Sacrifices` in both comparators:

```
Wanted → LeavesHand → Sacrifices → SacrificesCreature → Frozen → (restrictiveness | tier, slotCnt)
```

A creature body is the last sacrifice the planner reaches for — behind every
Treasure and Gold, still above a card out of hand — and a player who wants a
particular Spawn kept locks it in the preview, which is what the lock is for.
(Narrowed on 2026-12-23 by [ADR 0136's amendment for #7562](0136-planning-the-turns-mana.md):
on a generic pip an Eldrazi Spawn or Scion token goes before a Treasure or a Gold, unless it is needed as a blocker.)
(Refined on 2026-12-25 by #8266: among the noncreature sacrifices a **land**
that sacrifices itself for mana, such as Archaeological Dig or Crystal Vein, comes after
a Treasure, a Gold or a Lotus Petal, because it is a source lost from every later turn.
`tapSource.SacrificesLand` is read right after `SacrificesCreature`, so a land still
goes before a creature body.)
The key matters most in the generic recruiter, where a Spawn's `{C}` is the
colourless tier and would otherwise be spent ahead of a Gold.

### 5. What an announcement already SPENT is not the plan's to spend again

CR 118.3 read from the planner's side: one object pays one component once. It
held for an ability's own `{T}` since S15 and for convoke / waterbend taps since
S22. It now has to hold for the two components the planner can newly reach:

- a **sacrifice** — an Eldrazi Spawn named to Village Rites or Deadly Dispute
  is also a mana source, and `applyAutoTapLocked` runs BEFORE
  `payAdditionalCostLocked`, so a plan could crack it and leave the sacrifice
  nothing to pay with after the mana was made (reachable for a Treasure since
  #1215; common for a Spawn);
- a **discard** — a Spirit Guide named to Thrill of Possibility's discard
  could be exiled for mana first (reachable since #1228).

`game.CastAutoTapExclusions(params)` and `game.AbilityAutoTapExclusions(...)`
are the one list each path excludes; the latter also excludes the source of
an ability whose cost sacrifices it. Their readers: `applyAutoTapLocked`,
`ActivateCatalogAbility`, the `/autotap` preview (which now reads
`sacrifice_ids` / `discard_ids` and — fixing a gap it had since #696 — also
excludes its `tap_ids`), and the legal-move enumerator, which re-asks
affordability per payment it offers (`legal/cast.go`'s expansion,
`enumerator.payableExcluding` for abilities), so a bot is never offered
Deadly Dispute naming the Spawn that was also its `{1}` (#544).

### 6. `ManaAbilityShape.ExileCards`: "Exile a card from your hand" (#1283)

Cadaverous Bloom's cost exiles a card the activator PICKS. It is a new
component, `game.ExileCost` (`N`, `Label`, `Match`), and deliberately neither
of its neighbours:

- not `DiscardCost` routed to exile — discarding is a CR 701.8 keyword action
  with its own event, cause and CR 614 window that madness watches; exiling
  from a hand as a cost is a plain CR 406 zone change. The card leaves through
  the one exit primitive with `MustSettleNow` (a commander still gets its
  CR 903.9 answer; the CR 601.2h step cannot pause), fires no
  `EventDiscardCard`, and is invisible to madness;
- not `ExileSelf` — that names the source and asks nothing.

It has the discard's shape everywhere else: a candidate walk
(`ExileCostOptionsForEffect`), a validator that also refuses a card named to
both components, the wire triple under its own names (`exile_cost_n` /
`exile_cost_label` / `exile_cost_options`, answered with `exile_ids`), the
client's `DiscardCostModal` with the verb changed, and the enumerator's
one-payment arm. **The auto-tapper never plans it**, on the discard's ground:
which card leaves the hand is a decision. The CR 602 owner
(`AbilityCost.ExileCards`, mostly the GRAVEYARD form — Grim Lavamancer) is
#1297.

### 7. The preview DESCRIBES the plan (#1285)

`GET /games/:id/auto-tap-preview` keeps `plan` (the IDs, unchanged) and gains
`sources`, the same entries in the same order, each
`{card_id, name, zone, tap?, sacrifice?, exile?}`. They come from
`Game.AutoTapPlanPreferringExcluding`, which re-reads each planned card through
the SAME two pickers the executor uses under the snapshot the plan was made in
— so the preview names exactly the payment `materializePlanLocked` would make.
The name is safe to send: the preview is only ever answered for the asking
seat's own sources.

The client renders each row's payment (`tap`, `sacrifice`, `tap + sacrifice`,
`exile from hand`, the last three marked as spending the source for good) and
one summary sentence — "Taps 2 permanents and exiles Simian Spirit Guide from
your hand." — because a card spent out of the hand should not be discovered by
noticing it is missing.

### 8. CR 106.7 already agreed

`ProducibleManaLocked` never asked about costs ("if the ability were to
resolve") and so already counted a Gold's and a Spawn's mana. That was a
disagreement with the PLANNER before this amendment, but not one either reader
was wrong about: CR 106.7 is about what could be produced, not what can be
paid for. It needed no change.

**Still open**, named here rather than discovered later:

- `AbilityCost.ExileCards`, the CR 602 owner of decision 6's component (#1297).
- The tapped-aware picker of decision 3's named limit.

## Amendment (2026-09-30, #1621): a costless once-each-turn ability is the last tier

#1621 was reported as "the game doesn't recognize Vivi's activated ability as a
mana source". Vivi Ornitier prints "{0}: Add X mana in any combination of {U}
and/or {R}, where X is Vivi Ornitier's power. Activate only during your turn and
only once each turn." The hand-clicked activation always worked. The planner
refused it on #1242's demand (decision 2 of the amendment above): an ability
that costs its source neither a `{T}` nor itself is not a planned source. So the
`/autotap` preview, the strict cast gate and every bot read a Vivi board as
short of mana it had.

**Owner decision (2026-09-30):** the planner may use such an ability, but only
as a **last-resort tier**. It is used only when nothing else can pay: after
every ordinary source, every frozen source and the sacrifice tier, and with the
once-per-turn gate respected. It is #1215's Treasure pattern, one tier further
down.

Five decisions.

### 1. The bound is a declared bit: `ManaAbilityShape.OncePerTurn`

#1242's demand exists because a costless ability with nothing bounding it would
be a source the planner could book on every cast. Vivi's bound was a
`Condition`, an opaque closure the planner cannot read. So "Activate only once
each turn" on a mana ability is now a declaration, `effects.ManaAbility.OncePerTurn`.
It is carried onto `game.ManaAbilityShape.OncePerTurn`.

Its enforcement travels with it. `effects.manaShapes` sets the bit and, in the
same statement, folds the gate into the built ability's `Condition`
(`manaAbilityCondition`). The gate reads the per-turn half of the activation
record: `ActivatedThisTurn(source, label) == 0`, per OBJECT and per LABEL. Every
reader that already asks `Condition` therefore refuses a second use this turn
without learning the bit exists. Those readers are `ActivateManaAbility`, the
legal-move enumerator, the view's `condition_unmet`, and the planner's gather
and executor. `ActivationTally.Turn` finally has its first reader. Both
activation paths already write it before anything is paid.

This replaces `effects.ManaAbilityNotUsedThisTurn`, which counted
`EventManaAbilityActivated` in the turn's event log per permanent. That helper
had two stated faults, and the record has neither. It could not tell two mana
abilities of one card apart. It also counted a flickered permanent's previous
object, because the instance ID survives the zone change and CR 400.7 says the
returning permanent is a new object. Vivi and Ramos, Dragon Engine were its only
users, and both declare the bit now.

### 2. What the tier admits: `autoTapFreeOncePerTurn`

The picker's demand becomes "a `{T}`, the source itself, **or** a costless
once-each-turn ability". Costless means every cost component is empty, not only
the ones the picker's exclusions already refuse. That rules out a mana cost, a
life cost, a rider, a pre-rider, a counter removal or addition, a discard, an
exile, a tap-others and a sacrifice-others.

The counter removal is the case that matters. Ramos, Dragon Engine is
once-each-turn, and `manaCounterCostPlannable` would accept its "remove five
+1/+1 counters" on a `{T}` source. But ten mana from five counters is a
non-mana cost the player never agreed to pay, so Ramos stays out of every plan.
An output computed from the PAYMENT (`ProducedForPaid`) is refused too. With
nothing paid, the planner has nothing to predict it from.

The output is priced by the same `manaPlannableSlotsLocked` every source goes
through. For Vivi that is the power-scaled `ProducedFunc`, evaluated as the plan
is made. A power-0 Vivi prices at nothing and is not a source. A power-3 Vivi is
three `{U|R}` slots, which the executor answers greedily against the cost, as it
does for a Birds of Paradise.

The ability's other gates are asked exactly as for any source. "Activate only
during your turn" is the `Condition`, and the `{T}`-only checks do not apply. A
summoning-sick Vivi, a tapped Vivi (it attacked) and a Vivi under an untap
restriction can all pay, because the ability taps nothing.

### 3. The order: below everything, the hand included

`tapSource.FreeOncePerTurn` is a key in both comparators. It is tested
immediately after the #1212 wish and before every other tier, so it sorts
LAST:

```
Wanted → FreeOncePerTurn → LeavesHand → Sacrifices → SacrificesCreature → Frozen → (restrictiveness | tier, slotCnt)
```

It sits below the Spirit Guide tier too, which the owner's words decide: "only
when nothing else can pay". Paying with Vivi destroys nothing, but it spends the
turn's single activation. A plan that reached for it to save a Mountain would
leave the player without it for the next spell, the one that grows Vivi. The
cost of that is invisible at plan time, which is why it is a floor under every
other tier rather than a slot between two of them.

The generic recruiter is where this key matters most. A power-3 Vivi is three
any-colour slots, and without the key tier 1 would recruit it ahead of the
basic land beside it. Minimality follows from the order. The coloured pass
reaches Vivi only when backtracking through everything above it has failed.
The recruiter adds it only when every other source is already in the plan.
Whatever the cast does not need floats (CR 106.4), as any surplus does.

### 4. The preview says what the payment is

`AutoTapPlanEntry.OncePerTurn`, `once_per_turn` on the `/autotap` preview's
`sources`. Vivi's entry is not a tap, a sacrifice or an exile. Without the bit,
the client's `paymentOf` would have read it as a tap. The client renders it as
"once this turn", not spent for good, and names it in the summary: "Taps 2
permanents and uses Vivi Ornitier's once-each-turn ability."

### 5. One planner, three readers

Nothing new was added for the preview, the strict gate or the enumerator. All
three reach `gatherTapSources` through `autoTapPreferringLocked`, so they cannot
disagree about whether Vivi pays. The executor re-picks through
`autoTapAbilityForRef` and re-asks `Condition`. It emits
`EventManaAbilityActivated` and writes the activation record, which is what
spends the once-each-turn use.

**Still open.** The client-side "make it obvious" half of #1621 is a highlight
on the legal actions a seat can take, and it is being designed as ADR 0105. It
is not part of this amendment.

## Amendment (2026-10-06, #2392, #2215, #2278): life is a tier, a mana ability's mana cost is auto-paid, and generic spends the fewest colours

S59 made automation the default (ADR 0117, ADR 0118): a click casts, and the
planner's answer to "can this be paid?" is what the ready ring, the strict gate
and every bot read. Three gaps in that answer were reported from play.

### 1. A source that costs life is planned, in its own tier (#2392)

Mana Confluence was the only source for a one-mana instant, and nothing was
highlighted. The picker refused every mana ability with a life cost and every
one with a rider, on the old principle that the planner may not spend life it
was not asked to spend. Under click-to-act the click is the asking, as it
already was for Phyrexian life (ADR 0118 §2).

- **What is admitted.** A life cost the player can pay now (CR 119.4: a life
  total at least the amount; CR 119.8: not while the total can't change).
  And a rider that DECLARES its damage: `ManaAbilityShape.RiderSelfDamage`,
  set by `effects.ManaAbility.PainToYou`, which also builds the rider. Every
  `PainRider(n)` card moved to it: the painlands' and Talismans' coloured
  halves, Ancient Tomb, Grand Coliseum, Tarnished Citadel, Barbarian Ring,
  Cephalid Coliseum, Elves of Deep Shadow. An opaque `Rider` closure is still
  refused, because the planner cannot know what it does.
- **The tier.** `tapSource.Pain` is the life cost plus the declared damage.
  Both comparators test it after the sacrifice keys and before `Frozen`, so
  the order is ordinary → frozen → pain (cheapest first) → sacrificed → out
  of hand → once-each-turn. A painland's `{C}` half stays an ordinary
  candidate, so a generic pip never costs life while anything painless is
  left.
- **The budget.** A plan's total `Pain` stays below its controller's life
  (`painBudgetFor`: life − 1), summed over the plan, so two painlands at 2
  life are one too many. This is the planner's own bar, not a rule: CR 119.4
  allows paying down to exactly 0, and a rider is not a cost at all. A click
  that casts a spell must not be the click that loses the game, so below the
  budget the source is one deliberate tap from its ability menu.
  *Change note 2026-12-24 ([#7937](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7937)):*
  the life an activation pays beside its mana (its "Pay N life" and any
  Phyrexian life it announced, which `ActivateCatalogAbility` pays after the
  mana) comes off the budget first, through the spend context's `lifeOwed`.
  The legal-move enumerator prices the activation the same way. So Greed at
  3 life with only City of Brass is refused, where it used to end at 0. A
  cast's life costs are not counted yet.
- **The executor** pays the life after the tap and before a sacrifice, and
  runs the rider after the mint, which is `ActivateManaAbility`'s order.
- **The preview** says so: `AutoTapPlanEntry.Life` and `.Damage`, `life` and
  `damage` on the `/autotap` preview's `sources`, and the client's summary
  ends "…and costs you N life".

**Known limit.** A cast move's `cost` does not carry the life its auto-tap
plan would spend, so the heuristic bot does not price it. The move list and
the engine still agree on whether the cast is payable, because both ask the
same planner.

### 2. A mana ability's own mana cost is auto-paid (#2215)

Crystal Quarry's "{5}, {T}: Add {W}{U}{B}{R}{G}" refused an empty pool, so
the player had to tap five sources by hand first. `ManaAbilityParams.AutoTap`
(`auto_tap` on `activate_mana_ability`) plans what the floating pool is
missing through the same top-up every other payer uses, read-only and before
anything is paid, so an unpayable cost still fails with nothing tapped. The
plan is carried out once every other component has been validated, just before
the first payment. CR 605.1a keeps the ability a mana ability, and CR 605.3a
lets a player activate mana abilities while paying for one.

The source itself and every card another component names are excluded
(`ManaActivationAutoTapExclusions`). The client stamps `auto_tap` on every
mana activation, whatever the strict setting, because this mana is paid for
real in every mode and the only alternative is an error. The legal-move
enumerator asks the same top-up and puts `auto_tap` on every move whose
ability has a mana component.

§7 of ADR 0040 still holds for the PLANNER: a Signet or a Quarry is not a
source for a spell, because funding it is a second cost to solve inside the
first.

### 3. Generic spends the source with the fewest colours (#2278)

`tierForGeneric` ranked any multi-colour source before a single-colour one, so
a generic {2} tapped Glacial Fortress and Hallowed Fountain beside an untapped
Plains. The tier is now the number of colours a source can make: 0 for
colourless, 1 for a basic, 2 for a dual, 5 for Birds. What stays untapped makes
the most colours. The keys above it (the wish, once-each-turn, the hand, the
sacrifice and pain tiers, frozen) are unchanged and tested first, so a Treasure
is still the last thing a generic pip reaches for (#1215).

## Amendment (2026-10-21, #4185, #4189): declared riders beyond pain, the table tier, and the life-gain guard

#2392 admitted one rider the planner could read, "This permanent deals N damage
to you". Any other hand-written `Rider` kept its source out of every plan, so a
spell only that source made affordable was not offered until the player tapped it
by hand. #4185 added "You gain N life" (`ManaAbility.GainLife`,
`ManaAbilityShape.RiderSelfLifeGain`: The Great Henge, Pristine Talisman). #4189
adds the rest of the cases and decides each source in the #4189 list.

### 1. Riders that act on the opponents are declared, and tiered (#4189)

- **Two shapes.** `ManaAbility.OpponentsGainLife` ("Each opponent gains N
  life": Grove of the Burnwillows' coloured half) and `ManaAbility.PingOpponents`
  ("deals N damage to each opponent": Zhur-Taa Druid). Each builds the rider
  (`EachOpponentGainsLifeRider`, `PingEachOpponentRider`) and carries the number
  to the planner (`RiderOpponentLifeGain`, `RiderOpponentDamage`). A mana ability
  that does this is still a mana ability (CR 605.1a). `Register` refuses a spec
  that sets more than one of `Rider`, `PainToYou`, `GainLife`, `OpponentsGainLife`
  and `PingOpponents`.
- **Amendment (#4928).** Zhur-Taa Druid's damage was never a rider. Its printed
  "Whenever you tap this creature for mana" is a triggered ability, and CR 605.1b
  makes a trigger a mana ability only if "it could add mana to a player's mana
  pool when it resolves". `PingOpponents`, `PingEachOpponentRider` and
  `RiderOpponentDamage` are gone. `ManaAbility.PingOpponentsTrigger` grows a
  catalog `Triggered` row that watches the activation of that row and uses the
  stack. It carries `ManaAbilityShape.TriggerOpponentDamage` to the planner, which
  tiers the source as `tapSource.Table` as before. `OpponentsGainLife` stays a
  rider: Grove prints the life gain as part of the ability.
- **The tier.** A source that acts on other players is `tapSource.Table`. It
  spends nothing, so it needs no budget, but a click that casts a spell should
  not also feed or ping the table while a quieter source could pay. It shares the
  pain tier (`costTier` 2), and sorts before a source that costs life because
  its `Pain` is 0. A Mountain, a Forest or Birds of Paradise pays before Grove's
  coloured half or the Druid does.

### 2. The sources whose rider uses up a resource stay manual (#4189)

Owner decision (2026-10-21). Gemstone Mine and Temple of Cyclical Time remove
counters, Twitching Doll adds one, Runaway Steam-Kin removes three, and Vexing
Puzzlebox rolls a d20 whose total becomes charge counters. The planner does not
tap them: tapping the last mining counter sacrifices the land, and the others
change a count the player is keeping on purpose. Solar Array and Yuna set up a
bonus for a later spell; the value depends on which spell follows and on payment
order, which the planner cannot weigh, and neither is a number a shape could
declare. All of them stay hand-activated.

They are also not counted by the move list. Every move the enumerator offers
carries `auto_tap` and is accepted as it stands (the #544 invariant),
so offering a cast the planner cannot pay would hand a bot or an agent a
move that fails. Counting a source the planner will not tap needs a second kind
of move, "castable once you tap this by hand", with its own wire shape; that is
not done here.

### 3. A gain that becomes a loss is pain (#4189)

Under Tainted Remedy or Plague Drone ("if an opponent would gain life, that
player loses that much life instead"), The Great Henge's 2 life is a loss of 2.
`lifeChangePreviewLocked` asks the CR 614 life window what the gain would become,
read-only and with the same `Replace` functions the real window fires, as
`producedManaPreviewLocked` does for a mana production. A loss is booked as
`tapSource.Pain`, so `painBudgetFor` keeps the plan above 0 life, exactly as it
does for a painland. A gain that stays a gain, doubled by Rhox Faithmender or
not, costs nothing, and a "can't gain life" shield (CR 119.7) is a zero.

**Known limits.** The `/autotap` preview does not list a life-gain loss or an
opponent-facing rider against the source; `AutoTapPlanEntry` has no field for
them.

## Amendment 2026-11-30 — {Q} in a mana ability's cost (#5458, S82)

Pili-Pala: "{2}, {Q}: Add one mana of any color." The untap symbol (CR 107.6: "Untap this permanent. A permanent that's
already untapped can't be untapped again to pay the cost") had a CR 602 form (`AbilityCost.UntapSelf`) and no mana
ability form.

- **Engine.** `ManaAbilityShape.UntapCost` (`effects.ManaAbilityCost.Untap`; data, additive). `ActivateManaAbility`
  refuses it on an untapped source or one that can't become untapped (`ErrNotTapped`) and on a summoning-sick creature
  (CR 302.6, `ErrSummoningSick`), before anything is paid, and untaps the source with the other costs. Untapping is not
  tapping for mana, so no CR 605.1b trigger fires. The legal-move enumerator asks the same three questions.
- **Auto-tapper.** Never plans a `{Q}` row (`autoTapAcceptsBesidesManaCost`): the source would have to be tapped first,
  and the planner taps nothing it then untaps.
- **Register.** Refused beside `{T}` and off the battlefield.
- **Wire and client.** `untap_cost` on the mana row (additive); the menu greys it "not tapped" while the source is
  untapped and "summoning sickness" while it is sick.
- **Snapshot.** No change.

Cards: Pili-Pala (Full). Tests: `game/mana_untap_cost_test.go` and `cards/effects/tests/p/pili_pala_test.go`.

## Amendment 2026-12-26 — a land sacrificed when its last counter goes is a last resort (#8134, S75)

Owner decision (2026-12-25, on #8134). It replaces amendment 2026-10-21 §2 for
six lands: Gemstone Mine and the five Mercadian Masques depletion lands
(Hickory Woodlot, Peat Bog, Remote Farm, Sandstone Needle, Saprazzan Skerry).
Auto-pay may use them, but only when no other source can pay. §2 still holds
for Temple of Cyclical Time, Twitching Doll, Runaway Steam-Kin, Vexing
Puzzlebox, Solar Array and Yuna.

- **The rider is declared.** "If there are no <kind> counters on this land,
  sacrifice it" is `effects.ManaAbility.SacrificeWhenOutOf` (built as
  `SacrificeWhenOutOfRider`), carried to the planner as
  `ManaAbilityShape.RiderSacrificeWhenOutOf`, as `PainToYou` and `GainLife`
  are. `riderDeclared` accepts it. Gemstone Mine's mining counter is now a
  `RemoveCounters` cost, as the depletion lands' already was; its old rider
  key stays registered so a restore that names it still resolves.
- **The order.** Every use of such a land spends one of its last, so the row
  is `tapSource.Depletes` and shares the sacrifice tier (`lastResort`): a
  source that untaps always pays first. Inside the tier it ranks as a
  sacrificed land (`SacrificesLand`, tap51 #8266): after a Treasure, a Gold or
  a Lotus Petal, before an Eldrazi Spawn. That holds for every use, not only
  the one that takes the last counter.
- **The preview.** The activation that takes the last counter sets
  `Sacrifices`, so the plan entry reads as a sacrifice; an earlier one is a
  tap.
- **The move list** now counts these lands, because the planner pays with them
  (the #544 invariant is unchanged).
- **Manual activation** is unchanged.

Tests: `cards/effects/tests/cr/depletion_autotap_test.go`.

## Amendment 2026-12-26 — a filter that costs more than it makes is a last try (#8430, S75)

The costed planner (#2455) dropped every row that makes fewer mana than it
costs (`netPositiveCosted`), because activating it can only shrink the pool.
It also changes the pool's colour, so School of the Unseen's "{2}, {T}: Add
one mana of any color" beside two Forests is the only `{U}` on the board.

- A costed row that makes fewer mana than it costs but can make a colour
  (`lossyColorCosted`) joins the search only when the search without it
  finds no plan. Every payment the planner made before is made the same way.
- A lossy row that makes only `{C}` is still dropped.
- Nothing else changes: the costed planner's other exclusions, and the
  heuristics that weigh an alternative costed plan (`betterCostedLocked`,
  `lessDearCostedLocked`), keep the old prune.

Tests: `cards/effects/tests/l/lossy_filter_autotap_test.go`.
