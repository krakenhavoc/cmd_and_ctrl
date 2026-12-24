# ADR 0020 — Activated abilities in the catalog

**Status:** Accepted (S21 sub-PR 2)
**Supersedes:** nothing. Extends [ADR 0018](0018-triggers-on-the-stack.md).

## Context

By the end of S20 the catalog could express four of the five ways a
card does something: spells resolve (`OnResolve`), triggers fire
(`Triggered`, S19), statics apply continuously (`Static`, S16) and
replacements rewrite events (`Replacements`, S17). The fifth —
CR 602 activated abilities — did not exist.

`Game.ActivateAbility` accepted a card ID and a free-text label and
pushed a stack item with no cost and no effect. Players paid the
cost by hand (tapping the permanent themselves, dragging the
sacrificed creature to the graveyard) and resolved the effect in
their heads. That was tolerable for "{T}: add mana" — which has its
own path anyway — and untenable for the S21 goal, because an
aristocrats deck IS its sacrifice outlets. "Sacrifice a creature:
deal 1 damage" isn't an effect with a cost attached; the cost is
half the card, and the dies-triggers it causes are the whole
strategy.

## Decisions

### 1. One shape, mirroring the rest of the catalog

`Spec.Activated []ActivatedAbility`, converted at the wire hook into
`game.ActivatedAbilityShape` — the same import-cycle dodge
`ManaAbilityShape` uses. An entry is a label, a cost, an optional
target clause, a sorcery-speed flag and an `Effect` closure.

The effect is the *same* `func(g *Game, item *StackItem) error`
S19 gave triggered abilities. That was the whole point of ADR 0018's
closure: resolution was already written. `resolveTopAbilityLocked`
runs the CR 608.2b re-check and then the effect, and it cannot tell
an activated item from a triggered one.

### 2. Costs are a struct, not a string

`AbilityCost{Tap, SacrificeSelf, SacrificeOther, Mana, Life}` —
additive fields rather than a parsed cost line. Parsing "{2}, {T},
Sacrifice a creature:" from oracle text would be a second
mini-language to maintain against the same 20-odd shapes the
constructors already cover (`TapCost()`, `SacrificeACreature()`,
`Plus(...)`).

`SacrificeOther` reuses `TargetSpec` for its "what may I sacrifice"
predicate, because the shape is identical. It is emphatically not
targeting: a sacrifice cost doesn't target, so hexproof and
"can't be the target of" never apply to it, and the client picks it
from a plain list instead of the board-click targeting flow. The
controller restriction (CR 701.21a) lives in the engine's cost
validation rather than the spec.

### 3. Validate everything, then pay everything

Every cost component is checked before any is paid. A tapped Krenko
fails without sacrificing; an illegal target fails without tapping.
This is the same discipline S21 sub-PR 1 applied to sacrifice-cost
mana abilities, and it matters more here because the costs are
heterogeneous — a partial payment would leave the board in a state
no rule describes.

Payment order within the commit is mana → tap → life → sacrifice.
Sacrifices go last because they move cards, which invalidates the
`*Card` pointer the tap needed.

### 4. Costs are paid at announce, so their triggers sit above

Paying a cost happens during activation (CR 601.2h), not at
resolution. So sacrificing a creature to Goblin Bombardment puts the
creature's dies-trigger on the stack *above* the Bombardment
ability, and it resolves first. Blood Artist drains before the
damage lands. The engine gets this for free by running the state
checks at the end of activation, after the item is already on the
stack — but the ordering is load-bearing for the whole archetype, so
there's a test that asserts it directly rather than trusting the
side effect.

### 5. The free-form path stays

`ActivateAbility` (label-only, no cost, no effect) still handles
non-catalog cards, which is most of the corpus. The action layer
picks the path by whether the payload names an `ability_index`. A
card gains a real ability by being added to the catalog, not by a
migration.

## Consequences

- Sac outlets work end to end: Goblin Bombardment, Carrion Feeder.
- Tap abilities enforce summoning sickness (CR 302.6), which the
  free-form path never did — Krenko can't tap the turn he lands.
  `CardView.summoning_sick` now rides the wire so the menu can grey
  the entry instead of failing the click.
- The activation menu is the existing right-click popover, with the
  activated abilities listed under the mana abilities.

## Out of scope

- **Mana abilities with a non-self sacrifice cost** (Ashnod's Altar:
  "Sacrifice a creature: Add {C}{C}"). It's a mana ability, so it
  must not use the stack (CR 605.3b), but its cost needs the
  sacrifice picker this ADR builds for stack-using abilities. It
  fits neither surface cleanly; it wants a third path where the
  activation collects a cost choice and then resolves immediately.
- **X in an activation cost** ({X}: …), **counters as a cost**
  (`Remove a +1/+1 counter:`), and **"activate only once each
  turn"** — all wanted by cards further down the S21 list, none
  needed by the three cards here.
- **Loyalty abilities** keep their own `ActivateLoyalty` path.

## Addendum (#625): counters as a cost

The "counters as a cost" line under *Out of scope* is now in scope, in
part. `AbilityCost.RemoveCounters` is a `game.CounterRemovalCost{Counter,
N, From}`: remove N counters as part of paying the cost. It covers three
printed shapes, and nothing else.

| Shape | Printed | Declared as |
|---|---|---|
| self | "Remove a gold counter from this artifact" | `From == nil` — `RemoveCountersFromThis("gold", 1)` |
| other permanent | "remove a loyalty counter from a planeswalker you control" | `From` is a `TargetSpec` — `RemoveCountersFrom("loyalty", 1, "a planeswalker you control", Planeswalker())` |
| any kind | "Remove a counter from a creature you control" | `Counter == ""` — `RemoveCountersFrom("", 1, "a creature you control", Creature())` |

**The choice is made at announce.** The permanent rides
`ActivateAbilityParams.CounterSourceIDs` (omitted for the self form) and,
for the any-kind form, the kind rides `CounterKind`, beside the
sacrifice and crew picks. No pending prompt is involved.

**§2 still holds: it is a predicate, not targeting.** `From` reuses
`TargetSpec` the way `SacrificeOther` does, and the engine matches it
with `specMatchLocked(..., false)`. A hexproof or shrouded permanent you
control pays. "You control" is enforced by the engine, not the spec.
`game.CounterCostOptionsForEffect` is the single candidate walk (built on
`SpecCandidatesForEffect`, not `LegalTargetsForEffect`) that the
protocol view and the move enumerator both read, so the client, the bots
and the engine agree on which permanent pays.

**§3 still holds: validate everything, then pay everything.**
`validateCounterRemovalCostLocked` runs in the validate block beside the
crew check: exactly one permanent for the other form, controlled by the
activator, matching `From`, holding at least N of the kind (else
`ErrInsufficientCounters`). A bad target, sacrifice or crew ID on the
same activation removes no counter. Payment order is now
mana → tap → crew → life → loyalty → **counters** → sacrifice. Counters
come off before sacrifices so that a self-form removal on a source that is
also sacrificed still finds the source.

Three rules come with the component and are enforced by the engine rather than by each card:

- **Not replaceable.** The removal goes through `applyCounterLocked`, not
  `AddCounterForEffect`. It is a cost, not an effect, so nothing that
  doubles or modifies counters applies. This is the loyalty cost's rule.
- **Not a loyalty activation.** Removing a planeswalker's loyalty counter
  to pay another permanent's cost does not stamp
  `LoyaltyActivatedThisTurn` and has no sorcery-speed window. The walker
  can still activate its own loyalty ability that turn. A walker paid
  down to 0 dies to the CR 704.5i state-based action the activation
  already runs, with the ability on the stack.
- **No timing of its own.** Heart of Kiran's crew-by-counter is instant
  speed, like crew.

**A 0/0 that pays with its last counter dies, and a `*` creature does
not, by the toughness rule in [ADR 0007 §7](0007-stack-foundation.md)
as amended by #683, not by a rule of the cost's.** The payment goes
through `applyCounterLocked` like any other counter removal, and the
state-based check the activation already runs applies that rule with
the ability on the stack. What the cost adds is that the case becomes
ordinary play: Mikaeus, the Lunarch paying his team pump with his last
counter, or Fain, the Broker spending a 0/0's last counter. A card cast
for X=0 never had a counter, so it is still skipped; that gap is noted
on the X cards, and declared to players on Mikaeus.

**"Rather than pay" on an activated ability is a second ability entry,
not an alternatives slot.** Heart of Kiran lists "Crew 3" and "Crew —
remove a loyalty counter from a planeswalker you control" as two
abilities with the same effect. The client already lists abilities
separately. What #259 requires is that the second entry has a real
cost, and it does: it cannot be activated without a planeswalker that
holds a counter.

`effects.Register` panics on `N <= 0`, and on an any-kind cost with
`N > 1`, because one kind choice cannot say how "remove two counters"
was paid when the two could be different kinds. `effects.Plus` merges
the field. Without that, `Plus(TapCost(), RemoveCountersFromThis(...))`
would silently drop the counter and the ability would be free.

Bots see the price on `legal.MoveCost.Counters` (`{card_id, counter,
n}`), priced against the permanent the counters come off, not the
move's source. That follows the #74 and #547 precedent: a cost the wire
payload cannot name rides the move.

**Still out of scope:**

- A removal **split across several permanents**: Iron Spider, Stark
  Upgrade's "Remove two +1/+1 counters from among artifacts you control".
  One permanent per payment cannot express it, and the card keeps its
  caveat.
- A cost that **adds** a counter: Devoted Druid's "Put a -1/-1 counter on
  this creature".
- Counter costs on **mana abilities** (`ManaAbilityCost`).

`docs/engine-seams.md`'s counter-cost row lists what is still waiting.

## Addendum (2026-09-17): activation conditions (#743)

