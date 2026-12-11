# ADR 0155 — Having another object's activated abilities: a layer-6 borrow that names the lent row

**Status:** Accepted (owner decisions 2026-10-13) · proposed 2026-10-13 · S53 — Faces, zones, and shared payment (ADR first)
**Amended:** 2026-11-05 · Branch `feat/koh-borrowed-triggers` — borrowed TRIGGERED abilities and a "last chosen card" lender (Koh, the Face Stealer, [#4459](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4459)); see [the amendment](#amendment-2026-11-05-borrowed-triggered-abilities)
**Issue:** [#1557](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1557) (seam: "has all activated abilities of …").
Registry row: `all-activated-abilities-of` in `server/internal/roadmap/registry.go`, already pointed at #1557.
**Numbering:** assigned by the S53 orchestrator. `origin/develop` (`d66aec82`) has no `0155`, and no remote
branch carries a `0155-*` file.
**Builds on:** [ADR 0093](0093-abilities-granted-to-other-permanents.md) (layer-6 grants, the composed ability
key, ability refs, Decision 3's removal pre-sort, Decision 10, which sent this case here),
[ADR 0067](0067-layer-dependency-ordering.md) (CR 613.8 ordering), [ADR 0046](0046-layer-6-authoritative.md)
(layer 6 is authoritative), [ADR 0041](0041-game-persistence.md) phase 3 (`ScopedEffect` mods and P9's
`AbilityRef` on stack items), [ADR 0066](0066-granted-cast-and-play-permissions.md)'s 2026-10-02 and 2026-10-07 amendments
(`AnyColorSpendStatic`, `Card.ExiledWith`), [ADR 0071](0071-designations-that-switch-abilities-on.md) (designation-gated rows).

---

## Context

### The rules

- **CR 113.10:** effects can add abilities to objects. **CR 613.1f:** "Ability-adding effects, keyword
  counters, ability-removing effects" apply in layer 6.
- **CR 602.1 / CR 605.1a:** an activated ability has a cost and an effect. A mana ability is an activated
  ability that meets 605.1a's criteria. So "all activated abilities" includes mana abilities. Manascape
  Refractor and Mirran Safehouse exist for exactly that. Loyalty abilities are activated abilities too
  (CR 606), which is why Scheming Fence has to say "except for loyalty abilities".
- **CR 113.6:** an ability works only in the zone it says it works in. Necrotic Ooze gets a lent cycling or
  unearth ability, but can never use it from the battlefield.
- **CR 201.5b:** "If an ability of an object refers to that object by name, and an object with a different
  name gains that ability, each instance of the first name in the gained ability that refers to the first
  object by name should be treated as the second name." Quicksilver Elemental's reminder text says the
  same thing.
- **CR 607.5:** "If an object acquires a pair of linked abilities as part of the same effect", they stay
  linked to each other on the new object.
- **CR 613.8a/b:** dependency. A borrow depends on every layer-6 effect that adds or removes abilities on
  one of its lenders, because that effect changes what the borrow does. If two borrows lend to each other,
  that is a loop and timestamp order decides.
- **CR 608.2h / CR 611.2c:** for an effect created by a resolving ability ("gains … until end of turn"), the
  lent set and the affected set are fixed once, when the effect begins. Quicksilver Elemental keeps what it
  gained after the target leaves.
- **CR 113.7a:** an activated ability on the stack exists apart from its source. A lender leaving later does
  not change an ability that has already been activated.

### The cards

The Scryfall dump (`data/scryfall/default-cards.json`, refreshed 2026-09-24) was scanned for "has / have /
gains … activated abilit(y|ies) of", deduplicated by oracle ID, with tokens and art cards skipped. That
finds **27 cards. 26 are commander-legal**. Vazal, the Compleat is not. One of the 26 is catalogued: Hazel's
Brewmaster, with a caveat for this exact clause (`cards/effects/hazels_brewmaster.go`). So this seam
**unblocks 25 new cards and lifts 1 caveat**. The registry's `Unblocks: 1` and its three-card Waiting list
are stale.

| Where the lent abilities come from | Duration | Cards |
|---|---|---|
| Permanents on the battlefield, read through a predicate | static | Marvin, Murderous Mimic; Experiment Kraj; Robaran Mercenaries; Drana and Linvala; Manascape Refractor; Sharkey, Tyrant of the Shire |
| Cards in graveyards, read through a predicate | static | Necrotic Ooze; Mirran Safehouse; Thranduil, the Elvenking; Trazyn the Infinite |
| Cards exiled with the source (CR 607.2a), sometimes also needing a counter | static | Dark Impostor; Patchwork Crawler; Myr Welder; Hazel's Brewmaster (to Foods); Agatha's Soul Cauldron (to creatures with +1/+1 counters); Steward of the Harvest (to creatures); Territory Forge; Rex, Cyber-Hound (brain counters); Mairsil, the Pretender (cage counters, each once a turn); The Enigma Jewel // Locus of Enlightenment (craft materials, each once a turn) |
| The top card of your library, while revealed | static | Conspicuous Snoop; Skill Borrower |
| A permanent chosen as it enters | static | Scheming Fence |
| A target, fixed at resolution | until end of turn | Quicksilver Elemental; Havengul Lich; Grell Philosopher (to each Horror) |

Seven of these also let you spend mana "as though it were mana of any color" (Drana and Linvala, Manascape
Refractor, Scheming Fence, Agatha's Soul Cauldron) or "of any type" (Sharkey), or let you spend blue mana
that way (Quicksilver Elemental, Grell Philosopher). Three also stop the lender's own abilities: Drana and
Linvala, Sharkey, and Scheming Fence.

Out of the family: The Questing Role's "has all the abilities of Questing Beast" (ADR 0093's 2026-10-08
amendment). That is every ability, not only activated ones, and the gap there is the bundle's missing
block-rule slot.

### What the engine has today (checked on `develop` `d66aec82`)

- **One accessor per kind of ability row.** `activatedAbilityRows` and `manaAbilityRows`
  (`game/granted_abilities.go`) are the only bodies behind `ActivatedAbilitiesForCard`,
  `ActivatedAbilitiesWithOrigins`, `ManaAbilitiesForCard` and `ManaAbilitiesWithOrigins`. They return the
  object's own rows, then its intrinsic CR 305.6 land rows (mana only), then each layer-6 grant's rows, with a
  parallel `AbilityOrigins` list. The legal enumerator (`legal/abilities.go`), `MayActivate`
  (`game/any_player_activation.go`), the activation verbs, the auto-tapper, the views and the bot all read
  through them. A new half added there reaches every reader.
- **A grant is a bundle key.** `Characteristic.GrantedAbilities []GrantedAbility{Key, Source, Activator}` is
  written by `staticContinuousEffect.Apply` from `StaticAbility.GrantAbilities` (`game/layers.go`).
  `catalogDef` merges each bundle into the composite `CatalogAbilityKey`, and that is why a grant's triggers
  and 7c statics also work. A borrow has no bundle. The lent set is "whatever these other objects have right
  now". That is the gap the issue names.
- **Refs.** Each row has a stable ref: `own:<i>`, `land:<colour>` or `grant:<bundle>:<i>:<n>`. An activation
  whose ref no longer matches its index is refused with `ErrStaleAbilityRef` and pays nothing (ADR 0093
  Decision 5, the #544 rule).
- **Stack items name a catalog row, not a source.** `activatedAbilityRefFor` (`game/ability_ref.go`) stamps
  the item with `AbilityRef{Key, Slot, Ref, Name}`, where `Key` is the catalog key whose list holds the row.
  Restore and the `catalog/activated` body read that key through the catalog alone, with no source object.
  An instance-carried row (a Food's ability) is not stamped and stays an unkeyed closure, which the census
  counts.
- **Layer 6.** `applyBucketLocked` (`game/layer_dependency.go`) runs ADR 0093 Decision 3's
  `orderRemovalsBeforeTheirVictimsLocked`, then applies the bucket in timestamp order. The layer pass then
  runs `enforceCantHaveLocked` and `grantedStaticEffectsLocked` (`game/layers.go`, `layerPassWithLocked`).
  ADR 0067's trial-application dependency ordering is on for layer 4 only (`dependencyOrderedLayers`).
  `layerPassState.removedAt` records the bucket in which each object lost its abilities, but not the
  removal's timestamp.
- **Invalidation.** Any graveyard change bumps the layer version unconditionally (`layer_listener.go`, #1117).
  Leaving exile bumps it only while some static declares `DependsOnExile`. Nothing bumps it when the top of
  a library changes.
- **Exile links.** `Card.ExiledWith` (`game/card.go`) is CR 607.2a's object link. Only replacement-effect
  exiles stamp it (Valgavoth). Exiles made by a resolving ability (Duplicant, Angel of Serenity) are found by
  `b27ExiledWith` (`cards/effects/batch27_helpers.go`), which walks `g.Events`. That is fine for one
  resolution, and far too slow to run on every layer pass.
- **Mana-spend riders.** `AnyColorSpendStatic{Label, Whose, Covers func(ManaSpendContext) bool}`
  (`game/spend_any_color.go`) is read at payment, and `Covers` narrows it. `ManaSpendContext`
  (`game/mana_restriction.go`) carries the object's types and colours, but not which ability row is being
  paid for.
- **Duration effects as data.** ADR 0041 phase 3's `ScopedEffect` with the `grantAbilities` mod
  (`game/scoped_effects.go`) is the precedent for a resolved grant that keeps the table a restore point.

## Decisions

### 1. A borrow is a declaration on a layer-6 static, beside `GrantAbilities`

```go
// on game.StaticAbility (Layer6Ability only)
Borrows *AbilityBorrow

type AbilityBorrow struct {
    // Lenders lists the objects whose activated abilities are lent, read on every layer pass.
    // The recipients are the static's AppliesTo, as with any grant.
    Lenders func(g *Game, source *Card) []*Card
    // Except leaves out a kind of row: BorrowExceptLoyalty (Scheming Fence),
    // BorrowExceptMana (Sharkey). Zero lends everything.
    Except BorrowExcept
    // EachOncePerTurn is Mairsil's and Locus's "You may activate each of those abilities only
    // once each turn".
    EachOncePerTurn bool
    // Label is the printed clause, for the wire and the ability rows.
    Label string
}
```

This follows the reason ADR 0093's PR 1 amendment gave for `GrantAbilities`. The engine has to know the
static's source, and a test has to be able to read the declaration. `Register` refuses `Borrows` on any
layer except 6. It also refuses it inside a granted bundle, because a bundle that lends abilities would put a
borrow inside a borrow. The card side gets constructors in the `GrantAbilities` style:

| Printed | Constructor |
|---|---|
| "~ has all activated abilities of [permanents matching P]" | `effects.HasActivatedAbilitiesOf(BattlefieldLenders(P))` |
| "… of all [cards matching P] in [your / all] graveyards" | `effects.HasActivatedAbilitiesOf(GraveyardLenders(whose, P))` |
| "… of all cards exiled with ~" (plus a counter, optionally) | `effects.HasActivatedAbilitiesOf(ExiledWithLenders(P))` |
| "[Recipients] have all activated abilities of …" | `effects.GrantActivatedAbilitiesOf(appliesTo, lenders)` |
| "… of the top card of your library" | `effects.HasActivatedAbilitiesOf(TopOfLibraryLender(P))` |
| "… of the chosen permanent" | `effects.HasActivatedAbilitiesOf(ChosenPermanentLender())` |

The `Lenders` closure is catalog code and is never stored. A static borrow persists nothing, just like a
static grant.

### 2. What a borrow writes: one entry per lent ROW, named by the catalog row it came from

```go
// on game.Characteristic — layer-6 output, rebuilt every pass, NOT composed into CatalogAbilityKey
BorrowedAbilities []BorrowedAbility

type BorrowedAbility struct {
    Slot   string    // AbilitySlotActivated or "mana"
    Kind   LentKind  // LentCatalog, LentLand, LentInstance
    Key    string    // LentCatalog: the catalog key whose list holds the row — a card's own key
                     // (CatalogKey, face-aware) or a bundle's GrantKey
    Index  int       // LentCatalog / LentInstance: the row's index in that list (declared, pre-gating)
    Color  string    // LentLand: the CR 305.6 colour
    Lender uuid.UUID // the object it was read off this pass: wire label, instance rows, 201.5b
    Source uuid.UUID // the borrowing static's source (granted_by)
    Activator uuid.UUID
    Borrow string    // the static's identity (source + label), for EachOncePerTurn and the riders
}
```

Three reasons it is shaped this way:

- **It is not composed into `CatalogAbilityKey`.** Only activated and mana rows are lent. Merging a
  lender's whole `CardDef` into the borrower's key, the way a grant merges a bundle, would also lend its
  triggers, its statics and its cost modifiers. A field of its own, read only by the two row accessors,
  keeps every other reader blind to it, and that is the rule.
- **One entry per row, not one per lender.** A borrower has the abilities the lender has *right now*. That
  means the lender's ADR 0071 designation gate (a Class's level rows), its #1859 per-row removals, and
  Except filters such as "except mana abilities" are all settled once, when the pass writes the entry. The
  readers then look up `CatalogActivatedAbilities(Key)[Index]` and nothing else.
- **Named by catalog row, not by lender.** That makes the ref and the stack item (Decision 5) work without
  the lender. It also means two Llanowar Elves in two graveyards are the same row twice, which is CR 113.2c's
  two instances.

`activatedAbilityRows` and `manaAbilityRows` gain a fourth half after the granted half. The order is own,
intrinsic, granted, borrowed. So a borrow appearing never renumbers an existing row. `AbilityOrigin` gains
`Borrowed bool` and `LentBy uuid.UUID` beside `GrantedBy`.

### 3. Reading a lender's rows

- **A lender on the battlefield** is read from its *finished* layer-6 rows, using the same accessors with
  origins. Each origin turns into an entry:
  - `own:<i>` becomes `{LentCatalog, CatalogKey(lender), i}`;
  - `grant:<b>:<i>:<n>` becomes `{LentCatalog, b, i}`;
  - `land:<c>` becomes `{LentLand, c}`;
  - an instance-carried row becomes `{LentInstance, Lender, i}`;
  - a row the lender itself borrowed is copied as it is, so it can be lent again.

  So Marvin gets a Llanowar Elves' mana ability, a Cryptolith Rite grant on a lender, and a Necrotic Ooze's
  lent rows.
- **A lender anywhere else** (graveyard, exile, library) has no layered characteristic. It is read from
  `CatalogKey(card)`, which is face-aware, so a modal double-faced card in a graveyard lends its front face.
  It is also read through the card's designation gate, and through its printed land types for intrinsic
  mana rows. That is how Mirran Safehouse with a Forest card in a graveyard gets "{T}: Add {G}".
- **An uncatalogued lender lends nothing.** The engine does not know its abilities. The borrower's menu shows a disabled "<lender>: not automated" line (owner decision 2).
- **A face-down lender** lends nothing, for CR 708.2a's reason.

### 4. Layer 6 ordering (CR 613.8): borrows run last in the bucket, ordered among themselves

This answers the issue's question about how a borrow interacts with the #1551 removal pre-sort.

1. **Borrows apply after every other layer-6 effect**, as one step at the end of `applyBucketLocked`. They
   run before `enforceCantHaveLocked` and `grantedStaticEffectsLocked`. Every ordinary layer-6 effect that
   touches a lender (a grant, a removal, a keyword) changes what the borrow does, so under CR 613.8a the
   borrow depends on it and waits. This is exact, not a heuristic. The borrow reads the lender's finished
   rows, and that is what dependency asks for.
2. **Among borrows,** B goes before A when B's recipients include one of A's lenders. A cycle is CR 613.8b's
   loop, and timestamp order decides. The relation is read off the borrows' own `AppliesTo` and `Lenders`
   once per pass, as `orderRemovalsBeforeTheirVictimsLocked` reads its own relation. It is not ADR 0067's
   trial application. There are at most a handful of borrows on any board.
3. **A removal on the borrower's SOURCE wins, whatever the timestamps.** This is ADR 0093 Decision 3,
   unchanged. When the borrow step runs, `applyOneEffectLocked` finds the source silenced and skips it.
   Darksteel Mutation on Necrotic Ooze ends the borrow, whichever came first.
4. **A removal on a RECIPIENT that is not the source** keeps timestamp order (CR 613.6), the same as a
   grant. Hazel's Brewmaster lends to Foods. A Food hit by a later "loses all abilities" loses the lent rows.
   One hit earlier keeps them, because the borrow happens after it. Running borrows last would break the
   first case, so `layerPassState` records the latest removal *timestamp* per object beside `removedAt`.
   The borrow step skips any recipient whose recorded removal is later than the borrow's own timestamp.
   This costs nothing on a board with no removal (`st.track`).
5. **Self-borrowers are most of the list.** For them, point 3 decides everything and point 4 never applies.

Two Experiment Krajs each with a counter (or a Kraj and a Marvin) form a loop. The earlier one takes the
other's rows. The later one takes the earlier one's rows, and those include its own rows lent back. Under
CR 113.2c that is two instances of the same ability, which is harmless. The engine keeps both rows (owner
decision 4).

### 5. Refs, the stack and restore

- **Wire refs:**
  - `borrow:<key>:<i>:<n>` for a catalog row;
  - `borrow:land:<colour>:<n>` for an intrinsic land row;
  - `borrow:inst:<lender>:<i>:<n>` for an instance row.

  `<n>` counts earlier entries with the same row. `staleAbilityRef` is unchanged, so a lender that leaves
  between view and announce gives `ErrStaleAbilityRef` and pays nothing. If an identical row is still lent
  from elsewhere (the second Llanowar Elves), the ref still matches, and that is the same ability.
- **The stack item names the lender's catalog row.** `activatedAbilityRefFor` stamps
  `AbilityRef{Key: entry.Key, Ref: own:<i> or grant:<b>:<i>:0, Name}` for a borrowed catalog row. That is
  the row `resolveActivatedAbilityRef` already resolves. So `catalog/activated`, the restore path, the
  Q2/Q3 name check and the boot report work unchanged, and the item does not depend on the lender still
  existing (CR 113.7a). An instance row stays unkeyed and is counted by the census, exactly as the
  lender's own activation would be.
- **No snapshot schema change for static borrows.** `Characteristic` is embedded by value in the snapshot
  as last-known information, so `BorrowedAbilities` gets a `carried` row in `snapshot_drift_test.go`, beside
  `GrantedAbilities`.

### 6. "This creature" is the borrower; names are rewritten for the wire

ADR 0093 Decision 4 holds by construction. A row's `Effect` reads `item.SourceCardID`, which is the
borrower. So `{T}` taps the borrower, "Sacrifice this creature" sacrifices the borrower, the borrower's
controller activates the ability (CR 602.2), and CR 302.6's sickness check reads the borrower. Under CR
201.5b, the lender's name in a row's `Label` is replaced with the borrower's name in the view and the log,
using the lender's printed name, which the entry knows. Linked pairs (CR 607.5) work by construction, because
the engine keys "exiled with this" on the source, and the source is the borrower. Myr Welder's imprint pair,
lent to Necrotic Ooze, links on the Ooze. One known weakness: two lenders with the same linked pair share
one link record on the borrower. That is declared, and no card in the family reaches it.

### 7. The riders

- **"You may spend mana as though it were mana of any color to activate those abilities."** This is an
  `AnyColorSpendStatic` on the borrower with a `Covers` that accepts only an activation of a borrowed row
  from that borrow. `ManaSpendContext` gains `AbilityOrigin` (set by the activation and mana-ability payment
  sites, zero everywhere else). Agatha's Soul Cauldron's version covers "abilities of creatures you control",
  which is a plain `Covers` on the type. Quicksilver Elemental's and Grell Philosopher's "blue mana as though
  any color" is one more `AnyColorSpendStatic.From` colour filter.
- **"Activated abilities of [lenders] can't be activated"** (Drana and Linvala, Sharkey, Scheming Fence) is
  the existing board-wide activation gate (`CanActivateAbilities` / `CanActivateManaAbilities`, with
  Pithing Needle's predicate shape). The gate looks at the *source object*, which is the lender, so the
  borrower's copies are not stopped. That matches the rulings.
- **"Each of those abilities only once each turn"** (Mairsil, Locus) is a per-turn tally keyed by
  `(borrower instance, Borrow, Key, Index)`. `MayActivate` and the mana path both check it. Two identical
  lent rows count as one ability, which matches the Mairsil ruling.
- **`Except`** is applied when the entry is written (Decision 2).

### 8. Lender sets and invalidation

| Lenders | Read from | Bump |
|---|---|---|
| Battlefield predicate (Marvin, Kraj, Robaran, Drana and Linvala, Manascape, Sharkey) | `g.Battlefield`, layers 1-5 settled (control, name, types) | already: every battlefield move, counter and control change bumps |
| Graveyards (Ooze, Safehouse, Thranduil, Trazyn) | each player's graveyard | already: #1117's unconditional graveyard bump |
| Exiled with the source (eight cards) | `Card.ExiledWith == {source, epoch}`, plus counters | `DependsOnExile` (exists), plus a counter-change bump for an exiled card when a static declares it |
| Top of library (Snoop, Skill Borrower) | `Library.Top()` when revealed | **new** `DependsOnLibraryTop`, which follows the `DependsOnHandSize` pattern |
| Chosen as it enters (Scheming Fence) | the as-enters choice record | already: the choice is stamped when the permanent enters |

The exile row needs one engine change. A resolving ability's exile has to **stamp `Card.ExiledWith`**, as a
replacement exile already does, through `ExileLinkedForEffect(source, card)`. Walking `b27ExiledWith`'s event
log on every pass is not an option. The Duplicant family and Angel of Serenity can move onto the stamp in
the same PR. This is a small amendment to ADR 0066's 2026-10-07 amendment, and it is needed before any
"exiled with" lender ships.

### 9. Borrows from a resolving ability are data: a `borrowAbilities` mod

Quicksilver Elemental, Havengul Lich and Grell Philosopher lock in the lent set at resolution (CR 608.2h,
CR 611.2c). That is ADR 0093 PR 4's `grantAbilities` situation, so it is one more `ScopedEffect` mod kind:
`borrowAbilities` (`game.ModBorrowAbilities`, layer 6). Its `Mod.Borrows []LentRow{Slot, Kind, Key, Index,
Color}` is captured from the target when the effect resolves. The adapter writes them as `BorrowedAbility`
entries in the record's timestamp slot, so CR 613.6 timestamp order applies against removals on the
recipient. A `LentInstance` row can't be captured as data, so the mod refuses it. That loses a creature
token's instance-carried ability, which is declared. The kind string is an on-disk identity and the field is
additive within v7, which is ADR 0093 PR 4's precedent. An older binary refuses the file (ADR 0041 P4).
Restore checks each `Key` against the catalog and refuses with `ErrUnknownEffectKey`, the same as
`grantAbilities`.

### 10. Wire and client

- `ActivatedAbilityView` and `ManaAbilityView` already carry `ref` and `granted_by`. A borrowed row also gets
  `borrowed_from: {id, name} | null`, which is the lender. It is `null` for a non-controller viewer when the
  lender is hidden from them. No lender in the current family is hidden: graveyards and the exiles are
  public, and the library top is revealed. Even so, the projection asks the redaction helper rather than
  assuming that. The label is CR 201.5b's rewritten label.
- `GrantedAbilitiesOf` / `granted_abilities` on `CardView` get one line per borrowing static: its `Label`
  ("Has all activated abilities of all creature cards in all graveyards"). There is no per-row text, because
  the rows themselves are in the ability menu.
- **Client:** ADR 0093 Decision 8's left-click rule already covers it. A permanent with a granted or
  borrowed row opens its menu or picker. The menu groups borrowed rows under "From <lender>" and collapses
  identical rows (owner decision 3). `abilityRef.ts` learns the `borrow:` prefix.

### 11. The bot

Nothing new in `aiseat`. The enumerator (`legal/abilities.go`) reads the rows through the accessors, so
borrowed rows are offered, and the `dispatchAll` test holds them to the verbs. ADR 0126's heuristic prices a
row by its `Purpose` and its cost. A lent row brings its `Purpose` with it. The auto-tapper treats a borrowed
mana row like a granted one: a creature's borrowed mana is planned in the last tier (ADR 0093 Decision 6),
and Manascape Refractor's is an ordinary source. No combo planning (Necrotic Ooze loops) is in scope.

## Proposed PR split

1. **The seam, no cards.** `StaticAbility.Borrows`, `Characteristic.BorrowedAbilities`, the fourth half of
   both accessors, the `borrow:` refs, `activatedAbilityRefFor` for borrowed rows, the borrow step in layer 6
   with its own ordering and the removal timestamp, `ManaSpendContext.AbilityOrigin`, the per-turn tally,
   `borrowed_from` and the label rewrite, the drift-test row, and `Register`'s refusals. Tested with fixture
   lenders. Includes the benchmark ADR 0067 asks for: a 40-permanent board, with and without a battlefield
   borrower.
2. **Battlefield and graveyard lenders, the first slice players see** (owner decision 1). Marvin, Experiment
   Kraj, Robaran Mercenaries, Drana and Linvala, Manascape Refractor, Sharkey, Necrotic Ooze, Mirran
   Safehouse, Thranduil, Trazyn the Infinite. Ten cards, plus the client grouping.
3. **Exiled-with lenders.** `ExileLinkedForEffect` and the stamp. Dark Impostor, Patchwork Crawler, Myr Welder,
   Hazel's Brewmaster (caveat lifted), Agatha's Soul Cauldron, Steward of the Harvest, Territory Forge, Rex,
   Mairsil, and Locus of Enlightenment (its "copy each non-mana ability" half uses the existing ability-copy
   seam, and it ships with a caveat if that does not fit). Ten cards, one caveat lifted.
4. **The rest.** The `borrowAbilities` mod (Quicksilver Elemental, Havengul Lich, Grell Philosopher),
   `DependsOnLibraryTop` (Conspicuous Snoop, Skill Borrower), and Scheming Fence. Six cards.

#1557 stays open until PR 4 merges. Each PR moves its cards off the registry row's Waiting list. The row
closes with PR 4.

## Test plan

- `game/borrowed_abilities_test.go` (PR 1, fixture lenders):
  - a lent `{T}` row taps the borrower, is refused while the borrower is summoning sick, and is allowed with
    haste;
  - the borrower's controller activates it, and the lender's controller can't;
  - a lent mana row produces mana, and an intrinsic land row is lent from a land card in a graveyard;
  - a lender leaving between view and announce gives `ErrStaleAbilityRef` with nothing paid, and a second
    identical lender keeps the ref valid;
  - an activated borrowed ability resolves after its lender has left (CR 113.7a);
  - a snapshot taken with it on the stack restores through `catalog/activated`.
- Layer ordering (PR 1):
  - a removal on the borrower's source beats the borrow in both timestamp orders (CR 613.8a);
  - a removal on a non-source recipient keeps timestamp order in both orders (CR 613.6);
  - a grant and a removal on a lender are visible to the borrow whatever the timestamps;
  - two mutual borrowers settle in timestamp order with no growth across passes (CR 613.8b);
  - a token copy of a borrower copies the static, not the lent rows (CR 707.2).
- `legal/borrowed_abilities_test.go`: every enumerated borrowed move dispatches (`dispatchAll`), and a row
  whose lender has gone is not offered.
- Riders: any-colour spend covers only the borrowed rows of that borrow, Drana and Linvala's gate stops the
  lender but not the copy, and Mairsil's once-a-turn counts two identical rows as one.
- `protocol/borrowed_abilities_view_test.go`: `borrowed_from`, the 201.5b label and `ref` for every viewer.
- Card tests per PR, asserting behaviour rather than labels, and one arena smoke run with a Marvin deck to
  confirm the bot activates lent rows without stalling.

## Alternatives considered

- **Compose the lender's key into the borrower's `CatalogAbilityKey`, as a grant does.** This was rejected
  because it would lend triggers, statics, replacement effects and cost modifiers. To stop that, every one of
  roughly thirty readers would need a filter. Decision 2's separate field is read by two functions.
- **One entry per lender (`{Lender uuid}`), resolved live by the readers.** This was rejected for three
  reasons. The readers would have to find a card in another zone on every row read. The lender's designation
  gate and per-row removals would be re-derived at read time. And a stack item or ref naming a lender would
  stop working when the lender leaves, which happens constantly for graveyard lenders.
- **Synthesize a bundle key per lender (`grant:borrow:<oracle>`)** and register a bundle on the fly. This was
  rejected because the catalog is static data checked at boot (`TestEveryGrantKeyResolves`). A bundle made
  at runtime from another card's rows would also bring that card's triggers in through `catalogDef`.
- **ADR 0067 trial application for layer 6.** This was rejected because the dependency is structural ("does
  B touch A's lender") and readable without trials. Turning on O(N²) trials for every layer-6 bucket costs
  every board for the sake of a few cards.
- **Snapshot the lent rows when the borrower enters.** This is wrong under the rules. Static borrows change
  with the lender set (Necrotic Ooze gains a row the moment a creature dies).

## Out of scope

- Granting triggered, static or loyalty-only abilities of another object ("has all the abilities of"). That
  is the Questing Role, and ADR 0093's amendment covers it.
- Vazal, the Compleat (not commander-legal).
- Infinite-loop shortcuts for Necrotic Ooze combos (CR 732). The engine plays them one activation at a time,
  as it does for any other loop.
- Lending from an uncatalogued card (owner decision 2: a disabled "not automated" line only).

## Consequences

- `Characteristic` grows `BorrowedAbilities`, and the layer pass grows one step at the end of the layer-6
  bucket, plus a removal timestamp in `layerPassState`. A board with no borrower pays one nil-slice test per
  accessor call and one bool per pass.
- The ability row accessors have four halves. Every reader is unchanged.
- A resolving ability's exile stamps `Card.ExiledWith` (PR 3), and the effects package's event-log helper
  shrinks.
- `ManaSpendContext` carries the row being paid for. That is useful beyond this seam: "spend this mana only to
  activate abilities of …" can read it too.
- Twenty-five cards and one caveat, across three card PRs.

## Questions for the owner (answered 2026-10-13)

The owner accepted every recommendation on 2026-10-13. Each answer is recorded under its question.

1. **Which slice ships first?**
   - (a) Battlefield and graveyard lenders: Marvin, Necrotic Ooze, Experiment Kraj, Drana and Linvala and six
     more. This needs no new zone link.
   - (b) Exiled-with lenders first: Hazel's Brewmaster's caveat, Rex, Mairsil. This needs the
     `Card.ExiledWith` stamp first.
   - (c) Both in one PR.

   **Recommendation: (a).** It is the issue's named cards and ten cards on the seam alone. (b) follows
   directly.

   **Decision:** (a). Battlefield and graveyard lenders ship first, as PR 2. Exiled-with lenders follow
   in PR 3.
2. **What does a borrower get from a lender the catalog does not automate** (an imported card with no entry)?
   - (a) Nothing. The borrower's menu shows a disabled line, "<lender>: not automated", so the player knows to
     resolve it by hand.
   - (b) A sandbox row, "Activate <lender>'s ability (manual)", that puts a manual stack item naming the
     lender.
   - (c) Nothing, and no line.

   **Recommendation: (a).** It is honest and cheap. (b) invents a manual verb no other uncatalogued ability
   has.

   **Decision:** (a). An uncatalogued lender lends nothing, and the borrower's menu shows a disabled
   "<lender>: not automated" line.
3. **How are borrowed rows presented?**
   - (a) One row per lent ability, grouped under "From <lender>". Identical rows from different lenders
     (two Llanowar Elves in graveyards) collapse to one row in the client.
   - (b) One row per lent ability, ungrouped and uncollapsed, as ADR 0093's working default does for grants.
   - (c) One row per lender, which opens a sub-menu.

   **Recommendation: (a).** Necrotic Ooze in a creature-heavy graveyard can have twenty rows, and grouping
   is what makes that readable. Collapsing is display only: the engine keeps both rows, and the first ref is
   sent.

   **Decision:** (a). Rows are grouped under "From <lender>", and identical rows are collapsed in the client
   only.
4. **Mutual borrowers lend a creature its own abilities back** (two Experiment Krajs, a Kraj and a Marvin).
   - (a) Keep the duplicate rows, as CR 113.2c's two instances. The client's collapse from question 3 hides
     them.
   - (b) Drop a lent row whose catalog row the recipient already has as its own.

   **Recommendation: (a).** It is the rules answer. (b) is visible only to Mairsil's once-a-turn count, where
   it would be wrong.

   **Decision:** (a). The duplicate rows are kept as CR 113.2c instances, and the client's collapse hides
   them.
5. **The "can't be activated" half of Drana and Linvala, Sharkey and Scheming Fence:** ship it with its card
   (a), or leave it as a caveat at first (b)?

   **Recommendation: (a).** The gate exists (Pithing Needle's shape), and the cards are unfair without it.

   **Decision:** (a). The activation gate ships with each of the three cards, with no caveat.

## Amendment 2026-11-05: borrowed triggered abilities

**Card:** Koh, the Face Stealer (TLA, oracle `2bbb33e3-7d03-457c-92bb-b0c943615fa1`): "When Koh enters, exile up to
one other target creature. Whenever another nontoken creature dies, you may exile it. Pay 1 life: Choose a creature
card exiled with Koh. Koh has all activated and triggered abilities of the last chosen card."

"Out of scope" above left triggered abilities to ADR 0093's "has all the abilities of" bundle. Koh is neither: its
lent set is "whatever the chosen card has right now", like every borrow here, but it includes triggered abilities.
The first alternative this ADR rejected (compose the lender's key into the borrower's `CatalogAbilityKey`) is still
wrong, because it would also lend statics, replacements and cost modifiers. So the borrow grows instead.

### The rules (checked against the 20260925 text)

- **CR 113.10 / CR 613.1f:** still a layer-6 ability-adding effect. Decision 4's ordering is unchanged.
- **CR 113.3c:** a triggered ability triggers whenever its trigger event occurs. CR 605.1b makes some triggered
  abilities mana abilities, and those are triggered abilities too.
- **CR 113.6:** an object's abilities usually function only on the battlefield. A lent "when this card is put into
  a graveyard from anywhere" or an exile-zone trigger is lent and never fires from Koh.
- **CR 113.7a:** once triggered, an ability exists on the stack apart from its source.
- **CR 603.10a:** leaves-the-battlefield abilities look back in time, so Koh dying has the lent "when this creature
  dies" it had while on the battlefield.
- **CR 201.5b:** the lent ability's name for its source means Koh.
- **CR 400.7:** a card that leaves exile is a new object; a Koh that leaves the battlefield is a new object.
- **CR 607.2a:** "a creature card exiled with Koh" means a card Koh's OWN exile abilities exiled. A card exiled by
  an ability Koh borrowed is linked to that ability (CR 607.5), not to Koh's choice.
- **CR 607.5a:** a lent ability that refers to a choice its source made is "undefined" on Koh, and that part does
  nothing. Koh's own `Chosen*` fields are empty, so the engine reads it that way with no code.
- **CR 702.147a:** decayed is a static ability and a triggered ability; only the trigger is lent.

### Decisions

**A1. `AbilityBorrow.Triggered bool` lends triggered abilities too.** `effects.HasActivatedAndTriggeredAbilitiesOf`
sets it. Every other card in the family leaves it false, so nothing else changes.

**A2. A lent trigger is one more `BorrowedAbility` entry, named by the lender's catalog row.** The borrow step
(`lentTriggerRowsOf`, `game/borrowed_triggers.go`) writes, beside the activated and mana rows:

| Lent | Slot | Kind | Key / Index |
|---|---|---|---|
| a catalog trigger row | `triggered` | `LentCatalog` | the row's catalog stamp (`IdentifyCatalogRows`): the card's own key or a bundle's `GrantKey`, and its index |
| a triggered mana ability (CR 605.1b) | `mana-trigger` | `LentCatalog` | the lender's ability key and the row's index in `ManaTriggers` |
| a triggered keyword the engine derives from the ability list (prowess, evolve, exalted, decayed, melee, annihilator N, renown N, undying, persist, modular N) | `triggered` | `LentKeyword` (new) | the token |

Every other triggered keyword (ward, echo, cumulative upkeep, exploit, …) is already a catalog trigger row and is
lent as one. The lender's designation gate and CR 613.1f removals are settled when the entry is written (Decision 2).
A face-down lender lends nothing (CR 708.2a). A battlefield lender's own lent triggers are re-lent as they are.

**A3. Readers.** `triggersOf` and `manaTriggersOf` gain a second half after the object's own (`borrowedTriggersOf`,
`borrowedManaTriggersOf`), so the per-event harvest, the simultaneous-exit walk, the state-trigger walk (its
pre-filter also asks the lent keys) and every view see a lent trigger as an ability of the borrower. `harvestLTB`
adds `borrowedLTBTriggersOf`, read off the LAST-KNOWN characteristic (CR 603.10a). No other reader changes. A board
with no borrower pays one nil test per call.

**A4. Identity on the stack and across a restore.** `CatalogTriggers(Key)[Index]` is the lender's row with the
lender's catalog stamp, so the harvested item is stamped `AbilityRef{Key: <lender's key>, Slot: triggered, Ref:
own:<i> | grant:<b>:<i>:0, Name: <row Key>}`. That is the row `resolveTriggeredAbilityRef` already reads, as
Decision 5 does for a lent activated row. `SourceCardID` is Koh, so "this creature" is Koh (Decision 6). Restore, a
trigger frame (#4361 S14a) and the boot report need no lender (CR 113.7a). A keyword trigger is the engine's own row,
keyed or not exactly as the lender's own would be. **No new snapshot field for the rows:** `BorrowedAbilities` is
already `carried`, and `LentKeyword` is a new value of an existing field (additive within v9).

**A5. When it stops.** The entries are layer-6 output rebuilt every pass, so the borrower stops having a trigger
the pass after its lender stops being one: a new choice (`SetChosenCardForEffect` bumps the layer version) or the
card leaving exile (`DependsOnExile`). An instance already triggered, waiting or on the stack, is unaffected
(CR 113.7a). CR 113.6 is enforced by the harvests that already exist: every battlefield harvest skips a row that
declared another zone (`TriggerWatchesFromZone`).

**A6. The last-chosen lender is plain data on the permanent.** `Card.ChosenCard ObjectRef` is the card an ability
of this permanent chose last, as the object it was (with its CR 400.7 epoch). It has `ChosenPermanent`'s lifecycle:
per instance, carried by the snapshot (`chosenCard`, additive) and by clone, cleared when the permanent leaves the
battlefield, not a copiable value (CR 707.2). It is written only by `Game.SetChosenCardForEffect`, through
`Game.QueueChooseExiledCardForEffect` (one candidate is chosen without a prompt; several ask a keyed choose-cards
pick, `choose-cards/last-chosen-exiled-card`, an on-disk key). Each choice replaces the last. With no candidate
nothing is chosen and the last choice stands. `effects.LastChosenExiledCardLender()` reads it through
`Game.ChosenExiledCardOf`: the card while it is still in exile as that object.

**A7. When the chosen card leaves exile** it is a new object nobody chose (CR 400.7). Koh lends nothing from it,
and does not fall back to an earlier choice: "the last chosen card" no longer exists. It lends nothing even if the
card comes back to exile, until Koh's ability chooses again. Koh's candidates are read with
`Game.ExiledWithRowForEffect` over Koh's two exile rows, so they are exactly CR 607.2a's linked cards.

### Consequences

- Koh, the Face Stealer ships Full with no caveats.
- `Characteristic.BorrowedAbilities` can carry triggered entries; the activated and mana accessors filter by slot
  and are unchanged.
- The closure ratchet does not move: `AbilityBorrow` is catalog data reached through the static, and the new state
  is an `ObjectRef` and plain entries.
- Not addressed: a lent trigger's stack line keeps the lender's row label for its text; the effect reads Koh as its
  source (CR 201.5b) and the line shows Koh as the source.


## Amendment 2026-12-09: a whole text box, and backup shares as data (S82 seam S11-01, #6479)

### Context

GAP11's seam S11-01 asked for statics, keywords and triggers lent by catalog key. Two cards drove it: Do-It-Yourself
Seraph ("This creature has the text box of each card exiled with this creature in addition to its own") and Huge
Truck ("Whenever another creature you control becomes the target of a backup ability, Huge Truck permanently gains
all of the backup abilities shared this way").

### Decisions

**B1. A text box is a layer-6 grant of a merged part, not a borrow row.** The borrow step lends rows one at a time;
a text box is every row of every kind, replacements and cost modifiers included. ADR 0223 already has a part that
means "every ability of that card" (`MergedPartDef`, carried by a mutated permanent and S8-18's combined creature as
a copy grant). The same definition granted in layer 6 (`Characteristic.GrantAbility`) is "has the text box of":
every reader that composes a layer-6 grant into `CatalogAbilityKey` (trigger harvest, activation and mana paths,
`granted_statics.go`, replacements, cost modifiers, the other merged slots) sees the lender's abilities as the
borrower's, with the borrower as their source (CR 201.5b). The part has its own prefix, `grant:text-box:<key>`
(`game.TextBoxPartKey`), so the granted-abilities line reads "The text box of X."; the catalog answers it with
`MergedPartDef`. Keyword abilities ride the ability list, so `game.GiveTextBoxOf` appends the lender's tokens in the
same layer-6 step. Statics follow ADR 0093 Decision 10 for a granted static (layers 6, 7b, 7c and 7e; no static in
layers 1-5 and none that removes, grants or borrows), as for every layer-6 grant. Nothing is stored: the grant is
layer-6 output and names a catalog key, so the closure census does not move.

**B2. What a backup ability shares is data on its row.** `effects.BackupAlso` kept its grant key, keywords and mods
inside its closure. It now also writes them on the row (`TriggeredAbility.BackupShares`, a `game.BackupShare`), and
a became-target event whose targeter is a backup ability names that row (`Event.TargeterAbility`, additive,
omitempty). `game.BackupSharesOf` reads the share back through the running catalog, so a watcher needs neither a
closure nor the backup ability still on the stack.

### Consequences

- Do-It-Yourself Seraph and Huge Truck ship Full with no caveats.
- Polis the Planeshifter and The Whiteboarder stay out: Polis's "Rolls of the planar die don't affect Polis" needs
  every plane row that keys on the planar die told apart from the same row on a non-plane, and "do Polis's chaos
  ensues effect" needs a triggered row's effect run inside an activated ability's resolution; The Whiteboarder's
  "note ... one of its abilities" needs catalog rows grouped into printed abilities, which the catalog does not
  record.

## Amendment 2026-12-09 (2): keyword abilities as lendable rows (S82 seam S11-12, #6479)

S11-12 asked for a mark on catalog rows that are keyword abilities, so "all printed keyword abilities of" (Brigid,
Who's Seen Some Stuff's thoughtweft) and "distribute the sacrificed creature's keyword abilities" (Some Disassembly
Required) could list and lend them, plus the nimble keyword.

**Built:** nimble (`game.KeywordNimble`), an evasion keyword token enforced by `BlockPairRefusalLocked` with the
existing `cant_be_blocked_by` refusal and the label "creatures with power 3 or greater" (no new wire token).

**Not built, and why.** The printed keyword abilities of catalogued creatures span about 127 kinds (Scryfall's
`keywords` against CR 702, on the 2026-11-23 dump); many are written as catalog rows (ward, bushido, ninjutsu,
exploit, mentor, extort, training, soulshift, evoke, unearth, level up, ...), built by about a hundred constructors
(ward alone has 21) and by hand-written rows. Only eight families stamp `TriggeredAbility.Keyword` today (backup,
echo, cumulative upkeep, flanking, ingest, annihilator, soulbond, haunt), and activated and static rows carry no
mark. A borrow limited to printed keywords built on a partial mark would silently lend some keywords and not
others, which is weaker than printed with no signal. The mark needs that audit first, with a dump-driven guard that
every catalogued card's printed keyword is a token or a marked row; Some Disassembly Required also needs a prompt
that divides a set of abilities among targets (protocol and client).

## Amendment 2026-12-10: keyword abilities as lendable rows, built (S82 GAP12, #6479)

The previous amendment left the keyword mark unbuilt until a dump-driven audit existed. This one builds both.

**K1. A row says which keyword it is.** Activated, mana, static, replacement and cost-modifier rows gain a
`Keyword` mark (a trigger already had one, and gains `KeywordRow` for a mark that keeps the row on the art tile).
`game.RowKeywordsOf` reads the mark, else an activated row's keyword flag, else the keyword the row's printed label
starts with (`game.KeywordOfText`: a CR 702 name followed by its cost, number, dash or reminder text). Most
constructors needed no change: their labels already start with the keyword.

**K2. The audit is a test.** `TestEveryPrintedKeywordAbilityIsATokenOrAMarkedRow` (cards/coverage) reads every
catalogued card's Scryfall keyword list: each keyword ability that works on the battlefield and is not an engine
token must have a marked row, and every keyword ability Scryfall lists must be classified (rows on the battlefield,
or a reviewed reason it does nothing on a permanent: it works from another zone or the stack, it is linked to its
own cast, it restricts an Aura). It found three Vehicles with no crew row and a ward that was an unread token;
those cards are fixed.

**K3. A keyword moves as a part.** `game.KeywordPartKey(name, lender)` ("grant:keyword:<name>@<lender>") resolves
to the lender's rows of that keyword (`game.KeywordRowsDef`; a replacement as the recipient's own, a static a
layer-6 grant cannot give left out). Granted in layer 6 like any bundle, every reader sees the rows as the
recipient's. A keyword with no rows is a part with no rows, so the recipient has it by name. `game.KeywordAbility`
is the unit: its token, its part, or both, as the object had them.

**K4. Thoughtweft** (Brigid, Who's Seen Some Stuff) is a keyword token whose effect is a step at the end of the
layer-6 bucket, after the borrows: each creature with it gets the PRINTED keyword abilities
(`game.PrintedKeywordAbilitiesOf`) of the other creatures its controller controls with it.

**K5. A keyword division** (Some Disassembly Required) is announced at activation with the targets (CR 601.2d):
`activate_ability.keyword_division`, offered per sacrifice candidate on `divide_keywords`, carried on
`StackItem.KeywordDivision` (additive in snapshot v9).

### Consequences

- Brigid, Who's Seen Some Stuff and Some Disassembly Required ship Full with no caveats.
- No route from `Game` to a func: marks, parts and the division are strings and plain data. No effect key changed.

## Amendment 2026-12-10: one printed ability, grouped and lent (S82 GAP12, #6479)

The Whiteboarder notes "one of its abilities" off a creature spell and makes a token that "has ... up to two noted
abilities". B1's merged part lends every ability of a card; this lends one.

**C1. A printed ability is a group of rows, as data.** CR 113.2c: each paragraph is an ability, and each keyword of
a keyword line is one. `game.PrintedAbilitiesOf(def, text)` groups a definition's Triggered, Activated,
ManaAbilities, Static and Replacements rows into the printed abilities of its Oracle text (`game.PrintedAbility`,
`game.PrintedAbilityRows`). A keyword is lent as its token on the ability list. A card may declare its grouping
(`CardDef.PrintedAbilityRows`, `effects.Spec.PrintedAbilityRows`); otherwise it is derived only where the text forces
it: at most one paragraph per class (triggered, activated, mana, static), each with exactly the rows of its kind,
no slot outside the five filled, no row the catalog marks as a keyword's, and beside a keyword line a static
paragraph claims one Static row and no replacement (a keyword's own rows are often unmarked, amendment 2026-12-09
(2)). Nothing is read from row order or labels. Anything else is "not known" (ok = false), never a guess.

**C2. Lent as a part.** `game.PrintedAbilityPart` (`grant:printed-ability:<rows>:<key>`) names the lender and the
rows in the key; the catalog answers it with `game.PrintedAbilityPartDef`, those rows only (replacements as
`GrantedReplacements`), triggered rows keeping the lender's catalog stamp (#1497). On `Card.GrantedAbilities` it is
part of a token's own text (CR 111.3); as a layer-6 grant it is a granted ability. Nothing is stored on the Game and
no func is reachable from it; no snapshot, wire or effect-key change.

**Consequence.** On the 2026-11-23 dump the derivation groups 12,431 of the 18,755 single-faced catalogued creature
cards. The Whiteboarder stays out until every creature it could note has a grouping (derived or declared): offering
"one of its abilities" for only some creature spells is weaker than printed.

## Amendment 2026-12-11: every creature grouped (S82 GAP12, #6479; owner answer Q38)

The owner answered Q38 (2026-12-10): group every remaining creature so The Whiteboarder can ship Full. C1 is widened
and completed:

**C3. A wider exact derivation.** An activated row belongs to the paragraph its label prints (the text, one
comma-separated part of it, its cost when exactly one paragraph has that cost, or the keyword it begins with); a row
the catalog marks as a keyword's belongs to the keyword line that prints it (lent with its token) or to the one
paragraph that begins with the keyword; the count rule of C1 then applies to what is left. A mode's bullets, a die's
results table, a level band and a line a split frame breaks are joined to their ability; a chapter ability is
triggered; hints that are not abilities (`XMatters`, `WantsColors`, `CastConditionLabel`, ...) are ignored.
`TestDerivedPrintedGroupingsMatchTheirParagraphs` proves every derived grouping puts each row on a paragraph of its
own kind. Still nothing is read from row order.

**C4. Declarations as one data file.** The rest are declared in `effects/printed_ability_rows.txt` (one line per
catalog key, `game.FormatPrintedAbilityRows`' spelling), not in thousands of card files. A declared entry may also
name: a slot outside the five (`Slots`, a CardDef field or one element of it; a part copies it, and a part naming
`PrintedKeywords` merges as B1's merged components do); `Shared`, a row another paragraph names too (exploit's row
implements its payoff); `NoRows`, an ability no slot implements: one that works outside a game (deck construction,
the draft, a second commander), any unimplemented paragraph of a card that is not Full, or an ability of a Full card
the engine implements elsewhere, listed in `coverage/testdata/printed_ability_elsewhere.txt` (22 today; the list only
shrinks). A part lends a NoRows ability's text alone. The file is written by `scripts/printed-ability-rows.sh`, which
proposes each line from the text and the rows (labels, the events a trigger watches, the phrases that print a slot,
and the card file's row order where two placements read alike); hand-fixed lines end in a fourth field, `hand`.

**C5. Kept complete.** `coverage/testdata/creature_faces.txt` lists every catalogued creature face, both faces of a
double-faced card (19,582 on the 2026-11-23 dump), and `TestEveryCreatureFaceHasACompletePrintedGrouping` fails on
any of them without a complete grouping (every non-keyword paragraph implemented, every row and slot claimed or a
keyword's). `TestCreatureFaceListIsCurrent` (dump-gated, nightly) keeps the list equal to the dump.

**Known imprecision.** A Shared row lends both abilities it implements, and a slot shared by two paragraphs lends
both; a lent slot works on the borrower only where the merge reads that slot (the same set B1's merged components
carry).
