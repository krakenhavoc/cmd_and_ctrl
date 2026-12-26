# ADR 0093 — Abilities granted to other permanents: a layer-6 grant writes a catalog bundle key onto the recipient

**Status:** Accepted · 2026-09-24 · S38 — Layers: dependency ordering, ability grants, ability removal
**Amended:** 2026-09-24 — the owner answered four of the five open questions; see "Owner decisions".
2026-09-24 — PR 1's implementation notes; see "Amendment 2026-09-24 — what PR 1 built".
2026-09-24 — PR 4 (duration grants, #1584); see "Amendment 2026-09-24 — what PR 4 built".
2026-10-10 — Decision 10 lifted for layer-7c statics, and a name and type-line set (#2562); see
"Amendment 2026-10-10 — a permanent that becomes an Equipment".
2026-10-13 — a grant to cards in a hand, graveyard or exile (#3233); see "Amendment 2026-10-13".
2026-10-15 — a granted static in layer 6, 7b or 7e, at CR 613.7a's timestamp (#3784); see
"Amendment 2026-10-15 — a granted static in layer 6".
2026-10-15 — a bundle can carry game-end gates (#3862); see "Amendment 2026-10-15 — a bundle can
carry 'you can't lose the game'".
2026-11-10 — a granted static may grant one fixed bundle that cannot grant again (#5402); see
"Amendment of 2026-11-10 — a granted static that grants one fixed bundle".
2026-12-02 — a face-up plane's static can grant to cards in a zone (S82 #5473); see "Amendment of
2026-12-02 — a zone grant from a face-up plane".
2026-11-05 — a RESOLVED effect's grant to an exiled card (#4973) is [ADR 0219](0219-an-ability-a-resolved-effect-gives-an-exiled-card.md), which reuses the 2026-10-13 bundle and refs.
**Issue:** [#754](https://github.com/krakenhavoc/cmd_and_ctrl/issues/754) (this seam — the public roadmap's
top missing seam, `abilities-granted-to-other-permanents` in `server/internal/roadmap/registry.go`)
**Numbering:** swept with the AGENTS.md §4 check on 2026-09-24 — `git fetch origin`, then every
`docs/decisions/009*` file in the history of every remote head (`git log --all --remotes --name-only`,
413 remote branches). The highest number present anywhere is **0092**
(`0092-public-roadmap-and-site-portal.md`); `0093` appears on no branch.

**Related:** [ADR 0046](0046-layer-6-authoritative.md) (layer 6 is authoritative; `CatalogAbilityKey`),
[ADR 0067](0067-layer-dependency-ordering.md) (CR 613.6 / 613.8; the layer-4 dependency pass),
[ADR 0043](0043-copy-effects.md) and its #665 amendment (the `AbilityGrant` bundle and the composite
catalog key this reuses), [ADR 0064](0064-emblems.md) (a second `CardDef` that is not a card's),
[ADR 0083](0083-token-abilities.md) (token templates in the catalog), [ADR 0035](0035-until-end-of-turn-effects.md)
and [ADR 0063](0063-durations-and-control.md) (scoped statics and durations), [ADR 0041](0041-game-persistence.md)
(the continuation census), [ADR 0040](0040-mana-pipeline.md) (which named Chromatic Lantern and
The World Tree as blocked here).

---

## Context

CR 113.10 (pinned edition, effective August 7, 2026):

> Effects can add or remove abilities of objects. An effect that adds an ability will state that the
> object "gains" or "has" that ability, or similar.

CR 613.1f puts ability-adding effects in layer 6. The engine does layer 6 for **keywords only**.
`Characteristic.Abilities` is a `[]string`, and every other kind of ability reaches the engine
through a `Catalog*` hook keyed by the permanent's own catalog key. Checked on `develop` (`97438db2`):

- `ActivatedAbilitiesForCard` (`game/activated.go:623`) returns the instance list or
  `CatalogActivatedAbilities(CatalogAbilityKey(c))`. `ManaAbilitiesForCard` (`game/mutations.go:6055`)
  does the same, plus CR 305.6's intrinsic land abilities. `TriggersForCard`
  (`game/designations.go:296`) is the trigger harvest's one door. None of them can see an ability
  another permanent gave this one.
- The one catalog-level grant, `Spec.Grants` / `AbilityGrant` (#665, `cards/effects/ability_grant.go`),
  is a **copy effect's** "except it has …" clause. It rides `Card.GrantedAbilities`, a *copiable*
  printed field, and `CatalogKey` turns it into a composite key, `"<oracle>|grant:<name>"`, that
  `catalogDef` answers by merging the bundle into the card's definition (`game/copy_grants.go`).
  It is the right lookup and the wrong home for a layer-6 grant, which CR 707.2 says is **not**
  copied. It also has no mana slot.
- Four catalogued cards fake a triggered grant source-side: Dionus, Elvish Archdruid; Agent of the
  Iron Throne; `WardAttached` and `WardGranted` (#626). The granting object carries the trigger and
  watches the recipient. What this gets wrong: who controls the trigger, the recipient losing its
  abilities, and the recipient's last-known information.
- Springleaf Parade puts the mana ability on its own token template. That can't reach a permanent
  that already exists.

### What the printed cards need

A heuristic scan of the Scryfall dump found **664** commander-legal oracle cards with a quoted
`has "…"` / `have "…"` / `gains "…"` grant. It matched the regex on oracle text, deduplicated by
oracle ID and skipped art-series and token placeholders. Classified by the quoted ability:

| Granted ability | Cards | Examples |
|---|---|---|
| triggered only | 248 | Feign Death, Thornbite Staff (half), Dionus |
| activated only | 215 | Necrotic Sliver, Squirrel Nest, Retraction Helix |
| mana only | 118 | Cryptolith Rite, Chromatic Lantern, Gemhide Sliver, Rishkar |
| static only | 81 | "has 'this creature gets +1/+1 for each …'" |
| mixed | 2 | Urza's Saga (mana, then activated) |

By recipient, the common shapes are a **class** ("creatures you control", "all Slivers", "lands you
control", often conditional: The World Tree's six lands, Rishkar's counter), the **attached host**
(Equipment, Auras), and a **target, until end of turn** (about 130 rows). A few are self-grants from
a resolving ability with no stated duration (Urza's Saga's chapters). Thirteen of these cards are
already catalogued by other routes, among them the source-side approximations above, token templates
that print the ability (Awakening Zone, Pawn of Ulamog), and the two #665 copy grants (Phantasmal
Image, Sakashima the Impostor).

The registry's Waiting list, checked card by card:

| Card | Needs | Verdict |
|---|---|---|
| Cryptolith Rite, Chromatic Lantern, Jaheira, Insidious Roots, Great Divide Guide, Rishkar, The World Tree | static mana grant to a class | this ADR |
| Gemhide Sliver | mana grant to **every** player's Slivers | this ADR |
| Urza's Saga | self-grant from a chapter, no duration (mana, then activated) | this ADR (Decision 7) |
| Ultima, Origin of Oblivion | removal + mana grant "for as long as that land has a blight counter" | this ADR, plus a new `DurationCondition` |
| Rhythm of the Wild | **riot** (CR 702.136a), a keyword with a CR 614.12 entry choice | **misattributed** — riot is a keyword grant, which already works; riot itself does not exist |
| Marvin, Murderous Mimic | "has all activated abilities of …" | **deferred** (Decision 10) |

## Decision 1 — A grant is a catalog bundle, and a layer-6 grant writes its KEY onto the recipient's `Characteristic`

We reuse #665's bundle unchanged in shape and extend it with two slots:

```go
type AbilityGrant struct {
    Key       string                 // catalog-wide, "<card>/<what>", as permanent as an oracle ID
    Triggered []game.TriggeredAbility
    Static    []game.StaticAbility   // copy grants only; refused for a layer-6 grant (Decision 10)
    Activated []ActivatedAbility
    Mana      []ManaAbility          // NEW
    Text      string                 // NEW — the quoted ability as printed, for the wire (Decision 8)
}
```

The bundle stays **static catalog data**, registered under `game.GrantKey(Key)` in the same `defs`
map. What is new is the layer-6 output that names it:

```go
// on game.Characteristic
GrantedAbilities []GrantedAbility   // layer 6 output, rebuilt every pass

type GrantedAbility struct {
    Key    string    // game.GrantKey(bundle)
    Source uuid.UUID // the granting object — for the wire label and the stale-ref check, never for rules
}
```

A granting static's `Apply` appends one entry. It works exactly the way a keyword grant appends a
string to `Characteristic.Abilities`: in its timestamp slot of the layer-6 bucket.

Why this and not the alternatives the issue listed:

- **Not closures on `Characteristic` or `Card`.** A `Characteristic` is rebuilt every recompute and
  is never snapshotted, so it could hold closures. But its last-known-information copy is read by
  the dies harvest, and the lookup would need a second, closure-shaped seam beside `catalogDef`.
  A key keeps the single lookup #665 built.
- **Not "grant source key + ability kind + index + timestamp" resolved against the granting card's
  spec.** That makes the recipient's abilities depend on finding the grantor. The grantor is often
  gone by the time the ability matters (a dies trigger; an until-end-of-turn grant from a spell in
  the graveyard). A bundle key is resolvable with nothing but the catalog.
- **Not a second `Card` field beside `Card.GrantedAbilities`.** That field is copiable (CR 707.9a)
  and a layer-6 grant is not (CR 707.2: "Other effects … are not copied"). Keeping the layer-6 grant
  on the `Characteristic` makes the difference structural: `CopiableValuesOf` never reads the
  layered result, so nothing has to remember to exclude it.

Nothing new is persisted for a **static** grant. The grantor's static is catalog code, the
`Characteristic` is re-derived after restore, and the census gains no row. Duration grants are
Decision 7.

## Decision 2 — ONE key: `CatalogAbilityKey` composes the base, the copy grants and the layered grants

`CatalogAbilityKey(c)` is already the single "what does this permanent DO" accessor (ADR 0046 §1)
behind about thirty production call sites, and every ability reader reaches it through `TriggersForCard`,
`ActivatedAbilitiesForCard`, `ManaAbilitiesForCard`, the cost-modifier gather and the rest. So it
becomes the composition:

```
CatalogAbilityKey(c) = base  +  Card.GrantedAbilities (copy grants)  +  effective.GrantedAbilities (layer 6)
where base is "" when the object's own abilities are removed (AbilitiesRemoved) or it is face down
```

and `catalogDef` answers the composite as it does today, merging each bundle. Four changes to the
existing code:

1. **An empty base keeps its layered grants.** `catalogKeyWithGrants` returns `""` for an empty
   base today. It must not, for three real cases: a face-down 2/2 under Cryptolith Rite (CR 708.2a
   silences the card's *text*, not the effects on it), an uncatalogued imported creature (the common
   case — a vanilla bear under Cryptolith Rite), and a permanent whose own abilities were removed
   before the grant arrived (Decision 3). The composite form for these is `"|grant:<key>…"`, and
   `mergedCatalogDef` already handles a nil base lookup.
2. **`mergedCatalogDef` merges `ManaAbilities`.** #665 left mana out on purpose. The reason it gave,
   that mana is read "off the card object as well as the catalog", is Decision 5's job.
3. **`CatalogKey` does not change.** It stays the identity / printed surface: the `auto` badge and
   `game.Unimplemented`, the ETB hook, printed keywords, cast-time slots. A creature with a granted
   ability is not "a catalog card", and the ADR 0037 unimplemented signal must not flip because an
   enchantment is on the table.
4. **The key is composed once per layer pass, not per call.** Cryptolith Rite with twenty creatures
   breaks `mergedCatalogDef`'s assumption: "a handful of permanents in the rarest game … Deliberately
   NOT cached." The pass stores the composed key on the `Characteristic` (unexported), so
   `CatalogAbilityKey` stays a field read. The merged `CardDef` is memoised per game, keyed by the
   composite string and dropped at each recompute. It is not a process-lifetime cache: #665's
   objection about test stubs swapping `CatalogLookup` still holds. The implementation PR carries a
   benchmark, as ADR 0067 did: harvest and view cost for 40 creatures under one grant, against
   `develop`.

The last-known-information harvests read the same composition from the snapshot: `harvestLTB`
already holds `lastKnownBattlefield[id]`, a full `Characteristic`, and the simultaneous-exit batch
holds a `Card` whose `effective` is intact. So a creature that dies under Feign Death has the dies
trigger its snapshot says it had (CR 603.10a). `harvestLTB`'s hand-rolled "CatalogKey plus
AbilitiesRemoved" becomes one helper, `abilityKeyFromLKI(identity, lki)`, and it is the only other
place the composition is written.

## Decision 3 — Removal clears layered grants in its own slot; a later grant survives; a removal on the GRANTOR wins by dependency

**On the recipient (CR 613.6, CR 113.10c).** A `RemovesAbilities` effect already empties
`Characteristic.Abilities` and sets `AbilitiesRemoved` in its timestamp slot. It now also empties
`GrantedAbilities`. A grant sorted after it appends to the emptied slice and survives, which is
exactly how granted keywords behave today (ADR 0046 §2). `AbilitiesRemoved` narrows in meaning from
"has no abilities" to "**its own** abilities (printed, copy-granted, token-template) are gone". Every
reader of `HasLostAllAbilities` / `AbilitiesRemoved` is audited in PR 1. The early `return nil`
in `ActivatedAbilitiesForCard` and the `declared = nil` arm in `ManaAbilitiesForCard` become
"skip the own half, keep the granted half".

**CR 305.7 falls out.** `SetsBasicLandType` removes in **layer 4** (ADR 0067 §3), before any layer-6
grant. So Chromatic Lantern keeps working on a land under Blood Moon, which is the rule's last
sentence ("doesn't remove any abilities that were granted to the land by other
effects").

**On the grantor (CR 613.8a).** A Kenrith's Transformation on Gemhide Sliver removes Gemhide's
static, and so the grant, from **every** Sliver, whatever the timestamps. The grant's *existence*
depends on the removal (CR 613.8a(b)), so the removal applies first. Today the layer-6 bucket orders
a removal against the sources it silences by **timestamp only** ("IN the removal's bucket, timestamp
order decides", `applyOneEffectLocked`). That is already wrong for keyword lords: a Lord of Atlantis
under a later-timestamped removal still grants islandwalk. This ADR fixes it for both, with the
narrowest dependency rule that covers it:

> In the layer-6 bucket, a removal effect is applied before every effect whose **source** it
> applies to. If two removals each apply to the other's source, that is a dependency loop
> (CR 613.8b): timestamp order, which is today's answer for two Song of the Dryads.

This is a structural pre-sort of the layer-6 bucket, keyed on "does removal R apply to source S".
It is not ADR 0067's general trial application. ADR 0067 asked for "a catalogued pair that wants it
and a benchmark" before adding another dependency-ordered bucket: the pair is Gemhide Sliver plus
Kenrith's Transformation (and Lord of Atlantis plus the same), and the benchmark is Decision 2's.
Layer 1-5 effects of a silenced grantor are untouched: ADR 0067 §2 stands.
(2026-10-23, #4236: a catalogued creature's printed keywords were a layer-6 row that this pre-sort
silenced with its source, and that an older "loses flying" could not reach. They are the baseline now,
so a removal of either kind takes them away: [ADR 0067's last amendment](0067-layer-dependency-ordering.md).)

Other layer-6 dependencies between two grants (a grant whose "applies to" reads another grant's
output) are **not** ordered. Timestamp order applies, as it does today, and no catalogued pair
reaches it.
(2026-10-23: they are now ordered for a static that declares `ReadsAbilities`, Sephara, Sky's
Blade's. See [ADR 0067's amendment of that date](0067-layer-dependency-ordering.md), #2663.)

## Decision 4 — "This creature" is the host, by construction

Every reader walks the **recipient's** key, so a granted ability is handed the recipient as its
`source` everywhere:

- A granted trigger's `AppliesTo(ev, source, …)` sees the host. `NewTriggeredItem(source, …)` makes
  the host's controller the trigger's controller (CR 603.3a, CR 113.8). "When this creature dies"
  compares against the host's ID.
- A granted activated or mana ability's source is the host. `{T}` taps the host, "Sacrifice this
  permanent" sacrifices the host (Necrotic Sliver), and `NewContext(g, item)` resolves "this
  creature deals 1 damage" to the host (Thornbite Staff).
- The activator is the host's controller (CR 602.2: "only an object's controller … can activate its
  activated ability"). `ActivateCatalogAbility` already refuses anyone else with
  `ErrCardCallerMismatch`, so another player's Necrotic Sliver is theirs to use. The grantor's
  controller gets nothing.
- **CR 302.6 is free.** The sickness check reads the source's `SummonedThisTurn` and haste on the
  activation path, and the source is the host. So Cryptolith Rite on a creature cast this turn
  cannot tap for mana, a hasty one can, and Chromatic Lantern's lands are never "sick".
- CR 113.10a activation instructions ("Activate only as a sorcery") are fields on the bundle's
  shapes and come along with it. CR 607.1a (an ability granted within another ability is "printed
  on" the object for linked-ability purposes) needs nothing either: the linked pair lives in one
  bundle and both halves see the same host.

Two things a bundle may not declare, refused by `Register`:

- **`ActiveWhen`.** A designation is the *host's*. Gate the grant, not the granted ability: the
  grantor's own `StaticAbility` takes `ActiveWhen`.
- **`Zones` other than the battlefield.** The layer pass only reaches permanents. Grants to cards in
  a hand or graveyard are Decision 10.

## Decision 5 — Readers return own + intrinsic + granted, in that order; every row carries a stable `ref`

`ActivatedAbilitiesForCard` returns the own list (the instance list or the base catalog entry,
designation-gated as today) followed by the granted bundles' activated abilities, in layer-6 order.
`ManaAbilitiesForCard` returns declared own, then intrinsic (CR 305.6, deduplicated against the own
half only, as today), then granted. An instance list no longer hides the catalog's granted half:
"a grant must hide neither", per the issue.

**Granted abilities are always last**, so a grant appearing never renumbers anything that was
already there. A grant disappearing can still renumber later grants, and the wire indexes are
positional (`ability_index`, `ActivateCatalogAbility(…, index, …)`, `ActivateManaAbility(…, abilityIdx, …)`).
So every row gets a **ref**: `own:<i>`, `land:<colour>` or `grant:<bundle>:<i>:<n>` (the nth
occurrence of that bundle on this object).

- `ActivatedAbilityView`, `ManaAbilityView` and `legal.Move` carry `ref` beside `index`.
- The client and the bot send it back.
- The engine checks it against the row at `index` **before** anything is validated or paid. A
  mismatch is a new `ErrStaleAbilityRef`, and it costs nothing.
- An absent ref is accepted as today, for one release of client skew.

This is the #544 rule. A stale move must be **refused**, never silently fired on whichever ability
now sits at that index. And a refusal after the board changed is not a wedge, because the next
enumeration is fresh. It also closes a latent version of the same bug: a Class levelling up can
already shift a designation-gated own list between view and announce.

The accessors being the choke point is what makes the rest free. The legal enumerator
(`legal/abilities.go`), `CanActivateAbilities` / `CanActivateManaAbilities` (Arrest keeps working on
granted abilities, because they are the host's), the board-wide activation gate (Pithing Needle,
Linvala, Cursed Totem: the source is the host), `producible_mana.go`'s CR 106.7 "could produce"
(Exotic Orchard sees a Lantern'd land's any-colour), the cost-modifier readers, the view and the bot
all read through them.

**Identical grants are not merged.** Two Cryptolith Rites give a creature two instances of the
ability (CR 113.2c allows multiple instances). For a mana ability this is harmless; for a trigger it
is the rules (two Dionuses, two untaps). One known weakness: two instances of the same bundle share a
`(source, label)` tally key, so "only once each turn" on a doubled granted trigger is counted
together. That is weaker than printed, no catalogued card reaches it except a doubled Dionus, and it
is declared, not modelled.

## Decision 6 — The auto-tapper plans every plannable ability of a permanent as mutually exclusive alternatives

`autoTapAbilityFor` takes the **first** plannable mana ability of each permanent. Under Cryptolith
Rite, a Llanowar Elves would only ever be planned for `{G}`, and a Forest under Chromatic Lantern
only for `{G}`. #779 already gives the solver mutually exclusive candidates for one source (one per
colour of "N mana of any one colour"). PR 2 extends that to one candidate set **per plannable
ability**, so the solver may pick the granted any-colour ability when the cost needs it.

Until PR 2 lands, the gap is declared at the ADR level, as ADR 0074 §7 declared the triggered-mana
surplus: the planner may fail to find a payment that exists. That is weaker than printed and safe,
and a manual tap always works.

**Creatures are planned last (owner decision, 2026-09-24).** Cryptolith Rite turns every creature
into a mana source, and an auto-paid cast must not tap the creatures the player meant to attack or
block with. So a **creature's granted** mana ability is planned only as a last resort. It comes after
every land, mana rock and other ordinary source, in the same late tier #1215 gave Treasures and other
sacrifice-cost sources. A granted mana ability on a noncreature permanent (a Forest under Chromatic
Lantern) is an ordinary source and is planned normally. The per-ability candidate fix above stays in
PR 2 either way.

*Narrowed 2026-12-26 (#8486):* a granted row on a creature that has a `{T}` mana row of its own
(Birds of Paradise under Llanowar) is planned like that creature's own row. The creature is tapped
for mana either way, so the grant taps no body the planner would not already tap. A creature with no
mana row of its own stays in the last-resort tier.

## Decision 7 — Grants from a resolving spell or ability are DATA: `ScopedGrant`

Until-end-of-turn grants (Feign Death, Retraction Helix, Fake Your Own Death), "for as long as"
grants (Ultima) and no-duration self-grants (Urza's Saga's chapters, CR 611.2a) are continuous
effects created by a resolution. Today that means a `ScopedStatic`, whose `Ability` is two closures.
That makes the snapshot census non-empty for as long as the effect lives: Urza's Saga would block
restore points for three turns, and an indefinite grant for the whole game.

A grant is fully described by data, so it gets its own registry:

```go
type ScopedGrant struct {
    Key       string       // game.GrantKey(bundle)
    Affected  []ObjectRef  // CR 611.2c: the set, locked at creation — {instance, entered-at}
    Source    ObjectRef    // for the wire label; LKI is enough
    Timestamp int64        // CR 613.7b
    Duration  Duration     // ADR 0063: plain data, one expiry function
    Label     string
}
```

`activeStaticAbilitiesLocked` adapts each live `ScopedGrant` into an engine-built layer-6 effect.
This is the pattern `controlStatic` uses for layer 2, and it sorts by timestamp with everything
else. `ClearExpiredScopedStaticsLocked` sweeps `ScopedGrant` through the same
`durationExpiredLocked`. The snapshot carries it, the schema version is bumped, and the drift test
classifies every field as `carried`. The census gains no row. A grant's object set is pinned
(ADR 0063 Decision 6), so a flickered target is a new object without it (CR 400.7). Ultima's "for as
long as that land has a blight counter" needs one more `DurationCondition`, on the pinned object's
counters, added in PR 4.

**Amended 2026-09-24 (#1497, owner decision 1 on ADR 0041's phase 3 amendment):** `ScopedGrant` is
not a registry of its own. It is the `grantAbilities` mod of ADR 0041 phase 3's `ScopedEffect`
record (`server/internal/game/scoped_effects.go`), which landed first and already gives it the pinned
set, the timestamp, the `Duration`, the sweep, the layer-pass adapter and `carried` in the drift
plan. PR 4 adds the `grantAbilities` kind to that vocabulary; see
[ADR 0041](0041-game-persistence.md), "Amendment, 2026-09-24 — phase 3: effects as data".

**Not a delayed trigger.** The issue offered #663's event-conditioned delayed trigger as an
alternative route for "until end of turn, target creature gains 'When this creature dies …'". It is
the wrong model. A granted trigger is an **ability of the creature**: a later Darksteel Mutation
removes it, it is gone if the creature phases or flickers, and it goes on the stack under the
creature's controller. A delayed trigger has none of those properties.

## Decision 8 — The wire: granted rows are labelled, and the bundle's text ships

- `ActivatedAbilityView` / `ManaAbilityView` gain `ref` (Decision 5) and
  `granted_by: {id, name} | null`.
- `CardView` gains `granted_abilities: [{text, source_id, source_name}]`. This covers granted
  **triggers**, which have no row and would otherwise be invisible. `AbilityGrant.Text` is the source
  of the text, for ADR 0083 Decision 6's reason: a trigger's `Label` is a log line, and the recipient
  has no printing that says it. #665 recorded this gap for copy grants ("A granted ability's TEXT is
  not projected onto the wire"); copy grants pick it up too.
- All of it is public. The grantor is on the battlefield or is a spell that resolved in front of
  everyone.

**Click behaviour (owner decision, 2026-09-24).** A permanent that has a granted mana or activated
ability opens its ability menu or picker on **left-click**. This extends #368's rule (a land with a
non-mana activated ability is clicked for that ability) to granted abilities on any permanent. The
sandbox tap stays in the context menu. There is **never a silent default** between two mana
abilities:
- a creature under Cryptolith Rite opens the picker;
- a Birds of Paradise under the Rite, with its own ability and the granted one, opens the picker;
- a Forest under Chromatic Lantern opens the picker;
- a land enchanted by Squirrel Nest opens its menu.

The client derives this from `granted_by` on the rows. The server needs no new flag.

**Rows (working default, not decided).** Until the owner answers the open question below, each
grantor gets one row, labelled with the grantor's name: two Cryptolith Rites mean two rows,
"from Cryptolith Rite". There is no board-level marker.

`aiseat` needs nothing. It reads the view and the move list, and still imports nothing from
`internal/game`.

## Decision 9 — Card-side vocabulary

Declared on the granting card, in the vocabulary a printed ability already uses:

```go
Grants: []AbilityGrant{{
    Key:  "cryptolith-rite/any-color",
    Mana: []ManaAbility{{Cost: ManaAbilityCost{Tap: true}, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}},
    Text: "{T}: Add one mana of any color.",
}},
Static: []game.StaticAbility{
    GrantAbilities(creaturesYouControl, "cryptolith-rite/any-color"),   // a class (the AppliesTo shape)
},
```

| Printed | Constructor |
|---|---|
| "Creatures you control have …", "Lands you control have …", conditional classes | `GrantAbilities(appliesTo, key)` |
| "All Slivers have …", "Sliver creatures you control have …" | `TribalAbilityGrant(TribeFilter{…}, key)` — the `TribalKeywordGrant` twin |
| "Equipped creature has …", "Enchanted land has …" | `GrantAbilitiesToAttached(key)` — the `GrantToAttached` twin |
| "Until end of turn, target creature gains …" | `GrantAbilitiesUntilEOT{Targets, Key}.Apply(ctx)` |
| "… gains …" for another duration, or none | `GrantAbilitiesForDuration{Targets, Key, Duration}.Apply(ctx)` |
| "loses all abilities and has …" (Ultima) | `LoseAllAbilities().AndGrant(key)` — one effect, one timestamp, as ADR 0046 §2 requires |

`TestEveryGrantKeyResolves` (the `TestEveryTokenKeyResolves` twin) fails the build if a constructor
names a key no card registered, or if a layer-6 grant names a bundle with a `Static` slot.

## Decision 10 — Out of scope, stated

- **Granted static abilities** (81 cards). The layer pass gathers every static *before* it walks
  layer 1, so a static that only exists after layer 6 is never gathered. Doing it properly needs a
  second gather after layer 6, restricted to layer 7. A granted static that would apply in layers 1-5
  is a CR 613 question this engine should not open for 81 mostly-niche cards. `Register` refuses the
  combination until an ADR amendment does it.
  *Lifted for a layer-7c static ("Equipped creature gets +3/+3") by the amendment of 2026-10-10
  (#2562): the second gather after layer 6. Layers 1-6, 7a and 7b stay refused.*
  *Lifted for layer 6, 7b and 7e by the amendment of 2026-10-15 (#3784): a granted layer-6 static
  joins the layer-6 bucket when its grant applies. Layers 1-5 and 7a stay refused.*
  *Narrowed by the amendment of 2026-11-10 (#5402): a granted layer-6 static may itself grant ONE
  fixed, catalog-registered bundle that carries no static, by an explicit opt-in
  (`StaticAbility.GrantsFixedBundle`). Every other granted grant, removal and borrow stays refused.*
- **Granted replacement effects and the CR 614.12 look-ahead**, including riot (Rhythm of the Wild).
  Riot is a keyword, so granting it already works once the keyword exists. What is missing is riot
  and "abilities it would have on the battlefield" as it enters. PR 1 moves Rhythm of the Wild off
  this seam in the registry.
- **"Has all activated abilities of …"** (Marvin, Necrotic Ooze, Drana and Linvala, Hazel's
  Brewmaster's caveat). The grant's content is another object's text, computed each pass, and it has
  no bundle key. This needs its own ADR. PR 1 moves Marvin to a seam of its own.
- **Granted triggered MANA abilities** (CR 605.1b on a recipient) and **granted loyalty abilities**.
  `AbilityGrant` gets no `ManaTriggers` slot. No card on the Waiting list needs either.
  *Lifted for loyalty abilities by [ADR 0109](0109-rule-gates-land-types-mana-and-cost-components.md)
  §2, owner decision 2 (2026-10-02): a granted loyalty row shares its host's CR 606.3 count, and its
  stack item names its grantor (`StackItem.GrantedBy`), so an emblem it creates is the grantor's.*
- **Grants to cards off the battlefield** ("creature cards in your graveyard have …"). Cast
  permissions are ADR 0066's; anything else waits for a card.
- **Grants to players.** Player keywords are ADR 0072's.
- **CR 113.11 "can't have".**
- **Migrating `WardGranted` / `WardAttached`.** Ward's cost is a parameter a bundle can hold, so it
  *could* move. The observable difference (who controls the ward trigger, and a warded recipient
  that later loses its abilities) is small, and #626 declared it. It is a follow-up, not a
  prerequisite.

## Consequences

- One lookup seam, still. #665's composite key becomes the home of every granted ability, copy or
  layer 6. The difference between the two is where the name lives: `Card` (copiable) or
  `Characteristic` (layered).
- `Characteristic` grows `GrantedAbilities` and a composed key. `ScopedGrant` is a new persisted
  registry, with a snapshot schema bump and drift-test rows.
- `AbilitiesRemoved` changes meaning to "own abilities removed". Every reader is audited in PR 1.
- **A behaviour change on existing cards.** A layer-6 removal on a keyword lord now strips the lord's
  grant from everything it applied to, whatever the timestamps (Decision 3). That is rules-correct
  and is pinned by a test.
- The wire gains `ref`, `granted_by` and `granted_abilities`. The activate verbs gain an optional
  `ref`.
- The coverage guard learns the mechanic. A caveat naming "gains" / "has '…'" on a card that now
  declares a layer-6 grant fails the build, as with every other mechanic probe.

## Proposed PR split

1. **The seam, no cards.** `Characteristic.GrantedAbilities`; the composed `CatalogAbilityKey`
   (empty-base, face-down, LKI); `mergedCatalogDef` merges mana; the memo and the benchmark;
   removal clears grants; the layer-6 grantor-dependency pre-sort (with the Lord of Atlantis
   regression test); the `AbilitiesRemoved` reader audit; readers returning own + intrinsic +
   granted; `ref` on the views, `legal.Move` and both activate verbs; `ErrStaleAbilityRef`;
   `granted_by` / `granted_abilities` on the wire; `AbilityGrant.Mana` / `.Text`;
   `TestEveryGrantKeyResolves`; registry moves for Rhythm of the Wild and Marvin. Tested with
   fixture bundles.
2. **Static and attached grants, mana and activated — the first slice players see (owner decision,
   2026-09-24).** The constructors, the auto-tapper's per-ability candidates with creatures' granted
   mana in the last tier (Decision 6), and client rendering with the left-click picker (Decision 8). Cards: Cryptolith Rite, Chromatic
   Lantern, Gemhide Sliver, Manaweft Sliver (lifting `batch31_test.go`'s hold), Rishkar, Jaheira,
   Insidious Roots, Great Divide Guide, The World Tree, Paradise Mantle, Necrotic Sliver, Squirrel
   Nest. Springleaf Parade moves off its token-template workaround.
3. **Granted triggers.** LKI dies triggers through `abilityKeyFromLKI`; Thornbite Staff (both
   halves); and Dionus and Agent of the Iron Throne moved off their source-side approximations onto
   the seam (owner decision, 2026-09-24). Tests pin the two behaviour changes: after a control
   change the trigger belongs to the recipient's controller, and a recipient whose own abilities are
   removed later loses the grant.
4. **Duration grants.** `ScopedGrant` with persistence and the drift test;
   `GrantAbilitiesUntilEOT` / `ForDuration`; the blight-counter `DurationCondition`. Cards: Feign
   Death, Fake Your Own Death, Malakir Rebirth (the spell face), Retraction Helix, Urza's
   Saga, Ultima.

#754 stays open until PR 4 merges, per the claim comment.

## Test plan (across the PRs)

- `game/granted_abilities_test.go`:
  - A grant on an uncatalogued bear and on a face-down 2/2.
  - Removal before and after a grant, in both orders (CR 613.6).
  - Blood Moon plus a Lantern-style grant (CR 305.7).
  - A removal on the grantor strips the grant whatever the timestamps, and two mutual removals fall
    back to timestamp order (CR 613.8a/b).
  - The same fixture on a keyword lord.
  - A token copy and a Clone of a granted creature do not copy the grant (CR 707.2).
  - A granted `{T}` ability refused on a summoning-sick host and allowed with haste (CR 302.6).
  - Another player's Sliver activated by its controller only.
  - A granted ETB trigger fires for a creature entering under an existing grant (CR 603.6a).
  - A granted dies trigger fires from LKI in a single death and in a simultaneous wipe (CR 603.10a).
- `game/granted_abilities_ref_test.go`: a grant vanishing between view and announce is
  `ErrStaleAbilityRef` with nothing paid, and an absent ref is accepted.
- `legal/granted_abilities_test.go`: every enumerated granted move dispatches (`dispatchAll`), and a
  removed grant is not offered (#544).
- `game/autotap_granted_test.go` (PR 2):
  - Llanowar Elves under Cryptolith Rite pays `{U}`.
  - A cost that lands, rocks and Treasures can pay taps no creature for granted mana.
  - A creature's granted mana is used only when nothing else can pay.
  - A Forest under Chromatic Lantern is planned as an ordinary source.
- Client (PR 2): left-click on a permanent with a granted mana or activated ability opens the menu
  or picker, including a creature under Cryptolith Rite, a Birds with both kinds and a Squirrel
  Nest land; the sandbox tap is still in the context menu.
- Card tests for Dionus and Agent of the Iron Throne (PR 3): the trigger's controller after the
  recipient changes control, and the grant lost to a later removal on the recipient.
- `game/scoped_grant_test.go`: until-end-of-turn expiry at cleanup, the pin on a flicker, and a
  snapshot round trip with an empty census (PR 4).
- `protocol/granted_abilities_view_test.go`: `granted_by`, `ref` and `granted_abilities` on every
  viewer.
- Card tests per PR, asserting behaviour rather than labels.

## Owner decisions (2026-09-24)

The owner answered four of the five open questions this ADR was proposed with. The ADR stays
**Proposed** until the owner accepts it.

1. **Slice 1.** PR 2 as proposed. Mana and activated static grants (about a dozen cards) are the
   first slice players see, and triggers follow in PR 3.
2. **Click behaviour.** A permanent with a granted mana or activated ability opens its ability menu
   or picker on left-click. This is #368 extended to granted abilities, and the sandbox tap stays
   in the context menu. It covers a permanent with its own and a granted mana ability (always the
   picker, never a silent default) and Squirrel Nest's land. See Decision 8.
3. **Auto-tapper.** A creature's granted mana abilities are planned only as a last resort, in the
   late tier #1215 gave Treasures. The per-ability fix stays in PR 2. See Decision 6.
4. **Dionus and Agent of the Iron Throne.** They move onto the seam in PR 3, with tests pinning the
   changed control and removal behaviour.

## Amendment 2026-09-24 — what PR 1 built, and where it differs

PR 1 (the seam, no cards) shipped as planned, with four differences.

1. **The grant is a declaration on the static, not a call in `Apply`.** A layer-6 static names its
   bundles in `StaticAbility.GrantAbilities []string`, and the engine appends the `GrantedAbility`
   (with the static's source as the grantor) after the static's `Apply`, in the same timestamp slot.
   This is `RemovesAbilities`' reason: the grantor has to be the effect's source, and the key list
   has to be data a test can read. `effects.GrantAbilities(appliesTo, keys...)` is the constructor.
   `TestEveryGrantKeyResolves` walks every registered def's statics rather than scanning source.
2. **The composed key is not cached per pass.** Decision 2 §4 asked for the composed key to be
   written once per layer pass. The only home for it is an unexported field on `Characteristic`,
   which the snapshot drift guard forbids because `Characteristic` is embedded by value in
   `GameSnapshot` (last-known information). The alternative, a field on `Card`, would add 40 bytes
   to a struct whose layout is packed on purpose. So `CatalogAbilityKey` composes on each call. That
   costs one small allocation for an object that carries a layered grant, and nothing for any
   other object. The merged `CardDef` IS memoised, process-wide rather than per game, and
   validated: each entry records the definition pointer each part resolved to, and a hit
   re-resolves the parts and compares them. So a test that swaps `CatalogLookup` misses rather than
   reading stale data. The benchmark (`BenchmarkGrantedAbilityReaders`, 40 creatures) on an AMD
   9800X3D:

   | Board | recompute | trigger harvest | rows with refs |
   |---|---|---|---|
   | no grant | 8.5 µs, 161 allocs | 3.3 µs, 0 allocs | 5.8 µs, 0 allocs |
   | two grantors, three bundles | 16.9 µs, 425 allocs | 7.0 µs, 40 allocs | 19.5 µs, 360 allocs |

   The no-grant arms take the pre-ADR code path and allocate exactly what they did before.
3. **`granted_abilities` is redacted with the ability rows.** Decision 8 calls it public. It is, for
   every card the viewer can see. For a face-down permanent's non-controllers it is cleared along
   with `mana_abilities` and `activated_abilities`. A grantor's "applies to" is a closure that can
   read the card underneath, and the redaction does not publish fields on that basis.
4. **The seams moved off this one have no issues of their own yet.** The registry lists riot (Rhythm
   of the Wild) and "has all activated abilities of" (Marvin) as separate seams. Both still point
   at #754 until the owner files an issue for each.

Every other part of the PR 1 list is as written above.

## Amendment 2026-09-24 — what PR 2 built

PR 2 was split at its natural seam: the server half (constructors, the auto-tapper and the cards) is
one PR, and the client picker is the next.

- **Constructors:** `TribalAbilityGrant` and `GrantAbilitiesToAttached` as planned, plus two bundle
  helpers, `AnyColorManaGrant` and `TapForManaGrant`.
- **Auto-tapper (Decision 6):** a permanent contributes one candidate per acceptable mana ability,
  as mutually exclusive alternatives. The plan entry carries the booked ability's ref, and the
  executor re-finds that ability through the same picker. A creature's granted mana shares the
  last-resort tier with sacrifice-self sources. Inside the tier it is a peer of a Treasure and
  comes ahead of an Eldrazi Spawn. The per-ability change also finds payments for permanents that
  already had two plannable abilities: an uncatalogued dual land, whose two intrinsic land types
  used to plan as its first colour only.
- **Cards:** Cryptolith Rite, Chromatic Lantern, Gemhide Sliver, Manaweft Sliver, Necrotic Sliver,
  Rishkar, Jaheira (caveat: no Background, like Ganax), Insidious Roots, Great Divide Guide, The
  World Tree, Paradise Mantle, Squirrel Nest, and Springleaf Parade.
- **Springleaf Parade:** its Shapeshifter token template (slug `springleaf-shapeshifter`) is
  deleted, and the token is now a plain row. A live game saved with one of those tokens restores it
  flagged `AbilitiesLostOnRestore`. That path is the #522 rule; the snapshot corpus holds no such
  token.
- **Coverage:** a new mechanic row, "an ability granted to another permanent", with an exact probe
  on `StaticAbility.GrantAbilities`. It is the row the roadmap seam borrows.

## Amendment 2026-09-24 — what PR 3 built

- **Granted triggers.** PR 1 had already wired the mechanics: the battlefield walk and the
  simultaneous-exit walk read the composed key, and the dies harvest reads `AbilityKeyFromLKI`.
  PR 3 pins them with engine tests:
  - a single death and a wipe that takes the grantor with it (CR 603.10a);
  - the trigger belongs to the host's controller.
- **One engine change.** The trigger harvest now catches the layers up
  (`RecomputeLayersIfStaleLocked`) before it harvests an `EventETB`.
  - Why: a creature entering under a grant has a nil layer cache when its entry announces itself,
    so its granted "when this creature enters" was missed. CR 603.6a looks at the permanent as it
    exists on the battlefield.
  - Scope: ETB events only, and only when the cache is stale. By then the entry has landed every
    card it moves.
  - Side effect: other ETB triggers now also see the entering permanent's layered
    characteristics, where before they saw its printed ones. That is the rules answer.
- **Cards.**
  - Thornbite Staff is new, with two granted bundles: the ping and the untap-on-death trigger.
  - Dionus, Elvish Archdruid is now a real grant to Elves you control. "Only once each turn" reads
    the per-object trigger tally instead of walking the event log.
  - Agent of the Iron Throne is now a real grant to commander creatures you own. Its
    stolen-commander caveat is gone, and it is now `CompletenessFull`.
  - Both used to carry the trigger on the grantor. The tests pin the two behaviour changes the PR
    plan names: after a control change the trigger is the recipient controller's, and a later
    ability removal on a recipient takes the grant.
- **Declared, unchanged.** Two instances of one bundle share one tally key (Decision 5). This is
  reachable for Dionus only through a legend-rule-exempt copy.
- **Out of scope.** PR 4 (duration grants) is no longer this ADR's registry. Per the #1545
  decision, it lands as a `grantAbilities` mod on ADR 0041 phase 3's `ScopedEffect`.

## Amendment 2026-09-24 — what PR 4 built

PR 4 is [#1584](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1584). Per the #1545 decision it
is not a `ScopedGrant` registry. It is one more mod kind on ADR 0041 phase 3's `ScopedEffect`.

- **The mod.** `grantAbilities` (`game.ModGrantAbilities`), layer 6, built with
  `game.GrantAbilitiesMod(keys...)`. It reads a new `Mod.Grants []string` (JSON `grants`, omitted
  when empty), which holds keys in `GrantKey` form. ADR 0041's sketch called the field `keys`; the
  shipped name is `grants`, so it cannot be mistaken for keyword strings.
  - The kind string is an on-disk identity: it is never renamed and never reused.
  - The field is additive within v7, and the shape file records it. A v7 binary from before PR 4
    meets an unknown kind and an unknown `grants` key, and refuses the file (ADR 0041 P4). So no
    schema bump.
- **The adapter.** `adaptScopedEffects` gives the record's layer-6 `StaticAbility` a
  `GrantAbilities` list. That is the declaration a granting static makes (PR 1, amendment item 1),
  so the engine writes `GrantedAbility{Key, Source}` in the record's timestamp slot, with the
  record's source as the grantor. Every downstream reader is the static grant's code, unchanged:
  - `CatalogAbilityKey` and the `grant:` refs;
  - the ability rows and the auto-tapper's tiering;
  - the trigger harvest, including LKI dies triggers;
  - CR 613.6: a later removal takes the grant, an earlier one does not;
  - CR 707.2: the copiable values never read the layered result.

  The adapter memo (#1558) needs nothing new: the grant keys hang off the record's `Mods`, whose
  address is already part of the memo key.
- **The affected set and the duration.** Both come from the record: the set is pinned at resolution
  (CR 611.2c), and the duration is an ADR 0063 `Duration`.
  - A flickered or reanimated recipient is a new object without the grant (CR 400.7). Feign Death's
    returned creature does not return again.
  - A grant with no stated duration (CR 611.2a, Urza's Saga) is `IndefiniteDuration` pinned to its
    object, so the record is swept when the object leaves.
- **Validation, three places.**
  1. At resolution, the card-side builder refuses a bundle the catalog does not register, or one
     with a `Static` slot (Decision 10). `ScopedEffectFor` applies the same check to a hand-built
     mod.
  2. At build time, `TestEveryDurationGrantKeyResolves` scans the catalog's source for every
     `GrantAbilitiesFor{Keys: …}` literal and every `game.GrantAbilitiesMod(…)` call. It resolves
     each key from a string literal or a package-level constant and holds it to the same rule. A
     boot-time walk cannot see these keys, because they live in `OnResolve` closures.
  3. At restore, a `grantAbilities` mod naming an unregistered bundle, or naming none, is refused
     with `ErrUnknownEffectKey`, and the file is kept. This is the same refusal an unknown kind gets.
- **Card-side vocabulary.** Decision 9 planned two constructors. PR 4 ships one:
  `effects.GrantAbilitiesFor{Target | Match, Keys, Also, Duration, Label}`.
  - A zero `Duration` is "until end of turn".
  - `Also` carries the rest of the same effect at the same timestamp. Fake Your Own Death's
    "gets +2/+0 and gains …" is one record. The grant is applied after `Also`, so a removal in
    `Also` empties the list before the grant is written (ADR 0046 §2).
  - `game.GrantAbilitiesMod` inside a `ScopedEffectFor` works too.
- **One engine addition.** `Game.ReturnFromGraveyardWithCountersForEffect` carries "with a +1/+1
  counter on it" as a CR 614.1c "enters with" clause on the entry event, beside `tapped`.
  - Why: Hardened Scales sees the counter, and an ETB trigger finds it already there.
  - Shared body: the granted "return it to the battlefield tapped" dies trigger is
    `effects.returnThisCreatureFromGraveyard`.
- **Cards.** Feign Death, Fake Your Own Death, Malakir Rebirth (the spell face), Retraction Helix
  and Urza's Saga. All are `CompletenessFull`. The corpus gains `v7/duration_grants.json`, a new
  file holding Feign Death's grant and Fake Your Own Death's two-mod record.
- **Not built.** Ultima, Origin of Oblivion needs two more pieces:
  - a `DurationCondition` held by a counter on the pinned object ("for as long as that land has a
    blight counter on it");
  - a layer-4 "loses all land types" mod, which needs CR 205.3i's list of land types in the engine.

  Both are small, but neither is a grant, so they are left for their own change. The registry's
  `Waiting` list keeps Ultima. Teferi's Talent (granted loyalty abilities) stays out of scope per
  Decision 10.

## Amendment 2026-10-08 — a token template can declare the bundles it grants (#1945)

The Sorcerer, Young Hero and Chef Roles are token Auras that give the enchanted creature a
TRIGGERED ability ("Whenever this creature attacks, scry 1."), so the question was whether this
ADR's machinery already grants triggered abilities. It does: a bundle's `Triggered` slot is read
through `TriggersForCard` with the recipient as the trigger's source, so "this creature" is the
host by construction (Decision 4) and the ability is controlled by the host's controller, not the
Role's. Dorothea's Retribution was the first Aura to use it.

What was missing was a place for a TOKEN to declare a bundle. `Spec.Grants` belongs to a card with
an oracle ID, and a Role has none. The change is one slot:

- `tokenTemplate.Grants []AbilityGrant` (`cards/effects/token_catalog.go`). The token registry
  runs each bundle through the same boot-time checks as a card's (`checkGrants`: a key, an ability,
  a `Text`, a catalog-wide unique key, no `ActiveWhen`, no off-battlefield zone) and files it under
  `game.GrantKey(Key)` in the same `defs` map. `TestEveryGrantKeyResolves` therefore covers token
  grants with no change.
- The token's own `Static` names the bundle with `GrantAbilitiesToAttached(key)`. Keys are
  namespaced with the token's slug (`sorcerer-role/scry`, `young-hero-role/counter`,
  `chef-role/food`).

The closure rules are unchanged. A granted trigger's `Effect` reads everything off the item
(`item.SourceCardID` is the enchanted creature, `item.Controller` its controller) and captures
nothing, and a Young Hero's intervening "if its toughness is 3 or less" is checked in `AppliesTo`
and again in the effect (CR 603.4). None of the three triggers is optional or targeted, so no
enumerator or bot change was needed.

**Not covered.** The Questing Role ("has all the abilities of Questing Beast") still waits: two of
Questing Beast's abilities are card slots rather than bundle abilities (`BlockRules`, and
`DamageCantBePrevented`), and a granted block rule or damage-prevention rule has no bundle slot.

## Open questions for the owner

This is a product decision the code and the rules do not settle. The ADR does not answer it.

1. **Presentation of granted abilities.** Should identical grants from two sources (two Cryptolith
   Rites) show as one row or two? Should a permanent carrying a granted ability get a board-level
   marker, or is the labelled row in its menu enough? *Working default until decided:* one row per
   grantor, labelled with the grantor's name, and no board marker (Decision 8).


## Amendment 2026-10-09 — a bundle can be granted to a CLASS of planeswalkers (#2797, ADR 0140)

Decision 10's loyalty exclusion was lifted by ADR 0109 §2 for an Aura that enchants one planeswalker.
Reality Fracture prints the same grant to **every planeswalker its controller controls**: "Planeswalkers
you control have '[−8]: Create an 8/8 blue Leviathan creature token with hexproof.'" (Kiora of Salt and
Sand), and the same shape on Sanctum Lurker, Avatar of Burgeoning Echoes and the "Way of the …" cycle.

Nothing in the engine changes. A bundle row with a `LoyaltyCost` is the recipient's row, so the walker
pays the cost (CR 606.6) and CR 606.3's once-per-turn count is the walker's, shared with its printed rows
and with every other grantor's, in either order. What the class form adds is the recipient predicate,
read live every layer pass: a planeswalker that arrives after the grantor has the row at once, and one
that leaves takes it with it. The card side is `effects.PlaneswalkersYouControl` and
`effects.GrantAbilitiesToYourPlaneswalkers(keys…)` (`planeswalker_grants.go`).

Pinned by `TestKioraGrantsTheLoyaltyAbilityToEveryPlaneswalkerYouControl` (mine, an opponent's, one that
arrives later, the grantor leaving), `TestKioraGrantedMinusEightMakesALeviathan`,
`TestClassGrantedLoyaltyAbilitySharesTheWalkersOncePerTurn` (three orders, including two grantors), and in
`internal/legal` `TestEnumeratorOffersTheClassGrantedLoyaltyAbility` and `TestWireViewShowsTheClassGrantedLoyaltyRow`
(the bot's list and the client's menu). A granted STATIC to planeswalkers (Tomik, Orzhov Lawmage's
"No more than one creature can attack this planeswalker each combat") stays out of scope under Decision 10.

## Amendment 2026-10-09 — a bundle can carry an attack limit (#2821)

Tomik, Orzhov Lawmage reads 'Planeswalkers you control have "No more than one creature can attack this
planeswalker each combat."' The amendment above left it out under Decision 10, as a granted static. It is
not one in Decision 10's sense. Decision 10 refuses a granted `StaticAbility` because the layer pass gathers
statics before layer 1, so one that only exists after layer 6 would never be gathered. An attack limit
(`game.AttackLimit`, ADR 0045 Decisions 43-47) is not a layer effect: the attack check reads every limit live
through `CatalogAttackLimits`, keyed by `catalogAbilityKeyOf`, and that key is already the recipient's
composite key with its layer-6 grants on it.

So the change is one bundle slot:

- `AbilityGrant.AttackLimits []game.AttackLimit` (`cards/effects/ability_grant.go`), projected by
  `buildGrantDef` and counted by `checkGrants` as an ability.
- `mergeCatalogParts` (`game/copy_grants.go`) appends a bundle's `AttackLimits` to the merged definition,
  as it does `LegendRuleExemptions`.

The limit's source is the recipient, so `AttackLimitAttackingThis` counts attacks on the recipient and each
planeswalker is limited on its own. The grant follows the layer pass: a walker that arrives later is limited
at once, one that changes control stops being limited, and every limit ends when Tomik leaves. A
`StaticAbility` in a layer-6 bundle is still refused.

Pinned by `TestTomikLimitsEachOfYourPlaneswalkersToOneAttacker` (two walkers counted on their own, the
player unlimited, and the enumerator agreeing with the verb at every target) and
`TestTomikLimitEndsWithTomik`.

## Amendment 2026-10-10 — a permanent that becomes an Equipment (#2562)

The Irencrag reads: "Whenever a legendary creature you control enters, you may have The Irencrag become a
legendary Equipment artifact named Everflame, Heroes' Legacy. If you do, it gains equip {3} and 'Equipped
creature gets +3/+3' and loses all other abilities." The 2023-09-01 ruling says the change lasts indefinitely.
The issue named three missing pieces: a mod that sets a NAME, a granted equip on a permanent that was not an
Equipment, and a granted STATIC, which Decision 10 refused. This amendment adds the first and third. The
second was already there.

**1. A granted static, layer 7c only.** Decision 10 said what doing it properly needs: a second gather after
layer 6, restricted to layer 7. `game.grantedStaticEffectsLocked` (`game/granted_statics.go`) is that gather.
The layer pass calls it once the layer-6 bucket and the can't-have strip have run, so each permanent's
`GrantedAbilities` is final. It appends one effect per static of each granted bundle, with the HOST as the
static's source. So "equipped creature" is whatever the host is attached to (CR 301.5f), read by the static's
own `AttachedToSource`. The rules this leans on all come out right with no further code:

- CR 613.6. A removal on the host sorted after the grant empties `GrantedAbilities` in its own slot, so the
  static is never gathered. One sorted before it leaves the grant, and the static applies. So the gathered
  effect is not `live`: whether the host still has the ability is what the grant list already says. The host's
  `AbilitiesRemoved`, which The Irencrag's own "loses all other abilities" sets, is about its OWN abilities.
- CR 613.8a. A removal on the GRANTOR takes the grant, so nothing is gathered.
- CR 707.2. A layer-6 grant is not copiable, so neither is the static it carries.

Only sublayer 7c (CR 613.4c, "+N/+N") is allowed. Every 7c effect adds, and addition commutes, so the
effect's timestamp cannot change the answer. A granted 7a or 7b static would need CR 613.7a's timestamp ("the
timestamp of the effect that created the ability, if that is later"), and `GrantedAbility` does not carry it.
No card needs one yet. `game.GrantedStaticProblem` is the one statement of what a layer-6 bundle may carry: a
7c static with `AppliesTo` and `Apply`, no removal, no grant, no `ActiveWhen`, no zones and no invalidation
hint (the hints are read off the battlefield's own statics, which a granted one is not). Three readers use it:

- `TestEveryGrantKeyResolves`, for a static grant;
- `GrantAbilitiesFor` / `checkGrantMods` and `TestEveryDurationGrantKeyResolves`, for a resolved grant;
- the gather itself, which skips any other shape.

A copy grant (CR 707.9a) may still carry any static, since the copy's own statics are gathered before layer 1.

**2. Two new `ScopedEffect` mods** (`game/become_named.go`). Each is an on-disk identity like every other
kind, and an older binary refuses a file naming one (ADR 0041 P4):

- `setName`, layer 3. CR 612.8: an effect that sets an object's name is a text-changing effect, and the
  object "loses any names it had and has only the specified name". It reads `Text`. The legend rule
  (`legendRuleChoicesLocked`), every "named" check (`PermanentHasName`) and the wire already read the
  EFFECTIVE name, so the new name is the one they see. Two Everflames are a legend-rule pair. An Everflame
  and an unchanged Irencrag are not.
- `setTypes`, layer 4. "Becomes a [supertype] [subtype] [card type]" with no "in addition to its other
  types" is CR 205.1a's set. The card types become `Types`, but an instant or sorcery keeps that type. Each
  new subtype replaces the object's subtypes of the same set (artifact types, creature types, and so on).
  The subtypes of a card type the object no longer has go with it. `Supertypes` are gained and the others
  kept (CR 205.4b). The subtype sets are CR 205.3g-k's lists. A subtype on none of them, in practice a
  planeswalker type, is never dropped, which is the conservative reading for a list the engine does not
  carry. `Mod.Supertypes` is the one new field. It is additive, recorded in the shape file, and refused on
  every other kind.

**3. Granted equip needed nothing new.** Equip is an activated ability of the permanent (CR 702.6a). A bundle
row built with `effects.EquipAbility` is the host's own row (Decision 4), so its controller activates it, at
sorcery speed, and `AttachSourceToTarget` attaches the host. The attach legality checks (CR 301.5c, 704.5n)
already read the EFFECTIVE subtype. So a permanent that becomes an Equipment in layer 4 can be attached, and
one that stops being one falls off. An Equipment that is also a creature still can't equip
(`equipmentCreatureMayEquipLocked`, ADR 0036 decision 21), whichever effect made it either.

**The Irencrag** resolves one `ScopedEffect` record pinned to itself with no duration
(`IndefiniteDuration`, pinned, so it ends only if the permanent becomes a new object). The record is:

- `setName("Everflame, Heroes' Legacy")`;
- `setTypes([Artifact], [Equipment], Legendary)`;
- `loseAllAbilities`;
- `grantAbilities(equip {3}, "+3/+3")`.

All four mods share one timestamp. The removal comes before the grant in the same slot (ADR 0046 §2). It is
data, so the table stays a restore point.

**Other cards on the seam.** Gemcutter Buccaneer ("Treasures you control are Equipment in addition to their
other types and have 'Equipped creature gets +2/+0,' equip Pirate {1}, and equip {3}") is a layer-4
`effects.AreAlsoEquipment` plus a layer-6 grant of three bundles. Puresteel Paladin's metalcraft clause grants
equip {0} beside each Equipment's own (CR 702.6d). Both drop their caveats.

**Not covered.** A granted static in layers 1-6, 7a or 7b ("As long as enchanted permanent is an Equipment, it
has 'Equipped creature gets +1/+0 and has haste'", the Runes) stays refused. So does Dan Lewis's "noncreature,
non-Equipment artifacts … are Equipment … and have …", whose layer-6 half would read the layer-4 result it
depends on, and Bludgeon Brawl's equip {X} with X per artifact.

Pinned by `TestTheIrencragBecomesEverflameAndEquips`, `TestTheIrencragDeclinedStaysTheIrencrag`,
`TestTheIrencragIgnoresAnOrdinaryCreature`, `TestTheLegendRuleSeesEverflamesName`,
`TestEverflameSurvivesASnapshotRoundTrip`, `TestGemcutterBuccaneerTreasuresAreEquipment`,
`TestPuresteelPaladinGrantsEquipZeroWithMetalcraft` (`internal/cards/effects`) and, in `internal/game`,
`TestSetTypesFollowsTheTypeRules`, `TestBecomeNamedModProblems` and the two new rows of
`TestEveryModKindAppliesInItsLayer`.

## Amendment 2026-10-13 — a static can give an activated ability to CARDS in a hand, graveyard or exile (#3233)

Satoru Umezawa prints "Each creature card in your hand has ninjutsu {2}{U}{B}." Decision 4 refused a bundle
ability that functions off the battlefield, because the layer pass reaches permanents alone and the grant
would have had nowhere to live. This amendment gives it somewhere, for **activated abilities only**.

**1. The declaration.** `StaticAbility.GrantZone` (`ZoneHand`, `ZoneGraveyard` or `ZoneExile`; empty is the
battlefield, as before) sits beside `GrantAbilities`. `AppliesTo` is asked of each CARD in that zone of every
seat, with the static's source as `source`. Build it with `effects.GrantAbilitiesInZone(zone, appliesTo, keys…)`
and `effects.CardsYouOwn(match)`. The battlefield gather skips such a static, as it skips `AffectsSpells`, so a
predicate written for a hand card cannot reach a permanent. `AbilityGrant.Zone` says where a bundle's
recipients are. For a non-battlefield zone `Register` accepts activated abilities only, each of which must
list that zone in `Zones` and must not need a permanent to pay. `TestEveryGrantKeyResolves` checks the
static's zone against its bundle's.

**2. The stamp.** The grant is a layer-6 effect (CR 613.1f, 113.10), so it is a layer-pass step. It is
modelled on the stack keyword step (ADR 0107 §3), because a card off the battlefield has no layered
characteristic. `zoneGrantPassLocked` runs after layer 2 has settled control. For each card the static
accepts it appends the same `GrantedAbility` data a permanent's grant is (bundle key, grantor, activator) to
`Card.zoneGranted`, in the grantor's timestamp order (CR 613.7). Nothing else is stored: no closure, no
second field, no new wire or snapshot shape. `zoneGranted` is rebuilt, never snapshotted (the drift test
classifies it `rebuilt`), and a Clone shares the immutable slice.

**3. The one reader.** `activatedAbilityRows` reads `abilityGrantsOf(c)`, which is a permanent's layered
grants or, off the battlefield, `zoneGranted`. So the activation path (`ActivateCatalogAbility`, ref check,
`MayActivate`, `AbilityFunctionsFromZone`), the wire's `zone_abilities` row (with `granted_by`), the legal
enumerator (so a bot is offered it) and the stack item's `catalog/activated` ref all see a granted hand
ability with no change of their own. The ref is `grant:<bundle>:<i>:<n>`, so two Satorus are two rows
and a stale ref is refused. Undo and restore resolve the ref from the bundle's own catalog key, not from the
source card.

**4. When it ends.** The grant is re-derived on every pass, so it ends the pass after its source leaves the
battlefield or loses its abilities (CR 113.6, 613.6; the judgement is the battlefield pass's final answer,
as the spell statics are judged). `MoveCard` clears `zoneGranted`, since the card is a new object (CR 400.7).
A card ENTERING a hand, graveyard or exile while a source grants into that zone bumps the layer version
(`layerVersionBump`, gated on a live source), because that move alone invalidates nothing; a card drawn
while Satoru is out has the ability at once.

**5. Not covered.** Triggered, static and mana abilities on cards off the battlefield. The command zone (a
commander's text names it). An exact CR 613.7 ordering for a grantor whose own static is newer than the
effect that silences it: no pair of cards in the catalog makes it observable, and exactness would mean
running this step inside the bucket loop. Dynamic costs ("encore {X}, where X is its mana value", Graywater's
Fixer) need a bundle ability whose cost is read off the recipient, which nothing declares yet.

**Cards.** Satoru Umezawa (Full: the hand grant, plus a once-a-turn look trigger that reads the activation
event's label, so a printed or a granted ninjutsu triggers it), Rhet-Tomb Mystic and Tectonic Reformation
(cycling to cards in hand), Sedris, the Traitor King and Solemn Doomguide (unearth to cards in a graveyard).

Pinned by `TestSatoruGivesCreatureCardsInHandNinjutsuWhileHeIsOut`, `TestACardDrawnWhileSatoruIsOutHasTheGrant`,
`TestTwoSatorusGiveTwoNinjutsuRows`, `TestASilencedSatoruGrantsNothing`,
`TestHandGrantsSurviveCloneAndSnapshotRestore`, `TestAGrantedNinjutsuReturnsTheAttackerAndPutsTheCreatureInAttacking`,
`TestAGrantedNinjutsuRefusesAStaleRef`, `TestSatorusLookTriggersOncePerTurnOffAnyNinjutsu`,
`TestGraveyardGrantsUnearth`, `TestAGrantedUnearthReturnsTheCreatureFromTheGraveyard`,
`TestGrantedCyclingCyclesTheCard`, `TestAZoneGrantEndsWhenTheCardChangesZone`,
`TestZoneGrantRegistrationRefusals` (`internal/cards/effects`), `TestAGrantedNinjutsuIsEnumeratedForABot`
(`internal/legal`) and `TestAGrantedHandAbilityIsAZoneAbilitiesRowForItsOwnerOnly` (`internal/protocol`).

## Amendment 2026-10-15 — a granted static in layer 6, and the timestamp it carries (#3784)

Dancer's Chakrams reads "Equipped creature gets +2/+2, has lifelink and 'Other commanders you control get
+2/+2 and have lifelink,' and is a Performer in addition to its other types." The quoted ability is a static
the equipped CREATURE has. Its +2/+2 is a granted layer-7c static, which the amendment of 2026-10-10 already
applies. Its lifelink is a granted layer-6 static, and `GrantedStaticProblem` refused it. Putting the lifelink
on the Equipment instead would keep it working after the creature lost its abilities, which is stronger than
printed, so the card was left out (#3784, from deck #3657). The Kaldheim Runes ("As long as enchanted
permanent is an Equipment, it has 'Equipped creature has flying.'") and Giant's Amulet ("has 'This creature
has hexproof as long as it's untapped.'") waited on the same thing.

**1. The ordering, from CR 613.8a and 613.7a.** A granted layer-6 static does not exist until the effect that
grants its bundle applies, and that effect is in the same layer. CR 613.8a calls that a dependency: applying
the grant changes the static's existence, so the static waits for the grant. CR 613.7a gives the static its
timestamp: the host's, "or the timestamp of the effect that created the ability, if that effect is later".
That is never earlier than the grant's. So the static's place in the bucket is fixed by two rules, and both
point the same way: after its grant, and at its own timestamp among everything else.

`applyBucketLocked` therefore runs the layer-6 bucket through `applyGrantingBucketLocked`
(`game/granted_statics.go`). After each effect it looks at the grants that effect just wrote. For every
bundle that carries a layer-6 static, it inserts that static into the part of the bucket still to run, after
every effect whose timestamp is earlier or equal. No re-run of the bucket and no fixed point: the static
enters the queue where it belongs and is applied when the loop reaches it. A bucket that grants no
static-bearing bundle runs exactly as the plain loop did. The first test of that is one length comparison
per effect.

**2. A removal on the host is the second dependency.** A removal still waiting in the bucket that applies to
the HOST would take the grant away, so it changes the static's existence too (CR 613.8a, Decision 3's rule
from the other side). The inserted static goes after the last such removal, whatever the timestamps. When its
turn comes, the static asks whether the host still has the grant, matching the bundle key and the grantor,
before its own `AppliesTo` (`grantedStaticEffect.AppliesTo`). That is how a host that loses all abilities
after the Chakrams are attached stops buffing the commanders, and how one that lost them before keeps the
grant (CR 613.6) and the buff with it.

A removal on a RECIPIENT is not a dependency. The static's existence does not depend on it, so the two sort
by timestamp, as two keyword effects always have. A commander that lost its abilities before the Chakrams
were attached gets the lifelink back; one that loses them afterwards does not. Applying granted layer-6
statics after the whole bucket would get the second case wrong, and that is why the static is inserted
rather than appended.

**3. The timestamp is pass-local.** `GrantedAbility` does not carry the grant's timestamp, and it does not
need to. It is embedded by value in last-known information and in the snapshot corpus, and it is only
meaningful inside one pass. `applyOneEffectLocked` records each grant of a static-bearing bundle on the pass
state (`layerPassState.granted`: host, bundle, grantor, the granting effect's timestamp). The layer-6
insertion reads it as it goes. The layer-7 gather after the bucket reads it to give each granted 7b, 7c or 7e
static the same CR 613.7a timestamp. So 7b and 7e are allowed now: a granted "set" or "switch" sorts against
the host's own effects by the right timestamp. Nothing is persisted, and there is no new wire field.

**4. What a granted static still may not be** (`GrantedStaticProblem`, the one statement):

- Layers 1-5. The host's own layers 1-5 are applied before layer 6 gives it the ability, and CR 613.6 does
  not reach back. No card in the catalog asks for one.
- Sublayer 7a. A characteristic-defining ability is never one another object grants (CR 604.3a).
- A removal, a grant or a borrow. Each one changes which grants exist, which would put the bucket into a loop
  with no guaranteed end ("this creature has 'creatures you control have "…"'"). The issue asked for
  `GrantAbilities` on a granted static. No printed card needs it: lifelink, flying, haste, hexproof and the
  rest are keyword tokens an `Apply` appends, not bundles. So the refusal stands, and the amendment says why.
- The refusals the 2026-10-10 amendment listed: `ActiveWhen`, zones, spells and invalidation hints.

**5. Other layer-6 dependencies stay timestamp order.** A layer-6 effect whose "applies to" reads a keyword
a granted static gives ("creatures with lifelink have …") is not reordered, as Decision 3 already says of two
grants. No catalogued pair reaches it.

**Cards.** Dancer's Chakrams (Full), the five Kaldheim Runes (Rune of Flight, Rune of Might, Rune of
Mortality, Rune of Speed, Rune of Sustenance; Full) and Giant's Amulet (Full; its tap-state hexproof is
re-read on every tap, which already invalidates the layer cache). Each one's quoted ability is a granted
bundle, so it goes away when the host loses its abilities. The Equipment or Aura stays attached.

Pinned by `TestAGrantedLayer6StaticAppliesThroughItsHost`, `TestALaterRemovalOnTheHostEndsItsGrantedLayer6Static`,
`TestAnEarlierRemovalOnTheHostLeavesItsGrantedLayer6Static`,
`TestAGrantedLayer6StaticSortsAgainstARemovalOnItsRecipient`, `TestAGrantedLayer7bStaticTakesTheGrantsLaterTimestamp`
and `TestGrantedStaticProblemNamesWhatAGrantCannotCarry` (`internal/game`), and in `internal/cards/effects`
`TestDancersChakramsBuffsOtherCommandersYouControl`, `TestDancersChakramsOnACommanderBuffsTheOtherOneOnly`,
`TestDancersChakramsHostThatLosesItsAbilitiesStopsBuffingCommanders`,
`TestDancersChakramsLifelinkSortsAgainstARemovalOnTheCommander`, `TestDancersChakramsJobSelectEquipsAHero`,
`TestKaldheimRunesGiveACreatureAndAnEquipmentsCreatureTheirKeyword`,
`TestGiantsAmuletHexproofFollowsTheEquippedCreaturesTapState` and `TestGiantsAmuletMayPayForAGiantToWearIt`.

## Amendment 2026-10-15 — a bundle can carry "you can't lose the game" (#3862)

Cloudsteel Kirin reads "Equipped creature has flying and 'You can't lose the game and your opponents
can't win the game.'" The quoted ability belongs to the CREATURE. The card used to declare the two
gates on the Kirin itself (`game.GameEndGate.You` naming the host's controller) and switch them off
when the host `HasLostAllAbilities`. That is wrong in one direction. A creature that lost all its
abilities BEFORE the Kirin was attached still gets the quoted ability, because the grant is a layer-6
effect at the Kirin's attach timestamp (CR 613.7e). That makes it newer than the removal, and CR
613.6's timestamp order keeps it (Decision 3).

**1. The declaration.** `effects.AbilityGrant.GameEndGates` holds the gates, as `AttackLimits` and
`DealtDamageCantBeRegenerated` hold their rules (the amendments of 2026-10-09). `buildGrantDef`
copies them onto the bundle's `CardDef`, and `mergeCatalogParts` appends them to the recipient's
composite definition.

**2. The reader needs no change.** `forEachGameEndGateLocked` already reads
`CatalogGameEndGates(catalogAbilityKeyOf(c))` for every permanent. The recipient's key carries the
grant, so the creature has the gates while it has the grant. Their "you" is the creature's
controller (the gate's default, CR 109.5), and they end the pass the grant does: when the Kirin is
unattached, when a newer removal hits the creature, or when the Kirin itself is silenced (Decision
3's dependency).

**3. Refused for a zone grant.** A bundle given to cards in a hand, graveyard or exile still holds
activated abilities only (the amendment of 2026-10-13), so `checkZoneGrantBundle` refuses
`GameEndGates` too.

**Cards.** Cloudsteel Kirin is now Full: a granted bundle `cloudsteel-kirin/cant-lose` plus
`GrantAbilitiesToAttached`. Pinned by
`TestCloudsteelKirinProtectsTheEquippedCreaturesController`,
`TestCloudsteelKirinGrantsCantLoseToACreatureThatLostItsAbilitiesFirst` and
`TestCloudsteelKirinsGrantEndsWhenTheCreatureLosesItsAbilitiesLater` (`internal/cards/effects`).

## Amendment 2026-10-16 — a card in exile grants cipher's ability to the creature it is encoded on (#3867)

**Sprint:** S76 — Cards: incubate, face-down and outside the game.

CR 702.99a: cipher "represents two abilities. The first is a spell ability that functions while the
spell with cipher is on the stack. The second is a static ability that functions while the card with
cipher is in the exile zone." The static ability is "for as long as this card is encoded on that
creature, that creature has 'Whenever this creature deals combat damage to a player, you may copy
the encoded card and you may cast the copy without paying its mana cost.'" CR 702.99c keeps the card
encoded while it stays exiled and the creature stays on the battlefield, through a change of
controller or of type.

That is a layer-6 grant whose grantor is a card in EXILE, which no grant before it had. Two things
were missing: a link from the exiled card to the creature, and a trigger that knows WHICH card to
copy when two are encoded on one creature.

**1. The spell ability.** It is the spell's last instruction, so it is asked at the end of the
resolution (`finishSpellResolutionStageLocked`), after every prompt the spell's own text opened has
been answered: a keyed option pick (`cipher/encode`, a restore point) of the creatures the spell's
controller controls, plus "Don't encode it". Not a target. Encoded, the card is exiled from the stack
and `Card.EncodedOn` names the creature OBJECT `{instance, epoch}` (with `Card.EncodedAt`, the
timestamp); declined, the resolution ends as before. The resolution tail is parked behind the
question (`resolutionTail.cipherAsked`, carried by the snapshot), so the exit runs after the answer
and the question is not asked twice. A copy of the spell, or a card copy made to be cast (CR 707.12),
is not "represented by a card" and is never asked. `EncodedOn` is its own field, not
`Card.ExiledWith`: the creature did not exile the card, so "cards exiled with" it must not see it (CR
607.2a). `MoveCard` clears it, and a creature that leaves and returns is a new epoch.

**2. The static ability** is one more source list in the layer pass (`cipherContinuousEffectsLocked`):
one layer-6 effect per encoded card, at `EncodedAt` (CR 613.7), applying to the linked object and
granting the bundle `cipher/encoded` with the encoded card as grantor. So a "loses all abilities"
newer than the encoding takes the ability away and an older one does not (Decision 3), and the view
lists the ability on the creature by its bundle text, which `effects` files as a text-only bundle.

**3. The triggered ability is derived from the grant**, one per grant, the way prowess and
annihilator are derived from their keywords (`cipherTriggersFor`, read by `triggersOf`): each grant
carries its grantor, so each trigger is about its own card, and two cards encoded on one creature are
two triggers. It belongs to the creature, so the creature's controller controls it. Its body is keyed
(`cipher/cast`): it copies the encoded card if it is still in exile and offers the copy free through
`CopyCardsAndOfferCastsForEffect` (ADR 0066's 2026-10-13 amendment). The "you may" is taking the
offer; a copy not cast ceases to exist (CR 704.5e).

**Alternatives considered.** A trigger declared on the cipher card in exile (`TriggeredAbility.Zones`,
#925) would know its card without a grant, but the ability would not be the creature's: a later
"loses all abilities" on the creature would not stop it, and the view would not show it on the
creature. A per-card bundle key would make two copies of one card encoded on one creature
indistinguishable. Reusing `ExiledWith` was rejected above.

**Cards.** Trait Doctoring and Last Thoughts first, with the cipher cards whose spell text the engine
expresses. Pinned by `cipher_test.go` (`internal/cards/effects`): encoding, declining, no creature,
the combat-damage copy, the creature leaving, a change of controller, an ability removal
older and newer than the encoding, a restore with the question
open, and Trait Doctoring's prompt order.


## Amendment 2026-10-19 — a granted ability whose cost exiles its grantor (#4000)

**Sprint:** S76 — Cards: incubate, face-down and outside the game.

The Dominion Bracelet: "Equipped creature gets +1/+1 and has '{15}, Exile
The Dominion Bracelet: You control target opponent during their next turn.
This ability costs {X} less to activate, where X is this creature's power.
Activate only as a sorcery.'" The ability is the creature's (CR 113.10), so
two words of it point away from its source.

**1. "Exile The Dominion Bracelet."** `AbilityCost.ExileGrantor`
(`effects.ExileTheGrantor`): the permanent the row's origin names
(`AbilityOrigin.GrantedBy`, Decision 5), read when the activation names the
row. `ExileSelf` would exile the creature. The activation refuses a row
with no grantor and a grantor no longer on the battlefield, checks it pays
no other component (CR 118.3), refuses a grantor an effect has paused on
its way out as it refuses any moving cost card, and pays it with the permanent-moving components
through the one exit route, marked as a cost and settled at once
(CR 601.2h via 602.2b). The grant ends with it; the ability on the stack
does not (CR 113.7a). Register allows it only in a battlefield bundle's
activated ability, and never beside a component that picks permanents
(sacrifice another, return, exile, tap another, crew, saddle, waterbend),
so the enumerator's pick lists never have to exclude it.

**2. "This creature's power."** Nothing new: a bundle's activated ability
carries `CostModifiers` like a card's own (#1296), and the own clause is
bound to the ability's source, which for a granted row is the recipient.
`CostQuery.Card` is the layered creature, so the +1/+1 counts.

**Wire and bots.** `ActivatedAbilityView.exile_grantor` (advisory, like
`return_self`; the grantor is `granted_by`). The heuristic prices such a
row by the grantor's value, and no longer reads it as costing only mana
and taps.

Tests: `game/exile_grantor_cost_test.go`,
`cards/effects/the_dominion_bracelet_test.go`,
`protocol/combat_control_view_test.go`.

## Amendment of 2026-11-10 — a granted static that grants one fixed bundle (#5402)

**Sprint:** S79 — Card coverage: every Standard set, newest first. **Owner decision:** 2026-11-10, on
[#5402](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5402), approving the narrow amendment proposed
there.

**The printed need.** Roar of the Fifth People (the back face of Huatli, Poet of Unity, The Lost Caverns
of Ixalan), chapter II: 'This Saga gains "Creatures you control have '{T}: Add {R}, {G}, or {W}.'"'. The
Saga gains a static ability, and that static grants an ability. §4 of the amendment of 2026-10-15 refused
exactly this shape ("this creature has 'creatures you control have "…"'") because no printed card needed
it. This one does. Its ruling: the chapter has no duration and applies as long as the Saga remains on the
battlefield (CR 611.2a, pinned to the Saga as Urza's Saga's chapters are).

**1. What is allowed, and only this.** A static in a bundle a layer-6 grant names may declare
`GrantAbilities` when it opts in with `StaticAbility.GrantsFixedBundle` (`effects.GrantedFixedBundle`).
`game.GrantedStaticProblem` then accepts it only when:

- it is a layer-6 static;
- `GrantAbilities` names exactly ONE bundle;
- the catalog registers that bundle, and it has no `Static` slot. A bundle with no static cannot grant,
  remove or borrow, so the inner grant can do none of those things in its turn.

It still refuses, beside the opt-in, a removal (`RemovesAbilities`, `ContinuesAfterRemoval`) and a
borrow. A granted static that grants without the opt-in is refused as before. So is one that names two
bundles, an unregistered bundle, or a bundle with a static (its own included). `effects.Register` makes
the same refusal at boot (`checkFixedBundleGrants`): the inner bundle must be one the same card declares
in its `Grants`, with no static. `checkGrantMods` refuses the outer bundle at resolution, and
`TestEveryGrantKeyResolves` and `TestEveryDurationGrantKeyResolves` refuse it in the build-time scans,
all through `GrantedStaticProblem`. Every other refusal of §4 (2026-10-15) and of the 2026-10-10
amendment stands.

**2. Why it ends.** The cascade stops after two steps by construction. The outer grant (the Saga's
`ScopedGrant`) writes the outer bundle onto its host. `applyGrantingBucketLocked` inserts the bundle's
layer-6 static into the bucket, as the 2026-10-15 amendment already does. When that static applies, it
writes the inner bundle onto each object it applies to (`grantedStaticEffect.Apply`, with the host as the
grantor). `noteAppendedGrants` finds no static on the inner bundle, so nothing more is inserted. There is
no fixed point to look for, and no loop.

**3. Order needs no new rule.** CR 613.8a: "applying the other would change … the existence of the first
effect". The inner grant exists only once the outer static applies, and it is written in that static's own
slot. That static already waits for its grant and takes CR 613.7a's timestamp: "the same timestamp as the
object the static ability is on, or the timestamp of the effect that created the ability, whichever is
later".

**4. Rules-exactness, from the existing machinery.**

- The Saga losing all abilities after chapter II ends the static's existence. `grantedStaticEffect.AppliesTo`
  sees that the host no longer holds the outer grant, so the inner grant is never written, and the
  creatures lose the mana ability (CR 613.6, 613.8a).
- "Creatures you control" is read on every pass with the host as the source, so a creature that enters
  later has the ability too.
- When the Saga leaves the battlefield (sacrificed after IV), the pinned scoped grant ends, and so does
  everything it granted.
- A creature that loses all abilities after the inner grant loses the mana ability; one that lost them
  before keeps it. They sort by timestamp, as §2 of the 2026-10-15 amendment says of a recipient.

**5. Wire and persistence.** No new snapshot field and no new wire field. The `ScopedGrant` already
persists the outer key. The inner grant is rebuilt on every pass, and its mana row's ref is the ordinary
`grant:` ref of a granted mana ability. `GrantsFixedBundle` is catalog data on a `StaticAbility`, not a
func, so the closure census does not change.

**Cards.** Huatli, Poet of Unity // Roar of the Fifth People (both faces Full, no caveats).

Pinned by `TestGrantedStaticProblemAcceptsOnlyAFixedBundleGrant`,
`TestAGrantedStaticGrantsItsFixedBundleThroughItsHost` and the existing
`TestGrantedStaticProblemNamesWhatAGrantCannotCarry` (`internal/game`), and in `internal/cards/effects`
`TestCheckFixedBundleGrantsRefusesEveryOtherShape` and the `huatli_poet_of_unity_test.go` tests.

## Amendment of 2026-12-02 — a zone grant from a face-up plane (S82 #5473)

The Cave of Skulls is a plane that prints Varolz's "Each creature card in your graveyard has scavenge."
The 2026-10-13 amendment gathered zone-granting statics from the battlefield only, but a face-up plane's
static abilities function from the command zone (CR 901.7, ADR 0216 §6). `zoneGrantSourcesLocked` now also
walks `Game.PlanarFaceUp` (`appendPlanarZoneGrantSourcesLocked`), timestamped as the plane was turned face up,
and `zoneGrantStaticIsLiveLocked` counts a face-up plane, so a card entering the zone has the grant at once.
"Your" is the plane's controller, the planar controller (CR 901.6), so the grant moves with the planar
controller and ends when the plane is planeswalked away from. Nothing else changes: same bundle, same refs,
same `zoneGranted` stamp. A table without Planechase has no face-up zone and pays nothing.

Pinned by the `planes_seam5_d_cave_of_skulls_test.go` tests (`internal/cards/effects/tests/p`).

## Amendment of 2026-12-23 — a tap row and a tapless sacrifice row may be booked together (S75 #7326)

Decision 6 makes the candidates of one permanent mutually exclusive. That is right for two {T} rows and
wrong for one printed shape: the Ramos artifacts have "{T}: Add {B}" and "Sacrifice this artifact: Add {B}",
and a player paying by hand taps one for mana and then sacrifices it for a second. The auto-tapper reached
only one. **Owner decision (2026-12-23): the rules allow both, so one auto-tapped payment may book both.**

- **Which rows.** By shape, not by name (`manaPairRowOf`): a {T} row that leaves the permanent on the
  battlefield, and a sacrifice-this row with no {T} whose legality and output the tap cannot change (no
  condition, counter cost or computed output). Every other two candidates of a permanent stay alternatives.
  Rows that owe mana do not pair: a costed row runs after every ordinary one, so a costed {T} would come
  after the sacrifice.
- **Only as a last resort.** The pair is planned only when the ordinary and the costed planner have both
  found no plan. Every payment that had a plan keeps it, and none sacrifices a permanent it spared before.
  In a paired plan, each paired sacrifice is left out again when the rest still pays.
- **One count.** The payment, the move list's probe, the preview, the held-cards judge and `manaLeftAfter`
  agree: an untapped Ramos artifact is two mana, one a plan has tapped is one, and a sacrificed one is none.
- **Order.** The plan lists the paired sacrifices after the taps and before the costed chain, and the
  executor runs it in that order. The payment is still tried on a clone first, so a refusal spends nothing.
- **Wire.** Unchanged. The preview lists the permanent once, with both `tap` and `sacrifice` set.

The solvers are unchanged: the sacrifice row is solved under an ID of its own and mapped back
(`autotap_paired.go`), which costs one more solve of the same size, and nothing on a board with no such pair.

**Cards.** Heart, Skull, Eye, Horn and Tooth of Ramos, and any permanent with a sacrifice-only mana ability
that is granted a {T} one (an Eldrazi Spawn under Cryptolith Rite).

Pinned by the `autotap_paired_test.go` tests (`internal/game`).