**Status:** Accepted · 2026-09-17 · tracked on
[#743](https://github.com/krakenhavoc/cmd_and_ctrl/issues/743). This
status covers this section only. The decisions above and the #625
addendum are unchanged and stay accepted.
**Decided by the owner (2026-09-17):** mana abilities get the same
`condition_unmet` flag, on `ManaAbilityView`, in the same server and
client PRs. Temple of the False God and Mox Opal grey out like a
non-mana ability whose condition fails (§9). The options considered are
kept in [Decided questions (#743)](#decided-questions-743) at the end
of the section.

### Context

A non-mana activated ability can carry one activation restriction today:
`SorcerySpeed`. Nothing can say "Activate only if an opponent controls
four or more lands" (Tectonic Edge), "Activate only during your turn"
(Sanctum of Eternity) or "Activate only if this creature is attacking"
(Glint-Horn Buccaneer). CR 602.1b calls these activation instructions.
They restrict when the ability can be activated, they "function at all
times", and they are "not part of the ability's effect".

Checked on develop at `bcac391`:

- `game.ActivatedAbilityShape` (`server/internal/game/activated.go:211`)
  and `effects.ActivatedAbility` (`cards/effects/spec.go:467-473`) have
  Label, Cost, Targets, SorcerySpeed and Effect, and nothing else.
- `ActivateCatalogAbility` (`activated.go:335`) checks timing only for
  `SorcerySpeed` or a loyalty cost (`activated.go:384`). The enumerator
  does the same (`legal/abilities.go:56`).
- `ActivatedAbilityView` has `sorcery_speed` and no condition field
  (`protocol/view.go:1049`). `ManaAbilityView` has no condition field
  either (`view.go:1145`).

Mana abilities already have this shape. `ManaAbilityShape.Condition
func(g *Game, controller, source uuid.UUID) bool`
(`game/effect_hooks.go:183-197`, #352) is read-only and runs under
`g.mu`. It is checked before any cost in four places:

- `ActivateManaAbility` (`mutations.go:3373-3374`)
- the auto-tapper (`mutations.go:1190`, `autotap.go:189`)
- the enumerator (`legal/abilities.go:383`)

A false condition returns `ErrConditionNotMet` (`errors.go:267-272`), and
`effects.ControlsAtLeast` (`cards/effects/mana_derivation.go:274`) builds
conditions.

Two shipped cards settle for less:

- **Sanctum of Eternity** uses sorcery speed in place of "during your
  turn", and declares a caveat for it (`sanctum_of_eternity.go:21-33`).
- **Glint-Horn Buccaneer** leaves out its attacking-only ability
  (`glint_horn_buccaneer.go:14-24`). That ability also needs a discard
  cost (#660).

The census counts 29 cards where this is the only core blocker.

### Decisions

#### 6. `Condition` on the activated ability, with the mana ability's contract

Add `ActivatedAbilityShape.Condition` and `effects.ActivatedAbility.Condition`,
both typed `func(g *Game, controller, source uuid.UUID) bool`. They are
carried through `effects.buildDef` like every other field of the ability
(AGENTS.md §7 (now docs/adding-cards.md), "Adding a `Spec` slot"). Nil means no condition, which is
every ability in the catalog today.

The contract is the mana ability's, word for word:

- it is read-only;
- it runs under `g.mu`, held for write by the activation and for read by
  the view and the enumerator;
- it uses `*ForEffect` accessors and never a public locking accessor.

`g.ActivePlayer()` takes the read lock, so a condition that calls it
deadlocks the activation. That is why the helpers in §10 read `g.Turn`
and `g.Seats` directly, as `b23IsYourTurn` already does.

`controller` is the activating player, and "you" in the printed text
means that player. `source` is the permanent's instance ID. That is
enough to read a per-source activation count later, so the signature
does not change when the once-each-turn count lands (see *Out of scope*).

`SorcerySpeed` stays a separate flag. Some cards print both (Speaker of
the Heavens: "only if you have at least 7 life more than your starting
life total and only as a sorcery"). The two fail with different errors
and different client copy.

#### 7. Checked once, at activation, before anything is announced or paid

The check goes in `ActivateCatalogAbility`, immediately after the timing
check at `activated.go:384`. That puts it before X, the loyalty checks,
the costs and the targets:

```go
if ab.Condition != nil && !ab.Condition(g, playerID, cardID) {
    return ErrConditionNotMet
}
```

CR 602.5 says a player "can't begin to activate" an ability that is
prohibited from being activated. So a failed condition stops the
activation at this point: no later check runs and nothing is paid. The
layers are already current here, because `RecomputeLayersIfStaleLocked`
runs above the controller check. A condition that counts creatures
therefore sees the post-layer board.

When both checks fail, the error is `ErrSorcerySpeedRequired`, because
the timing check runs first. That order is our choice, not a rule, and
it only changes which error the player sees.

The condition is **not** checked again at resolution. Under CR 602.1b it
is an activation instruction, not part of the effect. Suppose Tectonic
Edge is activated while an opponent has four lands, and that opponent
sacrifices a land in response. The ability still resolves.
`resolveTopAbilityLocked` needs no change.

#### 8. The enumerator checks the same closure

In `legal/abilities.go`, `activatedMoves` checks `ab.Condition` with the
same arguments, right after the `speed` check at `:56`. This is what
`manaMoves` already does at `:383`. The enumerator then never offers a
bot an activation that the engine refuses (#544).

#### 9. Both ability views carry `condition_unmet`, evaluated for the controller

Add `ConditionUnmet bool` (`json:"condition_unmet,omitempty"`) to
**`ActivatedAbilityView` and `ManaAbilityView`** (owner decision, see
[Decided questions (#743)](#decided-questions-743)). It is true when
the ability has a condition and that condition is false right now. It is
absent when there is no condition, or when the condition holds. The flag
is negative because wire booleans use `omitempty`, which would drop a
positive `condition_met: false` from the JSON.

It is evaluated once per ability, with the permanent's controller as
`controller`:

- **Non-mana abilities:** in `viewOfActivatedAbilities`. That function
  already computes every sacrifice, crew and target option from the
  controller's side.
- **Mana abilities:** in `stampActivatedAbilities` (`view.go:1645`),
  beside `stampManaSacrificeOptions` (`:1665`, `:1717`). That pass has
  the game handle and the parsed controller. `viewOfManaAbilities`
  (`:2969`) takes only the card and cannot evaluate a closure. The
  closure is the `ManaAbilityShape.Condition` the activation, the
  auto-tapper and the enumerator already call, so no second copy of the
  rule is written.

Neither list is stripped per viewer. One value is right for every
viewer: the condition is about the controller, and only the controller
can open the menu.

Every viewer receives the flag, so **a condition must read only public
information**. Counts of permanents, graveyard cards and cards in hand,
life totals, the turn and the step are all public. A future condition
that needs hidden information, such as which cards are in a hand, must
not be written as a `Condition` unless the flag is first stripped for
other viewers. None of the 29 census cards needs hidden information.
Neither does any shipped mana-ability condition: they read permanents
controlled (Mox Opal, Temple of the False God, Shrine of the Forsaken
Gods, the Shapeshifter tokens from Springleaf Parade), counters on the source
(Gemstone Mine, Runaway Steam-Kin) and library size (Millikin).

The client greys the row the way it greys `sorcery_speed`: one arm in
`abilityBlocked` (`client/src/lib/contextMenu.logic.ts`) and one in
`ManaAbilityMenu.svelte`, with the reason "activation condition not
met". Both predicates already take mana and non-mana rows through one
cost-shaped type (`AbilityCost`, `CostShaped`), so `condition_unmet` is
added to that type once and the same arm greys both kinds of row.
`protocol.ts` gets the field on `ActivatedAbilityView` and
`ManaAbilityView`. The arm runs after the sorcery-speed and loyalty arms,
so those rows keep their more specific reasons, and after the existing
`cant_activate_mana` restriction check in `abilityItems`, which still
wins for a mana row. The row's label is already the full printed
ability, including the instruction, so the reason does not repeat the
clause.

Greying rather than hiding follows the `sorcery_speed` precedent from
S31. The player can see that the permanent has the ability, and that it
is not available right now.

#### 10. Helpers in `cards/effects`

Each helper returns a condition closure, and each is a pure read.

| Helper | Printed | Reads |
|---|---|---|
| `ControlsAtLeast(n, match)` (exists) | "only if you control N or more …" (Bonders' Enclave: "a creature with power 4 or greater") | the battlefield, as today |
| `OpponentControlsAtLeast(n, match)` | "only if an opponent controls four or more lands" (Tectonic Edge) | true when **one** opponent controls at least N on their own. In a four-player game the opponents' lands are not added together |
| `OpponentControlsMore(match)` | "only if an opponent controls more lands than you" (Weathered Wayfarer) | the same per-opponent comparison, against the activator's own count |
| `DuringYourTurn()` | "Activate only during your turn" | `g.Seats[g.Turn.ActiveSeat].ID == controller` (the body of `b23IsYourTurn`, moved to a shared helper) |
| `DuringStep(steps...)`, `DuringYourStep(steps...)` | "only during your upkeep", "only during combat", "only before blockers are declared" | `g.Turn.Step`, plus the `DuringYourTurn` check for the "your" forms. "During combat" is the list of combat steps. "Before blockers are declared" is every step up to and including declare attackers |
| `GraveyardAtLeast(n, match)` | threshold, "seven or more cards are in your graveyard" (Cephalid Coliseum, Barbarian Ring) | the controller's graveyard |
| `SourceIsAttacking()` | "only if this creature is attacking" | the source's `AttackingTarget != uuid.Nil`, which the combat code already sets and clears (CR 508.1k, 506.4) |
| `SourceHasCountersAtLeast(kind, n)` | "only if this enchantment has four or more quest counters on it" (Luminarch Ascension) | the source's counters |
| `LifeAtLeastAboveStarting(n)` | Speaker of the Heavens | `p.Life` against `game.StartingLife` |
| `AllOf(conds...)` | a card that prints two conditions | ANDs them |

"This turn" conditions read `Game.TurnTally` (#586) through
`TurnTallyFor`. Examples are Idol of Oblivion ("if you created a token
this turn") and Lagomos, Hand of Hatred ("if five or more creatures died
this turn"). They get no helper until a second card uses the same one.

The names are for the implementation to settle. Each row sets scope
only: a helper is added together with its first card, not before.

#### 11. Cards

- **Sanctum of Eternity** gets `Condition: DuringYourTurn()`, loses
  `SorcerySpeed`, and loses its caveat. It becomes activatable during
  your combat and end step, and in response on your own turn, as
  printed.
- **The first new cards** are Tectonic Edge, Weathered Wayfarer and
  Bonders' Enclave.
- The rest of the census list becomes ordinary catalog work through the
  batch issues. Three cards are misattributed and stay blocked on their
  own seams: Barad-dûr (amass), Hydra Broodmaster (monstrosity) and
  Broadside Bombardiers (boast).

### Out of scope

- **"Activate only once each turn"** and **boast**. Boast is CR
  702.142a: "Activate only if this creature attacked this turn and only
  once each turn". Both need a count of how many times *this source's*
  ability was activated this turn. Boast also needs "attacked this turn".
  `TurnTally` counts resolutions and triggers, not activations. That gap
  is the "Per-source activations-this-turn count" row in
  `docs/engine-seams.md`, and Beledros Witherbloom's untap waits on it.
  Once the count exists, a once-each-turn check is an ordinary
  `Condition` that reads the count by `source`, with this signature.
- **Restrictions that persist through a change of control** (CR 602.5b).
  This rule matters only for restrictions that carry state, like the
  count above. A `Condition` with no state is re-evaluated against the
  current controller on every activation, which is what the printed text
  means.
- **Restrictions on abilities granted by another object** (CR 602.5c).
  A granted ability is not a catalog `ActivatedAbilityShape` today.

### Consequences

- About twenty cards become catalog work with no further engine change,
  and Sanctum of Eternity loses its caveat.
- Each view build runs every declared condition once, on the snapshot
  path. At worst each run walks the battlefield. `ControlsAtLeast` already
  adds the same cost for mana abilities.
- Mana and non-mana conditions share one error, one signature, one set
  of helpers and one wire flag. A helper written for one kind of ability
  works for the other, and the menu greys both kinds of row the same way.
- Temple of the False God, Mox Opal and the other shipped mana abilities
  with a condition stop showing a clickable row that the server refuses.
  Their conditions now also run on every view build, not only in the
  activation, the auto-tapper and the enumerator.

### Alternatives considered

- **Declarative fields** (`MinLands int`, `YourTurnOnly bool`, and so
  on). Every census card would add a field, and the mana ability's
  condition is already a closure. Rejected.
- **Widening `SorcerySpeed` into a timing enum** that includes "during
  your turn". That covers two of the 29 cards and none of the board-count
  conditions. Rejected.
- **Checking the condition again at resolution.** That is wrong under CR
  602.1b, and the player would pay for an activation that then does
  nothing. Rejected.
- **Hiding an ability whose condition fails, instead of greying it.** An
  alternative-cost offer with a failed `Condition` is hidden (ADR 0048
  §7). But an offer is one way to cast a spell, and a menu row is an
  ability the permanent has. Greying matches `sorcery_speed`.

### Implementation plan

1. **Server PR.**
   - the field on both structs, and the `buildDef` line;
   - the check in `ActivateCatalogAbility`, and the same check in the
     enumerator;
   - the `condition_unmet` field on `ActivatedAbilityView` and
     `ManaAbilityView`, documented in `docs/protocol.md` at both;
   - the §10 helpers the cards below need;
   - the cards: Sanctum of Eternity, Tectonic Edge, Weathered Wayfarer and
     Bonders' Enclave;
   - the regenerated census;
   - `docs/engine-seams.md`: the activation-condition row moves to Closed.

   The server refuses a failed activation whether or not the client greys
   the row, so the cards can ship in this PR.
2. **Client PR.**
   - `condition_unmet` on both ability views in `protocol.ts`;
   - the greying arm in `abilityBlocked` and in `ManaAbilityMenu.svelte`,
     reached by mana and non-mana rows alike;
   - vitest cases.

### Test plan

- **Game package, failed condition.** Use an ability whose cost includes
  mana, {T} and a sacrifice. A failed condition returns
  `ErrConditionNotMet` and changes nothing:
  - the mana pool is unchanged;
  - the source stays untapped;
  - the permanent named for the sacrifice stays on the battlefield;
  - the counters for a counter cost stay on;
  - no stack item and no `EventTrigger` appear.
- **Game package, both checks.** A condition that holds lets the
  activation go through. On an ability with both sorcery speed and a
  condition, each check failing alone refuses the activation with its own
  error.
- **No resolution check.** Activate Tectonic Edge while an opponent has
  four lands, then have that opponent sacrifice one in response. The
  ability still resolves (CR 602.1b).
- **`DuringYourTurn`.** Refused on an opponent's turn. Allowed in your
  own combat, in your end step, and with an item on the stack. The Sanctum
  of Eternity regression test changes from "sorcery speed only" to this.
- **`OpponentControlsAtLeast`, four players.** Three opponents with two
  lands each do not meet "four". One opponent with four lands does.
- **`SourceIsAttacking`.** True while the creature is declared as an
  attacker. False before attackers are declared, and after combat ends.
- **Enumerator.** On the same board as the engine test, the ability is
  missing from the legal moves while the condition fails, and present
  once it holds.
- **Protocol.** `condition_unmet` is present only while the condition
  fails, and never present on an ability with no condition.
  - Non-mana: Tectonic Edge's ability with an opponent at three lands,
    then at four.
  - Mana: Temple of the False God's `mana_abilities[0]` with the
    controller at four lands carries the flag, and at five it does not.
    Mox Opal with two artifacts carries it, and with three it does not.
  - A mana ability with no condition (a basic land) never carries it.
- **Client.** `abilityBlocked` returns the condition reason for
  `condition_unmet`, on a mana row and on a non-mana row. A
  sorcery-speed row keeps its own, more specific reason. A mana row that
  is both restricted (`cant_activate_mana`) and condition-failed shows
  the restriction.
- **Catalog soak.** `go test ./internal/aiseat -run TestCatalogSoak` with
  the new cards in the catalog shows no refused move.

### Decided questions (#743)

Answered by the owner on 2026-09-17. The chosen option is marked
**(chosen)**; the recommendation text is kept for the record.

1. **Should mana abilities get the same flag?** `ManaAbilityView` has no
   condition field. So Temple of the False God with four lands, or Mox
   Opal with two artifacts, shows a clickable row that the server then
   refuses.
   - **(a) (chosen)** Add `condition_unmet` to `ManaAbilityView` in the
     same two PRs, with the same closure and the same client arm.
   - **(b)** Leave mana abilities alone and track the gap separately.

   **Recommendation: (a).** It takes a few lines on each side. Without it,
   the same menu greys one kind of row whose condition fails and leaves the
   other clickable.

   Applied in §9, *Consequences*, the implementation plan and the test
   plan.

## Addendum (2026-09-17): sacrifice costs of N permanents (#747)

**Status:** Accepted · 2026-09-17 · tracked on
[#747](https://github.com/krakenhavoc/cmd_and_ctrl/issues/747). This
status covers this section only. It amends §2 and §3 above for every
sacrifice cost site. [ADR 0021](0021-additional-costs.md) has a short
matching addendum for the additional-cost site.
**Decided by the owner (2026-09-17):** the picker is a multi-select that
confirms at exactly N, plus a "Choose for me" button that fills the
selection in the enumerator's §15 order (tokens first, lowest mana
value, source last). The button never confirms (§16).
**Decided by the lead on the owner's standing guidance (2026-09-17):**
Transmutation Font's "with different names" is out of this work. The
Font keeps its caveat, and a seam row covers set-level restrictions on a
sacrifice cost (§17, *Out of scope*). The options considered are kept in
[Decided questions (#747)](#decided-questions-747) at the end of the
section.

### Context

Every sacrifice cost pays **exactly one** permanent besides the source.
So "Sacrifice two artifacts", "Sacrifice three Foods" and "Sacrifice five
Treasures" cannot be written. Checked on develop at `bcac391`:

- **Three cost sites share one validator.** The sites are
  `AbilityCost.SacrificeOther` (`game/activated.go:43-49`),
  `ManaAbilityShape.SacrificeOther` (`game/effect_hooks.go:134-147`) and
  `AdditionalCost.Sacrifice` (`game/additional_cost.go:48`). All three call
  `validateSacrificeCostLocked` (`activated.go:651`): the activation at
  `activated.go:443`, the mana ability at `mutations.go:3399`, and the
  additional cost at `additional_cost.go:140`.
- **The validator accepts only one pick.** It refuses anything else with
  `if len(chosen) != 1 { return nil, ErrInvalidParam }` (`activated.go:662`).
- **The wire and payment already handle a list.** `ActivateAbilityParams.SacrificeIDs`
  is a slice "so the wire shape survives contact with Altar of
  Dementia-style" costs (`activated.go:274-279`), and every payment loop
  already ranges over the IDs.
- **The enumerator hard-codes one.** It calls `combinations(pool, 1, 1, …)`
  at `legal/abilities.go:148`, `:410` and `legal/cast.go:202`, although
  `combinations` (`cast.go:440`) takes a lower and upper bound.
- **The client picker holds one choice.** `SacrificeCostModal.svelte`
  keeps a single `chosen` ID (`:27`).

Every sacrifice clause is built by `sacrificeSpec`
(`cards/effects/activated.go:116`), which is `TargetPermanent`. That
constructor stamps `Min: 1, Max: 1` (`cards/effects/targets.go:306`). The
card-specific helpers (`b12SacrificeAGoblin`, `b27SacrificeAForest`,
`b29SacrificeALand`) all call it. The three sacrifice views already put
the clause's `Min` and `Max` on the wire: `abilityClauseView`
(`protocol/view.go:2892`) for abilities and mana abilities, and
`viewOfLegalTargets` (`view.go:1513`) for the additional cost.

Six catalog cards leave the ability out and declare a caveat: Savvy
Hunter, Samwise Gamgee, Sai, Master Thopterist, Magda, the Hoardmaster,
Magda, Brazen Outlaw, and Transmutation Font. Transmutation Font also
needs "with different names".

### Decisions

#### 12. The count lives on the sacrifice clause: `Min == Max == N`

A cost of "sacrifice N" is a sacrifice clause whose `TargetSpec` has
`Min == Max == N`. The constructors:

```go
// "Sacrifice two artifacts" (Sai), "Sacrifice three Foods" (Samwise).
func SacrificeN(n int, label string, preds ...CardPredicate) game.AbilityCost {
    return game.AbilityCost{SacrificeOther: sacrificeSpec(label, preds...).WithCount(n, n)}
}
```

A mana ability takes `SacrificeN(...).SacrificeOther`, the same way it
takes `SacrificeACreature().SacrificeOther` today. An additional cost
gets `SacrificeNCost(n, label, preds...)`. `SacrificeACreature()` and the
existing helpers are unchanged, because a count of 1 is what they
already build.

For a sacrifice clause, `Min` and `Max` count the permanents sacrificed.
§2 still holds: this is a predicate, not targeting. The field comment on
`TargetSpec.Min` says so.

This is chosen over a separate `SacrificeCount int` on each of the three
cost structs, for three reasons:

- **One place, not three.** Every site already carries the
  `*TargetSpec`, so the validator, the enumerator and all three views get
  the count with no new field.
- **No silent merge bug.** A new `AbilityCost` field would also need a
  line in `effects.Plus`. If that line were forgotten,
  `Plus(TapCost(), SacrificeN(3, …))` would silently cost one Food.
  That is stronger than printed (#259), the same hazard the #625
  addendum found for counters. On the clause, the count cannot be
  separated from the thing it counts.
- **The wire already carries it.** All three views already send the
  clause's `Min` and `Max` as `sacrifice_options.min` and `max`. Today
  both are 1.

`effects.Register` panics on a sacrifice clause where any of these holds:

- `Min != Max`, or `Min < 1`;
- `CountFromX` is set;
- `AllowSame` is set;
- `Players` is set.

The variable forms are refused until their seam exists (see *Out of
scope*), so no card can declare one and have it quietly read as a fixed
count. Every clause in the catalog today is 1/1, so the guard changes no
shipped card. The first sub-PR proves that with the catalog-wide
registration test.

#### 13. Validation: exactly N, distinct, yours, matching

`validateSacrificeCostLocked` reads `n := spec.Max` and requires:

1. `len(chosen) == n`, else `ErrInvalidParam`.
2. No ID twice, else `ErrInvalidParam`.
3. Each permanent is on the battlefield (`ErrCardNotFound`), controlled
   by the payer (`ErrCardCallerMismatch`, CR 701.21a), and matches the
   clause through `specMatchLocked(..., false)` (`ErrIllegalTarget`). The
   `false` means no targeting check, so hexproof never matters.
4. None is the source when `SacrificeSelf` is also set, else
   `ErrInvalidParam`. This check exists today.

Any failure refuses the whole activation or cast with nothing paid (§3,
and ADR 0021 §2). All three sites share the validator, so each site gets
all four checks with no further change.

#### 14. Payment: one event per permanent, observed as one simultaneous exit

The payment order does not change: mana → tap → crew → life → loyalty →
counters → sacrifice. Each permanent still goes through
`sacrificePermanentLocked`, which emits one `EventSacrifice`. So "whenever
you sacrifice a permanent" and dies triggers fire once per permanent.

**The sacrifices of one payment are wrapped in
`beginSimultaneousExitLocked`**, together with the source when
`SacrificeSelf` is set. That wrapper is the batch that
`destroyPermanentsLocked` (`game/simultaneous.go:195`) already uses for
board wipes. The trigger harvester consults the batch for every event
kind (`triggers.go:278`), `EventSacrifice` included.

Here is why the batch is needed. Suppose Priest of Forgotten Gods
sacrifices Blood Artist and a Goblin together. Blood Artist must see both
deaths: leaves-the-battlefield and sacrifice triggers look back in time
(CR 603.10a). Paid one at a time, the outcome depends on slice order. If
Blood Artist goes first, it is gone before the Goblin dies, and one drain
is lost.

`beginSimultaneousExitLocked` has no indestructible filter of its own.
That filter lives in `DestroyPermanentsForEffect`, which this path does
not call. So an indestructible permanent can still be sacrificed, as CR
701.21a requires.

The payment loop in `payAdditionalCostLocked` and the mana ability's
payment loop open the same batch. The batch also fixes today's
two-permanent case, where `SacrificeSelf` and `SacrificeOther` on one
ability are paid in order. With a batch the result is the same as the
player picking the best order, which CR 601.2h allows ("in any order").

#### 15. The enumerator: N from the clause, and one payment per move when N ≥ 2

All three enumerator sites call `combinations(pool, n, n, cap)`, with `n`
taken from the clause. When the pool has fewer than N permanents,
`combinations` returns nil (`cast.go:441`), so the ability or spell is not
offered (#544).

- **N = 1:** unchanged. Every candidate is its own move, up to
  `MaxExpansionPerSource`.
- **N ≥ 2:** one sacrifice set per move, not every combination. The set
  is the first N candidates in a policy-neutral order:
  1. tokens before nontokens;
  2. then lower mana value;
  3. then the ability's own source last, when the clause admits it;
  4. then board order, so the result is stable.

  Three reasons:
  - **The budget.** The expansion loops put targets outside and
    sacrifice sets inside, and they share one budget of 12. Ten Treasures
    choose five is 252 sets. Enumerating them would spend the whole budget
    on the first target and never reach the second, which is the #544
    failure again.
  - **The choice is about loss.** The sets differ only in which
    permanents are lost. `crewPayment` answers the same kind of choice
    with one answer (`legal/abilities.go:319`).
  - **Neutral.** The ordering favours no policy. `legal` must not import
    `aiseat` (#687). #687 orders *targets* by threat, which is a different
    question.

**The order is one shared helper in `game`.** The enumerator's three
sites and the protocol views (§16) sort the same candidate list with the
same function, for example `game.SacrificePaymentOrderForEffect(source,
ids)`; the name is for the implementation to settle. It lives in `game`
because `legal` and `protocol` both import `game`, and neither may own a
rule the other copies. Every key it reads (token, mana value, instance
ID, board position) is public.

The mana move's label (`abilities.go`, `len(sacs) == 1`) becomes a
comma-joined list of the sacrificed names.

#### 16. Wire and client: the existing `min`/`max`, a multi-select picker, and "Choose for me"

No new wire field. `sacrifice_options.min` and `sacrifice_options.max`
carry N on `activated_abilities[i]`, `mana_abilities[i]` and
`additional_cost`. `sacrifice_ids` is already a list on `activate_ability`,
`activate_mana_ability` and `cast_spell`. `docs/protocol.md` documents
both at the three places.

**`sacrifice_options.cards` is sent in §15's order.** `sacrificeCostOptions`
(`protocol/view.go:2883`) and the additional-cost stamp (`view.go:1482`)
sort the controller's candidates with the shared helper before they go
on the wire. The client has no token or mana-value field to sort by, and
it must not derive the rule (#429). For N ≥ 2, the first N entries of
the list are exactly the set the enumerator offers a bot for the same
board. At N = 1 the enumerator still offers every candidate, and the
list's order is the only change.
`docs/protocol.md` documents the order at the three places.

`SacrificeCostModal.svelte` takes the count from `options.max`. It
becomes a multi-select that confirms only when exactly N permanents are
chosen, and `onConfirm` takes `string[]` (owner decision). At N = 1 it
works as it does today.

**"Choose for me"** (owner decision) is a button in the modal when
N ≥ 2. It replaces the current selection with the first N entries of
`sacrifice_options.cards`, in wire order. It does not confirm: the player
can still change any pick, and Confirm and Enter stay the only ways to
pay. It is disabled when there are fewer than N options, which the menu
already prevents from opening. The client does no ordering of its own.

The menu's "nothing to sacrifice" check in `abilityBlocked` changes from
"no options" to "fewer options than `min`". Its reason names the count,
for example "needs 3 Foods (you have 2)".

#### 17. Cards

- **Caveats removed:** Savvy Hunter, Samwise Gamgee, Sai, Master
  Thopterist, Magda, the Hoardmaster, and Magda, Brazen Outlaw.
- **Transmutation Font keeps its caveat** (lead decision): its "three
  artifact tokens with different names" is a restriction on the set,
  which this addendum does not build (*Out of scope*).
- **Added:** Priest of Forgotten Gods and Kuldotha Forgemaster. After
  that, the fixed-N census cards (Hedron Detonator, Whisper, Blood
  Liturgist, Teysa, Orzhov Scion, and the rest) go through the batch
  issues.

### Out of scope

- **Variable counts:** "Sacrifice X Treasures", and "one or more" (Radiant
  Lotus). These need `Min != Max` or `CountFromX`, an announced count, and
  a record of the count that was paid. §12's registration guard refuses
  them until then.
- **Effects that read what was sacrificed** ("the sacrificed creature's
  power"). These need last-known information on the stack item.
- **Restrictions on the set as a whole**, such as "with different names"
  (Transmutation Font). Decided out (see
  [Decided questions (#747)](#decided-questions-747)). It could reuse a
  set-level `Validate` in the style of #682, but the enumerator would then
  have to search for a valid set rather than take the first N, and "Choose
  for me" could no longer take the first N entries. The cards PR adds a
  "Set-level restriction on a sacrifice cost" row to
  `docs/engine-seams.md`, with Transmutation Font as its first card.
- **Ward's sacrifice cost** (`effects.WardCost.Sacrifice`) is a separate
  shape on a separate path.
- The misattributed census cards stay out:
  - Liliana, Dreadhorde General's sacrifice is an effect on resolution,
    not a cost;
  - Phyrexian Soulgorger needs cumulative upkeep (#567);
  - Jolene, the Plunder Queen also needs a replacement effect for token
    creation.

### Consequences

- Fourteen cards become catalog work, and five shipped caveats go away.
- A clause's `Min` and `Max` now have two meanings, depending on the
  field that holds the spec: a target count, or a sacrifice count. The
  registration guard and the field comment keep the second meaning to
  the one shape this addendum supports.
- Bots with a sacrifice-N cost always offer the cheapest-looking payment.
  A policy cannot choose to sacrifice a better creature. That is the same
  trade crew made.
- The order of `sacrifice_options.cards` becomes part of the wire
  contract. A human's "Choose for me" and a bot's payment are the same
  set on the same board, because both come from one helper.
- Magda, Brazen Outlaw's "Sacrifice five Treasures" is one click and a
  confirm, not five clicks and a confirm.

### Alternatives considered

- **`SacrificeCount int`** on `AbilityCost`, `ManaAbilityShape` and
  `AdditionalCost`. That is three fields, one `Plus` line that must not be
  forgotten, and a count stored apart from its clause. Rejected (§12).
- **A `SacrificeCostSpec{Spec, N}` wrapper.** It would change the type of
  every existing `SacrificeOther` and `Sacrifice` field and every call site
  that reads one, for information the spec can already hold. Rejected.
- **Enumerating every combination for N ≥ 2.** This exhausts the
  expansion budget on the first target (§15). Rejected.
- **Paying the sacrifices one at a time, with no batch.** The
  trigger count would depend on the order of IDs on the wire. Rejected.

### Implementation plan

1. **Server PR, no catalog card changes.**
   - the registration guard;
   - the validator reads N;
   - the batch at all three payment sites;
   - the shared §15 order helper in `game`;
   - the enumerator at all three sites;
   - `sacrifice_options.cards` sorted by the helper at all three views;
   - the `SacrificeN` and `SacrificeNCost` constructors;
   - `docs/protocol.md`, including the option order.

   The tests use fixture cards. No shipped card declares N ≥ 2 yet, so a
   human cannot hit an N-cost the client cannot pay.
2. **Client PR.** The multi-select `SacrificeCostModal` with its
   "Choose for me" button, used by the ability picker and `Board.svelte`'s
   cast-time picker; the count-aware arm in `abilityBlocked`; and vitest
   cases.
3. **Cards PR.**
   - the five caveat removals (Transmutation Font keeps its caveat);
   - Priest of Forgotten Gods and Kuldotha Forgemaster;
   - the regenerated census;
   - `docs/engine-seams.md`: the "Sacrifice cost of more than one
     permanent" row moves to Closed, and a new "Set-level restriction on
     a sacrifice cost" row lists Transmutation Font.

### Test plan

- **N at every cost site.** Run a fixture N = 2 cost at each of the
  three sites: an activated ability, a mana ability, and an additional
  cost to cast. Each pays both permanents and emits two `EventSacrifice`.
- **Refused payments.** Each of these refuses with nothing paid, and each
  test asserts the pool, the tap state and the battlefield afterwards:
  - one ID for an N = 2 cost;
  - three IDs;
  - the same ID twice;
  - an opponent's permanent;
  - a permanent that does not match the clause;
  - the source named when `SacrificeSelf` is also set.
- **Simultaneity.** Blood Artist and a Goblin sacrificed together to an
  N = 2 cost drain twice, in both wire orders. Add a regression for the
  existing `SacrificeSelf` plus `SacrificeOther` case.
- **Registration guard.** `Register` panics on a sacrifice clause with
  `Min != Max`, with `CountFromX`, or with `Min` 0. The catalog-wide
  registration test still passes.
- **Enumerator.**
  - A pool of N-1 offers no move.
  - A pool of N offers one.
  - Tokens are chosen before nontokens.
  - A targeted N = 2 ability still reaches its second target.
  - Every offered move is accepted by dispatch.
- **Protocol.**
  - `sacrifice_options.min` and `max` are N on all three views.
  - `sacrifice_options.cards` is in §15's order on all three views: a
    token before a nontoken, a lower mana value before a higher one, and
    the source last when the clause admits it.
  - **Parity:** for an N = 2 fixture on the same board, the first N
    entries of the view's list equal the sacrifice set of the
    enumerator's move, at each of the three sites.
- **Client.**
  - The modal cannot confirm below or above N. `abilityBlocked` names
    the shortfall.
  - "Choose for me" selects the first N options in wire order and
    replaces an existing partial selection.
  - "Choose for me" never calls `onConfirm`. After it, changing one pick
    and confirming sends the changed set.
  - The button is absent at N = 1.
- **Catalog soak** with the cards PR applied.

### Decided questions (#747)

Answered on 2026-09-17: question 1 by the owner, question 2 by the lead
on the owner's standing guidance. The chosen option is marked
**(chosen)**; the recommendation text is kept for the record.

1. **Picker ergonomics for identical tokens.** Magda, Brazen Outlaw's
   "Sacrifice five Treasures" means five clicks and a confirm in a plain
   multi-select.
   - **(a)** A plain multi-select that confirms at exactly N.
   - **(b) (chosen)** (a), plus a "Choose for me" button that fills the
     selection in the enumerator's §15 order (tokens first, lowest mana
     value, source last). The player can still change the picks before
     confirming, and the button never confirms.
   - **(c)** When the pool has exactly N candidates, preselect all of
     them. Not chosen.

   **Recommendation: (b).** It is one button, it uses the order the bots
   already use, and it never confirms for the player. (c) fits in
   alongside it if wanted.

   Applied in §15 (the shared order helper), §16 (the wire order and the
   button), *Consequences*, the implementation plan and the test plan.
2. **Transmutation Font's "three artifact tokens with different names":
   in this work or not?**
   - **(a) (chosen)** Out. The Font keeps its caveat, and "a set-level
     restriction on a sacrifice cost" becomes its own seam row.
   - **(b)** In. The clause gains a set-level validator (#682 style), and
     the enumerator searches for a valid set instead of taking the first
     N.

   **Recommendation: (a).** One card needs it. It turns §15's "take the
   first N" into a search, and the addendum stays a count and nothing
   else.

   Applied in §17, *Out of scope* and the cards PR.

## Addendum (2026-09-18): the rest of counter costs (#789)

**Status:** Accepted · 2026-09-18 · S44 — Mana and cost components. Tracked
on [#789](https://github.com/krakenhavoc/cmd_and_ctrl/issues/789). Finishes
the seam the [#625 addendum](#addendum-625-counters-as-a-cost) opened, whose
"Still out of scope" list is now empty.

### Context

#625 shipped `AbilityCost.RemoveCounters` in three printed shapes and named
what it did not cover: counter costs on MANA abilities, a variable count, a
removal split across permanents, and a cost that ADDS a counter. Those four
blocked Vivid Creek and Vivid Grove (#451), Ramos (#391), Crucible of the
Spirit Dragon (#402), Mage-Ring Network (#449) and Tekuthal (#304) outright,
and shipped Devoted Druid (#301), Iron Spider (#393) and Hopeful Initiate
(#460) with caveats.

### 18. Four more answers to one question, not four more components

The new shapes are not new components. They are more answers to the question
the existing one already asks — *which counters come off, and from where* —
so `CounterRemovalCost` gains two flags rather than growing two siblings:

| Shape | Printed | Declared as |
|---|---|---|
| self | "Remove a gold counter from this artifact" | `RemoveCountersFromThis("gold", 1)` |
| other permanent | "remove a loyalty counter from a planeswalker you control" | `RemoveCountersFrom(…)` |
| any kind | "Remove a counter from a creature you control" | `Counter == ""` |
| **variable** | "Remove any number of storage counters from this land" | `RemoveCountersXFromThis("storage", 0)` — `Variable` |
| **among** | "Remove two +1/+1 counters from among artifacts you control" | `RemoveCountersAmong("+1/+1", 2, …)` — `Among` |
| **any-kind among** (#943) | "Remove three counters from among other artifacts, creatures, and planeswalkers you control" | `RemoveCountersAmong("", 3, …)` — `Counter == "" && Among` |
| **any kinds off self** (#3987, 2026-10-16) | "Remove two counters from Ghost-Spider" | `RemoveCountersOfAnyKindsFromThis(2)` — `Counter == "" && Among`, no `From` |

The last row is a 2026-10-16 amendment (#3987). "Remove two counters from
this creature" prints no kind, so the two may differ (CR 602.2b, 118.3: the
activator chooses while paying). One kind choice cannot say that, which is
why Register refused an any-kind self cost above one. It is the any-kind
among payment with the source as its one candidate: `Among` with no `From`
means "split across the source's kinds", every part names the source, and
the (permanent, kind) key refuses a kind named twice. Register accepts that
spelling only for an empty kind and a fixed count of two or more. The client
reads it as self and among together and opens the among picker on the
source's kinds, or pays straight from the menu when the source holds one
kind.

One type means one validator (`validateCounterRemovalLocked`), one candidate
walk (`CounterCostOptionsForEffect`), one enumerator arm, one protocol view
and one client picker. The alternative — a sibling type per shape — is four
validators that must agree about "you control it and it is not targeted",
which is four chances to disagree; #544's lesson is that the enumerator and
the engine disagreeing is the expensive bug.

The constructor names still read like the printed text
(`RemoveCountersXFromThis`, `RemoveCountersAmong`), because a card file
should say what the card says. The flags are the engine's business.

### 19. One component, two owners: `ManaAbilityShape.RemoveCounters`

The same `*CounterRemovalCost` now hangs off a mana ability, with the same
meaning and the same validator. `ManaAbilityCost.RemoveCounters` is built
from the same constructors (`RemoveCountersFromThis("charge", 1).RemoveCounters`),
and `ManaAbilityParams` carries the same three payment fields
`ActivateAbilityParams` does.

`AddCounter` rides along on both for the same reason, even though no printed
mana ability has one: a component declared once and owned by one ability
kind is a component the other kind has to learn about later.

Payment order on a mana ability is the CR 602 path's, minus the components
it does not have: **mana → tap → life → counters removed → counter added →
sacrifice**. Counters before the sacrifice for #625's reason — a self
removal has to find the source still on the battlefield.

This empties the last of S15's "mana / life / counter sub-costs land with
later sprints" note on `ManaAbilityCost`.

### 20. The auto-tapper plans a counter cost only when it can both decide and afford it

`autoTapAbilityFor`'s contract has always been "no further player decisions
and no hidden costs". Applied to counters, that is three conditions, checked
by `manaCounterCostPlannable` — one predicate shared by the planner
(`gatherTapSources`) and the executor (`materializePlanLocked`), for the
reason `manaTapBlockedBySickness` is shared: when the planner's copy is the
laxer one, the executor strands whatever the plan had already tapped.

- The counters come off the **source**. "From a creature you control" and
  "from among artifacts you control" both ask *which permanent*.
- The kind and the count are **printed**. An any-kind cost asks *which
  kind*; a variable cost asks *how many*, and the answer changes how much
  mana arrives.
- The permanent **holds enough right now**. This is the "never plan a Vivid
  land with no charge counters" rule, and the executor re-asks it, because
  a plan can arrive stale.

Vivid Creek and Vivid Grove pass all three, which is the point: the
commonest counter-cost mana ability in the game auto-taps like any other
land until its charge counters run out, and then quietly stops being a
five-colour source — exactly as it stops being one in paper.

A cost that ADDS a counter is never planned. It spends a resource the player
never agreed to spend, like a life cost.

### 21. A variable count is announced, and reaches the effect through the paid-cost record

`Variable` makes `N` a FLOOR rather than an amount, the way `MinX` is a
floor on an announced X, and for the same reason: what a cost's X can be is
bounded by what the payer can actually pay and by nothing else. There is
deliberately no maximum on the declaration — the permanent's own counters
are the ceiling, and the validator enforces it.

The count the activator announces is the payment itself, so it rides the
payment fields rather than a second X slot. It reaches the effect through
`StackItem.Paid.CountersRemoved` — **the same record [ADR 0068](0068-the-mana-spent-on-a-spell.md)
introduces for the mana half**, designed once and landing in the same PR.
An activated ability reads `ctx.CountersRemoved()`; a mana ability has no
stack item (CR 605.3b), so its record is handed to
`ManaAbilityShape.ProducedForPaid`, which is how "Add {C} for each storage
counter removed this way" knows how many came off. That callback wins over
`ProducedFunc`, which wins over `Produced`; CR 106.7's "could produce"
reader evaluates it with the largest payment the source could make right
now, because "could" is about the possible.

### 22. One payment shape on the wire, validated as a set

`counter_source_ids` (already a list since #625) is joined by
`counter_counts`, the per-permanent split, and the existing `counter_kind`:

```
self / other, printed count   counter_source_ids (or nothing)
among                         counter_source_ids + counter_counts, totalling N
variable                      counter_counts, at or above the floor
any kind                      + counter_kind
```

A fixed single-permanent payment still sends exactly what a #625 client
sends, so nothing that already speaks this payload has to change.

**#943 adds the sixth line, and one field.** An among cost whose kind is
EMPTY (Tekuthal, Inquiry Dominus' "Remove three counters from among other
artifacts, creatures, and planeswalkers you control") is paid in whatever
kinds the permanents hold, so the kind question is asked once per part:

```
any-kind among                counter_source_ids + counter_counts
                              + counter_kinds, one per permanent
```

`counter_kinds` is an EXTENSION of the triple, not a rival encoding of it:
it is sent only when the parts actually differ in kind, and a payment of
one kind still says so in `counter_kind` — byte-for-byte what a #625 client
sends. A `counter_picks: [{id, kind, count}]` list was the alternative and
was rejected for that reason: it is a second shape for every payment, which
means every existing client, every existing server test and the enumerator
all have to learn it to buy nothing for the five shapes that were already
right.

The set's identity becomes **(permanent, KIND)** rather than the permanent:
one creature carrying a +1/+1 and a shield counter may pay with both, which
is two parts of one payment. For a printed kind the two keys are the same
thing, so a fixed-kind among payment that names one permanent twice is
refused exactly as before.

Nothing new is projected for it. A `counter_cost_options` row has always
been a (permanent, kind) pair, so the option list already answers "which
kinds, off which permanent", and the client's many-pick modal — a stepper
per row — is already the kind selector. The enumerator's one-payment rule
is unchanged too: drain the fullest first, now across kinds as well as
permanents.

The among payment is validated as a SET, the crew shape: every permanent
distinct, controlled by the activator, matched by the clause without the
targeting gate (CR 601.2h), holding at least the count named against it, and
the counts totalling exactly N. Any failure refuses the whole activation
with no counter removed, per §3.

The enumerator offers ONE among payment (drain the fullest permanents
first) and ONE variable payment (every counter the permanent holds), for the
reason `crewPayment` and `sacrificePayments` offer one: the sets differ only
in which permanents are drained, and a policy has nothing to choose between
them with. `MoveCost.Counters` gains an entry per permanent drained, so a
bot sees what the payment costs it and not only what the card charges.

### 23. Adding a counter is its own small type, and CR 118.3 is a predicate

`AbilityCost.AddCounter` is a `CounterAddCost{Counter, N}`, always on the
source: no printed card pays a cost by putting a counter on something else,
and inventing the clause would mean inventing a picker for it.

Two rules ride with it, both already this file's:

- **Not replaceable.** `applyCounterLocked`, not `AddCounterForEffect`.
  A counter-doubling replacement applies only to a counter placed by
  an effect (CR 614.16), so Doubling Season does NOT
  double Devoted Druid's -1/-1 — which would double the price of a card
  that is meant to be pure upside.
- **Ordering.** Paid at announce with everything else (CR 118.3 / 602.2b),
  after the removal half and before the sacrifices.

**The "can't have counters" refusal is `canPlaceCounterLocked`**, one
predicate the validator, the legal enumerator and the protocol view all
read, so a greyed row, a skipped move and a refused activation are the same
answer. Today it answers no for exactly one reason — the permanent is not on
the battlefield under the payer's control — because the engine models no
Solemnity-class prohibition yet. That is stated rather than hidden: this
predicate is the one place such a static plugs in, and the refusal it drives
is already wired end to end.

### Still out of scope

- ~~**An any-kind removal spread across permanents.**~~ **Closed by #943**
  (§22 above): `Counter == "" && Among` is a shape, the kind is named per
  permanent on `counter_kinds`, and `effects.Register`'s refusal is gone.
  Tekuthal, Inquiry Dominus ships with it — with one caveat that is not
  this seam: "if you would proliferate, proliferate twice instead", a
  replacement of a keyword action (CR 701.34) the engine has no seam for.
  Its `{U/P}` symbols are payable either way since #971.
- **A counter cost as an ADDITIONAL cost to cast a spell.** The component
  lives on `AbilityCost`; `AdditionalCost` has its own shape.
- **A prohibition to refuse against.** §23.

## Addendum (2026-09-22): exhaust, and the activation tally (#1181)

**Status:** Accepted · 2026-09-22 · tracked on
[#1181](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1181). This
status covers this section only; every decision above stays accepted
and unchanged.

### Context

Exhaust is an activated-ability modifier printed on 41 cards across
`dft`, `tla`, `tle`, `fra`, `ytdm` and `yecl`:

> **Exhaust — {4}: Earthbend 4.** *(Activate each exhaust ability only
> once.)*

The engine had a shape for the ability and none for the "only once".
Two things already on `Game` look as though they should answer it and
neither does:

- `ActivatedAbilityShape.Condition` (the #743 addendum above) is the
  right GATE and the wrong question. A condition is a predicate over
  the board; "have I already done this" is a fact about the past, and
  nothing recorded it.
- `TurnTally` (#586, `game/turn_tally.go`) counts what a source's
  abilities **resolved** or **triggered** this turn. Both halves are
  wrong for exhaust. An exhaust ability countered on the stack is
  still spent, so the count has to be of ANNOUNCEMENTS; and exhaust
  never refreshes, while `TurnTally` is emptied on every turn advance
  by construction.

The seam doc's [Per-source activations-this-turn
count](../engine-seams.md) row (Quirion Ranger, Wirewood Symbiote,
boast) wants the same missing number in a different scope. That is why
this is one record and not two.

### Decision 1: one record, `Game.Activations`, with two scopes

`game/activation_tally.go`:

```go
type ActivationTally struct {
    Ever map[string]int `json:"ever,omitempty"` // whole game, never reset
    Turn map[string]int `json:"turn,omitempty"` // emptied on the turn advance
}
```

Both maps are keyed by `ObjectTallyKey(source, Card.ObjectEpoch,
label)` — the key `ResolvedThisTurn` and `TriggeredThisTurn` already
use. `Ever` is what exhaust reads (`ActivatedThisGame`); `Turn` is
what "Activate only once each turn" and boast will read
(`ActivatedThisTurn`) when their cards are written, and it is here now
because the two are one write at one call site.

Written in ONE place: `ActivateCatalogAbility`, beside
`notePlayerActivationLocked`, at the announce. Read in three, all
through one function — `Game.AbilityExhausted(source, shape)`.

**Mana abilities are deliberately not counted.** They take the other
entry point (`ActivateManaAbility`, CR 605.3b — no stack, no
priority), so `effects.ManaAbility` carries no `Exhaust` field and the
combination is unspellable rather than silently ignored. One printed
card wants it — **Loot, the Pathfinder**'s "Exhaust — {G}, {T}: Add
three mana of any one color" — and is not in the catalog for that
reason.

### Decision 2: the key is the object and the ability's LABEL

Per ABILITY, because a card may print three exhaust abilities (Loot,
the Pathfinder) and each is activatable once; per OBJECT, because
CR 400.7 says a permanent that changed zones is a new object with no
memory of its previous existence.

The label rather than the ability's index: the index is a position in
`ActivatedAbilitiesForCard`'s FILTERED list, and an
[ADR 0071](0071-designations-that-switch-abilities-on.md) designation
switching an ability on renumbers everything behind it. A label is
what the card printed. `effects.Register` refuses an exhaust ability
with a blank label, two exhaust abilities on one card sharing a label,
and a label that prints "Exhaust" without the bit (or the bit without
the word) — all at boot.

Three printed consequences fall out of the key rather than being
coded:

| board | answer | why |
| --- | --- | --- |
| flicker the permanent | its exhausts are available again | exile and return is two epoch bumps |
| phase it out | they are not | phasing is not a zone change (CR 702.26d) and does not bump the epoch — built in #1199, [ADR 0084](0084-phasing.md) |
| copy it | the copy has its own | a new instance is a new key (CR 707.2: what a permanent has done is not copiable) |

Phasing is not modelled in this engine. The rule the day it is: **a
phase-out does not bump `Card.ObjectEpoch`.**

Nothing is deleted at the battlefield exit, for the reason
`battlefield_exit.go` already gives about `TurnTally`'s per-ability
counts: the epoch IS the forgetting, so the old object's entries are
unreachable rather than absent.

### Decision 3: the card side is one bit

`ActivatedAbilityShape.Exhaust bool` / `effects.ActivatedAbility.Exhaust`,
carried through `activatedShapes`. No per-card logic, no per-card
condition closure, exactly as `Cycling` is one bit.

It is **not** `Condition` and **not** `ActiveWhen`:

- a `Condition` is CR 602.1b and may be true again tomorrow; the view
  says `condition_unmet` and the client says "activation condition not
  met";
- an `ActiveWhen` designation means the ability is not on the
  permanent at all, so it is absent from `ActivatedAbilitiesForCard`;
- an exhausted ability is still printed and still shown, greyed, with
  a different reason — it is never available again for this object.

A card that prints both sets both. **Bitter Work** ("Exhaust — {4}:
Earthbend 4. Activate only during your turn.") is the card, and the
order in `ActivateCatalogAbility` is timing → exhaust → condition, so
a second activation on your own turn is refused as exhausted rather
than as badly timed.

### Decision 4: one reader, three refusals

`Game.AbilityExhausted` is read by:

1. `ActivateCatalogAbility` — refuses with `ErrAbilityExhausted`,
   after the timing check and before X, targets and every cost, so
   nothing is paid;
2. `legal.activatedMoves` — does not enumerate the move;
3. `protocol.viewOfActivatedAbilities` — stamps `exhausted` on
   `ActivatedAbilityView`, and the client greys the row with
   "already activated (exhaust)".

That is #544's rule expressed as a property of there being one reader
rather than three copies of a rule that agree today.

`ErrAbilityExhausted` is its own error and `exhausted` its own wire
flag, both because the recovery differs: a condition can hold again on
the next turn, an exhaust only if the permanent becomes a new object.

### Consequences

- `Game.Activations` is classified `carried` in the snapshot plan
  (#1020's `snapshot_drift_test.go`), so the round-trip property test
  enforces it. It has to be: "have I used this yet" is game state a
  player can lose a game over, and a restore that dropped it would
  hand every exhaust ability on the board back.
- It rewinds with `Clone` / `RestoreFrom` for the mirror reason — an
  undo that kept the activation would take an ability away for the
  rest of the game on the strength of something that no longer
  happened.
- `Ever` is never flushed, so it grows by one entry per ability ever
  activated. That is the cost of "for the whole game" and it is
  bounded by the length of the game.

### Cards

**Prowcatcher Specialist** (the keyword and nothing else),
**Greenbelt Guardian** (an exhaust ability beside a repeatable one —
the per-ability proof on a printed card), **Bitter Work** (exhaust and
a printed condition, over earthbend) and **Ba Sing Se** (an earthbend
activation that is deliberately NOT exhaust: it prints "Activate only
as a sorcery" and repeats every turn). All four `full`.

### Still out of scope

- **The mana-ability half.** ~~([#1183](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1183))~~ **Closed** — see the note of 2026-09-22 below.
- **Cards that read the record from outside** ([#1184](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1184)). Rangers' Refueler and
  Afterburner Expert ("Whenever you activate an exhaust ability, …")
  want an event or a watch, not this map; Elvish Refueler ("you may
  activate exhaust abilities as though they haven't been activated")
  wants a permission that overrides the gate; Boom Scholar ("Exhaust
  abilities of other permanents you control cost {2} less") wants a
  `CostModifier` that can see the bit. None is built.
- **The per-turn row itself.** `ActivatedThisTurn` exists and has no
  reader: Quirion Ranger, Wirewood Symbiote, Varragoth, Broadside
  Bombardiers and boast are one `Condition` each away and are not in
  this PR.
- **Avatar Kuruk**'s "Exhaust — Waterbend {20}: Take an extra turn
  after this one" still waits on extra turns (#753), which is not this
  seam. (The waterbend cost it also waited on landed in #1310 — see the
  2026-09-23 waterbend amendment at the foot of this ADR.)

## Note (2026-09-22, #1183): the mana half, and the two write sites

**Status:** Accepted · 2026-09-22 · tracked on
[#1183](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1183). This
note closes the first bullet of "Still out of scope" above; every
decision in the addendum stays accepted and unchanged.

### Context

Decision 1 above says mana abilities are deliberately not counted:
they take the other entry point (`ActivateManaAbility`, CR 605.3b — no
stack, no priority, no announcement to hang a record on), so
`effects.ManaAbility` carried no `Exhaust` field and the combination
was **unspellable** rather than silently ignored. One printed card
wants it, and it is a Commander card people play:

> **Loot, the Pathfinder** — `{2}{G}{U}{R}`, Legendary Creature —
> Beast Noble, 2/4
> Double strike, vigilance, haste
> **Exhaust — {G}, {T}: Add three mana of any one color.**
> Exhaust — {U}, {T}: Draw three cards.
> Exhaust — {R}, {T}: Loot deals 3 damage to any target.

It is also the printed example Decision 2 is shaped for — three
exhaust abilities on one card, each activatable once — so it is the
card most worth reaching.

### Decision 1: the card side is the same bit, twice

`ManaAbilityShape.Exhaust` / `effects.ManaAbility.Exhaust`, carried
through `buildDef`'s mana projection. No new record, no new key, no
per-card logic — the twin of `ActivatedAbilityShape.Exhaust`.

The PREDICATE is one function and the two public readers are thin:

```go
func (g *Game) AbilityExhausted(source uuid.UUID, ab ActivatedAbilityShape) bool
func (g *Game) ManaAbilityExhausted(source uuid.UUID, ab ManaAbilityShape) bool
// both -> g.exhaustedLocked(source, ab.Exhaust, ab.Label)
```

Two entry points rather than one generic one because the two ability
kinds are two structs everywhere else in the engine; what must not
drift is the rule, and the rule is written once.

`effects.Register`'s boot checks now run over **both** ability lists
with **one** `seen` set. That shared set is the point: a mana ability
and an activated ability on the same card write to the same key space
on the same object, so two exhaust abilities that shared a label
across the kinds would share one use, and two per-list sets would not
have caught it.

### Decision 2: TWO write sites, because the auto-tapper spends abilities

The CR 602 path has one write site (`ActivateCatalogAbility`). The
mana path has two, and this is the whole reason #1183 is its own issue
rather than a line in #1181:

1. **`ActivateManaAbility`** — the hand click. The key is taken before
   anything is validated or paid (a Lotus Petal-shaped sacrifice cost
   ends the object and carries `Card.ObjectEpoch` with it), the gate
   is read from it immediately, and the record is written at the point
   every gate has passed and the first payment is about to be made.
   CR 605.3b makes the activation one indivisible step with no
   priority window inside it, so there is no later "announcement
   finished" to hang the write on — and an activation that begins
   paying has happened. That is #1181's "an exhaust ability countered
   on the stack is still spent", spelled for a path with no stack.
2. **`materializePlanLocked`** — the AUTO-TAPPER's executor, which
   taps a permanent and mints its mana **directly** rather than
   routing through `ActivateManaAbility`. A plan that spent an exhaust
   ability without recording it would hand the player the ability
   straight back.

Both writes are **unconditional**, exactly as the CR 602 one is:
`Ever` is what exhaust reads and `Turn` is the per-turn count the
"Activate only once each turn" cards will read, and both are one write
at one call site.

### Decision 3: five readers, and the planner is one of them

`Game.ManaAbilityExhausted` is read by:

1. `ActivateManaAbility` — refuses with `ErrAbilityExhausted` before
   any cost is validated, so a second click taps nothing;
2. `legal.manaMoves` — does not enumerate the move;
3. `protocol`'s `ManaAbilityView` — stamps `exhausted`, under the SAME
   wire name the activated view uses, so the client's row predicate is
   structural and `ABILITY_EXHAUSTED` needed no sibling string;
4. the **auto-tapper**, both halves, through the one picker the
   planner (`gatherTapSources`) and the executor
   (`materializePlanLocked`) share. `autoTapAbilityFor` became a
   method for this: one of its exclusions is now a fact about the game
   rather than about the ability shape. Putting it inside the picker
   rather than beside the sickness and gate checks at the two call
   sites is deliberate — a card whose FIRST mana ability is a spent
   exhaust still auto-taps the second, which a per-source check
   outside the picker would have got wrong;
5. `ProducibleManaLocked` — CR 106.7's "could produce".

### Decision 4: CR 106.7 answers no, and that is a declared narrowing

`producible_mana.go`'s own docblock says costs and timing are not
asked about: a tapped Island still offers `{U}`, a Temple of the False
God its controller cannot activate still offers `{C}`, a false
`Condition` is irrelevant. Read strictly, "Activate each exhaust
ability only once" is an activation restriction of that same family,
so CR 106.7 would still count a spent exhaust ability.

**It answers no anyway**, and the reason is the direction of the
error. The readers of CR 106.7 are Exotic Orchard, Reflecting Pool and
Fellwar Stone, and their answers price casts: a Pool deriving a colour
from a Loot whose exhaust is already gone is a colour the auto-tapper
cannot actually produce, and the executor would tap the Pool for
nothing on the way to a cast it cannot pay. Answering no is one colour
short — the WEAKER-than-printed direction, which is the same direction
the recursion guard in that file is already short in — and it keeps
CR 106.7 and the auto-tapper saying the same thing about the same
permanent.

It is the only place in that file where a permanent can be "could
produce nothing" for a reason that is not about its output, and it is
written down there as well as here.

### Consequences

- The activation record now covers **every** activation the engine
  performs. `ActivatedThisTurn` consequently has a mana-side number
  too, which the "Activate only once each turn" seam row can read when
  its cards are written.
- Nothing about the snapshot changes: `Game.Activations` was already
  `carried` (#1020) and already rewound with `Clone` / `RestoreFrom`.
  The mana path writes to the same maps, which the tests re-assert on
  this path because it writes its own record and could have got the
  key wrong on its own.
- Nothing on the wire moves in a breaking direction: `exhausted` is
  one more `omitempty` flag on `ManaAbilityView`, absent for every
  mana ability but a spent exhaust one.

### Cards

**Loot, the Pathfinder**, `full`. Its second and third abilities are
ordinary activated abilities on existing primitives (draw three; three
damage to any target), and "Add three mana of any one color" is
`OneColorOfAmount(3)` — ONE colour pick that adds three tokens (#742),
not three independent picks.

The auto-tapper never plans Loot's mana ability, and that is **not** a
simplification of exhaust: a mana ability with a MANA component in its
cost (`{G}` here) is excluded from planning outright, because the
planner would have to solve a second cost to fund the first
(`autoTapAbilityFor`, unchanged since S32). The player floats the `{G}`
and clicks, which is how the card is played on paper. The exhaust
refusal sits in that same picker, so the day a planner learns to fund
a mana cost, a spent Loot is already refused.

### Still out of scope

Unchanged from the addendum above: the cards that read the record from
OUTSIDE (#1184) and Avatar Kuruk's extra turn (#753).

## Note (2026-09-22, #1184): the three seams that read the record from outside

The addendum above built the record and one reader, and listed the
cards that read it from OUTSIDE the ability that owns it as still out
of scope. They are in scope now, and the point of writing them down
together is that they were never one gap: **three different
mechanisms wear one keyword.**

### 1. The activation event (Rangers' Refueler, Afterburner Expert)

*"Whenever you activate an exhaust ability, …"* is a trigger over an
ANNOUNCEMENT, and before this there was no announcement to watch.
`ActivateCatalogAbility` emitted `EventTrigger` — the "an item reached
`PendingTriggers`" breadcrumb, shared with triggered abilities — and
`triggerHarvester.OnEvent` returns immediately on that kind, by
design: a trigger that fires further triggers does so at resolution,
so re-entering the harvest at announce would only spam. Even if it had
not, the event carried no ability identity at all.

`EventActivateAbility` is that announcement said in a kind anything
may watch. It carries:

- `Label` — the ability's printed label, which is the same string the
  activation record is keyed by, so an event and a record entry name
  the same thing;
- `Exhaust` — the keyword bit, read off the shape at the announce.

The bit is on the EVENT rather than looked up by each watcher, and
that is not convenience. By the time a watcher runs, a `SacrificeSelf`
or `DiscardSelf` cost may have ended the object, and an ADR 0071
designation gate may have renumbered or removed the ability; the
announcement is the only moment the fact is reliably knowable.

`EventManaAbilityActivated` gained the same two stamps, at both of its
write sites (the click and the auto-tapper's executor), because
CR 605.1a makes a mana ability an activated ability and Loot, the
Pathfinder prints an exhaust one. Two kinds and not one, because the
two paths differ in what a watcher may assume: a mana ability used no
stack and granted nobody priority.

**Deliberately wider than the two cards.** The open *"Whenever an
opponent activates an ability"* row on
[docs/engine-seams.md](../engine-seams.md) (Harsh Mentor, Runic
Armasaur) is the same event with `ByAnOpponent` in place of `ByYou`
and no exhaust test. That row closes on this shape rather than on a
second one, and the seam doc now says so.

### 2. The permission (Elvish Refueler)

*"During your turn, as long as you haven't activated an exhaust
ability this turn, you may activate exhaust abilities as though they
haven't been activated."*

This is why `Game.AbilityExhausted` and `Game.ManaAbilityExhausted`
now take the **asking player**. A permission is not a fact about the
object: the record still says the ability was activated, and every
opponent still reads it that way. So the question stopped being "is
this spent" and became "is this spent FOR YOU", and every reader had
to start naming the asker — the activation path the activator,
`internal/legal` the seat it is enumerating for, the view the
controller whose menu it is stamping, the auto-tapper the tapping
player, `ProducibleManaLocked` the permanent's controller. That is the
same set the addendum above pointed at one reader so they could not
disagree; they still read one reader, it takes one more argument.

**Not an entry point that clears the record**, which was the obvious
alternative and is wrong twice over. The permission is continuous
while its conditions hold, so there is no moment to run a clear AT;
and a clear would be visible to every player and would survive the
Refueler dying, which "as though" never does (CR 609.4 — an effect
that lets you do something as though a rule were different changes
nothing else).

Keeping the record honest is also what makes the card self-limiting
with no code: activating under the permission WRITES the record a
second time, and the second activation is itself an exhaust ability
activated this turn, so the printed condition goes false on its own.
One extra activation per turn, on your turn, is the whole card.

`Game.ExhaustAbilitiesActivatedThisTurn(player)` is the counter that
condition reads, and it is an `EventsThisTurn` scan rather than a
`PlayerTurnTally` field: this is a FILTERED question (whose
activation, and was it an exhaust one) that no counter carries, and
`Game.Activations` is keyed by object rather than by player so it
cannot answer "you". It runs only when a permission is already on the
battlefield, because the gate consults the record first and the
permission only if the record said "spent".

The card side is `Spec.ExhaustPermissions` + `game.ExhaustPermission`,
a battlefield static with the ADR 0071 designation gate and the
CR 613.1f ability-removal key, read through one accessor
(`ExhaustPermissionsForCard`). `effects.Register` panics at boot on a
nil `Applies` — it would grant the permission to every player at every
moment, which no card prints — and on a blank `Label`.

### 3. The priced activation (Boom Scholar)

*"Exhaust abilities of other permanents you control cost {2} less to
activate."* The CR 601.2f pass already existed with its ordering, its
generic floor and its negative-amount refusal; what it could not do
was look at the ABILITY. `CostQuery` already carried the SOURCE
permanent, so "of other permanents you control" was expressible.

Two fields close it:

- `CostQuery.Ability` (`AbilityCostSubject`: the label, the exhaust
  bit, and a `Mana` flag that is always false today so a predicate
  written now says which kind it means);
- `CostModifier.Activations`, which **partitions** the board's
  modifiers into the ones that price casts and the ones that price
  activations.

The partition is not bookkeeping. Sphere of Resistance's `AppliesTo`
is nil, meaning "every spell"; without the partition every `{T}`
ability in the game would have started costing `{1}` more the day
`CostQuery.Ability` appeared. A modifier prices casts or activations
and never both, because every printed clause in either family says
which it means. The self-modifier slot is skipped entirely for an
activation query: "this SPELL costs {1} less to cast" (CR 113.6d) is
about the card as a spell on the stack, not about a permanent's
ability.

`Game.AbilityManaCostForEffect` is the one function three readers
share: the payment path pays it, `internal/legal` checks affordability
against it, and a test reads it. That is #544's rule with the sign
reversed — an enumerator pricing at the printed cost would silently
HIDE legal moves rather than offer illegal ones.
`payAbilityManaCostLocked` therefore takes a `ParsedCost` now; the
attack tax (CR 508.1h is a cost to attack) still parses its own string
and stays unpriced. **The special-action path is priced too, since
#1319** — CR 116.2 is not an activation, so it does not share
`CostQuery.Ability`'s door, but it wanted the identical third one; see
[ADR 0062](0062-abilities-and-special-actions-from-the-hand.md)'s
2026-09-23 note.

### Cards

**Rangers' Refueler**, **Afterburner Expert** and **Elvish Refueler**
ship `full`. Rangers' Refueler's animation prints no duration
(CR 611.2a), so it is `BecomeArtifactCreature` —
`BecomeCreatureUntilEOT`'s body with `IndefiniteDuration`, factored
out rather than flagged — and it is not the crew ability beside it.
Afterburner Expert's trigger is `InGraveyard`, which REPLACES the zone
list (#925): a battlefield copy of "return this card from your
graveyard" would have nothing to return, and "you" there is the OWNER
(CR 108.4).

**Boom Scholar** ships `caveats`, two of them: the ability's row in
the menu still lists the printed cost (the engine charges the
discounted one — the wire's `ActivatedAbilityView.mana_cost` is the
printed string and nothing renders a `ParsedCost` back), and mana
abilities are not priced through the activation pass.

### Still out of scope

Avatar Kuruk's extra turn (#753), unchanged. Two new, both narrow:
the ability view's printed-cost display, and running the CR 601.2f
pass over a MANA ability's cost.

---

## Addendum (2026-09-22): abilities that function from the graveyard and exile (#1221)

**Status:** Accepted · 2026-09-22 · tracked on
[#1221](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1221). This
status covers this section only; every decision above stays accepted
and unchanged.

### Context

CR 113.6 is one rule and the engine had answered a quarter of it.
[ADR 0062](0062-abilities-and-special-actions-from-the-hand.md)
Decision 1 gave `ActivatedAbilityShape.Zones []ZoneKind` to the ONE
activation path — nil means the battlefield, `{ZoneHand}` is cycling —
and #922 gave `TriggeredAbility` the same field. What was missing was
not a shape. It was **every consumer past the activation path**:

- `internal/legal`'s enumerator walked the battlefield and the seat's
  own HAND and stopped there, so a bot could never unearth.
- `protocol/view.go` stamped `hand_abilities` on a hand card and
  nothing anywhere else, so a human could never see the row.
- `AbilityCost` had no component for "Exile this card from your
  graveyard", which is the cost three of the four graveyard keywords
  print.

The seam doc's ["Ability activatable from a non-battlefield
zone"](../engine-seams.md) row says the same thing from the other
side: four cards were "one `Spec` edit away", and had been since #660,
because nothing would have offered the edit to anybody.

The keyword family behind the row is what settles the design, because
it is four keywords' worth of variation over one dimension:

| keyword | CR | zone | cost | effect |
|---|---|---|---|---|
| cycling | 702.29a | hand | discard this | draw |
| unearth | 702.84a | graveyard | mana only | return it, haste, exile it later |
| scavenge | 702.97a | graveyard | **exile this** | counters equal to its power |
| embalm / eternalize | 702.128a / 702.129a | graveyard | **exile this** | a token copy with changes |

Four keywords, one activation path, one zone field. Nothing here is a
new KIND of thing; all of it is the existing kind, one zone further
out.

### Decision 24: the consumers get a zone walk, not a second entry point

`ActivatedAbilitiesForCard` is unchanged and `AbilityFunctionsFromZone`
stays the one predicate. What changes is who asks it, and about how
many piles:

```go
// internal/legal/abilities.go
func (e *enumerator) abilityZones() []abilityZone   // hand, graveyard, command, exile

// internal/protocol/view.go
func stampZoneAbilities(g, seats, exile)            // the same four
```

The enumerator's walk is deliberately shaped like `castZones`
(#1014's five-zone cast walk) and deliberately one pile shorter. The
**library is not walked**, and that is a rule rather than an omission:
CR 401.2 makes a library hidden, no printed ability functions from
one, and an enumerator that read it would be touching cards the seat
is not entitled to see to answer a question whose answer is always
"nothing". The one line it would take is named in the comment, so the
day a card prints such an ability the change is a line and not a
rediscovery.

Exile is the shared pile and gets the CR 108.4 treatment in both
walks: the "you" is read off `Card.Owner` rather than off the loop,
because `g.Exile` holds every seat's cards and the per-seat piles hold
only their own. That is the same rule `ActivateCatalogAbility` has
enforced since #660 (`source.Owner != playerID`), asked by the two
consumers that have to agree with it or fall foul of #544 in one
direction or the other.

### Decision 25: `AbilityCost.ExileSelf`, and why it is not `DiscardSelf` with a zone

Scavenge, embalm and eternalize all print the same cost clause:
"Exile this card from your graveyard". It is `DiscardSelf`'s sibling
and it is a **second bool**, not a zone parameter on one "the source
pays itself" component, because the two are different rules:

- discarding is a CR 701.8 keyword action with its own event
  (`EventDiscardCard`), its own cause (`DiscardCauseCost`) and, for
  cycling, `EventCycle` on top;
- exiling as a cost is a plain CR 406 zone change with none of that.

A card file that wanted "discard this from your graveyard" would be
writing a card that does not exist. The part they genuinely share —
"the payment IS the source, so nothing is announced, nothing is
picked and nothing goes on the wire" — they get for free by both
being a bool.

Everything else is the discard component's shape, one zone over
(`game/exile_cost.go`):

- **Validated** with the rest of the cost, before anything is paid:
  the source has to be in a GRAVEYARD, or `ErrActivationZoneNotAllowed`
  with nothing spent. "Your" needs no second check — the activation
  path has already refused a non-owner off the battlefield.
- **Paid last**, beside the discards, because it moves the source and
  invalidates every pointer the payment block held.
- **Through `routeCardToZoneLocked`** like every other exit, with
  `MustSettleNow` set for the reason `DiscardCauseCost` sets it:
  CR 601.2h / 602.2b make activating an ability one indivisible step,
  so the CR 614 window runs over the move and never stops to ask.
- **Refused at BOOT** on an ability that does not declare the
  graveyard (`effects.Register`), exactly as `DiscardSelf` is refused
  off the hand. A component that could never be paid is a card-file
  mistake, and the treatment it gets is the one `MinX`-without-`{X}`
  already gets.

### Decision 26: the effect reads its source back out of exile; no snapshot on the stack item

Scavenge needs "this card's power" and embalm needs the whole card to
copy — and by the time either effect runs, its own COST has moved the
card to exile. `StackItem` carries no last-known-information snapshot
of its source (`SourceCardID` and `SourceEpoch`, and that is all), and
this addendum deliberately does not add one.

It does not need to. `LookupCardForEffect` finds a card in whatever
zone holds it, and a card outside the battlefield has no layers
applied to it (CR 613 runs on permanents), so the printed power read
out of exile at resolution is the same number the graveyard held. A
snapshot field would be a second LKI store beside the damage event's,
for a question that already has a right answer — the same call
`targets.go` declines to make for the same reason.

The cost of that choice is stated rather than hidden: a card somehow
moved OUT of exile between the announce and the resolution (a shuffle
of exile into a library) answers `ok == false` and the ability does
nothing, which is CR 608.2a's "as much as it can" and is the weaker
direction (#259).

### Decision 27: the wire renames `hand_abilities` to `zone_abilities`, and it is scoped rather than merely hidden

Two changes to `CardView`, and the second is the one that matters.

**The rename.** `hand_abilities` was named for the only zone it had.
Now that a graveyard card carries the same rows it is `zone_abilities`
— one field, because the engine has one activation path with a zone
dimension, so the wire has one row list and the client has one reader.
A second `graveyard_abilities` beside it would have been two fields
that can disagree about a card in neither zone.

**The scoping.** Through #660 the field was written to the exported
`CardView` field and got its privacy from the HAND: `FilterViewFor`
blanks another seat's hand wholesale. A graveyard is public, so the
same code would have shipped one seat's answer to the whole table —
which is exactly the surface #1055 and #1167 took off the cast
stamps, arriving again one field over. An ability row carries
`legal_targets` and `clauses`, and hexproof, shroud and "target
opponent" all narrow a target set **by who is asking**.

So the rows ride `castOffers`, the per-seat carrier that already
exists for that question, and `publicIn` drops them: the seat whose
card it is gets the list, every other seat gets the card and no list,
a spectator gets no list. The hand's rows moved there with the
graveyard's rather than leaving two lifecycles for one field.

One wrinkle worth naming, because it is the kind of thing that breaks
silently: `stampLegalTargets` and `stampGrantedPermissions` file a
seat's entry with `stampsFor`, which REPLACES. The ability stamp
therefore merges (`stampZoneAbilitiesFor`) and runs after both — the
two passes answer different questions about the same card, and a
plain `stampsFor` here would have blanked a flashback card's announce
surface the moment the card also printed a graveyard ability.

`ActivatedAbilityView.exile_self` joins `discard_self` as the
advisory bit for the new cost component. Neither has a renderer: the
keyword's own label spells the clause out, and the field is there so
a client that wants to mark the row need not parse the label.

### Decision 28: the client offers the row where a player actually looks at a graveyard

`ZoneBrowserModal` is the only place anyone inspects a graveyard or
exile, and it rendered `<Card>` with no `onActivateAbility` — so the
pop-over every battlefield permanent and every hand card already has
was suppressed for every browsed card. It now wires the same callback
`Hand.svelte` wires, gated on the card carrying rows at all, which
for a bystander is never (the server stamped none).

Like the impulse-cast button (#874) it closes the browser and hands
the choice up to `Board`: an activation can open a target picker, an
X prompt or a mode picker, and those are Board's chain, not the
modal's. The viewer's CR 307.1 window is passed down so a
sorcery-speed row greys with a reason instead of being clickable and
refused — every keyword on this surface prints "only as a sorcery",
so without it the row would be wrong more often than right.

### Cards

**Dregscape Zombie** (unearth), **Deadbridge Goliath** (scavenge) and
**Sacred Cat** (embalm) are each the keyword and almost nothing else,
which is the point: a test that sees five counters or a Zombie Cat
token is seeing the keyword's own arithmetic rather than a card's.
Dregscape Zombie ships `caveats` for the bounce hole below; the other
two ship `full`.

`ExileInsteadOfLeavingBattlefield` is factored out of Whip of Erebos
(#296) and shared with unearth, because the clause is identical, its
failure modes are silent (a missing `NewZone != ZoneExile` guard is
an infinite loop; a missed event kind is a creature that can be
reanimated twice), and two inline copies would have drifted. Its two
declared limitations are inherited whole: the redirect is turn-scoped,
and a BOUNCE bypasses it because `BounceToHandForEffect` moves a card
without running the CR 614 pipeline.

### Still out of scope

- **Ninjutsu** (CR 702.49). It is a HAND activation, so the zone
  dimension already reaches it, but its two other halves do not
  exist: a cost component that returns an unblocked attacker you
  control, and an entry that puts a card onto the battlefield
  **attacking** (`ZoneEntryOptions` has `Tapped` and no `Attacking`;
  only the token path can do it, `entry_choice.go`'s minted-token
  branch). Filed separately. *(Delivered by the 2026-09-23 amendment
  below, #1227.)*
- **Statics that function from a graveyard** — `StaticAbility.Zones`,
  the layer pass's own half of CR 113.6c (Anger, Wonder, Brawn). The
  other row of the same seam issue, and the next PR.
- **A per-instance grant of an exile ability** (Greater Gargadon while
  suspended). ADR 0062 open question 2, unchanged: the shape is
  per-DECLARATION, and a grant over one suspended card is a different
  object.
- **Cost modification for activated abilities**, unchanged from the
  #1181 addendum.

---

## Amendment (2026-09-23, [#1227](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1227)): ninjutsu, a hand activation whose cost reads combat

The #1221 addendum above listed **Ninjutsu** under "Still out of scope" with
its two missing halves named. Both exist now —
[ADR 0045](0045-combat-restrictions.md)'s 2026-09-23 amendment has the combat
half (the attacking entry, and an exported "unblocked attacker") and
[ADR 0073](0073-optional-additional-costs-and-the-cast-gate.md)'s has the
paid-cost half — and what is left for this ADR is the part that turned out to
be nothing at all.

### Decision 29: the keyword is a constructor, and the activation path is untouched

`effects.Ninjutsu(cost)` is `effects.Cycling(cost)`'s shape with a different
cost component and a different verb:

```go
Label:  "Ninjutsu {1}{U} (…)",
Cost:   Plus(ManaCost("{1}{U}"), ReturnAnUnblockedAttacker()),
Zones:  []game.ZoneKind{game.ZoneHand},
Effect: ninjutsuEnter,
```

Not one line of `ActivateCatalogAbility` changed. The zone dimension reached
the hand in #660 (Decision 1 of [ADR 0062](0062-abilities-and-special-actions-from-the-hand.md)),
the return component landed in #1213, and the boot-time guard that refuses a
cost naming the source as a permanent on a non-battlefield ability
(`AbilityNeedsPermanentSource`) already admits `ReturnToHand`, because the
permanent it returns is not the source. That is the zone dimension paying off:
the keyword that most obviously wanted a fork needed none.

### Decision 30: the timing restriction is the COST, not a `Condition`

Ninjutsu is activatable only from the declare-blockers step onward, while an
unblocked attacker you control exists. That is a real restriction and it is
deliberately NOT expressed as `ActivatedAbilityShape.Condition`.

CR 118.3 already says a player can't begin to activate an ability whose cost
they can't pay, and outside that window no creature is an unblocked attacker —
so the cost IS the restriction, and a `Condition` would be the same sentence
said twice in two places that could drift. The three consumers all get the
right answer from the one clause: the validator refuses the activation
(`ErrIllegalTarget`), `returnCostOptions` ships an empty picker, and the
legal-move enumerator offers no move at all, because `returnPayments` returns
nil when the pool cannot reach the clause's count (#544).

The one thing that gets worse is the greyed ROW, and that is fixed on the
client rather than by bending the ability's shape — see Decision 31.

### Decision 31: one shortfall predicate, both menus

`returnShortfall(options, label)` is factored out of `contextMenu.logic.ts`'s
`abilityBlocked` and is now asked by `ManaAbilityMenu.svelte` too — the
pop-over a HAND card and the zone browser open, which had no return arm at all.

It matters more for ninjutsu than for any earlier card with the component.
Quirion Ranger's row is unpayable when you control no Forest, which is rare;
a ninjutsu row is unpayable for nearly the whole game and payable only inside
one step with an unblocked attacker on the board. A row that never greyed
would have been clickable and refused far more often than it worked.

No other client change, and none was needed: `return_options` / `return_label`
have been on `ActivatedAbilityView` since #1213 and `return_ids` on the
`activate_ability` payload since the same PR, and Board's announce chain
(`afterAbilityDiscardCost` → the return picker → `continueActivation`) never
inspects the card's zone. Zone-ness is decided once, in `abilitiesOf`.

### Cards

**Ninja of the Deep Hours** (the canonical proof — draw a card on connect),
**Ingenious Infiltrator** ("whenever a Ninja you control deals combat damage to
a player", which fires off the keyword's own arrival because the Infiltrator is
a Ninja), **Moonblade Shinobi** (an Illusion token) and **Prosperous Thief**
(the batch form — "one or more Ninja or Rogue creatures you control deal combat
damage", one Treasure per player connected with). All four `full`; all four are
one `Ninjutsu(cost)` entry plus an ordinary combat-damage trigger.

### Still out of scope

- **Commander ninjutsu** (CR 702.49c) — Yuriko, the Tiger's Shadow. The entry
  would come from the COMMAND ZONE as well as the hand, and
  `putOntoBattlefieldFromZoneLocked` is already generic in its source zone, so
  the ENTRY is free. What is not free is the commander bookkeeping around a
  command-zone exit that is not a cast, which nothing in the engine does today;
  it did not fall out, so it is not here. *Shipped by #1278 — see the
  2026-09-24 amendment below.*
- **Ninjutsu on a card whose other half needs machinery.** Fallen Shinobi
  ("you may play those cards without paying their mana costs" over another
  player's exiled cards) and Silent-Blade Oni (cast a spell from an opponent's
  hand) are ordinary catalog work behind other seams, not ninjutsu work.

---

## Addendum (2026-09-23): a MANA ability that functions from the hand (#1228)

The 2026-09-22 addendum above closed the CR 602 half of CR 113.6 and named
what was left: "`ManaAbilityShape` has no zone dimension, so the Spirit Guides
stay blocked." This closes that.

```
Simian Spirit Guide   Exile this card from your hand: Add {R}.
Elvish Spirit Guide   Exile this card from your hand: Add {G}.
```

CR 605.1a makes both of those mana abilities — they could add mana, they are
not loyalty abilities, they target nothing — so they take the OTHER entry
point. `ActivateManaAbility` found its source on the battlefield and nowhere
else, `ManaAbilityShape` had neither the zone field nor an exile-this cost, and
[ADR 0071](0071-designations-that-switch-abilities-on.md) Decision 1 note 3 had
already written the sentence this issue is the answer to: mana abilities do not
get the field, "not a principle — the field plus its accessor is the same two
lines on the day one does".

Six decisions. The auto-tapper is the seventh reader and has an amendment of
its own on [ADR 0011](0011-mana-pool-and-auto-tapper.md), because it is the
consumer with no CR 602 counterpart: nothing plans a cycling activation on the
player's behalf, and a mana source is exactly the thing the planner exists to
find.

### 1. `ManaAbilityShape.Zones`, with the same nil default and the same posture

`ActivatedAbilityShape.Zones`' sibling (#660), `TriggeredAbility.Zones`' (#922)
and `StaticAbility.Zones`' (#1221). Nil means the battlefield and nowhere else,
which is every mana ability the catalog held before this, the synthetic
basic-land ability included.

The posture is the one `AbilityFunctionsFromZone` takes and is worth restating
because it is the half that surprises: **a declared zone is not an ADDITION to
the battlefield.** A Simian Spirit Guide that got cast is a 2/2 Ape with no
abilities, which is the paper card — "from your hand" is the ability, not a
permission bolted onto one. The predicate is
`game.ManaAbilityFunctionsFromZone`, a separate function from the CR 602 one
rather than a generic over both, because the two ability kinds carry their cost
components in different shapes (`ManaAbilityShape` holds them directly,
`ActivatedAbilityShape` holds an `AbilityCost`) and a shared signature would
have to take an interface to hide a four-line loop.

What IS shared is the rule underneath: `ManaAbilityNeedsPermanentSource` is
`AbilityNeedsPermanentSource` with the mana shape's field names mapped onto the
CR 602 cost's, so "a tap cost needs a permanent" is written once and a
component that becomes unpayable off the battlefield becomes unpayable for both
kinds at once.

### 2. Only the HAND is supported, and `effects.Register` refuses the rest at boot

`game.supportedManaAbilityZones` is `{ZoneHand}`, the exact shape
`supportedStaticZones` took for the graveyard in #1221 and for the same reason:
a zone the planner's gather, the enumerator's walk and the view's stamp do not
visit would be a declaration the engine silently ignores. The card would
register, look complete on the catalog page, and never make a mana.

*Amendment (#5896, 2026-11-18):* the GRAVEYARD joined the set for
Jack-o'-Lantern's "{1}, Exile this card from your graveyard: Add one mana of
any color." The walk, the enumerator and the view already visited the
graveyard for CR 602 abilities. Its cost owes mana besides the exile, so the
auto-tapper's costed pass (#2455) gathers off-battlefield sources too
(`autoManaExileCostedFor`), and the executor pays the planned {1} before the
exile.

The graveyard, exile and the command zone are each one line in that list plus
one pile in `gatherManaZoneSources` on the day a printed card asks. Nothing
does: a scan of the Scryfall dump finds exactly two cards with a mana ability
that functions off the battlefield, and they are the two above.

### 3. `ManaAbilityCost.ExileSelf` is #1221's clause with a second owner

`AbilityCost.ExileSelf` is scavenge's and embalm's "Exile this card from your
graveyard". This is the same clause, and it is the same `bool` in a second
struct rather than a new component, for the reason `SacrificeOther`,
`RemoveCounters`, `TapOthers` and `DiscardCards` are each one type with two
owners: a component declared twice is a component that can be paid two ways.
`exile_cost.go`'s validator and payer now take the zone and the bit rather than
an `AbilityCost`, and both ability kinds call them.

The ZONE it is validated against comes off the ability's own `Zones`, not off
the component. The clause names "this card"; which pile the card is in is
CR 113.6's business, and duplicating the zone on the cost would be two places
that can disagree. (The CR 602 side keeps its hard-coded graveyard: every card
that prints it there says "from your graveyard", and changing that was not this
issue's to do.)

It pays through the one exit primitive with `MustSettleNow`, so a commander
spent as a Spirit Guide's cost gets its CR 903.9 window and settles without
pausing — CR 601.2h and CR 602.2b make paying a cost one indivisible step, and
a cost may not stop to ask a question. That is the same answer #660 gave for a
commander pitched to a cost discard.

### 4. The zone and the cost imply each other, at boot

`checkManaAbilityZones` panics in both directions:

- a non-battlefield zone with NO exile cost is a free repeatable mana source,
  which is not a card anybody printed;
- an exile cost with no non-battlefield zone has nothing to exile from.

The first is the one that matters. Every other cost component a mana ability
can carry is refused off the battlefield (there is nothing to tap, sacrifice or
put a counter on), so without this rule the only way to declare a hand mana
ability would be to declare a costless one. Stating the implication at boot is
cheaper than discovering it as an infinite mana engine, and the auto-tapper's
picker states it a second time rather than trusting a check two packages away.

### 5. One activation path, and the CR 108.4 "you"

`ActivateManaAbility` finds its source in whatever zone holds it —
`findCardAndZoneLocked`, the same helper `ActivateCatalogAbility` has used
since #660 — and branches exactly where the CR 602 path branches: on the
battlefield the CONTROLLER is "you" and `CanActivateManaAbilities` applies; off
it the OWNER is "you" (CR 108.4) and the layer-6 restriction is not asked,
because Arrest and Cursed Totem restrict a permanent.

The zone check goes after the index lookup and before everything else, so the
ability judged is the one the view and the enumerator published and a refusal
costs nothing. The exile is paid LAST, after the discards, because it moves the
source and invalidates every pointer the payment block holds — and #1212's
`ManaSourceKinds` snapshot is taken before the first payment, for the reason it
already was on the Treasure path: by the time the {R} is minted the card is in
exile. Off the battlefield the snapshot reads printed characteristics, which is
the honest answer, because nothing outside the battlefield has layers.

### 6. The wire gets `zone_mana_abilities`, and `mana_abilities` means the battlefield

`zone_abilities`' twin one ability kind over, riding the same per-seat carrier
(`castOffers`) and dropped by the same `publicIn`. A separate field rather than
a reuse of `mana_abilities`, for the reason `zone_abilities` is separate from
`activated_abilities` **and one reason more**: the two lists take different wire
verbs (`activate_mana_ability` against `activate_ability`), so a client sends
the verb that matches the row it read.

The half that is a behaviour change for existing clients:
**`mana_abilities` is now filtered to the battlefield.** It has always been
stamped on every card in every zone, which was harmless while every mana ability
functioned from the battlefield — a Forest in hand publishing "{T}: Add {G}" is
a true statement about the permanent it would become. It stops being harmless
the moment a card's mana ability does NOT function there, so the exported field
now means what it always said it meant: what does this permanent do. A Forest in
hand is unaffected; a Spirit Guide on the battlefield publishes neither list.

A hand is hidden wholesale, so the per-seat scoping is belt-and-braces today.
It is written that way because `supportedManaAbilityZones` is one entry away
from a public pile, and a public pile publishing one seat's rows is #1055 and
#1167 arriving one field over.

### Shipped on

**Simian Spirit Guide** and **Elvish Spirit Guide**, both `full`. They are the
entire printed family — a scan of the Scryfall dump for "exile this card from
your hand" finds nine other cards, and all nine are CR 602 activated abilities
that GRANT a mana ability to a land (the OTJ "Outlaw" cycle, Emrakul, the
Exigent Doom), which is a different seam. Cadaverous Bloom's "Exile a card from
your hand: Add {B}{B}" is a BATTLEFIELD mana ability whose cost exiles a card
from hand — a component `ManaAbilityCost` still does not have, and the sibling
of the discard clause #1213 added.

### Still out of scope

- **A mana ability from a GRAVEYARD, exile or the command zone.** One line in
  `supportedManaAbilityZones` and one pile in `gatherManaZoneSources`; no
  printed card asks.
- **`ManaAbilityCost.ExileCards`** — "Exile A CARD from your hand" as a cost
  (Cadaverous Bloom). `DiscardCards`' sibling, on the battlefield, and a
  different component from this one for exactly the reason `ExileSelf` is a
  different component from `DiscardSelf`.
- **A mana ability with a `Rider` off the battlefield.** The picker refuses one
  and nothing prints one; it would be a rider on an object that no longer
  exists by the time it ran.
- Everything the #1221 addendum left open and #1227 did not take — the
  per-instance exile grant (Greater Gargadon while suspended) and cost
  modification for activated abilities — is unchanged. Ninjutsu closed in the
  amendment above, which landed while this one was in flight.

---

## Amendment (2026-09-23, [#1310](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1310)): waterbend as an activated ability's cost

**Sprint:** S44 — mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
Deck tracker [#1306](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1306).
The ward half (#1311) is in [ADR 0073](0073-optional-additional-costs-and-the-cast-gate.md)'s
amendment of the same date.

CR 701.67a (checked against the pinned edition, effective August 7, 2026):
*"Waterbend [cost]" means "Pay [cost]. For each generic mana in that cost, you
may tap an untapped artifact or creature you control rather than pay that
mana."* S22 built it for a SPELL (`Spec.TapCost`, `game.TapPermanentsCost`,
tap_cost.go). Three printed activated abilities waited on the other half —
Aang, Swift Savior's "Waterbend {8}: Transform Aang" (shipped at a flat {8},
weaker than printed), Katara, Water Tribe's Hope's "Waterbend {X}", and Avatar
Kuruk's "Exhaust — Waterbend {20}" — and `AbilityCost` had no waterbend
component. #758's `TapOthers` is not it: that is a fixed count a cost DEMANDS,
this is an optional discount a cost OFFERS.

### Decision 32: `AbilityCost.Waterbend` is the spell's component, and the mana stays in `Mana`

`AbilityCost.Waterbend *game.TapPermanentsCost` — the same struct a spell's
convoke and waterbend use, a third owner rather than a new kind. One reading
differs, deliberately, and it is where the mana lives:

- On a **spell** the waterbend is an additional cost, so `Extra` is ADDED to
  the printed cost.
- On an **ability** the waterbend IS the cost ("Waterbend {8}:" has no other
  mana), so the mana goes in `AbilityCost.Mana` and `Extra` names the part of it
  the taps may cover (CR 701.67b: the waterbend's own generic, never the rest of
  the total).

Keeping the mana in `Mana` is the point. X detection (`DemandsX`, `MinX`), the
CR 601.2f cost-modifier pass (Boom Scholar's exhaust discount reaches Kuruk's
{20}), the view's cost chip and every affordability check already read it, and
none of them needed to learn that waterbend exists. The only new question is
"how many permanents, and which", and it has one answer shared by three readers
(`server/internal/game/waterbend_cost.go`):

- `game.WaterbendBudget(clause, priced, x)` — the clause's generic at the
  announced X, capped by the PRICED cost's generic (a discount that already
  removed a symbol leaves nothing for another tap to pay);
- `game.WaterbendReduced(priced, x, n)` — the priced cost with `n` generic paid
  by tapping, applied AFTER the cost-modifier pass (CR 601.2f before 601.2h, the
  cast path's order);
- `Game.WaterbendOptionsForEffect` — the non-targeting candidate walk the
  validator, the view's picker and the enumerator all read (#544).

`effects.WaterbendCost(cost)` builds both halves; a card file never writes
either by hand. `Plus` SUMS a waterbend's mana with another mana component
instead of letting the later one win — "{1}{U}, Waterbend {2}" owes {1}{U}{2} —
and `Register` refuses, at boot, a clause with no pool, an unparseable cost, or
more generic (or more {X}) than the mana component charges. `Plus` also learned
the `TapOthers` component it had silently dropped since #758.

### Decision 33: the activation path — validate with the rest, subtract after pricing, tap on the stack

`ActivateAbilityParams.WaterbendIDs` (wire `waterbend_ids`, its own field rather
than `tap_ids` because an ability printing both would need to say which tap paid
which). In `ActivateCatalogAbility`:

1. **Validated with every other component**, before anything is paid, through
   tap_cost.go's own validator (controlled, untapped, artifact or creature, named
   once, no more than the budget) plus what only the activation path can see: the
   source when the cost also prints {T} (CR 118.3), and a permanent another
   component of the same cost already spends (crew, tap-another, sacrifice,
   return). The last two are refused rather than sequenced: paper lets you tap
   then sacrifice, no card prints both, and refusing is the weaker direction.
2. **Excluded from the auto-tapper** (`WithAutoTapExclusions`), so a Birds of
   Paradise named to the waterbend cannot also make the {G} for the rest.
3. **Subtracted from the priced mana**, and the remainder paid through the
   ordinary strict / permissive / auto-tap path.
4. **Tapped after the ability is on the stack**, with the tap-another taps, so a
   "becomes tapped" payoff resolves first (§4, CR 603.3b).

Tapping to waterbend is not the {T} symbol (CR 302.6), so there is no
summoning-sickness check, and a source whose cost prints no {T} may pay for its
own ability — Aang, who has flash and is often freshly arrived, may be one of
the eight.

### Decision 34: the view, the enumerator, the client

- **View.** `ActivatedAbilityView.Waterbend` is the `TapCostView` a hand card's
  convoke / waterbend already ships as `tap_cost`, so the client's one picker
  (TapCostModal) serves both. `Max` is the budget at X=0; a Waterbend {X} ships 0
  with `demands_x`, the client's cue to size it from the X it collects first.
- **Enumerator.** `legal/waterbend.go` offers ONE payment, not every subset —
  crew's discipline. Free permanents first (a non-creature artifact that makes
  no mana, which costs the seat nothing), then non-mana creatures, then mana
  sources; the smallest affordable prefix is offered, always taking the free
  ones. For {X} it offers the largest X the taps and the mana reach together,
  never below the printed floor. The heuristic prices each tapped creature as a
  spent blocker, as it prices crew.
- **Client.** Board's announce chain asks after X and the Phyrexian stepper and
  before modes and targets — the position the cast chain asks its own taps in —
  and skips the question when nothing could help.

### Cards

**Aang, Swift Savior** (`full` — the caveat is gone), **Katara, Water Tribe's
Hope** (`full` — ETB Ally, "Waterbend {X}" with `MinX(1)` and
`DuringYourTurn()`, base X/X in layer 7b with the affected set locked at
resolution). **Avatar Kuruk** keeps its extra-turn caveat and nothing else: the
cost is now expressible as `WaterbendCost("{20}")` with `Exhaust: true`, and the
ability stays unregistered only because extra turns (#753) do not exist.

### Still out of scope

- **CR 701.67c** — "whenever a player waterbends". No catalog card asks, and
  neither the cast path nor this one emits an event for it.
- **Waterbend on a MANA ability.** No printed card.
- **An ability whose waterbend is only part of a larger mana cost.** The shape
  is supported (`Plus` sums, the budget is the waterbend's own generic) and
  tested; no printed card uses it yet.

## Amendment (2026-09-23, [#1297](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1297)): "Exile N cards from your graveyard / hand" as an activated ability's cost

**Sprint:** S44 — mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
The vocabulary half — one component, two owners, one new field — is in
[ADR 0073](0073-optional-additional-costs-and-the-cast-gate.md)'s amendment of
the same date (Decision 7).

#1283 built `game.ExileCost` for a MANA ability — Cadaverous Bloom's "Exile a
card from your hand: Add {B}{B} or {G}{G}" — and said in its own doc comment
that the CR 602 owner would be "a second caller and not a second
implementation". The CR 602 form is far commoner, and nearly all of it reads the
GRAVEYARD, not the hand:

```
Grim Lavamancer    {R}, {T}, Exile two cards from your graveyard: 2 damage to any target.
Moorland Haunt     {W}{U}, {T}, Exile a creature card from your graveyard: a 1/1 flying Spirit.
Tome Shredder      {T}, Exile an instant or sorcery card from your graveyard: a +1/+1 counter.
Mines of Moria     {3}{R}, {T}, Exile three cards from your graveyard: two Treasures.
Holistic Wisdom    {2}, Exile a card from your hand: return a card that shares a type with it.
```

`AbilityCost` had `ExileSelf` (#1221, the SOURCE — scavenge, embalm) and
`DiscardCards` (#660, a discard), and neither is this. Mines of Moria shipped
with the ability left out and a caveat naming the gap, the #259 posture.

### Decision 35: `AbilityCost.ExileCards` is the mana ability's component, with a pile

`AbilityCost.ExileCards *game.ExileCost` — the same struct
`ManaAbilityShape.ExileCards` carries, and the same three functions:
`ExileCostOptionsForEffect` (the candidate walk the view stamps and the
enumerator pays from), `validateExileCardsCostLocked` (exactly N, distinct, in
the pile, matching, never the source, never also a discard) and
`payExileCardsCostLocked` (the one exit primitive with `MustSettleNow`, so a
commander exiled this way still gets CR 903.9 and the CR 602.2b indivisible step
never pauses). What the component learned is WHERE: `ExileCost.From`, the hand
or the graveyard, read through `Zone()` so the zero value stays the hand and
every #1283 declaration means what it meant.

A field and not a second type because the two printed forms are one rule read
against two piles of the activator's own cards: both are plain CR 406 moves,
neither is a keyword action, neither targets (CR 601.2h), and "your" (CR 108.4)
means no other player's pile is ever readable. A second type would have been a
second validator with its own opinion about overlap and the source.

The source is never a legal pick, which is what makes a graveyard ability's
"Exile ANOTHER creature card from your graveyard" (Scrapheap Scrounger) need no
predicate of its own. Cards are constructed with `ExileFromGraveyard(n, label,
match)` / `ExileFromHand(...)`, which compose with `Plus` (and `Plus` learned the
field — a composed "{R}, {T}, Exile two cards" that dropped it would be a
Lavamancer pinging for {R} forever).

### Decision 36: the activation path — validate beside the discard, pay beside it, record what was paid

In `ActivateCatalogAbility`:

1. **Validated** right after the discard component and against it, before
   anything is paid.
2. **Excluded from the auto-tapper**: `AbilityAutoTapExclusions` takes the exile
   ids. For the HAND form this is live — a Simian Spirit Guide named to Holistic
   Wisdom's cost is a mana source (#1228), and without the exclusion the planner
   would exile it for the {2} first and leave the cost paying with a card that
   is already gone. For the graveyard form it is the list being right in advance
   (no card functions as a mana source from a graveyard today).
3. **Paid** after the discards and before the exile-self: it moves cards, never
   the source, so it keeps the discard's slot in the order.
4. **Recorded** on `PaidCost.Exiled` (the ids, in the order named), read by
   `Context.Exiled()`. Every printed reader asks about the card itself — Holistic
   Wisdom's "shares a card type with the card exiled this way", Dread Defiler's
   "the exiled card's power" — and the card is findable in exile by the same
   instance ID, so an id list is the whole answer and a count would be
   `Sacrificed`'s shape answering a question nobody on this component asks.

### Decision 37: the view, the enumerator, the bot, the client

- **View.** `activated_abilities[i]` (and `zone_abilities[i]`) carry
  `exile_cost_n` / `_label` / `_options` / `_zone`, the mana view's fields under
  the same names; the mana view gained `_zone` too. The answer is `exile_ids`,
  never `discard_ids`.
- **Enumerator.** ONE payment, not one move per subset (the discard's and crew's
  discipline), from the engine's own walk minus the discard picks, CHEAPEST FUEL
  FIRST when the policy supplies `Options.OrderCostFuel` — the price escape's
  exiled graveyard is already paid by (#1013), which is the same resource spent
  the same way. The mana owner's arm now calls the same solver.
- **Heuristic.** `activateParams.ExileIDs`, each priced with `fuelValue`, so the
  payment offered first is the one priced cheapest.
- **Client.** Board's announce chain asks after the discard and before the
  return / sacrifice / crew pickers, through `DiscardCostModal` with the verb
  changed and the pile named (`exileCost.ts`, shared with the mana path), and
  skips the question when the pile holds exactly N options.

### Cards

**Mines of Moria** (caveat removed — `full`), **Grim Lavamancer**, **Moorland
Haunt**, **Tome Shredder** and **Holistic Wisdom**, all `full`.

### Still out of scope

- **A variable count** — "Exile X cards from your graveyard" (Necropolis Fiend,
  Taigam, Sidisi's Hand, Ludevic), "one or more" (Corpseweft), and The
  Capitoline Triad's "any number … with total mana value 30 or greater". These
  are an ANNOUNCED number, the #1213 variable-sacrifice question one component
  over, and `ExileCost.N` is a fixed count; `Register` refuses a zero.
- **Craft** (CR 702.167) — "Exile this artifact, Exile a creature you control or
  a creature card from your graveyard" spans the battlefield AND the graveyard in
  one clause, and returns the card transformed; its own seam.
- **A graveyard exile on a MANA ability** (Molt Tender, Titans' Nest, Sunken
  Palace). The component expresses it (`ExileCardsFromGraveyard`) and the view
  ships the zone; no catalog card declares one yet, and the auto-tapper already
  refuses any source with an exile-cards cost.

## Amendment (2026-09-24, [#1278](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1278)): commander ninjutsu, a non-cast exit from the command zone

**Sprint:** S42 — casting from non-hand zones. Tracker
[#885](https://github.com/krakenhavoc/cmd_and_ctrl/issues/885) (the issue's own
tracker; the keyword is also hand-special-action adjacent, #886, and a combat
entry, #880).

The #1227 amendment above left **commander ninjutsu** (CR 702.49c) out with one
sentence: the entry from the command zone would work, but "the commander
bookkeeping around a command-zone exit that is not a cast" was unexamined.
Examined, it is almost entirely things that already do not happen:

> Commander ninjutsu [cost] means "[cost], Return an unblocked attacker you
> control to hand: Put this card onto the battlefield from your hand **or the
> command zone** tapped and attacking."

### Decision 38: the keyword is Ninjutsu with a second zone

`effects.CommanderNinjutsu(cost)` is `Ninjutsu(cost)` with
`Zones: {ZoneHand, ZoneCommand}` and CR 702.49c's reminder text, and shares its
effect body (`ninjutsuEnter`). As with #1227, **not one line of
`ActivateCatalogAbility` changed**: `findCardAndZoneLocked` has scanned the
command zone since #660, `AbilityFunctionsFromZone` is the CR 113.6 gate, and
the CR 108.4 "you" off the command zone is the card's owner — the same
`source.Owner != playerID` arm the hand takes. The timing restriction is still
the COST (Decision 30); nothing about the command zone changes that.

### Decision 39: one more door into the shared entry batch, keeping the ID

`Game.PutFromCommandZoneOntoBattlefieldForEffect(cardID, ZoneEntryOptions)` is
the hand door with `ZoneCommand` for `ZoneHand`: `startEntryBatchLocked` now
admits the command zone as a `BatchEntry.From`, so the arrival runs the one
CR 614 entry window, lands through `landEntryLocked`, stamps the CR 506.3c
attacker, and announces `EventZoneMove` / `EventETB` like every other put. The
card **keeps its instance ID**, as a hand or library card does, and here the
reason is load-bearing: `Player.CommanderCasts` is keyed by it, so a fresh ID
would quietly reset the CR 903.8 tax.

What the door does NOT do is the answer to the issue's question:

- **No commander tax, and nothing added to the next one.** CR 903.8 taxes
  CASTING from the command zone. The tally is bumped by the cast path alone
  (`mutations.go`, after `CastSpell` succeeds); a put never reaches it, and an
  activation's cost is not a spell's cost, so no tax is priced either.
- **No CR 903.9 prompt on the way in.** `commanderZoneReplacement`'s
  `AppliesTo` is destination-only (library, hand, graveyard, exile), so an
  arrival on the battlefield is none of its business. PR #539 moved that window
  into the shared exit primitive (`routeCardToZoneLocked`), and it applies on
  the way OUT: `Card.IsCommander` rides the card through the non-cast exit, so
  a ninjutsu'd Yuriko that is bounced, killed or exiled is offered the command
  zone exactly as a cast one is, and deals commander damage while she is out
  (CR 903.10a).
- **No colour-identity check.** CR 903.4 is deck construction and mana; it
  says nothing about which card may leave the command zone.

The return cost's bounce was already on the shared exit primitive (#1227) with
`MustSettleNow`, so returning a COMMANDER as the ninjutsu cost does not stop
for CR 903.9 — a cost cannot pause (the posture `payLifeAsCostLocked` and the
discard cost take). That is unchanged and not new here.

### Decision 40: the effect checks the OBJECT, not just the zone

With two zones, `ninjutsuEnter`'s old "is it still in its owner's hand"
check stopped being enough. A commander discarded in response to her own hand
ninjutsu takes CR 903.9's command zone — a zone the same ability also names,
with the same instance ID. By CR 400.7 she is a new object and the ability has
lost her. The effect now compares `Card.ObjectEpoch` against
`StackItem.SourceEpoch` (stamped at announce for every catalog activation) and
does nothing on a mismatch, which also guarantees the zone it reads is the zone
the ability was activated from — so plain ninjutsu can never reach the
command-zone arm. This tightens plain ninjutsu too (a ninja discarded and
returned to hand in response no longer enters), which is the printed rule.

### The rest is already built

The enumerator's `abilityZones()` has walked the command zone since #1221, and
the view's `stampZoneAbilities` ships its rows on `zone_abilities`, owner-only.
No wire change. The client's one change is where the command zone's actions
live: `CommandZone.svelte` hands `zone_abilities` to its `Card` the way
`Hand.svelte` does, so right-clicking the commander opens the same popover
(with #1227's shortfall greying) that a hand card and the zone browser open,
and the tile shows an `ability` hint beside `cast` while a row is present.

### Cards

**Yuriko, the Tiger's Shadow** (`full`) — the only non-joke printing of the
keyword. Her trigger is Dark Confidant's flip with the life lost by each
opponent, on Ingenious Infiltrator's per-Ninja combat-damage condition. The two
"Fixed commander ninjutsu" cards (The Multifaceted Phyrexian, Monet) are
playtest / Un printings whose whole point is that the tax DOES apply; neither is
catalogued.

### Still out of scope

- **"Put onto the battlefield blocking"** — unchanged from #1227.
- **A commander returned as a ninjutsu COST** goes to hand without the CR 903.9
  offer, because costs cannot pause (see Decision 39). Weaker for the player
  than printed in the rare case it matters; the same posture every cost exit
  takes. Filed as [#1397](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1397).

## Amendment (2026-09-24, [#1296](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1296)): an ability's own cost clause, and a price that reads the target

**Sprint:** S44 — mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
Decisions 38–40 are the commander-ninjutsu amendment above (#1399); this
one starts at 41.

### Context

An in-app report: *"Equip costs were not paid when equipping to Vivi Ornitier"*,
with Dragonfire Blade:

```
Dragonfire Blade   Equipped creature gets +2/+2 and has hexproof from monocolored.
                   Equip {4}. This ability costs {1} less to activate for each
                   color of the creature it targets.
```

Two things were wrong, and only one of them was the card.

1. **Nothing was charged.** The client stamps its `gameplay.strictMana` setting
   on `cast_spell` and on nothing else, so every `activate_ability` a player
   clicked reached `payAbilityManaCostLocked` with neither `Strict` nor
   `AutoTap` — the sandbox paper path, which spends what the pool covers and
   otherwise waives the charge (`PaidCost.OnPaper`). The reporter had strict
   mana on (their casts were refused with `insufficient_mana` minutes earlier),
   tapped a land by hand (a raw tap, no mana), and equipped for free. This has
   been true of every activated ability since S21; the bots never saw it because
   `internal/legal` sends `strict` + `auto_tap` on every move.
2. **The discount could not be said.** The card shipped with the full {4} and a
   caveat. #1184 put activations through the CR 601.2f pass, but only for BOARD
   modifiers (`CostModifier.Activations`, Boom Scholar), and a board modifier
   has two problems here: it never sees the target, and it is gathered from the
   battlefield. The second one had already bitten: Takenuma's channel discount
   was written as a board modifier scoped to its own ability, and channel is
   activated from the HAND, so the scan never found it — its caveat said "the
   discount applies when you pay for it", and it did not.

### Decision 41: `ActivatedAbilityShape.CostModifiers` — the ability's own clause

"This ability costs {1} less to activate …" is part of the ability, so it lives
on the ability: `ActivatedAbilityShape.CostModifiers` (card side
`ActivatedAbility.CostModifiers`), the activation twin of a spell's
`SelfCostModifiers` (ADR 0048 addendum). `abilityCostQueryLocked` carries the
list on `AbilityCostSubject` (unexported — a predicate cannot reach another
modifier's hooks), and `activeCostModifiersLocked` binds each one to the
ability's source **with the activator as its controller** (CR 602.2) after the
board's activation-scoped modifiers. Consequences:

- It prices this ability and no other — the slot is the scope, so no
  `q.Card.InstanceID == q.Source.InstanceID` predicate to get wrong.
- It works wherever the ability does (CR 113.6): the channel lands price their
  discount from the hand.
- The CR 601.2f rules are the same pass: increases before reductions, the
  generic floor at zero, the negative-amount refusal. Boseiju with five legends
  still costs {G}.

`effects.Register` refuses the shapes the engine would ignore: a clause on an
ability with no mana component (the pass never runs), a `CostFloor` (no printed
ability sets a floor on its own cost — Power Artifact's "can't reduce … to less
than one mana" is a board clause about other abilities, and is still open),
`SpecialActions`, or a designation gate.

### Decision 42: the price is determined after the targets, with them

CR 602.2b runs activation through 601.2b–i, so the targets (601.2c) are chosen
before the total cost is determined (601.2f). `CostQuery.Targets` already
existed for casts (ADR 0048 addendum §13), shown only to a modifier that sets
`ReadsTargets`. The activation door now fills it:

- `Game.AbilityManaCostForTargetsForEffect(activator, source, zone, ab, targets)`
  is the pricer; `AbilityManaCostForEffect` is it with nil targets.
- `ActivateCatalogAbility` prices with `params.Targets` **after** validating
  them, in the one place it pays (and in the waterbend budget, which is sized
  against the same priced cost).
- A target-reading clause with no target (a query before one is chosen, or a
  target that has left) reads zero — for a reduction, the printed cost, the
  #259 direction.

`effects.CostsLessForTheCardItTargets(label, per)` reads the first card target
("the creature it targets" — every printed clause has one target) and sets
`ReadsTargets`; `ColorsOf` (layer-5 colours) and `CountersOf(kind)` are the two
readers the cards use. `CostsLessIfItTargets` (Price of Fame's constructor)
works in the new slot unchanged.

### Decision 43: the enumerator and the view price per target

A nil-targets price is not the price of a target-reading ability, and for a
reduction it is not even a usable gate — it is higher than the real one, so it
would hide legal moves (#544 with the sign reversed). The cast path's §14 rule,
one path over:

- `Game.AbilityPriceReadsTargetsForEffect(ab)` is true when the ability's own
  clause, or any activation-scoped board modifier, reads targets (it ignores
  `AppliesTo`, erring toward true).
- `internal/legal` solves the mana half (`abilityManaPayment`, split out of
  `abilityMovesForSource`) once up front when nothing reads targets, and
  otherwise once per announcement, skipping an unaffordable set before any
  budget is spent on it.
- The view keeps `charged_mana_cost` as the no-target price and adds
  `activated_abilities[i].target_charged_mana_costs` — one price per legal
  target, from the same pricer — when the price reads the target and the
  ability is one clause, one pick, no modes. The client shows the range in the
  menu row ("{2}–{4} depending on the target") and each price with its targets
  in the targeting banner, because an equip's single click is also its confirm.

### Decision 44: the client charges activations when the player enforces mana

`client/src/lib/manaEnforcement.ts` stamps a catalog `activate_ability`
(`ability_index` present) with `strict: true, auto_tap: true` when
`gameplay.strictMana` is on, and leaves it untouched when it is off. `auto_tap`
as well as `strict`, because a cast has the "Auto-tap & cast" override toast to
fall back on and an activation has no retry path; the engine taps for the
shortfall exactly as it does for every bot activation, special action and
attack tax, and refuses only when the board cannot pay — with "insufficient
mana to activate that ability" and no `card_id`, so the cast-only override is
never offered for it. Strict mana off keeps the paper posture it always had.

### Cards

**Dragonfire Blade** (equip discount ships; the hexproof-from-monocolored
caveat stays), **Ghostfire Blade** and **Warrior's Blades** (new, `full`),
and **Takenuma, Abandoned Mire**, **Otawara, Soaring City** and **Boseiju, Who
Endures** (`full`, via `effects.ChannelDiscountPerLegendaryCreature`).

### Still out of scope

- ~~**Board reductions with a per-reduction floor**~~ — closed by the
  amendment of 2026-11-06 below (Training Grounds).
- **Belt of Giant Strength** ("{X} less, where X is the power of the creature
  it targets") is one `CostsLessForTheCardItTargets` away and was not added;
  the non-target members of the family (Arm-Mounted Anchor, Crown of Gondor,
  Plate Armor, Mirror of Galadriel, …) are ordinary card work now.
- **Per-target prices for a multi-target or modal ability.** No printed card
  prices by target on one; the view omits the map rather than guess.
- ~~**The auto-tap preview's ability branch**~~ — closed by
  [#1405](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1405).
  `/games/:id/auto-tap-preview?ability=` now prices through
  `Game.PriceActivation`, which calls `AbilityManaCostForTargetsForEffect`,
  so it applies board modifiers and the ability's own clause. It also takes an
  optional `targets=<kind>:<uuid>,…` for the target-keyed price.

## Amendment (2026-09-24, [#1404](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1404)): "Exile this <permanent>" paid from the battlefield

**Sprint:** S44 — Mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).

Decision 25 made `AbilityCost.ExileSelf` a graveyard component: scavenge,
embalm and eternalize all print "Exile this card from your graveyard", and both
`effects.Register` and `validateExileSelfCostLocked` hard-coded the graveyard.
The same words appear on permanents, paid from the battlefield:

```
Perpetual Timepiece   {2}, Exile this artifact: Shuffle any number of target cards from your graveyard into your library.
Hanged Executioner    {3}{W}, Exile this creature: Exile target creature.
Nyx Weaver            {1}{B}{G}, Exile this creature: Return target card from your graveyard to your hand.
Feldon's Cane         {T}, Exile this artifact: Shuffle your graveyard into your library.
```

Perpetual Timepiece shipped with its second ability left out (#1381), and its
pin in `knownOracleMismatches` named this gap. The scan behind this amendment
found about 40 printed cards with the clause and none in the catalog apart from
the Timepiece.

### Decision 45: `ExileSelf` follows the ability's zone

The component is the same bit on the same struct. What changed is where the
source is exiled FROM: the zone the ability was activated from, which the
activation path has already checked is one the ability functions from (CR 113.6).
`game.ExileSelfZoneSupported` lists the zones the component can be paid from,
the graveyard and the battlefield. `effects.Register` checks every zone the
ability declares against it at boot (nil `Zones` means the battlefield), and
`validateExileSelfCostLocked` checks the activation zone against it at runtime.
Because both use the one predicate, the boot check and the runtime check cannot
disagree. The HAND is not in the list: the only printed "exile this card from
your hand" is a mana ability (the Spirit Guides, #1228), which has its own
owner.

A new bit, `ExileSelfFromBattlefield`, was not needed. The printed clause is the
same clause, the source is the payment in both zones, and nothing goes on the
wire in either. A second bit would give a card file two ways to say one thing
and the validator two places to be wrong.

### Decision 46: the battlefield leg is a battlefield exit, asked about first like every other cost

The payment is the same `payAbilityExileSelfLocked` call the graveyard leg
makes. `routeCardToZoneLocked` finds the zone itself, and for a battlefield
source it takes its battlefield arm (`battlefieldExitLocked`: CR 603.10
last-known information and the CR 400.7 forget) and emits one `EventLTB` naming
exile. So:

- **Leaves-the-battlefield watchers fire, and dies watchers do not.** Every dies
  predicate reads `NewZone == ZoneGraveyard`, and the card went to exile.
- **It is not a sacrifice.** No `EventSacrifice` fires, so "whenever you
  sacrifice" payoffs never see it. This is why the Timepiece could not be
  shipped as `SacrificeThis()`.
- **It is paid last and before the stack item is built.** The leaves-triggers it
  queues are drained ABOVE the ability (CR 603.3b), which is the sacrifice
  cost's order.
- **The auto-tapper excludes the source.** `AbilityAutoTapExclusions` adds the
  source when the cost exiles it, for the reason #1242 gave for a sacrifice: a
  planner that cracked the permanent for the mana half would leave the exile
  with nothing to pay. The legal enumerator builds from the same list, so the
  bot is offered only activations the engine accepts.
- **A commander is asked BEFORE the payment**, by the gate [ADR 0013
  §5af](0013-replacement-effects.md) put in front of every cost (#1397,
  `askCostCommanderLocked`). The activation path already lists the source among
  the cards the payment moves whenever the cost has `ExileSelf`, so the
  battlefield leg needed nothing new. The announcement parks with nothing paid;
  the owner's answer makes it again, and the move then settles with
  `MustSettleNow` and the answer on the route. Both legs therefore behave the
  same way: neither pauses mid-payment, and a commander cannot be spent twice
  while its owner decides.

### Cards

**Perpetual Timepiece** (caveat and pin removed, `full`), **Hanged
Executioner**, **Nyx Weaver**, **Feldon's Cane**, all `full`.

### Still out of scope

- **Exile this AND other permanents in one cost.** Mechtitan Core prints "Exile
  this Vehicle and four other artifact creatures and/or Vehicles you control",
  and craft (CR 702.167) prints "Exile this artifact, Exile a creature you
  control or a creature card from your graveyard". Both need a
  battlefield-picking exile clause with a count. Neither is `ExileSelf`, and one
  cost that moves several permanents would need the simultaneous-exit batch
  `payCostSacrificesLocked` uses. The exile-self leg is a single-card exit.

## Amendment (2026-09-28, [#1594](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1594)): a computed life cost

**Sprint:** S44 — Mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
Decisions 45–46 are the #1404 amendment above; this one starts at 47.

### Context

```
War Room             {3}, {T}, Pay life equal to the number of colors in your
                     commanders' color identity: Draw a card.
Murderous Betrayal   {B}{B}, Pay half your life, rounded up: Destroy target
                     nonblack creature. It can't be regenerated.
Lurking Evil         Pay half your life, rounded up: This enchantment becomes a
                     4/4 Phyrexian Horror creature with flying.
```

`AbilityCost.Life` is a printed number. These three print a rule for the
number. Slice 294-c (#1592) shipped War Room with only its mana ability and a
caveat, because a flat life cost would have made the card stronger or weaker
than printed depending on the deck. War Room is rank 141 on the play-rate table
in `docs/decklists/top-100-commander-staples.md`, the one entry under "Cost
amounts computed at activation". A scan of the Sep-23 Scryfall dump for
activated costs whose life component is not a printed number found five real
cards: these three, Krumar Initiate ("Pay X life"), and an Un-card.

### Decision 47: `AbilityCost.LifeFrom` — a registered count, read at announce

The component is `LifeFrom game.LifeCostCount`, a KEY into a registry
(`game.LifeCount(key, fn)`, `life_cost_count.go`). It is not a func. An
`AbilityCost` is reachable from `Game` through every card's
`ActivatedAbilities`, and ADR 0041 phase 3's closure ratchet
(`testdata/closure_fields.txt`) admits no new func-typed route. The shape copies
`ModeCountCondition` (#1590): the key field is unexported, so the only way to
hold a non-zero count is the constructor, and a func literal on a cost does not
compile. A cloned or snapshot-restored game finds the same function under the
same key, because the catalog registers it at init.

The count's signature is `func(g, activator, source) int`. `activator` is the
card's "you". The amount charged is `Life + count` (negative reads as 0).

**When it is read.** CR 601.2f–g (through CR 602.2b) fixes the total cost before
any of it is paid. `ActivateCatalogAbility` reads the count once, beside the CR
119.4 check and before the first payment, and charges exactly that amount. The
amount is recorded on `PaidCost.LifePaid` with the Phyrexian life. Nothing reads
the count again. A commander that changes after the announcement, or a life
total that moves, changes nothing about an activation already on the stack.
`TestWarRoomAmountIsFixedAtAnnounce` pins this. An announcement parked on the
CR 903.9 cost-commander question (#1397) has paid nothing, so re-making it
re-reads the count. That is a new announcement, not a re-price.

**One reader.** `(*Game).AbilityLifeCostLocked` is the function all three
callers use, so they cannot disagree:

- the engine's gate and payment (`activated.go`);
- the legal enumerator (`internal/legal/abilities.go`). It drops an activation
  whose computed amount the seat cannot pay (CR 119.4 and CR 119.8, #695's
  "never offer what the engine refuses"). It holds that amount back from the
  Phyrexian strike and puts it on `Move.Cost.Life`, which is what the heuristic
  bot prices a life payment by;
- the view. `ActivatedAbilityView.life_cost` is the computed amount for the
  permanent's controller, re-priced every snapshot. The client's existing "pay
  N life" chip therefore shows the real price with no client change.

An unregistered key reads as "cannot be paid", never as "free", because free
is the stronger-than-printed direction. A cost built through `LifeCount` cannot
hold one.

**The War Room count** is `CommanderIdentityColorCountForEffect`. It is the
length of `commanderIdentityFor`'s colours, the same union over every commander
the player owns, in every zone, that Command Tower and Arcane Signet narrow by.
So a partner pair or a background counts both halves once each. No commander is
0, and a colourless commander is 0, so the ability is free.

### Decision 48: "Pay X life" on an ability is not this component

Krumar Initiate's "{X}{B}, {T}, Pay X life" has the announced X as its amount,
and the life total is then a CEILING on X. On the cast path that is Toxic
Deluge's `AdditionalCost.PayLifeX`, where the enumerator solves X against life.
A count that took X as an argument would compute the payment correctly, but
the ability enumerator's X search would not see it and would offer an X the
engine refuses (#544). So the count's signature has no X. Krumar Initiate also
needs endure, which the engine does not implement.

### Cards

**War Room** (caveat removed, `full`), **Murderous Betrayal** and **Lurking
Evil** (new, `full`). Lurking Evil's "becomes a 4/4 Phyrexian Horror creature"
has no "in addition to its other types" and no "artifact creature", so under
CR 205.1a it SETS the card type: the animated permanent is no longer an
enchantment. It is one pinned, indefinite ScopedEffect record.

### Still out of scope

- **"Pay X life" on an activated ability**: Decision 48 (Krumar Initiate).
- **A computed life cost on a MANA ability.** `ManaAbilityShape.LifeCost` is
  still a fixed int. No printed card needs a computed one.
- **The client greys no row for an unaffordable life cost**, fixed or computed.
  The server refuses the activation and the enumerator never offers it, but the
  row stays clickable. This predates #1594 (Greed's "Pay 2 life" at 1 life
  behaves the same way).

## Amendment (2026-10-02, [#1600](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1600)): "Discard your hand" as a cost, and "Activate only as an instant" on a mana ability

**Sprint:** S44 — Mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
Decisions 47–48 are the #1594 amendment above; this one starts at 49.

### Context

```
Lion's Eye Diamond  Discard your hand, Sacrifice this artifact: Add three mana of
                    any one color. Activate only as an instant.
Diamond Lion        {T}, Discard your hand, Sacrifice this creature: Add three mana
                    of any one color. Activate only as an instant.
Null Brooch         {2}, {T}, Discard your hand: Counter target noncreature spell.
Slate of Ancestry   {4}, {T}, Discard your hand: Draw a card for each creature you
                    control.
```

`game.DiscardCost` (#660, given a mana-ability owner by #1213) is a COUNT: "N
cards, matching this", named by the activator, with `effects.Register` refusing
N below one because a clause that discards nothing would make the ability free.
"Discard your hand" is not a count. It takes every card the activator holds,
there is nothing to choose, and an empty hand pays it: CR 118.3 makes a cost
unpayable only when the resources to pay it fully are missing, and discarding
every card of an empty hand is paying it fully. Slice 295-b (#1596) skipped
Lion's Eye Diamond for it, and the `discard-your-hand-cost` seam row listed the
other three.

The two mana-ability cards add a second gap. CR 605.3a lets a mana ability be
activated "whenever they have priority, whenever they are casting a spell or
activating an ability that requires a mana payment, or whenever a rule or effect
asks for a mana payment, even if it's in the middle of casting or resolving".
CR 602.5e: "Activate only as an instant" means "the player must follow the
timing rules for casting an instant spell", and CR 117.1a's rule is "any time
they have priority". The rulings say what that buys: Lion's Eye Diamond's
(2004-10-04) "it can only be activated at times when you can cast an instant",
and Diamond Lion's (2021-06-18) "you can't activate the ability intending to use
the mana to cast a spell from your hand". It is still a mana ability (CR 605.3b:
no stack, no response).

### Decision 49: `DiscardCost.Hand` — the all-cards form of the one component

`game.DiscardCost` gains `Hand bool`, built by `effects.DiscardYourHand()` (an
`AbilityCost`, so `Plus` composes it and a mana ability reads
`DiscardYourHand().DiscardCards`, exactly as `DiscardACard` reaches Skirge
Familiar). A field and not a new component, because both owners already carry a
`*game.DiscardCost` through every reader — the validator, the payer, the options
walk, the view, the enumerator, the auto-tapper — and every one of them already
pays a discard through the one door with cause cost. A second component would
have been a second validator with its own opinion about madness and CR 903.9.

- **Validation** (`validateDiscardCostLocked`): the hand form refuses any
  `discard_ids` (as the random form does) and returns the activator's hand as it
  stands, in hand order, skipping the source of a hand activation. An empty hand
  returns nothing and is a payment.
- **Payment** is unchanged. On a mana ability the discard is the last component
  before the exile-this; on a CR 602 ability it is paid with the other
  card-moving components at announce, so a discard trigger lands on the stack
  above the ability and resolves first, and the cards are recorded on
  `PaidCost.Discarded`. Discard triggers fire per card, madness exiles and
  offers, and Library of Leng (effects only) does not replace a cost discard.
  A mana ability's triggers wait for the state-check pass on the way out, so
  they reach the stack after the mana is in the pool (CR 603.3, CR 117.5).
- **The wire** carries nothing for it. `DiscardCostOptionsForEffect` returns no
  options and the view's `discard_cost_n > 0` gates stamp nothing, so the client
  opens no picker and sends no ids. The ability's label prints the clause.
- **Register** (`checkDiscardClause`, `discard_hand_cost.go`, shared by both
  owners) refuses a hand clause with a count, a predicate or "at random", and
  beside any component that spends a card from the hand (cycling's "Discard this
  card", "Exile a card from your hand", "Put a card from your hand on top of your
  library", a Spirit Guide's exile-this). The hand is gone by then, so such a
  cost could never be paid; no printed card has one.

### Decision 50: "Activate only as an instant" is a Condition over the enumerator's own window

`effects.OnlyAsAnInstant()` is an ordinary mana-ability `Condition` over
`Game.InstantWindowOpenForEffect(player)`: the game is running, the mulligan
window is shut, the player holds priority, owes no prompt, and no prompt that
stops the table is open. That is the legal enumerator's existing reading of
"this seat may act now" (`enumerateLocked`), written once in the game package.
A Condition and not a new `ManaAbility` field because "Keep any other 'activate
only …' clause in Condition" is the documented home (Vivi's `DuringYourTurn`),
and because every reader already asks it: the click path (`ErrConditionNotMet`,
before anything is paid), the enumerator, the view's `condition_unmet` (so the
client greys the row while another seat holds priority) and the auto-tapper's
executor.

The engine has no window in which a player clicks mana abilities while a spell
is half-cast; a cast arrives whole. So "never mid-cast" is two facts:

1. **The auto-tapper never plans the ability.** It runs inside a cast while the
   caster holds priority, so the window reads open there, and it cannot read a
   timing rule out of a closure. What keeps both printed cards out of every plan
   is their discard: `autoTapAbilityAccepts` refuses any discard component, the
   hand form included even with an empty hand (throwing a hand away to pay for a
   spell is a resource nobody agreed to spend). Every printed mana ability with
   the restriction has the discard, so this is complete; a future card that
   printed the restriction beside a plannable cost would need the planner taught
   first.
2. **A hand-click is refused in every pause**: a pay-unless tax (the classic
   illegal play, paying Mana Leak with a cracked Diamond), a colour pick still
   open (so a second Diamond waits for the first to finish resolving), a CR 903.9
   answer that parked a cast, anyone's blocking prompt.

Split second does not close the window (CR 702.61b stops abilities that aren't
mana abilities, and this one is).

### Decision 51: the bot sees the hand it throws away

The enumerator offers the activation with no `discard_ids`, and since the params
cannot name the price, `legal.MoveCost.Hand` carries the count (the hand, less
the source if it is in that hand) and the label says `discarding your hand (N
cards)`. The heuristic charges `Weights.Hand` per card in `costValue`, the price
a cast already pays for leaving the hand. Without it, Slate of Ancestry would
read as free and a bot would discard seven cards to draw two.

### Cards

**Lion's Eye Diamond**, **Diamond Lion**, **Null Brooch** and **Slate of
Ancestry**, all `full`.

### Still out of scope

- **"As an additional cost to cast this spell, … discard your hand."** The cast
  path's `AdditionalCost.DiscardCards` is a plain count, not a
  `*game.DiscardCost`, so it does not inherit the hand form, and the only printed
  card is Kaervek's Spite, whose cost also sacrifices every permanent you control
  (a component nothing has).
- **The other printed carriers**: Bomat Courier, Kyren Archive and Connecting the
  Dots (cards exiled with the permanent), Reverberating Summons (becomes a Monk
  until end of turn), Subira, Tulzidi Caravanner (an until-end-of-turn trigger),
  Tarrian's Journal (transform) and Flamewar (intel counters). The cost works for
  each; the rest of each card was not checked.
- **`hand` on the wire's `MoveCost` mirror.** `docs/protocol.md`'s `cost`
  paragraph and `client/src/lib/protocol.ts`'s `MoveCost` interface do not list
  the new advice-only field yet; the client reads no move cost, and the field is
  `omitempty`. Both list it since #2015.

## Amendment (2026-10-03, [#1600](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1600)): "Exile a creature you control" as a cost

**Sprint:** S44 — Mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
Decisions 49–51 are the 2026-10-02 amendment above; this one starts at 52.

### Context

```
The Soul Stone     {6}{B}, {T}, Exile a creature you control: Harness The Soul Stone.
Altar of Bhaal     {2}{B}, {T}, Exile a creature you control: Return target creature
                   card from your graveyard to the battlefield. Activate only as a sorcery.
City of Shadows    {T}, Exile a creature you control: Put a storage counter on this land.
Food Chain         Exile a creature you control: Add X mana of any one color, where X is
                   1 plus the exiled creature's mana value. Spend this mana only to cast
                   creature spells.
```

The engine could exile the source (`ExileSelf`, Decisions 25 and 45) and cards
in the activator's hand or graveyard (`ExileCost`, #1283 / #1297), but not
another permanent the activator controls. The #1404 amendment named the gap
under "Still out of scope". The Soul Stone was the last open item on #1600, and
its harness and ∞ trigger were already buildable (harness shipped with The Mind
Stone).

### Decision 52: `ExilePermanentsCost` — the return clause one destination over, on both owners

`game.ExilePermanentsCost{Count, CardType, ExcludeSource, Label}`
(`exile_permanent_cost.go`) is carried by `AbilityCost.ExilePermanents` and
`ManaAbilityShape.ExilePermanents` (`effects.ManaAbilityCost.ExilePermanents`),
built with `effects.ExileACreatureYouControl()` or
`effects.ExileAPermanentYouControl(label, cardType)` and composed with `Plus`.
It is the picking problem `SacrificeOther` and `ReturnToHandCost` already
solve: the activator's own permanents, matching the clause, exactly `Count`,
each once. One candidate walk (`ExilePermanentsOptionsForEffect`) is read by the
view, the enumerator and the validator (#544).

**The clause is data, not a `TargetSpec`.** Every printed clause the component
covers is "a <card type> you control", so `CardType` is one permanent card type
(CR 110.4), read off the permanent's current types (`Card.HasCardType`): an
animated land is a creature you may exile, and a creature an effect turned into
a noncreature artifact is not. A `TargetSpec` would have put its predicate
closures within `Game`'s reach, three new routes that ADR 0041's closure
ratchet (`closure_fields_test.go`) refuses to admit without raising a ceiling
it says must only fall. `effects.Register` refuses a count below one, a missing
label and a card type that is not a permanent's
(`checkExilePermanentsClause`). Curie, Emergent Intelligence's "another
nontoken artifact creature" is the first clause a card type cannot say. When
that card is built, it adds a field here.

**Validation** (`validateExilePermanentsCostLocked`) runs with every other
component, before anything is paid: ids for an ability without the component
are refused, the count must be exact, each permanent may be named once, none
may also be moved by another component of the same payment (the sacrifices,
with the source among them for a sacrifice-this cost, the returns, and the
source for an exile-this cost; CR 118.3), and each must be on the battlefield,
yours (`ErrCardCallerMismatch`) and of the type (`ErrIllegalTarget`, the code
the sacrifice and return clauses use). A tapped permanent is a legal pick, and
a hexproof one too: paying a cost does not target (CR 601.2h).

### Decision 53: an exile, not a sacrifice, paid through the one exit

`payExilePermanentsCostLocked` routes each permanent to exile through
`routeCardToZoneLocked` with cause cost and `MustSettleNow`. That is #1404's
battlefield exit, so:

- **Leaves-the-battlefield triggers fire, dies and sacrifice triggers do not.**
  No `EventSacrifice` is emitted and the card goes to exile, so Zulaport
  Cutthroat, Juri and Blood Artist do not see it, and Circuit Mender's "When
  this creature leaves the battlefield" does.
- **A commander is asked first.** The ids join the payment's `moving` list on
  both paths, so `askCostCommanderLocked` (#1397) parks the announcement on
  the owner's CR 903.9 question with nothing paid. The answer re-runs it, and
  the move carries the answer. Either way the cost is paid; a commander sent to
  the command zone still pays for Food Chain's mana.
- **Ordering.** On a CR 602 ability the exile is paid with the returns, after
  every component that needs the source where it was and before the stack item
  is built, so its triggers resolve above the ability (CR 603.3b). On a mana
  ability it is paid beside the sacrifices and its triggers wait for the
  state-check pass on the way out, so they reach the stack with the mana
  already in the pool (CR 605.3a, the Ashnod's Altar posture).
- **The record.** The exiled permanents join `PaidCost.Exiled`, after any cards
  an `ExileCards` component exiled, on both paths. A mana ability's
  `ProducedForPaid` reads them there. `PermanentInfo.ManaValue` (the CR 608.2h
  record `rememberDepartingPermanentLocked` writes at every battlefield exit,
  additive in snapshot schema v7) is the permanent's mana value as it last
  existed: a copy effect's cost while it was a copy, and zero face down
  (CR 708.2a). That is how Food Chain reads "the exiled creature's mana value"
  after the creature has left.

### Decision 54: the planner never pays it, and the bot prices it

The auto-tapper refuses a mana ability with the component in all three of its
pickers (`autoTapAbilityAccepts`, `autoTapFreeOncePerTurn`,
`autoManaExileAbilityFor`): which creature to give up is a decision, the bar
the discard and exile-a-card components already fail.
`ActivationAutoTapExclusions` adds the named permanents, for the sacrifice's
#1242 reason. A sacrifice-for-mana creature named to the exile could otherwise
be cracked for the ability's mana first. Excluding one that merely taps for
mana is the weaker-than-printed direction (CR 601.2g before 601.2h would allow
it), and the player can float that mana by hand.

The enumerator offers one move per creature, out of the engine's walk and in
the sacrifice payment order (cheapest to keep first), crossed with any return
payment and never pairing a permanent with itself across components
(`permanentCostPairs`). The heuristic charges an exiled permanent
`permanentValue`, as it charges a sacrificed one. The view stamps
`exile_permanent_label` / `exile_permanent_options` on both ability views. The
client asks right after the return pick (CR 602 abilities) or first among the
permanent picks (mana abilities), through `SacrificeCostModal` with the verb
"Exile", and greys the row when the list is short.

### Cards

**The Soul Stone**, **Food Chain**, **City of Shadows** and **Altar of Bhaal //
Bone Offering**, all `full`.

### Still out of scope

- **The casting-cost form.** Lunar Hatchling's "Escape—{4}{G}{U}, Exile a land
  you control, Exile five other cards from your graveyard" has two card-shaped
  payments, and an `AlternativeCost` carries at most one.
- **A variable count.** Fabrication Foundry's "Exile one or more other
  artifacts you control with total mana value X" is an announcement, like the
  variable sacrifice (#1213).
- **Craft** (CR 702.167): "Exile a creature you control or a creature card from
  your graveyard" spans two zones in one clause.
- **Curie, Emergent Intelligence**: "another nontoken artifact creature" needs
  a nontoken field, and its effect ("becomes a copy of the exiled creature")
  needs a seam of its own.

## Amendment (2026-10-07, [#2526](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2526)): "Sacrifice a Swamp and a Forest" — a set rule on a sacrifice clause

**Sprint:** S58 — Deck requests, October batch. Tracker [#2532](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2532) (the Betor deck).
Decisions 49–54 are the amendments above; this one starts at 55. No new ADR number: the clause it extends is
this ADR's (#747), and ADR 0021 reads the same struct for a cast.

### Context

```
Jarad, Golgari Lich Lord   Sacrifice a Swamp and a Forest: Return this card from your
                           graveyard to your hand.
```

Abilities that function from the graveyard have existed since #660, so the zone was never the gap. The cost is: a
sacrifice clause is ONE predicate with a count (#747, `Min == Max == N`), and every permanent is judged against it
alone. "Two permanents of DIFFERENT kinds" is a rule about the SET — two Swamps pass a per-permanent check for "a
Swamp or a Forest" and are not what the card prints. The card shipped with a caveat for it, and the roadmap row
(`set-level-sacrifice-cost`) named the likely shape: a rule over the set, with the enumerator's "first N" turned
into a search.

### Decision 55: `TargetSpec.EachOf` — the entries, as data, beside a union predicate

A sacrifice clause may carry `EachOf []SacrificeKind`. The picks (count `Min == Max == len(EachOf)`) must be
matchable ONE-TO-ONE against the entries: every entry is filled by a distinct pick that is of that kind. The head spec's own predicate is the UNION of the entries, built by `effects.SacrificeEach`, so every
walk that lists candidates (`validateSacrificeCostLocked`, `legal.sacrificePool`, the protocol view) keeps judging
one permanent at a time and needed no new idea of "candidate".

It is DATA rather than a predicate over the picks, for the reason `Different` is (ADR 0019 amendment 2026-09-24):
three readers answer it and only one is Go. The validator and the enumerator are; the client's picker is not.
`SacrificeKind` is a subtype or a card type (`Card.HasSubtype` / `HasCardType`, so a land something turned into a
Swamp counts and a changeling is every creature type), not a `TargetClause`: a clause there would have been a
second route from `Game` to a func, which ADR 0041's closure ratchet (`closure_fields.txt`) counts and which may
only fall, for a rule that only ever asks "is it a Swamp". A matching rather than a per-entry "does some pick fit"
because a Swamp Forest fills either entry but not both (one permanent pays one sacrifice).

`effects.Register` refuses the shapes the three readers would read differently: one entry (that is `SacrificeN`),
an open or X count, a count that is not the entry count, an entry that names no subtype or card type.

### Decision 56: the enumerator searches, and prefers the card that fits fewest entries

`legal.sacrificePayments` took "the first N of the payment order", which for this clause can be two Swamps.
A clause with `EachOf` is one payment found by `game.SacrificeSetPaymentForEffect`: a backtracking walk that
tries, for each entry in turn, the candidates that fit FEWER entries first. A seat holding a Swamp, a Forest and an
Overgrown Tomb therefore pays the basics and keeps the dual, which is what a player would do and what the bot
should. No board that can fill every entry means no move (#544). It is one payment, not a choose-N expansion,
for the reason #747 gives for any N ≥ 2.

### Decision 57: the wire says which part each candidate could fill

`LegalTargetsView.each_of` (`[{label, cards}]`) rides on a sacrifice clause's `sacrifice_options` in all three
places it appears. `cards` and `min` / `max` are unchanged: the union, and `2 / 2`. A client that ignores
`each_of` still sends a legal-looking pick and the server refuses a wrong one with nothing paid.
`SacrificeCostModal` holds its confirm button until the picks fill every part, `Choose for me` fills a set that
does (the same fewest-fits preference), and a row whose board cannot fill every part greys the way a short row does.

### Cards

**Jarad, Golgari Lich Lord** loses its caveat and ships `full`.

### Still out of scope

- **A set rule that is not "one of each kind"** — Transmutation Font's "three artifact tokens with different
  names" is a rule over an attribute of the picks, not a matching against entries. It is `TargetSpec.Different`'s
  shape (#1559) on a sacrifice clause, and still waits.
- **A variable count with a set rule.** `EachOf` is a fixed count by construction.

## Amendment (2026-10-08, [#2598](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2598)): "Reveal X black cards from your hand" as a cost

**Sprint:** the issue names none (it was filed from #1807's work, S50), and none of the trackers #879–#892 covers a
reveal cost (S44's "Mana and cost components", #887, is the nearest). The active sprint, S58 — Deck requests, October
batch, is the one the commit trailer uses.
Decisions 55–57 are the amendment above; this one starts at 58. No new ADR number: the struct it extends is this
ADR's `AbilityCost`, and the either/or reveal branch it shares a walk with is ADR 0100's amendment of 2026-10-07.

### Context

```
Martyr of Bones   {1}, Reveal X black cards from your hand, Sacrifice this creature:
                  Exile up to X target cards from a single graveyard.
```

The Martyr cycle (Sands, Frost, Spores, Ashes, Bones) is the one printed family that pays a reveal to ACTIVATE.
The only reveal cost the engine had was `AdditionalCost.Reveal = RevealCost{Subtype, Behold}`, a branch of a
spell's either/or cost (ADR 0100): exactly one card, named on `cast_spell.reveal_ids`. `AbilityCost` had no reveal
component at all, so Martyr of Bones sat on the single-graveyard row's Waiting list (#1807) and the other four
could not be written.

### Decision 58: `AbilityCost.RevealCards` — the branch's walk, with a count

`game.RevealCardsCost{RevealCost, N, CountFromX, Label}` embeds the spell branch's `RevealCost`, so the candidate
walk (`RevealCostOptionsForEffect`: matching cards in the activator's hand, the source excluded) and the quality
test (`RevealCost.matches`) are written once and the validator, the view and the enumerator read the same set
(#544). `RevealCost` gained one field, `Color` ("W", "U", "B", "R", "G", read with `Card.HasColor`), which
combines with `Subtype` by AND. A cast's branch still names a creature type only: `effects.Register` refuses a
colour there.

What the ability adds is the COUNT. A fixed `N` is the printed number; `CountFromX` makes the count the X
announced with the activation (CR 602.2b), exactly as `DiscardCost.CountFromX` does (ADR 0113's 2026-10-07
amendment): `AbilityCost.DemandsX` is true for it, there is no `{X}` symbol so the mana cost is the printed one
whatever X is, X may be zero (CR 107.3a), and the effect reads the same number with `ctx.X()`. `effects.Register`
refuses it beside any other claim on the announced X (`{X}` in the mana cost, pay-X-energy, sacrifice X, tap X,
discard X), a zero fixed count, a fixed count beside `CountFromX`, an unknown colour, a clause with no `Label`, and
behold. A mana ability has no field for it (it announces no X, CR 605.3b), so that refusal is the compiler's.

### Decision 59: revealing moves nothing, so nothing is excluded and nothing is kept out of the auto-tapper

The pick rides `activate_ability.reveal_ids` (`ActivateAbilityParams.RevealIDs`). Revealing is CR 701.20: the cards
stay in the hand (CR 701.20b) and the whole table sees them (`RevealForEffect`, which marks every seat a knower and
emits `EventRevealCards`). So, unlike a discard or an exile, no other component's pick is excluded from it, the
auto-tapper has nothing to keep away from (`AbilityAutoTapExclusions` is untouched), and the cards are not recorded
on `PaidCost`. Ids sent to an ability with no reveal component are refused, as a stray `discard_ids` is. The
reveal is paid after the mana and before the sacrifices, validate-all-then-pay, so a refused activation reveals
nothing, and a revealed card is shown while the Martyr is still on the battlefield.

### Decision 60: the wire, the picker and the bot

`ActivatedAbilityView` gains `reveal_cost_n`, `reveal_cost_label`, `reveal_cost_count_from_x` and
`reveal_cost_options`. The options are the activator's hand cards, so they are stripped from every other viewer's
copy of the row (`publicActivatedAbilityRow`, placed `rowHiddenZone` in the privacy test); the rest is the printed
clause and stays public. The client reuses `DiscardCostModal` with the verb "Reveal" (the variable-count picker
"Discard X cards" opens), asked FIRST, before the discard question; the number picked is the announced X, so the X
stepper is skipped and the target picker's "up to X" ceiling reads it. The enumerator offers a bounded ladder of
reveals (the first 1, 2 and 3 matching cards in hand order — nothing leaves the hand, so there is no fuel to rank),
never the X = 0 no-op for a card that declares `XMatters`, and nothing when the hand holds no matching card. A
target count defined by that X ("up to X target cards", `TargetSpec.CountFromX` + `UpToX`) is held to each
payment's own X in the innermost loop, mirroring the engine's `xCountMismatch`, so no offered move bounces.
`reveal_ids` joins the heuristic's non-mana activation keys.

### Cards

**Martyr of Bones**, **Martyr of Sands** (three times X life), **Martyr of Spores** (+X/+X), **Martyr of Frost**
(counter unless its controller pays {X}) and **Martyr of Ashes** (X damage to each creature without flying, dealt by
the sacrificed Martyr as it last existed) — all `full`, all `XMatters`.

### Still out of scope

- **"Reveal this card from your hand" as a cost** — the forecast, augment and Tetzimoc family reveal the SOURCE, a
  different component (the card is the payment, nothing is picked) with its own timing rules.
- **A quality that is a relation, not a property** — Illuminated Folio's "Reveal two cards from your hand that
  share a color" is a rule over the set, `EachOf`'s neighbourhood (Decision 55), not a colour or a type.
- **The reveal as a cast's additional cost with a count, or on a mana ability's cost.** No printed card uses either.

## Amendment (2026-10-08, [#2697](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2697)): boast, and a limit that something can raise

### Context

Boast (CR 702.142a) is "[cost]: [effect]. Activate only if this creature attacked this turn and only once each turn."
The "Out of scope" paragraph above deferred it for want of a per-source activation count, #1213 built the count, and
`TurnTally.Attacks` already says which creatures attacked. What was left was a join of the two, and a thing to modify
the "once": Birgi, God of Storytelling prints "Creatures you control can boast twice during each of your turns rather
than once", and the Sami Whammy deck (#2190) shipped Birgi with a caveat because nothing could carry it.

### Decision 61: one bit, one gate, and a verdict that names the half

`ActivatedAbilityShape.Boast` (set by `effects.Boast` and `effects.BoastTargeting`, which also write the "Boast — "
label) is the whole keyword, for the reason `Exhaust` is: the keyword IS the rule, and a card file that spelled out
"attacked this turn" and "once each turn" would be writing a rule the engine enforces in three places.
`Game.BoastBlockLocked` (`game/boast.go`) is the one gate and returns `BoastClear`, `BoastNotAttacked` or
`BoastSpent`. `ActivateCatalogAbility` refuses with `ErrBoastNotAttacked` or `ErrBoastSpent` after the exhaust gate
and before the printed condition, so nothing is paid; `internal/legal` does not enumerate the move; the view stamps
`boast_blocked` (`"not_attacked"` | `"used"`). It is NOT a `Condition`: a condition greys a row with one generic
sentence, and the halves recover differently (the creature can still attack this turn; a spent boast waits for the
next one), so the client says which. The count is the announcement, written at the announce on the one path that pays
for an activation, so a countered or fizzled boast is spent and a second one cannot be announced above it.

### Decision 62: the limit is a modifier, and the largest wins

`CardDef.BoastLimits` (`game.BoastLimit{Label, Limit, Applies, ActiveWhen}`, built with
`effects.YourCreaturesBoastTimes`) is read from the battlefield through `Game.BoastLimitFor(boaster)` at the moment a
boast is announced, announced-time reading being the duration: nothing is stored, so Birgi leaving takes the limit
with her and a creature that has boasted twice is simply spent. The limit is a MAXIMUM over the applicable entries
and not a sum, because the text is "twice rather than once" — a replacement of the number, so two Birgis make two.
`Applies` receives the boasting creature and the permanent granting the limit; Birgi's checks "a creature you control"
and "during your turn". `Register` panics on a limit below two (the printed one is already one), on a nil `Applies`
(it would reach every creature at the table) and on a blank label. The count is per boast ability, as the activation
tally keys it (object plus label); a creature with two boast abilities may use each once.

### Decision 63: the activation is announced as a boast, and priced as one

`Event.Boast` is stamped on `EventActivateAbility` at the announcement (Frenzied Raider's "whenever you activate a
boast ability": the bit is read there because a `SacrificeSelf` cost has ended the object by the time a watcher
runs), and `AbilityCostSubject.Boast` lets a board cost modifier price boast abilities only — Dragonkin Berserker's
"Boast abilities you activate cost {1} less to activate for each Dragon you control", through the new
`effects.ActivationCostsLessEach` and `ABoastAbilityCost` / `ActivatedByTheModifiersController`. The snapshot gains
`events[].boast` (additive under v7, omitted when false).

### Cards

Birgi (the caveat cleared), Varragoth, Broadside Bombardiers, Eradicator Valkyrie (a caveat: hexproof from
planeswalkers), Dragonkin Berserker, Fearless Liberator, Usher of the Fallen, Fearless Pup, Duskwielder, Draugr
Recruiter, Horizon Seeker, Tuskeri Firewalker, Frenzied Raider, Axgard Braggart and Battershield Warrior. The roadmap
row is `boast`.

### Still out of scope

- **Sigurd, Jarl of Ravensthorpe, Baron Helmut Zemo, Arni Brokenbrow** — each needs something that is not boast (a
  put-or-remove lore counter and a trigger on lore counters; copying a variable set of exiled cards; a resolution-time
  "you may" on an activated ability).
- **Goldmaw Champion, Hagi Mob** — no blocker; left for a later slice of the same keyword.
- **Besieged Viking Village** — not Commander-legal; its "all creatures have 'Boast — …'" needs an ability grant
  carrying the bit, which the grant path would pick up for free once the card is wanted.

## Amendment (2026-10-15, [#3778](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3778)): the equip bit on an activation's cost query

A board cost modifier could price activations (`CostModifier.Activations`,
#1184) and read their announced targets (`ReadsTargets`, #1296), and it
could tell an exhaust or a boast ability from the rest by a bit on
`game.AbilityCostSubject`. It could not tell an equip ability, so
"Equip abilities you activate that target this creature cost {2} less to
activate" (Helitrooper) had nothing to read but the label.

`AbilityCostSubject.Equip` is that bit, copied from
`ActivatedAbilityShape.Equip` by `abilityCostQueryLocked`, the one
builder the activation, `internal/legal` and the view all price through.
`ActivatedAbilityShape.Equip` is still set by `effects.EquipAbility` and
by no card file, so the bit means exactly "a CR 702.6 equip ability".
The mana-ability query never sets it.

Card side (`effects/cost_modifier.go`): `AnEquipAbilityCost()`,
`YouActivate()` (the activator is the modifier source's controller) and
`ThatTargetThisPermanent()` (one announced target is the modifier's
source), composed as `EquipAbilitiesYouActivateCostLess(n, label)` and
`EquipAbilitiesThatTargetThisCostLess(n, label)`. The second sets
`ReadsTargets`, so `AbilityPriceReadsTargetsForEffect` answers true with
it on the battlefield and the enumerator and the view price each target
on its own: a seat with one land and a {3} equip is offered the equip
onto Helitrooper and not onto anything else. A reduction takes generic
mana only (CR 118.7a), so Fervent Champion's {3} off a {3} equip is free
and off an equip with coloured symbols leaves them.

Cards (Full): Helitrooper, Dwarven Mauler, Fervent Champion, Bureau
Headmaster, Cloud, Planet's Champion.

Not covered: Bladehold War-Whip's "of other Equipment" (needs the
ability's source compared with the modifier's, one predicate), Strong
Back's Aura half (a cast modifier over targets), Nahiri, Storm of Stone
and Fighter Class, Éowyn, Lady of Rohan. None needs another engine
field.

## Amendment (2026-10-15, [#3779](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3779)): "the first activated ability you activate … that targets a creature you control"

Professor Hojo's "The first activated ability you activate during your turn that targets a creature you control costs
{2} less to activate" needs two things the activation path did not have: a record of what the turn's activations have
already targeted, and a way for an activation-pricing modifier to read it beside the targets it was handed.

### Decision 64: a per-player record of activations that targeted the activator's own creature

`ActivationTally` gains `OwnCreatureTargeted map[string]int`, keyed by the activating player's ID. It counts the
activations this turn whose announced targets included a creature on the battlefield controlled by that player, at most
one per activation however many of their creatures it names. It sits beside `Turn` rather than inside it because `Turn`
is keyed by object and ability label and summed by prefix, and a player-keyed entry would be swept into every prefix
sum. `resetActivationTurnTallyLocked` empties it on the turn advance; `cloneActivationTally` copies it.

It is written by `noteOwnCreatureTargetedLocked`, at the announce, on both activation paths that put an ability on the
stack (the catalog path in `activated.go`, beside `noteAbilityActivationLocked`, and the manual sandbox announce in
`mutations.go`). The write is at the announce for the reason the rest of the tally is: a countered or fizzled
activation was still made, and a refused one never reaches the line, so it does not spend the discount. The creature's
controller is read as the activation is announced. `Game.OwnCreatureTargetedActivationsThisTurn(player)` is the reader.

The cost side needs no new engine type: an activation modifier that sets `ReadsTargets` already receives the announced
targets (ADR 0048 addendum §13), so `effects.ActivationCostsLessIfItTargets` (the activation twin of
`CostsLessIfItTargets`), `YouActivate`, `ActivatedDuringYourTurn` and
`TheFirstOwnCreatureTargetingActivationThisTurn` compose into the clause. Because the modifier reads targets, the
enumerator and the ability view already price each legal target on its own (`AbilityPriceReadsTargetsForEffect`), so a
bot and the client see the discounted price on the right targets only.

### Snapshot

`activations.own_creature_targeted` is additive under v9: absent in an older file it reads as no activations, and a
binary that drops it restarts the turn's record at zero, which can offer the discount a second time in the one turn that
straddles the downgrade.

### Cards

Professor Hojo (Full).

## Amendment (2026-10-15, [#3845](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3845)): "Mill a card" as a cost

The Warring Triad's "{T}, Mill a card: Target player adds one mana of any color" and Millikin's "{T}, Mill a card: Add
{C}" had no cost component to be built from. Millikin worked around it with the two slots a mana ability did have, a
`Condition` gating on a non-empty library and a `Rider` that milled after the mana landed. The Triad could not (its ability
targets, so it is not a mana ability, CR 605.1a), and shipped without the ability.

### Decision 65: `AbilityCost.Mill` and `ManaAbilityCost.Mill`, one count, paid last through the mill door

`game.AbilityCost.Mill int` (CR 701.17a) is "Mill N cards"; `ManaAbilityShape.MillCost` and
`effects.ManaAbilityCost.Mill` are the same component on a mana ability. Zero means no such component. A cost with a
count and nothing to choose, so it rides no params field and no wire pick, exactly as `ExileFromLibraryTop` (ADR 0109
§7) does. Built with `effects.MillCardsCost(n)` (named so because `MillCards` is the effect primitive) and composed
with `Plus`.

It is not an exile. `ExileFromLibraryTop` is a plain CR 406 move; a mill is a keyword action, so the payer is
`payMillCostLocked`, which calls `MillNForEffect`, the one mill door. The CR 614 window on the amount (Bruvac the
Grandiloquent) and on each card (Rest in Peace, Leyline of the Void) therefore applies, "whenever you mill" payoffs see
one `EventMill` per card, and a milled commander is offered the command zone once it has landed (CR 903.9a). A card a
replacement sent to exile is still a card that left the library, so the cost is paid. Nothing is recorded on
`PaidCost`: no card reads "the milled card" yet (Charmed Pendant would, and is not in the catalog).

### Decision 66: validated with the other components, paid last, and an empty library is not an offer

CR 701.17b makes a cost that mills more cards than the library holds one that can't be paid (CR 118.3), so
`MillCostShortfall` (`game/library_cost.go`) is checked in `activateCatalogAbilityLocked` and `ActivateManaAbility`
with the rest of the validation, before anything is tapped or paid, and answers `ErrCantPayLibraryCost`. CR 601.2h pays
a cost that moves objects from the library to a public zone after every other cost, so the mill is the last payment on
both paths; on a mana ability the mana still lands in the pool afterwards and the graveyard-arrival triggers wait for the
state-check pass on the way out (CR 605.3a, 605.3b).

The same predicate is read by the three places that decide whether an ability is on offer: the legal-move enumerator (an
activated move and a mana move are not emitted, so a bot is never offered one, #544), the view (`mill_cost`, plus
`cant_activate` carrying the engine's own refusal text on an activated row and on a mana row, which is what greys the
row), and the auto-tapper. The auto-tapper never plans a mana ability with a mill cost: milling a library to pay for a
spell is the player's call, which the opaque `Rider` it replaces did by accident. A library is public in size, so the
refusal is `rowPublic` in the ability-row privacy table.

A replacement that must be ordered (two amount replacements, CR 616.1) can park a prompt inside the payment. The ability is
already paid for and the mill finishes when the prompt is answered, as it would for the same replacements meeting a mill
inside an effect. This is the same posture Millikin's rider had.

`effects.Register` refuses a negative mill count on either ability kind and a mill beside an exile of the top, which no
printed card has: the exile reads its cards at announce and the library would have to hold both counts.

### Cards

The Warring Triad (Full: `Plus(TapCost(), MillCardsCost(1))`, a player target, and an `AddMana` of any color whose pick
goes to the target player) and Millikin (Full, now on the real cost).

The Triad's layer-cache note was stale and is corrected: a card reaching a graveyard from outside the battlefield bumps
the layer version unconditionally (`layerVersionBump`, #1117), so the eighth card, including the one this ability mills,
wakes it at once.

### Still out of scope

Deranged Assistant, Manakin and Millikin, Charmed Pendant, Sinister Concoction and Rot Farm Skeleton print a mill cost
and are not in the catalog; each is a card on this component (Charmed Pendant additionally needs the milled card
recorded on `PaidCost`). The bot's `MoveCost` carries no mill price, so a policy sees a mill-paid move as free; the only
catalog cards that use the component are mana, which the heuristic does not weigh by cost.

## Amendment 2026-10-15 (#3849): the milled card on `PaidCost`, and the five cards

`PaidCost.Milled` (`[]uuid.UUID`, `json:"milled,omitempty"`) records the cards a `Mill` component put into the payer's
graveyard, in the order they came off the top. Both payers fill it: `ActivateCatalogAbility` and `ActivateManaAbility`
take the cards `payMillCostLocked` now returns (the moved cards, wherever they ended up). Every
card the mill took from the library is in it, through `MillToZoneThenMovedForEffect` (#3847): a card Rest in Peace
exiled is still one (CR 701.17c finds the milled card in whatever public zone it went to). A leg parked on a CR 616
ordering prompt is not, and reads as "nothing milled", the weaker-than-printed direction. It is cloned with the
record and counts toward `IsZero`.

The first reader is Charmed Pendant's `ProducedForPaid`: one mana per coloured symbol of the milled card's mana cost. A
hybrid symbol of two colours is a pipe pick, a Phyrexian or two-brid symbol is its one colour, generic, `{C}` and `{X}`
add nothing.

Cards: Deranged Assistant, Manakin and Millikin, Sinister Concoction, Rot Farm Skeleton (a graveyard-zone sorcery-speed
return beside a `can't block` self-restriction) and Charmed Pendant, all Full.

Still out of scope, unchanged: the bot's `MoveCost` carries no mill price, so a policy sees a mill-paid move as free.
Sinister Concoction and Rot Farm Skeleton are the first non-mana users, so the bot may pay a library for them without
weighing it.

## Amendment 2026-10-16 ([#3940](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3940)): "with different names" on a sacrifice clause

Transmutation Font's "{3}, {T}, Sacrifice three artifact tokens with different names" is a rule over an attribute of the
picks, which #2526's `EachOf` (one pick per printed kind) cannot say. It is the target clause's set rule instead:
`TargetSpec.Different` (ADR 0019's amendment of 2026-09-24), a key no two picks may share, carried on the sacrifice
clause and built with `effects.SacrificeNDifferent(n, label, EachDifferentName(), preds…)`. The field already hangs off
`TargetSpec`, so no new route from `Game` to a func is added (ADR 0041).

The four readers of a sacrifice clause each read it. `validateSacrificeCostLocked` refuses a payment in which two picks
share a key, naming the rule. `legal.sacrificePayments` takes one payment from `game.SacrificeDifferentPaymentForEffect`,
the first permanent of each key in the shared payment order, instead of "the first N" (permanents with one key are
interchangeable under the rule, so the earliest in payment order is the one to lose). The view ships each option's key
under `different` on `sacrifice_options`, the target picker's own field, and `SacrificeCostModal` greys an option whose
key is already picked, holds Confirm until the picks differ, and its "Choose for me" takes the first of each key, as the
enumerator does. The ability row's shortfall counts keys, not options.

A cost reads the rule strictly, where a target clause reads it leniently. CR 201.2b: objects "have different names only
if each of them has at least one name". A permanent the key can't be read from (a face-down permanent has no name) is
therefore no candidate: `SacrificeCostCandidatesForEffect` drops it from every walk and the validator refuses it. The
target clause's lenient reading (a pick with no key conflicts with nothing) is unchanged.

`effects.Register` allows the rule on an activated ability's sacrifice clause only, at a fixed count of two or more, and
not beside `EachOf`. A mana ability, a cast's additional cost (whose payability check counts candidates) and an optional
or alternative cost each have payers or offer checks of their own that this change does not teach, so they refuse it
until a printed card needs it there. Transmutation Font ships Full.

## Amendment 2026-10-19 ([#4062](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4062)): "Activate only during your turn, before attackers are declared"

About thirty Commander-legal cards (Diaochan, Artful Beauty and the Portal Three Kingdoms creatures) print this window,
and Nettling Imp, Norritt and Arcum's Whistle print variants of it. It is an activation condition (CR 602.1b), and the one
fact it needed already existed.

1. **The fact is the turn tally's step count.** `Game.DeclareAttackersHasBegunThisTurnForEffect` reads
   `TurnTally.StepsBegun[StepDeclareAttackers] > 0`. `noteStepBegunLocked` stamps that count as a step really begins (a
   step the turn does not have, or one a replacement cancelled, is never counted), the snapshot already carries it,
   `derivePrePlanOrdinalsLocked` rebuilds it for a restore point older than the turn plan, and every turn change empties
   it. No new state, no snapshot change.
2. **First combat, not each combat.** Diaochan's ruling: "If a turn has multiple combat phases, the ability can only be
   activated before the beginning of the declare attackers step of the first combat phase in that turn." The first
   declare attackers step to begin is the first combat's, so once any has begun the window is shut for the rest of the
   turn, an extra combat's included. A turn whose combat is skipped never begins the step, and the window stays open all
   turn, which is what the rule says. The beginning of combat step is still inside the window.
3. **Builders.** `effects.BeforeAttackersAreDeclared()` (the fact alone, for Arcum's Whistle and Norritt, which name no
   turn), `DuringYourTurnBeforeAttackersAreDeclared()` (`AllConditions(DuringYourTurn(), …)`, the printed pair) and
   `DuringAnOpponentsTurnBeforeAttackersAreDeclared()` (Nettling Imp). The view's `condition_unmet` and the legal
   enumerator read the same closure, so the ability greys out when the window shuts and a bot never offers it.
4. **Cast restrictions use the same fact.** Siren's Call's `CastCondition` calls the same method. Master Warcraft's
   "cast only before attackers are declared" needs the window too, but its effect (the spell's controller declares every
   attack and block) is a seam of its own, #4154.

Cards: Alaborn Veteran, Apprentice Sorcerer, Capricious Sorcerer, Cao Cao Lord of Wei, Coastal Wizard, Cunning Advisor,
Diaochan, Fire Bowman, Goblin Firestarter, Hua Tuo, King's Assassin, Lady Sun, Loyal Retainers, Lu Su, Norwood Priestess,
Pang Tong, Shu Farmer, Steam Catapult, Stern Marshal, Stone Catapult, Talas Researcher, Temple Elder, Wu Longbowman,
Xiahou Dun, Xun Yu and Zhuge Jin (all Full), and the forced-attack family (Nettling Imp, Norritt, Arcum's Whistle,
Siren's Call; `forced_attack_helpers.go`).

## Amendment 2026-10-19 ([#3971](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3971)): an ability that moves a card to or from a library is not a mana ability

**Why it lands here.** Decisions 65 and 66 put "Mill a card" on `ManaAbilityCost` so Millikin could stay a mana ability, and #3849 did the same for Deranged Assistant, Manakin and Millikin and Charmed Pendant. Chromatic Sphere ran "Draw a card" as a mana ability's rider. None of that checked CR 605.1a, which ADR 0118's 2026-10-16 amendment (#3943) then did, when it built the printed-text classifier. This amendment reverses the *shape* decision 65 made for those five cards and leaves the *component* alone.

**The rule.** CR 605.1a (September 25, 2026): an activated ability is a mana ability only if it doesn't require a target, could add mana when it resolves, is not a loyalty ability, "and its cost and effect don't move any card to or from a library". A mill moves the top card of a library to the graveyard; a draw moves it to the hand. So `{T}, Mill a card: Add {C}` and `{1}, {T}, Sacrifice this artifact: Add one mana of any color. Draw a card` are ordinary activated abilities. The owner's recommendation on the issue (2026-10-16) was to follow the pinned rules.

### Decision 67: the five cards are `Activated`, with `AddMana` on resolution

Millikin, Manakin and Millikin, Deranged Assistant, Charmed Pendant and Chromatic Sphere declare `Spec.Activated`, not `ManaAbilities`. What follows from CR 602, which a mana ability skipped:

- **The stack.** The cost is paid at announce (CR 602.2b): the tap, the mana, the sacrifice and the mill (still last, CR 601.2h). The ability goes on the stack, an opponent may respond, it can be countered (Stifle), and the mana is added on resolution through `AddMana` (CR 106.4, and the CR 106.12b window). Chromatic Sphere sacrifices itself as a cost, so a response cannot save it; it adds the colour (a pick, since the pipe slot asks) and then draws, in the printed order, and the draw waits for the pick (CR 608.2c, the `Do` step walk).
- **CR 605.3a no longer applies.** They cannot be activated in the middle of paying a cost, so a cast no longer reaches into them. The auto-tapper plans only `ManaAbilities`, so it never taps these either. That is unchanged in effect: the mill and the sacrifice-and-draw were already outside its plans.
- **Charmed Pendant.** `AbilityCost.Mill` already records the milled card on `PaidCost.Milled` for an activated ability (decision 65's #3849 amendment), and the stack item carries the record, so the effect reads `Context.Paid().Milled` on resolution instead of a `ProducedForPaid` callback. It sees the card wherever it now is (CR 701.17c). A card the effect cannot find adds nothing.
- **Deck purposes** read `Purpose.Answers` (ADR 0142): each row declares `AnswerValue` (Chromatic Sphere also `Draws: 1`).

`ManaAbilityCost.Mill` and `ManaAbilityShape.MillCost` (decision 65's mana-ability half) stay for now but have no catalogued user, and by CR 605.1a can have none: a mana ability whose cost mills is not a mana ability. Removing them, with the `mana_abilities[i].mill_cost` wire field and the enumerator, view and auto-tapper reads, is its own change, filed as a tech-debt issue. `ProducedForPaid` stays (Black Mana Battery, Bottomless Vault and Food Chain use it). `samiDrawRider` and `samiAnyColorManaThenDraw` had no other user and are deleted.

### The guard that finds the next one

`knownManaAbilityDisagreements` (`cards/coverage/mana_ability_text_test.go`) no longer pins the five. `TestManaAbilityTextAgreesWithTheCatalog` fails on any catalogued card whose `ManaAbilities` row the printed text says is not one, so a card written the old way fails CI. `TestLibraryMovingManaCardsAreNotManaAbilities` pins the five as `Activated` with no `ManaAbilities`.

### Snapshot impact

None to the schema. A mana ability never waits on the stack, so no restore point holds a pending one of the old shape. A stack item names its catalog row (`Activated` index 0); the five cards had no `Activated` row before, so none exists in an old restore point.

### Tests

`cards/effects/mill_cost_cards_test.go`, `batch11_test.go`, `mill_cost_test.go`, `sami_b_test.go`: each card activates, stacks (the pool is empty on the stack), resolves into the pool, mills or draws, refuses an empty library with `ErrCantPayLibraryCost` and a summoning-sick creature, and is never auto-tapped; Charmed Pendant counts coloured symbols, adds nothing for a colourless or costless card, and counts a card Rest in Peace exiled.

### Back-out

Put `ManaAbilities: []ManaAbility{...}` back on Millikin: `TestLibraryMovingManaCardsAreNotManaAbilities` and `TestManaAbilityTextAgreesWithTheCatalog` fail.

## Amendment 2026-10-19 ([#4180](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4180)): a skipped combat closes the "before attackers are declared" window

The #4062 amendment above (point 2) left the window open for a whole turn whose combat phase is skipped, reading "a
turn whose combat is skipped never begins the step". That was wrong. CR 506.8a ties "only before attackers are
declared" to the beginning of the declare attackers step, and CR 506.8e says: "If the stated point doesn't exist
because the relevant combat phase has been skipped, the spell may be cast only before the precombat main phase ends."
CR 506.8g applies 506.8 and 506.8a-f to abilities with a combat timing restriction as well, so the activation windows
(Diaochan and the Portal Three Kingdoms creatures, Arcum's Whistle, Norritt, Nettling Imp) close the same way as the
cast windows (Siren's Call, Master Warcraft).

1. **One fact.** `Game.BeforeAttackersWindowClosedForEffect` (`game/turn_plan.go`) is the whole of it: closed when a
   declare attackers step has begun this turn (the tally fact `DeclareAttackersHasBegunThisTurnForEffect` the #4062
   amendment added, which stays as its first half), or when a second main phase or the ending phase has begun with no
   declare attackers step behind it (read off `TurnTally.PhasesBegun`, which snapshots already carry and
   `derivePrePlanOrdinalsLocked` rebuilds), or when the cursor is in the postcombat main or ending phase (for a restore
   point or a test that set the cursor by hand). A main phase after the first always follows a combat phase, so
   reaching one without a declare attackers step means that combat was skipped. No new state, no snapshot change.
2. **An added combat does not reopen it.** CR 506.8d reads the first combat phase, and the first one was the skipped
   one; the phase tally keeps the closure after the cursor re-enters a combat phase.
3. **Callers.** `effects.BeforeAttackersAreDeclared` (and so the `DuringYourTurn…` and `DuringAnOpponentsTurn…` pairs),
   Siren's Call's `CastCondition` and Master Warcraft's `CastCondition` all call it. Master Warcraft's own copy of the
   skipped-combat rule is gone, so there is one source of truth.
4. **"Before blockers" is a different point.** Berserker's Frenzy ("before combat or during combat before blockers
   are declared", CR 506.8b, 506.8c) reads the cursor, not this fact: before the declare blockers step of the combat in
   progress, any combat phase of the turn, and the precombat main phase of a skipped combat.

## Amendment 2026-10-20 ([#4175](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4175)): the mana-ability mill cost is removed

The 2026-10-19 amendment (#3971) left `ManaAbilityCost.Mill` and `ManaAbilityShape.MillCost` in place because nothing
catalogued used them, and noted that by CR 605.1a (the September 25, 2026 edition, as that amendment quotes it) a mana
ability whose cost mills is not a mana ability, so they can have no legal user. They are removed.

Decision 65 stands for `AbilityCost.Mill`; its "and `ManaAbilityCost.Mill`" half, and the 2026-10-15 text that gave the
wire `mana_abilities[i].mill_cost`, are withdrawn:

- **Gone:** `effects.ManaAbilityCost.Mill` and its negative-count check in `effects.Register`; `game.ManaAbilityShape.MillCost`
  and every reader (the payer in `ActivateManaAbility`, the auto-tapper's three predicates, `land_mana_each`, the
  enumerator's gate and `withMill` on mana moves, the view's shortfall stamp); `ManaAbilityView.MillCost`
  (`mana_abilities[i].mill_cost`) and the client's type and rider text.
- **Kept:** `AbilityCost.Mill`, `MillCostShortfall`, `payMillCostLocked`, `PaidCost.Milled`,
  `activated_abilities[i].mill_cost`, `Move.Cost.Mill` and the heuristic's mill pricing, all of which activated abilities use.
- **Wire:** the field was `omitempty` and no catalogued card ever set it on a mana row after #3971, so no frame carries it.
  The client reads it nowhere else, so an old or new client tolerates its absence. `docs/protocol.md` is updated.
- **Snapshot impact:** none. A restore point stores a card's mana-ability count, never the shape
  (`cardSnapshot.ManaAbilityCount`; the shapes are rebuilt from the catalog), so no persisted field is removed.

## Amendment 2026-10-29 ([#4475](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4475)): "you may pay {0} rather than pay the equip cost", an alternative cost as a derived row

Kíli the Resourceful prints "As long as you have an enduring story, you may pay {0} rather than pay the
equip cost of the first equip ability you activate each turn." That is a CR 118.9 alternative cost on an
activated ability. The S22 `AlternativeCost` machinery is a cast-time clause that only spells reach, and
Heart of Kiran's "rather than pay its crew cost" was a second row on the card itself (#625). Kíli's
alternative applies to other permanents' equip abilities, so it can be neither of those.

**The choice is a derived row.** While the alternative is open to a player, each equip ability of a
permanent they may activate it on has a *twin* row (`game/equip_cost_alternative.go`). The twin is the
mirrored row with the alternative as its whole cost (CR 118.9: it replaces the cost, non-mana parts too)
and a label that says so. Everything else is the mirrored row's: its target clause, timing, gates and
origin. So "Equip legendary creature {3}" paid with {0} still equips only a legendary creature, and the
player who wants to pay the printed cost still can. Increases and reductions still apply to the twin's
cost (CR 601.2f through 602.2b), because its mana component is "{0}", not empty.

**Addressing.** A twin's index is `AltEquipIndexBase` (1 << 20) plus the mirrored row's index, and its ref
is `alt-equip:` plus the mirrored row's ref. Every reader that already sends a row's index and ref back
(the client's menus, the legal enumerator, a bot's move) therefore sends a twin's back unchanged, and
`activateCatalogAbilityLocked` decodes it before the ref check. A twin index with a plain ref, or a
plain index with a twin ref, is refused as stale. A twin named while no alternative is open is refused
with `ErrAlternativeCostUnavailable`, before anything is paid. A parked announcement (the CR 903.9 and
opponent's-choice resumes) keeps the twin's index and ref, so the resume decodes the same twin. The stack
item names the mirrored row (ADR 0041 P9). How the cost was paid is not part of the item.

**"The first equip ability you activate each turn"** is `PlayerTurnTally.EquipActivations`, bumped at the
announce of every equip activation, either row, whether or not it resolves. It is additive within schema
9 and is emptied with the rest of the turn tally. Activating the printed row first spends the
alternative for the turn.

**Declaring it.** `effects.Spec.EquipCostAlternatives` / `game.CardDef.EquipCostAlternatives`, read
through `CatalogEquipCostAlternatives` from the battlefield, as attack taxes are. Each entry has a
`Label`, a `Cost`, `FirstEachTurn` and a `Condition` on its controller. Nothing is stored on the Game, so
the closure census does not move.

**Readers.** The view (`viewOfActivatedAbilities`) and the enumerator (`abilityMovesForSource`) both ask
`Game.EquipTwinsLocked` and append the twins after the permanent's own rows. The client needs no change:
a twin is an ordinary row with its own index, ref, label and `mana_cost`.

**Back-outs.** Making `EquipCostAlternativeLocked` ignore `FirstEachTurn`, or dropping the
`EquipActivations` bump, fails `TestHobKiliPaysZeroForTheFirstEquipEachTurn` and
`TestHobKiliAPaidEquipFirstSpendsTheAlternative`; building the activated twin from another equip row than
the one it mirrors fails `TestHobKiliTwinKeepsTheRowsTargets`; dropping the twins from the enumerator fails
`TestHobKiliTwinIsOfferedToTheEnumerator`.

## Amendment 2026-10-29 ([#4527](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4527)): power-up, a coloured reduction by the source's mana cost, and a "{0} rather than" alternative

### Context

Marvel Super Heroes and its Commander deck print power-up on about 37 cards (#4455). CR 702.193 reads:

> 702.193a Power-up is a keyword that adds additional rules to the activated ability that follows it. "Power-up —
> [Cost]: [Effect]" means "[Cost]: [Effect]. If this permanent entered this turn, this ability's cost is reduced by
> this permanent's mana cost. Activate this ability only once."
>
> 702.193b Generic mana in the permanent's mana cost reduces generic mana in the cost to activate its power-up
> ability. Colored and colorless mana in the permanent's mana cost reduces mana of the same type, and any excess
> reduces that much generic mana. (See rule 118.7.)

Exhaust (Decision 61's sibling, #1181) already had "activate only once" per object, and the CR 601.2f pass already
priced activations. Three things were missing: a reduction that takes coloured symbols (every reduction so far was
generic only, ADR 0048 addendum §3), a reduction keyed to "entered this turn", and a way for another card to replace
a power-up's cost ("You may pay {0} rather than pay the power-up cost of the first power-up ability you activate
during each of your turns", Advancing the Spirit).

### Decision 68: one bit, read where exhaust is read

`ActivatedAbilityShape.PowerUp`, set by `effects.PowerUp` (which writes the "Power-up — " label), is the whole
keyword. "Activate this ability only once" is `Game.PowerUpUsed` (`game/power_up.go`). It reads the exhaust
activation record (`Activations.Ever`, per object epoch and printed label, written at the announce), so:

- a flickered creature is a new object and may power up again (CR 400.7), and a copy has its own;
- a countered or fizzled power-up has been activated;
- the record is already in the snapshot, so a restore keeps a used power-up used.

It is its own reader rather than `Exhaust`, because an exhaust permission (Elvish Refueler's "as though they
haven't been activated") is not a power-up permission, and the client names the keyword. `ActivateCatalogAbility`
refuses with `ErrPowerUpUsed` beside the exhaust gate, before anything is paid; `internal/legal` drops the move; the
view stamps `power_up_used`, and the client greys the row with `L.powerUpUsed`. `Register` panics when a label
prints "Power-up —" without the bit, the bit without the label, two power-up rows share a label, a power-up row is
also a loyalty, equip, cycling, exhaust or boast row, or its cost has no mana.

### Decision 69: the reduction is in the CR 601.2f pass, and takes coloured symbols

While the source entered the battlefield this turn (`TurnTally.Entered`, the per-object entry tally), a power-up
activation's cost is reduced by the source's mana cost (`Card.ManaCost`, so a transformed back face or a face-down
permanent has none). It is taken in `applyCostModifiersLocked` with the other reductions, so the payment, the
legal-move enumerator and the view's `charged_mana_cost` read one price. `reduceByManaCost` follows CR 702.193b and
118.7: generic reduces generic (118.7a); a coloured or colourless symbol removes one requirement that mana of its
type pays, an exact single-colour requirement before a hybrid one, and reduces one generic when none is left
(118.7b–d); a Phyrexian symbol is its colour (118.7f); snow is generic (118.7g); {X} in the mana cost is 0. For a
hybrid symbol the payer chooses a half (118.7e): the engine chooses the half that removes a coloured requirement
when one matches, and otherwise reduces generic mana (N for a {N/C} symbol). What is left floors at {0}, and a
remainder may come off the mana announced for {X} as any generic reduction does (#2701). Within the reductions the
order cannot change the result: each component floors at zero and a coloured symbol's excess only reduces generic.

This narrows ADR 0048 addendum §3 ("a reduction spends generic mana and nothing else") by one named exception. Board
and self modifiers are still generic only; `CostModifier.Unit` is still an increase's shape.

### Decision 70: a "{0} rather than" alternative on an activation is taken for the player

`game.CostZeroAlternative` is a fourth `CostModifierKind`, appended so no existing value moves. While its
`AppliesTo` holds, the CR 601.2f pass starts from {0} instead of the printed cost (CR 118.9, step 1), and increases
and reductions still apply (CR 118.9d through 602.2b). Advancing the Spirit declares it with
`effects.PayZeroRatherThanThePowerUpCost`: a power-up ability, activated by the modifier's controller during their
turn, while `PlayerTurnTally.PowerUpActivations` (bumped at every power-up announce, additive within schema 9) is
zero.

Unlike Kíli's equip alternative (the 2026-10-29 #4475 amendment above), there is no twin row: the engine takes the
alternative without asking. Declining can never help the player. {0} is no more than any cost in every component,
the pass is monotone, and "the first power-up you activate" is spent by the first activation whichever cost it
paid. A second row would offer a choice that is always worse. The one exception is a cost with {X}: taking the
alternative would hold X to 0 (CR 107.3b, through 602.2b), so a zero alternative is never applied to a cost with
{X}, and Stature, Size Shifter pays its printed cost. `Register` refuses the kind in a spell's or an ability's own
slot, without `Activations`, or with an `Amount`.

### Decision 71: a card can read the bit

`AbilityCostSubject.PowerUp` lets a board modifier price power-up abilities ("Power-up abilities of other creatures
you control cost {3} less to activate", Hulk, Gamma Goliath, through `APowerUpAbilityCost` and
`OfAnotherCreatureYouControl`), and `Event.PowerUp` is stamped on `EventActivateAbility` at the announce (Marvel
Boy, Noh-Varr's "whenever you activate a power-up ability", through `APowerUpAbility`). The snapshot gains
`events[].power_up` and the turn tally's `powerUpActivations`, both additive under v9 and omitted when zero.

### Cards

Brave Brawler, Hulk, Gamma Goliath and Advancing the Spirit, all Full. The roadmap row is `power-up`.

### Still out of scope

- **Wonder Man, Hollywood Hero** ("Each power-up ability of permanents you control can be activated an additional
  time") needs a limit on `PowerUpUsed`, as Birgi's `BoastLimits` is for boast.
- **Kang the Conqueror** ("During that turn, power-up abilities can't be activated") needs an extra-turn-scoped ban
  that reads the bit; `ActivationGateLocked` is the place.
- **Quinjet Technician** ("Spend this mana only to activate power-up abilities") needs a spend restriction keyed to
  the bit.
- The other power-up cards are card work on this seam.

### Tests and back-outs

`game/power_up_test.go` (once only, a flicker refreshes it, reduced only the turn it entered, no bit no rule, the
reduction table, the reduction reaching X, a snapshot round trip, the event bit and count, the zero alternative and
X), `effects/power_up_cards_test.go` (the three cards), `legal/power_up_test.go` and
`protocol/power_up_view_test.go`, and `client/src/lib/powerUp.test.ts`. Backing out `PowerUpUsed` fails the once
tests in all four Go packages; reducing whether or not the source entered fails
`TestThePowerUpCostIsReducedOnlyTheTurnItEntered` and the Brawler and Hulk next-turn checks; a generic-only
reduction fails the reduction table and the Brawler and Hulk prices; dropping the `PowerUpActivations` bump fails
the Advancing the Spirit test and the event and snapshot tests; dropping the your-turn predicate or Hulk's "other
creature" predicate fails their card tests; dropping `Event.PowerUp` fails `TestAPowerUpActivationIsAnnouncedAsOne`;
letting the alternative reach an {X} cost fails `TestPowerUpZeroAlternativeReplacesTheCostButNeverAnXCost`.

## Amendment 2026-10-29 ([#4571](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4571)): three more rules on the power-up bit

The amendment above left three small additions to the power-up seam as "out of scope". All three read the one bit
(`ActivatedAbilityShape.PowerUp`) in the place the rule already lives, so none adds a gate; they are Decisions 72
to 74. CR text checked against the 2026-09-25 edition (CR 106.6, 101.2, 113.6, 500.7, 611.2a, 614.10a, 702.193a).

### Decision 72: "an additional time" is a static that adds to the printed once

Wonder Man, Hollywood Hero prints "Each power-up ability of permanents you control can be activated an additional
time." CR 702.193a's "Activate this ability only once" is the number it changes, so the number moved out of
`PowerUpUsed` into `Game.PowerUpLimitFor`: the printed 1, plus the `Times` of every `PowerUpExtra` (a struct of hooks
on `CardDef.PowerUpExtras`, built with `effects.YourPowerUpAbilitiesActivateAnAdditionalTime`) that a battlefield
permanent contributes and whose `Applies` reaches the ability's source. `PowerUpUsed` is now "activations recorded
>= the limit", reading the same activation record as before (per object and label, written at the announce), and it
takes the source card, not its id, because `Applies` reads the permanent's controller.

It is the shape of `BoastLimits` with two differences. The text says "an additional time", so the entries add
(two sources make three) where Birgi's "twice rather than once" takes the largest; the printed card is legendary, so
two at once needs a clone, and the choice costs nothing today. And it is read at the moment of activation and
stores nothing: when Wonder Man leaves, an ability activated twice is simply spent (two against a limit of one), and
a restore recomputes the limit from the battlefield. His own power-up is one of "each power-up ability of permanents
you control", so he can be powered up twice, and each activation the turn he entered is reduced (CR 702.193a,
"this ability's cost").

The registry refuses an entry with no `Applies` (it would reach every permanent of every player), no label, or
`Times` below 1. `CardDef.PowerUpExtras` is `defFieldInert` (a static the battlefield reads) and has an ability-row
fallback ("Power-up abilities can be activated an additional time"). Nothing is added to the snapshot.

### Decision 73: the ban is a rules effect queued with the extra turn

Kang the Conqueror's power-up ends "Take an extra turn after this one. During that turn, power-up abilities can't
be activated." That is ADR 0188 Decision 3b's shape, "During that turn, damage can't be prevented": a game-wide
`ScopedEffect` carried on the queued `ExtraTurn` (`TakeExtraTurn.DuringThatTurn`), registered with
`UntilEndOfTurnDuration` as that turn begins (CR 500.7, CR 611.2a) and swept at its cleanup step. A skipped extra turn
takes the effect with it (CR 614.10a), and the turn the ability resolved in is untouched. The new mod kind is
`cantActivatePowerUp` (`ModCantActivatePowerUp`, reader `readerRule`). It is an on-disk identity: never renamed,
never reused, and a binary from before it refuses a file that carries it (`ErrUnknownEffect`) instead of banning
nothing.

`ActivationGateLocked` is where "can't beats may" (CR 101.2) is asked of an activation, and its header already
named the extension point, "a restriction with a duration ... a third source slots into this function without
changing its signature". The ban is that source: `ActivationAbility` gained `PowerUp` (derived from the shape by
`ActivationAbilityOf`, never set by a card file), and the gate refuses a power-up ability with a `CantActivateError`
naming "Power-up abilities can't be activated — Kang the Conqueror" while `powerUpBanLocked` finds the effect, for
every player, Kang's controller included. `AnyActivationRestrictionsForEffect`, the fast negative the view and the
enumerator take before asking the gate, also reports the ban, so `internal/legal` drops the move and the view stamps
`cant_activate` with the same clause. The two call sites that built an `ActivationAbility` by hand
(`protocol/view.go`) now carry the bit.

### Decision 74: power-up-only mana is a purpose tag the payer sets

Quinjet Technician's "Spend this mana only to activate power-up abilities" (CR 106.6) is
`game.ManaRestrictPowerUp` (`"purpose:power_up"`), a purpose tag beside `ManaRestrictActivate`. A tag is matched
against `ManaSpendContext`, which gained `PowerUp bool`: true when the ability being paid for is a power-up ability,
set where the payment is built for a row (`ActivateCatalogAbility`, the enumerator's `abilitySpend`, the cost
preview). The tag matches only an activation with that bit; a cast, an unlock, a mana ability's own cost and a
payment that names no purpose all refuse it, so a context that forgot to say what it pays for makes the mana weaker
than printed, never stronger. The #2059 purpose guard (`TestRestrictedManaNamingAnObjectPropertyAlsoNamesAPurpose`)
accepts it as a purpose tag. The auto-tapper plans restricted mana for casts only (the existing rule for every
activation-only restriction, Gwenna and Boommobile among them), so the player taps the {R}{R} row first *(superseded
2026-12-24 by [ADR 0040's amendment](0040-mana-pipeline.md#amendment-2026-12-24--restricted-mana-is-planned-for-an-activated-ability-it-admits-7847):
auto-pay plans it for the abilities it admits)*. The wire
carries the tag in `mana_abilities[].restrictions` as it does the others; the client does not parse tags, so no
label changed.

### Cards

Wonder Man, Hollywood Hero, Kang the Conqueror and Quinjet Technician, all Full. `effects.powerUpAnswering` lost its
always-`AnswerPump` parameter (the three rows that counter themselves call it with three arguments) and Kang, whose
row also queues a turn, builds `PowerUp` and sets `Purpose{Answers: AnswerPump, ExtraTurns: 1}`.

### Snapshot, closure and ledger

Two additions, both additive within v9. `cantActivatePowerUp` is a new value of the existing `mods[].kind` string on
an existing record (a binary from before it refuses the file, as above). `ManaSpendContext` is stored in an assist
prompt (`pendingChoices[].assist.spend`), so its new `PowerUp` bool is a new key there, recorded in
`snapshot_shape/v9.txt`; a file written without it restores as "not a power-up", the only direction an older file can
mean, since no earlier binary could produce power-up-only mana. No `Game` route to a func is added (the new hook lives
on `CardDef`, reached through the catalog, as `BoastLimits` is), so the closure counts do not move. The effect-key
ledger takes none: the cards write no keyed body, and the mod kind is the only new on-disk identity.

### Tests and back-outs

`game/power_up_additions_test.go` (the tag's matcher table and the pool solver, the ban refusing only power-ups for
every player, the fast negative, the sweep at the turn's end, the bit on the gate identity),
`effects/power_up_additions_test.go` (the three cards: twice and not thrice, other players' permanents untouched,
his own power-up twice at the reduced price, the sum of two sources, leaving takes it back, a restore between
activations; Kang's price, counter and queued turn, the ban for everyone in the extra turn and not before or after,
a restore before the extra turn; Quinjet's {R}{R} paying a power-up and nothing else, the plain row staying
ordinary), `legal/power_up_test.go` and `protocol/power_up_view_test.go`. Backing out the limit (nothing added in
`PowerUpLimitFor`) fails the Wonder Man tests in `effects`, `legal` and `protocol`; dropping the gate's ban check fails
the Kang tests and the `game`, `legal` and `protocol` ban tests; dropping the ban from the fast negative fails those
three packages' tests; dropping `riderCtx.PowerUp` in the activation fails
`TestQuinjetTechnicianManaPaysAPowerUpAbility`; dropping the enumerator's row bit fails
`TestPowerUpOnlyManaMakesAPowerUpAbilityAMove`; matching the tag on any activation fails
`TestQuinjetTechnicianPowerUpManaPaysNothingElse` and the matcher table; dropping the bit from the view's
`ActivationAbility` fails `TestPowerUpAdditionalTimeAndBanAreProjected`; dropping `DuringThatTurn` from Kang fails his
two ban tests.

## Amendment 2026-10-30 ([#4600](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4600)): equip-only mana, a second purpose bit

Ronin, Shadow Stalker's "Spend this mana only to cast Equipment spells or activate equip abilities" needs the payer to
say that the ability being paid for is an equip ability. The source cannot say it: the spend context for an activation
is built from the source card alone (`ManaSpendForAbility`), so an Equipment's equip ability and its other abilities
(Shadowspear's "{1}: Permanents your opponents control lose hexproof and indestructible") look identical. This is
Decision 74's shape, one keyword over. CR text checked against the 2026-09-25 edition (CR 106.6, 702.6a, 702.6d, 119.4).

### Decision 75: equip-only mana is a purpose tag the payer sets

`game.ManaRestrictEquip` (`"purpose:equip"`) is a purpose tag beside `ManaRestrictPowerUp`, matched against
`ManaSpendContext.Equip`, a new bool: true when the ability being paid for is an equip ability
(`ActivatedAbilityShape.Equip`, CR 702.6a). It is set at the same three places `PowerUp` is, and for the same reason
each one builds its own context: `ActivateCatalogAbility` (`riderCtx.Equip = ab.Equip`), the legal-move enumerator
(`enumerator.rowEquip`, read by `abilitySpend`) and the `?ability=` cost preview in `lobby/http.go`. The {0} twin of an
equip ability (Decision on #4475) is a copy of the row, so it carries the bit through the enumerator unchanged. The
tag matches only an activation with the bit; a cast, an unlock, a mana ability's own cost and a payment that names no
purpose all refuse it, so a context that forgot the bit makes the mana weaker than printed, never stronger.

The "Equipment spell" half is not new: it is `ManaRestrictCast` with `ManaRestrictSubtype("Equipment")`. Ronin's clause
is the two halves joined by `ManaRestrictAnyOf`, the shape Creeping Peeper uses for its three-way restriction. The
#2059 guard accepts it (the tag is a `purpose:` one and the `anyof:` wrapper counts as naming a purpose).

Two consequences are existing rules rather than choices. The auto-tapper plans restricted mana for casts only
*(superseded 2026-12-24 by [ADR 0040's amendment](0040-mana-pipeline.md#amendment-2026-12-24--restricted-mana-is-planned-for-an-activated-ability-it-admits-7847))*,
so it does not plan the activation half; and it never plans a mana ability whose cost is life with no {T} (the only
costless shape it takes is the bounded, wholly costless `OncePerTurn`, `autoTapFreeOncePerTurn`), so the player fires
Ronin's ability first and the mana floats, exactly as with every other "Pay N life" mana ability that does not tap.
The auto-tap top-up and the pool solver then read the floating mana through the same `ManaSpendContext.allows`, so
the equip is finished with it and a creature spell or the Equipment's other ability is not. "Activate only once each
turn" is the existing `ManaAbility.OncePerTurn` bit (#1621), per object and label.

### Cards

Ronin, Shadow Stalker (Full). His second ability, "{T}, Sacrifice an Equipment attached to Ronin: Target creature gets
-4/-4 until end of turn. Activate only as a sorcery.", is the existing `AttachedToThis` sacrifice clause
(Faunsbane Troll) with `HarmUntilEOT(0, -4, -4)`.

### Snapshot, closure and ledger

One addition, additive within v9: `ManaSpendContext` is stored in an assist prompt (`pendingChoices[].assist.spend`),
so its new `Equip` bool is a new key there, recorded in `snapshot_shape/v9.txt`. A file written without it restores as
"not an equip ability", the only direction an older file can mean, since no earlier binary could produce equip-only
mana. No `Game` route to a func is added, so the closure counts do not move, and no keyed body or mod kind is added,
so the effect-key ledger takes none.

### Tests and back-outs

`game/equip_mana_test.go` (the tag's matcher table, Ronin's whole clause as a table, and the pool solver),
`cards/effects/ronin_shadow_stalker_test.go` (the mana paying an Equipment spell and an equip ability, and paying
nothing else: not a creature spell, a plain artifact spell, an instant, or Shadowspear's non-equip ability; the
auto-tap top-up; once per turn; the -4/-4 needing an attached Equipment, killing a 4/4, and sorcery speed),
`legal/equip_mana_test.go` and `lobby/auto_tap_preview_equip_mana_test.go`. Dropping `riderCtx.Equip` in the activation
fails the equip-ability tests in `effects`; dropping the enumerator's `rowEquip` fails
`TestEquipOnlyManaMakesAnEquipAbilityAMoveAndNothingElse`; dropping the preview's bit fails
`TestAutoTapPreviewAbilityReadsTheEquipBitOfTheRow`; matching the tag on any activation fails the matcher tables and
`TestRoninManaPaysNothingButEquipmentSpellsAndEquipAbilities`.

## Amendment 2026-11-02 ([#4799](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4799)): unattaching an Equipment as a cost, and a division read from it

Captain America, First Avenger: "Throw ... — {3}, Unattach an Equipment from Captain America: He deals damage equal to
that Equipment's mana value divided as you choose among one, two, or three targets." Two things were missing: a cost
component that unattaches, and a divided amount that depends on which Equipment the cost names. CR text checked
against the 2026-09-25 edition (CR 118.3, 301.5d, 601.2b, 601.2d, 601.2h, 602.2b, 701.3d).

### Decision 76: "Unattach an Equipment from <this>" is a counted cost component

`game.AbilityCost.UnattachEquipment` is an int, the number of Equipment the cost unattaches; `effects.Register` admits
only 1, the one printed count, and refuses the component on an ability that functions off the battlefield
(`AbilityNeedsPermanentSource`). The activator names the Equipment in `ActivateAbilityParams.UnattachIDs`
(`unattach_ids` on the wire). The one candidate walk is `UnattachCostOptionsLocked`: the permanents attached to the
source that have the subtype Equipment through the layered view, whoever controls them. The printed words are "from
Captain America", not "you control", and CR 301.5d separates an Equipment's controller from the equipped creature's.

The validator runs with every other component, before anything is paid (§3): ids sent for an ability without the
component, a count other than the cost's, a repeated id or a source off the battlefield are `ErrInvalidParam`; an id
that is not an Equipment attached to the source is `ErrIllegalTarget`. With nothing attached the cost can't be paid and
the activation is refused (CR 118.3). The payment is `UnattachForEffect`, the one primitive every unattach uses, so
the Equipment stays on the battlefield attached to nothing (CR 701.3d) and `EventUnattach` fires. It is paid with the
reveals, before any component that moves a permanent. Nothing moves, so the pick is excluded from no other component,
and naming an Equipment to pay a cost does not target it (CR 601.2h), so hexproof does not matter.

The pick is part of the announcement a parked activation writes into the snapshot
(`pendingChoices[].parked.activate.params.UnattachIDs`), an additive key in v9.

### Decision 77: a divided amount may read the unattach pick

CR 601.2d announces the division before CR 601.2h pays the cost, but the amount here is "that Equipment's mana value",
which only the cost choice names. CR 601.2b covers the shape for a variable: "If the value of that variable is defined
in the text of the spell by a choice that player would make later in the announcement or resolution of the spell,
that player makes that choice at this time instead of that later time." The engine already takes the whole
announcement in one message (CR 602.2b), so the choice is made with it: `DivideAmountArgs.Unattached` carries the
validated `UnattachIDs` into `bindDivideAmountsLocked`, and an amount rule reads them while the Equipment is still
attached. `effects.DivideUnattachedManaValue` sums their printed mana values (CR 202.3). The amount is fixed there, as
every bound amount is (ADR 0065's 2026-09-28 amendment), so nothing done in response changes the division. An
Equipment with mana value 0 sizes the division at 0, so no target can be chosen and the ability can't be activated with
it.

The protocol view can't know the pick, so the divided clause on the row carries `divide.by_unattach`: the amount each
candidate in `unattach_options` would announce, read by the same rule (`stampUnattachDivide`). The client asks for the
Equipment before the targets, as CR 602.2b orders the cost announcement, and sizes the split from that entry. The
legal-move enumerator makes one row per attached Equipment (`expandUnattachPicks`, beside `expandCostBranches`), so
each row's steps are bound with its own pick before its targets and division are built, and a row with nothing
attached offers no move (#544). The bot prices an unattached Equipment at the share of a bounced permanent: it stays on
the battlefield and can be attached again.

### Cards

Captain America, First Avenger (Full). Its "... Catch" trigger is Cloud, Ex-SOLDIER's attach at the beginning of combat
on your turn; the shared body moved to `effects.AttachTargetsToSource`, which now also does nothing when the source
has left the battlefield or come back as a new object (CR 400.7, CR 701.3b).

### Snapshot, closure and ledger

`ActivateAbilityParams.UnattachIDs` is a new key in `snapshot_shape/v9.txt` under the parked activation; a file
written without it restores with no pick, which only an ability without the component can have. The component is an
int and the divided amount is a registered key, so no `Game` route to a func is added and the closure counts do not
move. The new divided-amount key is not an effect key, so the ledger takes none.

### Tests and back-outs

`game/unattach_cost_test.go` (the candidate walk, the validator's table, the payment and its event, a bound amount
reading the pick, the parked announcement's round trip), `cards/effects/captain_america_first_avenger_test.go`
(paying with one Equipment, choosing between two with one an opponent's, refusals with nothing attached under strict
activation, a division sized for the wrong Equipment refused with nothing paid, a restore with the ability on the
stack, and the Catch trigger answered after a restore at its target prompt), `legal/unattach_cost_test.go` (one row
per attached Equipment, each division sized by its own mana value, every move accepted, none with nothing attached)
`protocol/unattach_cost_view_test.go` and `aiseat/heuristic/unattach_cost_test.go` (an activation that unattaches
prices below the same one free; dropping the price fails it). Dropping `Unattached` from the activation's `bindDivideAmountsLocked` call
sizes every division at 0 and fails the card tests; dropping the payment leaves the Equipment attached and fails
`TestCaptainAmericaThrowsOneEquipmentForItsManaValue`; dropping the validator lets an Equipment that is not attached
to him pay and fails `TestCaptainAmericaCannotThrowWithNothingAttached`; dropping the enumerator's pick from its
binding fails `TestUnattachCostIsOneRowPerEquipmentSizedByItsManaValue`.

## Amendment 2026-11-03 ([#4684](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4684)): blight N as part of the cost

Lorwyn Eclipsed prints "Blight N" inside activation costs: Gristle Glutton's "{T}, Blight 1: Discard a card. If you
do, draw a card.", Sting-Slinger's "{1}{R}, {T}, Blight 1:", Evershrike's Gift's "{1}{W}, Blight 2:" from the
graveyard, Spiral into Solitude's "{1}{W}, Blight 1, Sacrifice this Aura:". `AbilityCost.AddCounter` puts a counter on
the source only (Devoted Druid); blight lets the activator choose any creature they control (CR 701.68a). CR text
checked against the 2026-09-25 edition (CR 118.3, 601.2h, 602.2b, 614.16, 701.68a-d).

### Decision 78: "Blight N" is a counted cost component paid by the cast path's blight

`game.AbilityCost.Blight` is N; zero is no component, and `effects.Register` refuses a negative one. `effects.BlightN(n)`
builds it and `effects.Plus` keeps it. Nothing new is decided about blight itself: the component is the cast path's
blight cost (#1703, ADR 0073) one surface over, and shares every piece of it.

- **The pick.** The activator names one creature in `ActivateAbilityParams.BlightIDs` (`blight_ids`, the name a cast's
  blight pick rides). The candidates are `BlightOptionsForEffect(activator)`, the creatures they control that can have
  counters put on them, the source included; the check is `validateBlightCreatureLocked`. It is chosen with the rest
  of the announcement, as every other cost pick is (CR 602.2b runs CR 601.2h, and the engine takes the announcement in
  one message). It is not a target, so hexproof does not matter. The source's zone does not matter either: a graveyard
  ability blights a creature on the battlefield.
- **The refusals.** Ids sent for an ability without the component are `ErrInvalidParam`, as a stray `unattach_ids`
  is. With no creature to blight the cost can't be paid (CR 701.68b, CR 118.3) and the activation is refused with
  `ErrCantPayCounterCost`, the counter cost's refusal. A 1/1 is a candidate for blight 2: it dies of the counters at the
  next state-based check, after the cost is paid.
- **The payment.** `blightLocked`, which marks the counters `CounterFromCost` and settles the CR 614 window at once (a
  cost can't pause). A cost is not "the effect of a resolving spell or ability" (CR 614.16), so Doubling Season ("if an
  effect would put") leaves the counters alone, and a replacement that names no effect (Vizier of Remedies, Winding
  Constrictor) applies. The cost is paid whatever the window settles on. It is paid beside `AddCounter`, after the
  counter removal and before the sacrifices, so "Blight 1, Sacrifice this Aura" reads left to right; the creature is on
  the list `refusePausedCostCardsLocked` checks.

The pick is part of the announcement a parked activation writes into the snapshot
(`pendingChoices[].parked.activate.params.BlightIDs`), an additive key in v9. The component is an int, so no `Game`
route to a func is added and the closure counts do not move; no effect key is added.

**The wire.** The row carries `blight` (N) and `blight_options`, a `LegalTargetsView` `{ cards[], min: 1, max: 1 }`
from the same walk; present and empty means the cost can't be paid, and the client greys the row. The client asks
which creature after the unattach pick, through the sacrifice picker with the verb "Blight", and skips the question
when exactly one creature could pay.

**The enumerator and the bot.** The cast path offers one blight payment, the cheapest. An ability's pick is the
activation's whole price, so the enumerator offers one move per candidate (`expandBlightPicks`, beside
`expandUnattachPicks`), in the cast path's order: a creature that survives the counters first, then the least power.
`legal.MoveCost.Blight` names the creature and N, since the params carry no N, and the heuristic prices it by
`blightCounterCost`, the price #4683 gave a resolving blight's pick: the whole creature when the counters kill it,
else N points of toughness and up to N of power.

### Cards

Gristle Glutton, Sting-Slinger, Evershrike's Gift and Spiral into Solitude ship Full. Dawnhand Dissident waits: its
third ability casts creature cards it exiled "by removing three counters from among creatures you control in addition
to paying their other costs", an additional cost a granted cast can't carry yet. Champion of the Weird waits for a
"behold a Goblin and exile it" additional cost.

### Tests

`game/blight_ability_cost_test.go` (the validator's table and the payment), `cards/effects/blight_ability_cost_test.go`
(each card, a creature of the activator's choice and the source itself, the refusals paying nothing, a hexproof
creature, a creature that dies of the counters, Doubling Season and Vizier of Remedies, the graveyard activation with
and without a creature, and a restore with the ability on the stack), `legal/blight_ability_cost_test.go` (one move per
creature in order, none from the graveyard with no creature, every move accepted), `protocol/blight_cost_view_test.go`
and `aiseat/heuristic/blight_cost_test.go` (an activation that blights prices below the same one free, and a wall
takes the counter rather than a 1/1; dropping the price fails both).

## Amendment 2026-11-05 ([#4896](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4896)): "with different names" on a discard clause

Ormos, Archive Keeper prints "{1}{U}{U}, Discard three cards with different names: Draw five cards." A discard clause
was a count and a per-card predicate (`DiscardCost.Match`), so the only way to write it was `DiscardN(3, …)`, which is
stronger than printed: it takes three copies of one card. The sacrifice clause's twin closed with the 2026-10-16
amendment above (#3940); this is the same rule one cost component over. CR text checked against the 2026-09-25 edition
(CR 118.3, 201.2a, 201.2b, 602.2b, 709.4).

### Decision 79: the rule is a bit on the discard clause, read strictly

`game.DiscardCost.DifferentNames` is the rule, built with `effects.DiscardNDifferentNames(n, label, match…)`. It is data
beside `SameNameAsLegendaryPermanent` (#4487), not a predicate, so no route from `Game` to a func is added and the
closure counts do not move. The sacrifice clause carries its rule as `TargetSpec.Different`, a keyed func; a discard
clause has no `TargetSpec`, and the one key it needs is the card's names, which the engine can read itself.

It is read as a cost reads the sacrifice rule: strictly (CR 201.2b). A card with no name is never a candidate, and two
cards differ only if no name of one is a name of the other (CR 201.2a), so a split card's two names both count
(CR 709.4): Fire // Ice and Fire share a name. Names are compared trimmed and case-insensitively, as an outside pick's
`CardNamesDiffer` compares them.

The readers are the ones every discard clause has:

- **Candidates.** `discardClauseAcceptsLocked` drops a nameless card, so `DiscardCostOptionsForEffect` (the view and
  the enumerator) and the per-card check in `validateDiscardCostLocked` agree.
- **The activation.** `validateDiscardCostLocked` checks the whole set once every card is found
  (`game.DiscardNamesDiffer`) and refuses a repeat with `ErrInvalidParam`, naming the rule, with nothing paid.
- **The enumerator.** The fixed-count path takes one payment from `game.DiscardDifferentNamesPaymentForEffect`: N cards
  in the seat's fuel order whose names differ. Cards with one name each are interchangeable, so that is the first of
  each name; a split card can block a set greedy picking would miss (Fire // Ice, Fire, Ice, for two), so the walk
  backtracks. With fewer than N names in hand there is no move (#544).
- **The wire and the client.** The row carries the public `discard_cost_different_names`. `DiscardCostModal` greys a
  card whose name is already picked, holds the confirm until the names differ, and says the hand is short when it holds
  fewer than N names; the board opens the picker even at exactly N options, because they may share a name.

`effects.Register` allows the rule on an activated ability's fixed count of two or more only. It refuses it beside
"at random", "your hand", "X cards", "a card with mana value X" and the legendary-name clause, and on a mana ability,
whose payer takes the cheapest N with no set rule. An either/or branch is plain data with no such field. A cast's
additional discard is a count with no clause at all. No printed card needs any of those.

### Cards

Ormos, Archive Keeper ships Full. Its other clause, "If you would draw a card while your library has no cards in it,
instead put five +1/+1 counters on Ormos", is Laboratory Maniac's window with a `DrawInstead` body instead of a
`Replace`, because the counter placement can pause on a CR 616 ordering prompt (Doubling Season beside Hardened
Scales). The rest of the draw instruction waits behind it as a parked `DrawDone` on a keyed tail
(`ormos-archive-keeper/then-draw`), so the paused table is a restore point. Each draw of "draw five" is replaced on its
own (CR 121.2), so five counters land for each one that finds the library empty.

### Snapshot, closure and ledger

The rule is catalog data and never persisted. The draw-instead body and the tail are new on-disk keys in
`effect_keys.txt`. No snapshot change, and no closure count moves.

### Tests

`game/discard_different_names_test.go` (the strict set check, a repeat and a split card refused, a nameless card not
offered, the payment's first-of-each-name and its backtrack past a split card),
`cards/effects/ormos_archive_keeper_test.go` (the activation and its refusals paying nothing, the enumerator offering
nothing with two names and an accepted payment with three, the Register refusals, one replaced draw, an ordinary
draw, draw five off a two-card library for fifteen counters, and the ordering prompt holding the next draw),
`protocol/discard_different_names_view_test.go`, and the client's `discardNames.test.ts` and
`discardDifferentNames.render.test.ts`.

## Amendment 2026-11-06 ([#5193](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5193)): collect evidence N

Murders at Karlov Manor prints collect evidence N (CR 701.59a: "exile any number of cards from your graveyard with
total mana value N or greater") in three places: an optional additional cost to cast ("As an additional cost to cast
this spell, you may collect evidence 6"), part of an activation cost (Forensic Researcher's "{T}, Collect evidence 3:"),
and an effect ("you may collect evidence 4. If you do, …"). CR text checked against the 2026-09-25 edition (CR 118.3,
400.7d, 601.2b, 601.2f, 607.2i, 701.59a-c, 712.8a, 715.4).

### Decision 80: collect evidence is the graveyard exile cost with a total mana value floor

`game.ExileCost` gains `ManaValueAtLeast`, the second floor an `AnyNumber` clause may read beside Baron Helmut Zemo's
`ManaSymbolTotal`. `game.CollectEvidenceCost(n, label)` builds the clause, and `ExileCost.FloorMet` is the one test
the validator, `ExileCostPayableForEffect` (CR 701.59b: a graveyard whose whole total is below N can't collect),
`ExileCostCheapestSufficientForEffect` (the bot's pick) and the effect form's set rule (`game.CollectEvidenceMet`)
read. A card's mana value is `Card.ManaValue` as it sits in the graveyard, so a modal double-faced card counts its
front face (CR 712.8a) and an adventurer card its normal characteristics (CR 715.4). No new component, no new wire
list: the picks ride `exile_ids` on both a cast and an activation.

The optional additional cost is an `AdditionalCost` keyed `game.CollectEvidenceKey` whose only component is the
clause (`effects.OptionalCollectEvidence`). It joins the cast's payment plan like any announced optional cost, so
`planExileCards` finds it, the cards are exiled with the spell on the stack, and the record is `PaidCost.Exiled` plus
the index on `PaidCost.OptionalCosts`; "if evidence was collected" (CR 701.59c, 607.2i) reads the announcement, and a
permanent reads `Card.Provenance.OptionalCosts` (CR 400.7d, `game.CardEvidenceCollected`). `effects.Register` allows
an optional graveyard exile only under that key, at most one per card, and never beside a mandatory or branch
graveyard exile, which would share `exile_ids`. `game.CostQuery.OptionalCosts` carries the announcement to a spell's
own cost modifier at CR 601.2f (Bite Down on Crime's "{2} less if evidence was collected"), filled by the one pricer
and by the enumerator.

The effect form is `effects.RegisterCollectEvidence(key, n, then)`: a keyed choose_cards prompt over
`Game.CollectEvidenceOptionsForEffect` (nothing asked below N), any number, none included, whose registered set rule
refuses a pick that falls short, so a restored prompt keeps the floor.

### Cards

Analyze the Pollen, Behind the Mask, Bite Down on Crime, Crimestopper Sprite, Extract a Confession, Forensic
Researcher, Hedge Whisperer, Izoni, Center of the Web, Polygraph Orb, Sample Collector and Vitu-Ghazi Inspector ship
Full. Not built: "whenever you collect evidence" (Evidence Examiner, Surveillance Monitor), collect evidence X
(Incinerator of the Guilty, Urgent Necropsy), a mana ability that collects evidence (Cryptex), ward with a collect
evidence cost (Axebane Ferox), collect evidence as an alternative cost for every spell (Conspiracy Unraveler), and
the other text of Deadly Cover-Up, Kylox's Voltstrider, Lamplight Phoenix and Tenth District Hero.

### Snapshot, closure and ledger

The floor and the key are catalog data and never persisted; the payment is the existing `PaidCost.Exiled` and
`PaidCost.OptionalCosts`. No snapshot change. The clause is an int, so no `Game` route to a func is added and the
closure counts do not move. The new prompt continuations, tail and reflexive body are on-disk keys in the ledger.

### Tests

`game/collect_evidence_test.go` (exactly N and more than N, a short graveyard and a short pick refused with nothing
moved, cards named without the offer refused, declining, an MDFC and an adventurer counted at their front faces, the
effect form's walk), `cards/effects/mkm_collect_evidence_cards_test.go` (each card, both branches of "if evidence was
collected", the Register refusals, the view row and the enumerator reading the gate), and the client's
`collectEvidence.test.ts`.

## Amendment 2026-11-06 ([#5223](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5223)): "whenever you collect evidence" and collect evidence X

Two pieces Decision 80 left out: "Whenever you collect evidence, …" (Evidence Examiner, Surveillance Monitor) and
"you may collect evidence X. When you do, … X …" (Incinerator of the Guilty). Their rulings say the payoff triggers on
any collection its controller makes, and that collect evidence 0 is a collection (with no card exiled). CR text
checked against the 2026-09-25 edition (CR 107.1b, 107.3f, 603.12, 608.2d, 701.59a-b).

### Decision 81: one event per collection, and X chosen as the effect resolves

`game.EventCollectEvidence` is the keyword action, emitted once per collection after the cards are exiled, by each
owner Decision 80 has: the cast path for an announced `OptionalCollectEvidence`, the activation for a
`CollectEvidenceN` component, and the effect form (`Game.NoteCollectEvidenceForEffect`, called by
`RegisterCollectEvidence` and `RegisterCollectEvidenceX`). Actor is the player, Source the card, `Event.CardIDs` the
exiled cards in the order named and `Amount` their total mana value. `effects.WheneverYouCollectEvidence` watches it.
The public log stays silent on it: the exiles are its lines.

Collect evidence X as an effect is `effects.RegisterCollectEvidenceX`: a keyed yes/no (always asked, since X = 0 is
always possible), a keyed choose_cards over the whole graveyard (any number, none included), then a keyed number
from 0 to the chosen cards' total (not asked when the total is 0). Asking for the cards before X reaches the same
outcomes the rule allows, since nothing can happen between the answers. The gate is
`Game.CollectEvidenceXMetForEffect`, Decision 80's `FloorMet` with the floor at X, and the number prompt's ceiling
is the same total, so an X above it is refused. Every prompt is keyed, so a table waiting on one is a restore point.

Not built: collect evidence X as a cast's additional cost whose X is the total mana value of the spell's targets
(Urgent Necropsy). Its floor is known only once the targets are chosen, and the client's cost pickers and the bot's
cast payment are both settled before the targets. Built since (#5240): see [ADR 0021's 2026-11-06
amendment](0021-additional-costs.md#amendment-2026-11-06-a-cost-sized-by-the-chosen-targets-5240).

### Snapshot, closure and ledger

`Event.CardIDs` (`card_ids`) is a new optional field, additive within v9 (`-update-shape`). No `Game` route to a
func is added. The three keyed prompts of Incinerator of the Guilty, its reflexive body and the two new collect
evidence picks are on-disk keys in the ledger.

### Cards and tests

Evidence Examiner, Surveillance Monitor and Incinerator of the Guilty ship Full. `game/collect_evidence_event_test.go`
(one event from the cost form with the cards and the total, none when declined or refused, the X gate) and
`cards/effects/mkm_collect_evidence_x_cards_test.go` (one event from each of the three forms, the cards' rules, X = 0
on an empty graveyard and with cards, an X above the total refused, declining).

## Amendment 2026-11-06 ([#302](https://github.com/krakenhavoc/cmd_and_ctrl/issues/302)): a reduction that keeps one mana

**Sprint:** S79 — Card coverage: every Standard set, newest first. Card:
Training Grounds (#5075).

"This effect can't reduce the mana in that cost to less than one mana"
(Training Grounds, Power Artifact) is `CostModifier.KeepsOneMana` on a
generic `CostReduction`, built with `effects.KeepsOneMana`. Three decisions:

1. **What the floor measures.** The total cost as the pass has it so far,
   increases included (the Training Grounds ruling on Suppression Field),
   with {X} at its announced value (the ruling on Drana, Kalastria
   Bloodchief's {X}{B}{B}). The reduction takes off what it can while one
   mana remains, and leaves a cost of one mana or less alone: it never adds
   a {1} (the ruling on {R}{R} and {0} costs).
2. **Order.** CR 601.2f: "If multiple cost reductions apply, the player may
   apply them in any order." The floored reductions go first. A floored
   reduction can only take more off a larger total, and the others take
   theirs whatever the order, so this is the order that leaves the least to
   pay; the engine takes it on the activator's behalf, as it takes a
   `CostZeroAlternative`.
3. **X for activations.** `CostQuery.XValue` was set only for casts. The
   activation now prices with its announced X
   (`Game.AbilityManaCostAtXForEffect`, read in `ActivateCatalogAbility` for
   the payment and the waterbend budget). The menu row, the enumerator and
   the auto-tap preview price before X is chosen, at 0, where the floor
   keeps more of the cost: an upper bound on what the activation charges,
   never below it, so a bot is never offered an activation it cannot pay.

`effects.Register` refuses the flag on an increase, a `CostFloor`, a
reduction with a mana `Unit` and an ability's own cost clause; the pass
refuses it the same way (`CostModifier.KeepsOneManaProblem`).

## Amendment 2026-11-30 ([#5458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5458), S82): "Exile a card with mana value X" as a cost

Osgir, the Reconstructor: "{X}, {T}, Exile an artifact card with mana value X from your graveyard: Create two tokens
that are copies of the exiled card. Activate only as a sorcery."

X is announced with the activation (CR 107.3a, CR 602.2b), and the one card named must have mana value X (CR 202.3).
As for Kozilek's "Discard a card with mana value X" (#2190) and Necropolis Fiend's "Exile X cards" (#5368), the card
IS the announcement:

- **Engine.** `game.ExileCost.ManaValueX` (plain data, additive). `AbilityCost.DemandsX` counts it.
  `ActivateCatalogAbility` reads X off the named card (`exileManaValueXLocked`) before the X checks, so the {X} is
  priced and paid at that value, and refuses a payment whose card has any other mana value. One card, from the
  activator's graveyard, matching the clause, as for any `ExileCards` component.
- **Register.** `checkExileManaValueX`: a CR 602 ability's one-card graveyard clause, beside an `{X}` in the same cost,
  and nowhere else. Build it with `effects.ExileCardWithManaValueXFromGraveyard(label, match)`.
- **Bots.** The enumerator walks no X ladder for it: the one exile payment it names (the cheapest fuel) sets the move's
  `x_value` to that card's mana value (`ExileManaValueXForEffect`).
- **Wire and client.** `exile_cost_mana_value_x` on the activated row (additive). The client opens the exile picker as
  for any one-card exile, then sends the picked card's mana value as `x_value` and skips the X stepper.
- **Snapshot.** No change: the exiled card rides `PaidCost.Exiled`, which the effect reads.

Cards: Osgir, the Reconstructor (Full). Tests: `game/x_sized_cost_components_test.go` and
`cards/effects/tests/o/osgir_the_reconstructor_test.go`.

## Amendment 2026-11-30 ([#5458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5458)): exiling cards from a single graveyard as a cost

**Sprint:** S82 — Card coverage: sets outside Standard, newest first. Card:
Night Soil (#5560).

"{1}, Exile two creature cards from a single graveyard: Create a 1/1 green
Saproling creature token." The `ExileCost` component read only the
activator's own hand or graveyard (CR 108.4's "your"). Night Soil names any
graveyard, so the component gains `ExileCost.SingleGraveyard`
(`effects.ExileFromASingleGraveyard`):

1. **The walk reads every graveyard.** Each seated player still in the game,
   in seat order (a player who left took their cards, CR 800.4a). A graveyard
   is public, so the options ship to every viewer as the graveyard form
   always has.
2. **One graveyard pays.** CR 601.2h: "Partial payments are not allowed.
   Unpayable costs can't be paid", and CR 602.2b applies it to activations.
   The N cards named must all be in one graveyard: the validator takes the
   first card's graveyard as the pile and refuses any card outside it. The
   walk offers only graveyards holding N matches on their own, so the
   payable check stays the count test (CR 118.3: one creature card in each
   of four graveyards pays nothing).
3. **Who it is offered to.** The enumerator groups the options by graveyard
   (`Game.ExileCostGraveyardGroupsForEffect`) and pays out of an opponent's
   graveyard first, in seat order, then the seat's own, cheapest fuel first,
   the order Jötun Grunt's "from a single graveyard" payment already takes
   (`graveyardGroupPayments`). A commander in another player's graveyard is
   offered to its owner before the payment (#1397), as for any cost.

The view stamps `exile_cost_single_graveyard`; the client's exile picker
resolves the options out of every seat's graveyard, labels each with whose
graveyard it is in and greys a card from a graveyard other than the first
pick's. `effects.Register` refuses the flag anywhere but a CR 602 ability's
printed count from the graveyard. Snapshot: none (an `ExileCost` is catalog
data, not game state, and `TestSnapshotShapeIsRecorded` is unchanged); no
closure route, no effect key.
