# ADR 0100 — Delve, either/or additional costs, and a variable sacrifice count on a cast

**Status:** Accepted · 2026-09-30 · Post-S30 — Rolling deck-driven catalog growth. The owner answered the seven open questions on 2026-09-30; the answers are recorded under [Owner decisions](#owner-decisions-2026-09-30) and folded into the Decisions below. No engine code lands with this ADR.
**Amended by:** [ADR 0113](0113-small-seams-for-the-s58-deck-requests.md) §1 (2026-10-03, [#2072](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2072)) — owner decision 5 is closed: `PaidCost.SacrificedObjects` names each sacrificed permanent, and Corpse Cobble ships.
**Amended:** 2026-10-30 ([#4566](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4566)): the either/or choice on an activated ability's cost, a resolution-time "you may", and a ward. See [the amendment](#amendment-2026-10-30-eitheror-on-an-activated-ability-a-may-pay-and-a-ward-4566).
**Amended:** 2026-11-05 ([#4687](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4687)): "behold a Kithkin and exile it" as the whole mandatory cost, linked to the permanent (CR 607.2q). See [the amendment](#amendment-2026-11-05-behold-a-kithkin-and-exile-it-on-the-mandatory-slot-4687).
**Amended:** 2026-11-20 ([#5782](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5782)): an optional additional cost (kicker, buyback) may pay a fixed amount of life. See [the amendment](#amendment-2026-11-20-an-optional-cost-may-pay-life-5782).
**Issue:** [#1732](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1732), rows 1, 3 and 6 (Demand Answers, Treasure Cruise, Plumb the Forbidden). It relates to #296 and #1731.
**Numbering:** checked with the AGENTS.md §4 sweep on 2026-09-30. I ran `git fetch --all --prune`, then listed `docs/decisions/` on every remote branch (37 heads). The highest number anywhere is **0098**. 0099, 0101 and 0102 are reserved for ADRs being written at the same time, so this one takes 0100.
**Builds on:**
- [ADR 0021](0021-additional-costs.md): the additional cost is validated at announce and paid once the spell is on the stack.
- [ADR 0073](0073-optional-additional-costs-and-the-cast-gate.md): the payment plan, and the #1213 amendment's variable sacrifice count on an ability.
- [ADR 0020](0020-activated-abilities.md) §21: a variable count is announced and recorded.
- The one pricer (#696, `game.PriceCast`).
- Convoke and waterbend (`game.TapPermanentsCost`, S22).
- ADR 0013 §5af (#1397): a commander paid as a cost is asked before the payment.

---

## Context

Slice 296-a skipped six cards, and three of them wait on cost shapes the cast path cannot express:

| Card | Printed cost | Why it cannot be written |
|---|---|---|
| Treasure Cruise | Delve, {7}{U} | Nothing lets a graveyard card pay for generic mana. |
| Demand Answers | "As an additional cost to cast this spell, sacrifice an artifact or discard a card." | `game.AdditionalCost` requires every component it names. It cannot offer a choice. |
| Plumb the Forbidden | "As an additional cost to cast this spell, you may sacrifice one or more creatures." | `effects.Register` refuses a variable sacrifice clause on a cast. The comment in `validateAdditionalCostLocked` gives the reason: the flat `sacrifice_ids` list is walked in plan order, and a clause with no fixed width cannot be told apart from the next clause's payment. |

The other three rows of #1732 are out of scope: Veil of Summer's turn-scoped "can't be countered", Distant Melody's creature-type choice at resolution, and Grab the Prize's record of the discarded card. Grab the Prize is taken by sub-PR 3 after all (owner decision 6), because the record this ADR adds for the either/or cost is one field away from it.

### How many cards

Counted in the Scryfall dump of 2026-09-24. Art-series and placeholder printings are skipped, and each card is counted once by oracle ID. "Legal" means legal in Commander. No card below is in the catalog today. I checked every oracle ID against `cards/coverage/testdata/oracle/`.

- **Delve.** 30 cards have the keyword, and 28 of them are legal. One more legal card, Teval, Arbiter of Virtue, grants delve ("Spells you cast have delve"). Two legal delve cards also have {X} in their cost: Logic Knot and Empty the Pits.
- **Either/or additional cost.** 45 cards print "As an additional cost to cast this spell, *A* or *B*", where *A* and *B* are two cost verbs; 43 are legal. This leaves out the type disjunctions, which already work, such as "sacrifice an artifact or creature" (Deadly Dispute). The branches pair up like this:

  | Branches | Legal cards |
  |---|---|
  | mana or sacrifice | 10 |
  | discard or sacrifice | 5 (Dusk Mangler adds a third branch: pay 4 life) |
  | mana or discard | 3 |
  | reveal a card from your hand, or mana | 9 |
  | behold, or mana | 6 |
  | blight, or mana | 2 |
  | life or discard, life or sacrifice, life or mana | 1 each |
  | sacrifice or sacrifice (Lethal Throwdown) | 1 |
  | tap an artifact, exile two cards from your graveyard, forage, or "choose a creature you control or reveal a creature card" | 1 each |

- **Variable sacrifice as an additional cost.** 13 cards; 12 are legal. They come in three forms:
  - "Sacrifice X …": Devastating Summons, Eliminate the Competition and Immoral Bargain. None has {X} in its mana cost.
  - "Sacrifice any number of …": Corpse Cobble and Vicious Betrayal.
  - "You may sacrifice any number / one or more …": Plumb the Forbidden, Torgaar, Famine Incarnate, Dargo, the Shipwrecker, Devouring Greed, Devouring Rage, Rottenmouth Viper, and Extus's back face, Awaken the Blood Avatar.

  Four of the cards (Torgaar, Dargo, Rottenmouth and Extus) also say "this spell costs {N} less to cast for each permanent sacrificed this way".

The roadmap registry (`server/internal/roadmap/registry.go`) has no row for any of the three shapes. Its `set-level-sacrifice-cost` row is a different gap. So is the Marches' variable exile from hand: March of Swirling Mist ships with a caveat for it.

### What the rules say

- **CR 702.66a.** Delve means: "For each generic mana in this spell's total cost, you may exile a card from your graveyard rather than pay that mana."
- **CR 702.66b.** "The delve ability isn't an additional or alternative cost and applies only after the total cost of the spell with delve is determined."
- **CR 702.66c.** More than one instance of delve on the same spell is redundant.
- **CR 702.51a and 702.51b.** Convoke is worded the same way, one resource over: it taps creatures, and it can also pay coloured mana. That is why delve belongs next to convoke in the pricer, and not next to kicker or escape.
- **CR 607.2q.** A permanent spell that exiles cards while its cost is paid is linked to the permanent's ability that refers to cards "exiled with [this object]". "The second ability refers only to cards exiled to pay the cost of the spell that became that permanent." Murktide Regent, Soulflayer and Ethereal Forager read these linked cards.
- **CR 601.2b.** The player announces their intentions to pay alternative or additional costs, and announces the value of any variable cost. **CR 601.2f** determines the total cost; additional costs are added before cost increases and reductions. **CR 601.2h** pays the costs, and "Unpayable costs can't be paid."
- **CR 118.3.** A player can't pay a cost without the resources to pay it in full. For an either/or cost, this is what makes the other branch the only choice.
- **CR 118.8a and 118.8d.** Any number of additional costs may apply, and none of them changes the spell's mana value. **CR 202.3** says the same for delve: mana value comes from the mana cost.
- **CR 107.3a.** An X in an additional cost is announced while the spell is being cast. That is where Devastating Summons' "sacrifice X lands" gets its X.
- **CR 119.4.** Life can be paid only by a player whose life total is at least the amount.
- **CR 701.21a.** A player can sacrifice only a permanent they control.
- **CR 903.9.** A commander exiled from a graveyard by delve, or discarded or sacrificed for a branch, can go to the command zone instead.

---

## Decisions

The three shapes share one rule: **every one of them is settled by the announcement, and the price is read from the announcement in one place.** The auto-tap preview, the bot enumerator and `CastSpell` all price through `PriceCast`. A new cost shape that one of them priced for itself would reopen #696.

### 1. Delve is a payment, priced next to convoke

**Declaration.** `Spec.Delve bool` feeds `CardDef.Delve` and is read through `game.DelveFor(caster, card)`. It is a `Spec` slot, not a keyword token, for convoke's reason. Delve changes what may pay for the cost, so the cast path needs a bit it can ask. A token in `canonicalKeywords` would give delve to every deck-imported card whose effect is still manual. Open question 1 asks whether that is what the owner wants.

`DelveFor` is a function rather than a field read so that Teval's "Spells you cast have delve" can join it later. That grant would be a standing statement from a battlefield permanent, derived the way `standingCastPermissions` is, and not a keyword on a stack object. CR 702.66c makes a second source of delve do nothing, so `DelveFor` returns a bool and not a count.

**The options walk.** `Game.DelveOptionsForEffect(caster, castID)` returns the cards in the caster's own graveyard, except the card being cast. The card being cast is on the stack by CR 601.2a, but validation runs before it moves: Hogaak can be cast from the graveyard. Cards whose exit is paused are left out as well (#1445). This one walk is read by the validator, the view and the enumerator, which is the #544 rule every cost component follows.

**The budget is part of the price.** `CastPrice` grows one field:

```go
// DelveBudget is how many graveyard cards this announcement may exile to
// delve (CR 702.66a): the GENERIC mana in the total cost, after the cost
// modifiers and after what the announced convoke taps pay. 0 when the card
// has no delve.
DelveBudget int
```

`costAfterModifiersLocked` becomes: modifiers, then convoke or waterbend, then delve. Delve comes after the modifiers because CR 702.66b says it "applies only after the total cost … is determined". It comes after the taps because convoke can pay coloured symbols and delve can pay only generic ones. Taking the taps first lets convoke's matching put creatures on the coloured symbols, and delve then competes only for the generic that is left. The validator refuses a delve list longer than `DelveBudget`, as convoke refuses over-tapping. It does not truncate the list, because a card exiled for nothing is a card the player lost for nothing.

**Two traps, stated so the implementation does not fall into them.**

- **The "spend mana as though any colour" fold.** `spendAsThoughAny` runs inside `printedCostLocked` and turns coloured symbols into generic ones. That is correct for the mana solver, and wrong for delve: a Breeches-granted Murktide would otherwise delve away its {U}{U}. `ParsedCost` records how many symbols the fold moved (`FoldedColored`), and the budget is `Generic − FoldedColored`, floored at zero. A generic reduction can only lower the budget, which matches the rule, because in paper that reduction hits the generic part too.
- **X.** The budget folds X into generic, as `tapPermanentsAdjusted` already does. Logic Knot at X = 5 can delve five, and Empty the Pits at X = 3 can delve six. `CastPrice.Base` keeps the {X} slot, so the enumerator's X search still works (the #696 note on `Base`).

**Payment.** The cards are exiled at CR 601.2h, at the point where escape's graveyard exile is paid: after the spell is on the stack, and through `routeCardToZoneLocked` with `MustSettleNow`. Anything watching a graveyard sees the cards leave while the spell is on the stack. Murktide's own "whenever an instant or sorcery card leaves your graveyard" does not see its own delve, because Murktide is a spell at that moment, and that matches paper. A commander among the cards goes through the #1397 ask-first check: `askCostCommanderLocked` is handed the delve list with the rest of the moving cards.

**The record.** `PaidCost.Delved []ObjectRef` lists what was exiled to pay the cost, in the order named, with the object epoch. It is a list and not a count because CR 607.2q links the permanent to *those cards*. A card that has since left exile is a new object (CR 400.7) and no longer counts, and the epoch is what lets the engine see that. This is the same reasoning `PaidCost.Exiled` and `PaidTap` are built on.

**Readers.** They are split out as sub-PR 2 (§6):

- `CastCounts.Delved []Card` holds the cards still in exile as that object. `CountersPerDelved(kind, match)` is Murktide's entry clause, built as arithmetic over `CastCounts` like `XCounters`.
- `CastProvenance.Delved` carries the list onto the permanent (CR 400.7d, like `OptionalCosts`). Soulflayer's static and Ethereal Forager's attack trigger read it.

**What delve does not touch.**

- The mana value and `LocksXAtZero`. Delve is a payment, not a cost.
- The Phyrexian strike, which happens later, in `applyCastCostLocked`, and only on coloured symbols.
- The auto-tapper. It never chooses which cards to exile, for the reason it never chooses a discard: which card to spend is a decision, not an inference. It pays whatever `Total` is left after the player's delve.

### 2. Either/or is one mandatory cost with branches, and the branch is announced

**Declaration.** `game.AdditionalCost` grows `Either []AdditionalCost`. A cost with branches has no components of its own. Each branch is an ordinary `AdditionalCost` with a `Key`, which is what the card's resolution asks for, and a `Label`. Branches go in the existing mandatory slot, `Spec.AdditionalCost`, because the cost is mandatory and CR 601.2b only asks *which* one:

```go
AdditionalCost: EitherCost(
    SacrificeCost("an artifact", Artifact()).Keyed("sacrifice"),
    DiscardCost(1).Keyed("discard"),
), // Demand Answers
AdditionalCost: EitherCost(ManaAdditionalCost("{4}").Keyed("mana"),
    SacrificeCost("an artifact or creature", Or(Artifact(), Creature())).Keyed("sacrifice")), // Annihilating Glare
```

Two alternatives were rejected:

- **Two `OptionalCosts` with an "exactly one" rule.** `PaidCost.OptionalCosts` means "the caster chose to pay extra", and `ctx.WasKicked()` and `Card.Provenance` read it that way. A branch that is not optional would be a lie in that record. The enumerator would also have to learn a group constraint that the optional-cost sets do not have.
- **An alternative cost per branch.** CR 118.9a allows one alternative cost per spell. Demand Answers cast with flashback would then have no way to pay its sacrifice.

**Components a branch may carry in the first sub-PR:** `ManaCost`, `DiscardCards`, a fixed-count `Sacrifice`, a new fixed `PayLife int`, and `Blight`. `PayLife` is paid through `PayLifeForEffect` on the cost path, as `PayLifeX` is. `Blight` exists today; `Register` only has to stop requiring that it be optional and keyed `blight`. Together these cover 24 of the 43 legal cards. The rest need components the cast path does not have yet: reveal a card from your hand, behold, tap an untapped artifact, exile two cards from your graveyard, and forage. Forage is itself an either/or. Each of those arrives with its first card, as a new component that branches can use (ADR 0021 §1: a component earns its slot when a card prints it).

`Register` refuses:

- a branched cost that also has components of its own;
- fewer than two branches;
- a branch that is empty, `Optional`, `Repeat > 1`, or itself branched;
- a missing or duplicate branch `Key`;
- a variable sacrifice clause inside a branch. No printed card has one, and it would reopen §3's width question.

**The announcement.** `CastSpellParams.CostBranch *int`, sent on the wire as `cost_branch`, is an index into `Either`. It is **required** on a branched card, and a missing or out-of-range value is refused. It is not defaulted to zero, for the reason `Face` and `PhyrexianLife` give: silently casting at a different price from the one the player chose is the worst failure available, and for Annihilating Glare branch 0 is "pay {4}". On a card with no branches the value is refused if present, the same posture as `discard_ids` on a card with no discard.

**The plan.** `castCostPayments` takes the chosen branch as the plan's mandatory entry. The validator and the payer do not change at all, which is the point of ADR 0073's plan. The flat `discard_ids` and `sacrifice_ids` lists are walked against the branch that was announced. A payload for the other branch fails the exact-consumption check.

**The price.** A branch's `ManaCost` joins the total at CR 601.2f, next to the optional costs' mana and before the modifiers. There is one helper, `AdditionalCostMana(plan)`, which replaces `AddOptionalCostMana` and sums the mana across the whole plan. `printedCostLocked` calls it, and so does the bot enumerator, on the same announcement. So Thalia taxes Lash of the Balrog's "pay {4}" branch once, and a Ghalta-style reduction may reduce it.

**Payability.** `Game.AdditionalCostBranchPayableLocked(caster, castID, branch)` is modelled on `AlternativeCostPayableLocked` (#695). A branch is payable if it has enough cards in hand other than the spell, enough matching permanents, and life of at least `PayLife` (CR 119.4). Mana is deliberately not checked, because CR 601.2g lets the caster tap afterwards. The view, the enumerator and `CastSpell` all read it. A cast whose every branch is unpayable is `castable_here: false` (CR 601.2h: "Unpayable costs can't be paid"), and CR 118.3 is why the other branch is then the only choice.

**The record.** `PaidCost.CostBranch int` holds the chosen index plus one; 0 means there was no either/or cost, which keeps the common case empty. The reader is keyed: `ctx.PaidCostBranch("modified")` is Lethal Throwdown's "if the modified creature was sacrificed". A CR 707.10 copy keeps the value, as `OptionalCosts` does. It is not carried onto the permanent, because no permanent in the 43 reads it. If one does, it joins `CastProvenance` then.

**The discard record (owner decision 6).** Sub-PR 3 also adds `PaidCost.Discarded []uuid.UUID` (`discarded,omitempty`): the cards the additional cost discarded, in the order named, filled by `payAdditionalCostLocked` for a branch's discard and for a plain `DiscardCost` alike. The reader is `ctx.Discarded()`. It takes Grab the Prize (#1732, row 5): "if the discarded card wasn't a land card". The cards are read in the graveyard by instance ID, for the reason `PaidCost.Exiled` gives; a card that has since left the graveyard is read from its last-known record, because the printed clause asks about the card that was discarded, not about where it is now.

> **Amended by [ADR 0109](0109-rule-gates-land-types-mana-and-cost-components.md)** (2026-10-02):
> its §8 has the activated-ability payer record its discards on the same
> `PaidCost.Discarded` (cycling's "Discard this card" included), read
> through `Context.DiscardedCard`, and has a CR 707.10 copy of an ability
> carry it with `Exiled`, `Sacrificed` and `ReturnedAttacking` (Delivery
> PR 7, #1862).

### 3. A variable sacrifice count on a cast: one variable clause, and it takes the whole list

The #1213 amendment solved the count for an ability. It left casts out because of the width problem described above. The fix is a rule, not a new wire shape:

> **A cast's payment plan may hold at most one variable sacrifice clause, and if it holds one, no other entry in the plan may carry a sacrifice.** The variable clause then consumes all of `sacrifice_ids`, bounded by `SacrificeCostBounds(spec, x)`.

No card in the dump breaks this rule. None of the 12 has a second sacrifice clause, a kicker that sacrifices, or a branch. `Register` enforces the rule across the mandatory slot, the branches and `OptionalCosts`, so a future card that breaks it is refused at boot rather than paid wrong.

Two alternatives were rejected. A structured per-entry payload (`payments: [{sacrifice_ids}, …]`) would rewrite a wire shape that three payers and the client share, to fix a problem no printed card has. A separately announced count would be redundant, since the list's length is the count, and redundancy is a second chance to disagree.

**The shapes.** `checkSacrificeClause` gains an `allowZero` argument, true only for a cast's additional cost:

- **"Sacrifice X …"** is `SacrificeXCost(label, preds…)`, which sets `CountFromX`. The X is `CastSpellParams.XValue`, the X that {X} spells and `PayLifeX` already use. CR 107.3i says every X on an object has the same value, so sharing it is correct. `Register` refuses `CountFromX` together with `PayLifeX` anyway, because no card prints both (the ADR 0073 Decision 9 posture). Eliminate the Competition's "destroy X target creatures" is the existing `CountFromX` target clause.
- **"Sacrifice any number of …"** and **"you may sacrifice any number / one or more …"** are all `SacrificeAnyNumberCost(label, preds…)`, with `Min 0` and `Max 0`. For these cards the printed "you may" and "any number" mean the same thing: sacrificing none is not paying. Plumb the Forbidden's "When you do" is a cast trigger that reads `PaidCost.Sacrificed ≥ 1`. Nothing about it needs the optional slot. The #1213 guard ("a cost that can be paid with nothing is free") stays for abilities, because it protects against a card-file mistake there. On a cast, zero is printed.

**The record** is the existing `PaidCost.Sacrificed`, read through `ctx.Sacrificed()`. Vicious Betrayal, Devouring Greed and Devouring Rage need nothing more.

**The price.** The per-sacrifice discount cards (Torgaar, Rottenmouth, Dargo and Extus) are self cost modifiers that read the announcement. `CostQuery` grows `Sacrificing int`, the number of permanents the announced variable clause names. The pricer fills it from `params.SacrificeIDs`, the way it already passes `XValue` and `Targets` (ADR 0048 addendum §13). The constructor is `CostsLessPerSacrificed("{2}")`. CR 601.2b announces the count before 601.2f totals the cost, so the modifier sees it. Because this goes through `PriceCast`, the preview and the enumerator price Torgaar with three creatures sacrificed exactly as `CastSpell` charges it.

**Out of scope.** Corpse Cobble's "X is the total power of the sacrificed creatures" needs last-known information for a list. That was named out of scope in #1213 Decision 2 as well. The cost can ship now, but the card waits (open question 5).

### 4. Wire, view and preview

| Where | Addition | Shape |
|---|---|---|
| `cast_spell` | `delve_ids` | `[uuid]`. The graveyard cards, in the order named. |
| `cast_spell` | `cost_branch` | `int`. Required on a branched card, refused on any other. |
| `CardView` | `delve` | `{options: LegalTargetsView, max}`. The options are `DelveOptionsForEffect`. `max` is the budget for the default announcement (from hand, X = 0, no taps), and is shown as a hint only. |
| `AdditionalCostView` | `branches` | `[AdditionalCostView]`. Each branch carries its `key`, `label`, `mana_cost`, `pay_life`, `discard_cards`, `sacrifice_options` and `payable`. |
| `AdditionalCostView.sacrifice_options` | (existing) | `min` / `max` of 0 / 0 is an open count. `count_from_x` is the X form; the sacrifice picker already reads it (ADR 0073 Decision 10). |
| `GET /games/{id}/auto-tap-preview` | `?delve_ids=`, `?cost_branch=` | The response grows `delve_budget`, which is `CastPrice.DelveBudget` for the announcement as it stands. |

The client reads `delve_budget` from the preview it already calls while a cast is being put together. So it never works out a budget from a mana string (#916's rule), and a change to X, the taps, a kicker or the branch updates the cap.

`docs/protocol.md` documents every row in the PR that adds it.

### 5. Client prompts

All three sit in the one cast chain, `handlePlayCard` (#874), and ride the `CastChoices` bundle in `targeting.ts` as `delveIDs` and `costBranch`. No parallel parameter is added.

- **The branch** is a radio group inside the alternative-cost picker, next to the optional-cost toggles. It is the same question ADR 0073 §9 put there: "what am I paying for this?", which CR 601.2b announces all at once. Unpayable branches are shown disabled. Choosing a branch opens that branch's own picker (`DiscardCostModal` or `SacrificeCostModal`), which the chain already has.
- **Variable sacrifice** is `SacrificeCostModal` with an open or X count. For the X form, the number of permanents picked is X, and the numeric X prompt is skipped, as tap-X does (ADR 0073 Decision 10). For a discount card, the running price comes from the preview.
- **Delve** is a card grid over the caster's graveyard: the escape-exile picker, capped at `delve_budget`. It opens after the X prompt and after the convoke picker, because both change the budget. It is skipped when the budget is zero or the graveyard is empty. Picking nothing is always legal. It has a **"Choose for me"** button (owner decision 2), as the sacrifice picker does (ADR 0020 §16): the button fills the budget with the first entries of `delve.options.cards`, which the server sends in the fuel order the bot pays from (§6), and it never confirms for the player.

### 6. The bot enumerator

`legal.castMovesForCard` prices every move through `PriceCastForEffect` with the full announcement, as it does today.

- **Delve.** For each X candidate it offers **two** payments (owner decision 3), both taken in `OrderCostFuel` order (the fuel price `aiseat/heuristic/fuel.go` already charges for escape): the **fewest** graveyard cards that make the cast affordable, and the **full budget**, `min(DelveBudget, graveyard size)` cards. Murktide Regent and Soulflayer want the second. When the two are the same set, one move is offered. If the pool already pays, the fewest is the empty payment. Two payments, not every subset, so the new dimension cannot use up the target and mode budget, which is the discipline the waterbend and discard payments follow. `affordableX` counts the delve budget when it searches, so a bot can reach Logic Knot at X = 3 with an empty pool and three cards in the graveyard.
- **Either/or.** One move per payable branch (at most three), each priced with its `cost_branch`. The existing payment search pays each branch's cards.
- **Variable sacrifice.** Zero when the floor allows it, then up to `maxEnumeratedVariableCounts` (3) positive counts, smallest first, with `sacrificePayments` choosing which permanents. For the X form, X is the count, so the X search and the payment are a single dimension.

`docs/bot.md` records the three policies.

### 7. Snapshot impact

Everything is additive within schema **v7**. There is no version bump.

- `PaidCost.Delved []ObjectRef` (`delved,omitempty`) and `PaidCost.CostBranch int` (`costBranch,omitempty`). `StackItem.Paid` is already carried. `clonePaidCost` deep-copies the new slice, and `PaidCost.IsZero` covers both fields. The shape file is updated with `-update-shape`.
- `CastProvenance.Delved` (sub-PR 2) is additive in the same way.
- A new board is added to `testdata/snapshots/v7/` beside the others: a delved Murktide Regent on the stack, with its cards in exile. The writer adds the file without changing any existing fixture (ADR 0041 phase 3, owner decision 6). A restore then has to find the linked cards by `ObjectRef`.
- The catalog slots (`Spec.Delve`, `AdditionalCost.Either`, `PayLife`, the clause shapes) are not snapshot data.
- `CastSpellParams` is not persisted. A cast parked on a commander's CR 903.9 answer (#1397) captures its parameters by value in `costCommanderFrame.announce`, so `delve_ids` and `cost_branch` come along with no change. That frame stays in the `census:ChoiceResumeFrames` class of the closure ratchet, and its ceiling does not change.

### 8. Delivery in sub-PRs

Each sub-PR is one PR into `develop`, with its own seam row in the roadmap registry and its first cards.

| # | Scope | First cards | Cards whose cost stops being the blocker |
|---|---|---|---|
| 1 | Delve: slot, options walk, `DelveBudget`, pricer step, validator, payer, `PaidCost.Delved`, view, wire, preview, client picker with "Choose for me", two bot payments | Treasure Cruise, Dig Through Time, Murderous Cut | 22 |
| 2 | Delve readers: `CastCounts.Delved`, `CountersPerDelved`, `CastProvenance.Delved`, and Teval's grant in `DelveFor` | Murktide Regent | 4 |
| 3 | Either/or: `Either`, `PayLife`, blight in a branch, `cost_branch`, `AdditionalCostMana`, branch payability, `PaidCost.CostBranch`, `PaidCost.Discarded`, view, client radio, bot | Demand Answers, Bone Shards, Lightning Axe, Grab the Prize | 24 + Grab the Prize |
| 4 | Variable sacrifice on a cast: the one-clause rule, `allowZero`, `SacrificeXCost`, `SacrificeAnyNumberCost`, `CostQuery.Sacrificing`, `CostsLessPerSacrificed` | Plumb the Forbidden, Vicious Betrayal, Torgaar | 11 |

Sub-PRs 1 and 3 are independent of each other. Sub-PR 4 depends on 3 only for `Register`'s cross-slot check, which is easier to write once branches exist. The owner fixed the order as 1 → 3 → 4 → 2 (owner decision 4).

Each card PR still triages its own card, because the cost is not always the card's only blocker. The next section lists the cases I know of.

---

## Cards unblocked, per shape

### Delve

- **Sub-PR 1 (22 cards):** Treasure Cruise, Dig Through Time, Murderous Cut, Become Immense, Gurmag Angler, Hooting Mandrills, Sultai Scavenger, Tombstalker, Shambling Attendants, Death Rattle, Dead Drop, Magmatic Sinkhole, Rite of Undoing, Set Adrift, Tasigur's Cruelty, Will of the Naga, Sibsig Muckdraggers, Tasigur, the Golden Fang, Logic Knot, Empty the Pits, Afterlife from the Loam and Sorcerous Squall.
- **Sub-PR 2 (4 cards):** Murktide Regent, Soulflayer and Ethereal Forager, which read the linked cards (CR 607.2q), and Teval, Arbiter of Virtue, which grants delve.
- **Still blocked by something else:**
  - Temporal Trespass needs extra turns (#753).
  - Hogaak, Arisen Necropolis needs "You can't spend mana to cast this spell"; its convoke and delve both work once sub-PR 1 lands.
  - Necropolis Fiend needs a variable "Exile X cards from your graveyard" on an ability, the question ADR 0073 Decision 7 left open.

### Either/or (sub-PR 3: 24 of the 43 legal cards)

- **Mana or sacrifice:** Annihilating Glare, Deadly Precision, Bayou Groff, Betrayer's Bargain, Eaten Alive, Lash of the Balrog, Louisoix's Sacrifice, Morkrut Behemoth, Spark Harvest, Stir Up Trouble.
- **Discard or sacrifice:** Demand Answers, Bone Shards, Minion Missile, Souls of the Lost. Dusk Mangler has a third branch, pay 4 life.
- **Mana or discard:** Lightning Axe, Pumpkin Bombardment, Titania, Rugged Rumbler. Titania's "Ward—Discard a card or pay {2}" is a separate either/or on a ward and is still missing.
- **Life:** Bitter Triumph, Final Payment, Redirect Lightning.
- **Sacrifice or sacrifice:** Lethal Throwdown. It also needs a "modified creature" predicate, which the engine does not have yet.
- **Blight or mana:** Bogslither's Embrace, Wild Unraveling.

The other 19 wait for their own component, and each becomes a new kind of branch when its first card arrives:

- **Reveal a card from your hand (9):** Daring Buccaneer, Flamekin Bladewhirl, Goldmeadow Stalwart, Sadistic Skymarcher, Silvergill Adept, Squeaking Pie Sneak, Surtland Elementalist, Thunderherd Migration, Wren's Run Vanquisher.
- **Behold (6):** Caustic Exhale, Kinsbaile Aspirant, Lys Alana Dignitary, Mudbutton Cursetosser, Silvergill Mentor, Soulbright Seeker.
- **Tap an untapped artifact:** Disruption Protocol.
- **Exile two cards from your graveyard:** Soaring Stoneglider.
- **Forage:** Feed the Cycle.
- **Choose a creature you control, or reveal a creature card:** Monstrous Emergence.

### Variable sacrifice (sub-PR 4: 11 of the 12 legal cards)

- **"Sacrifice X":** Devastating Summons, Eliminate the Competition, Immoral Bargain.
- **"Any number" or "one or more", read through the count:** Vicious Betrayal, Devouring Greed, Devouring Rage, Plumb the Forbidden. Plumb also needs a cast trigger and `CopySpell` with `Count`, and both already exist.
- **With a per-sacrifice discount:** Torgaar, Famine Incarnate, Rottenmouth Viper, Dargo, the Shipwrecker, and Awaken the Blood Avatar (Extus's back face).
- **Waiting on last-known information for a list:** Corpse Cobble.

---

## Consequences

- One pricer still answers every price. `DelveBudget` and the branch's mana are read from `CastPrice`, so the preview, the enumerator and `CastSpell` agree on the budget and the total.
- There is still one validator (`validateAdditionalCostLocked`) and one payer (`payAdditionalCostLocked`), and neither gets a second walk. The branch only decides which entry goes in the plan. The validator gains two checks: the fixed `PayLife` check (CR 119.4), and the rule that a variable clause, as the plan's only sacrifice entry, takes whatever is left of `sacrifice_ids`.
- #1213's comment ("a cast's sacrifice clause is always a FIXED count") and the `checkSacrificeClause` doc comment are rewritten in sub-PR 4.
- ADR 0021 and ADR 0073 each get a dated amendment pointing here when their sub-PR lands.
- `docs/adding-cards.md` gains a delve paragraph next to the convoke and waterbend (`Spec.TapCost`) note, and an either/or paragraph and a variable-sacrifice paragraph next to `SacrificeCost` and `SacrificeNCost`.

## Owner decisions (2026-09-30)

The owner answered all seven open questions on 2026-09-30. The Decisions above already read this way.

1. **Delve is a `Spec.Delve` slot**, not a keyword token, as recommended (§1). Only catalogued cards delve.
2. **The delve picker gets "Choose for me"**, which fills the budget in the server's fuel order, like the sacrifice picker (ADR 0020 §16). See §5.
3. **Bots are offered two delve payments**: the fewest cards that make the cast affordable, and the full budget. See §6.
4. **The sub-PR order is 1 → 3 → 4 → 2**: delve core, then either/or, then variable sacrifice, then the delve readers and Teval.
5. **Corpse Cobble waits.** Sub-PR 4 ships the cost and leaves the card out, until last-known information exists for a list of sacrificed permanents. (Closed by [ADR 0113](0113-small-seams-for-the-s58-deck-requests.md) §1, #2072.)
6. **Sub-PR 3 adds `PaidCost.Discarded` and takes Grab the Prize.** See §2.
7. **Each sub-PR adds its own registry row**, with its `Waiting` list and its closed-seam fragment. There is no separate rows PR.

## Open questions for the owner (answered)

The questions as they were put. The answers are above.


1. **Delve as a `Spec` slot or a keyword token.** I recommend `Spec.Delve`, like convoke, so only catalogued cards delve. The alternative is a `"delve"` token in `canonicalKeywords`. That would let every deck-imported delve card delve at once, with its effect still resolved by hand, the way split second works. Which do you want?
2. **"Choose for me" on the delve picker.** Should it fill the budget from the graveyard in the server's fuel order, as the sacrifice picker's button does (ADR 0020 §16), or should delve always be picked by hand?
3. **How many delve payments a bot considers.** One (the fewest cards that make the cast affordable) is the proposal. Should the bot also be offered the full-budget payment, which Murktide Regent and Soulflayer want, at the cost of one more move per cast?
4. **Order of the sub-PRs.** I propose 1 → 3 → 4 → 2: delve first, because it unblocks the most cards, and Murktide's linked readers last. Should variable sacrifice (Plumb the Forbidden, from the #1731 slice) go before the either/or instead?
5. **Corpse Cobble.** Ship the cost in sub-PR 4 and leave the card out until last-known information exists for a list (`PaidCost` gaining a `PaidTap`-style entry for each sacrificed permanent)? Or add that record in sub-PR 4 as well?
6. **Grab the Prize (#1732, row 5).** "If the discarded card wasn't a land card" needs `PaidCost.Discarded []uuid.UUID`, a record of the discard, which is one field next to `CostBranch`. Should sub-PR 3 add it and take Grab the Prize, or should it stay its own row?
7. **Registry rows now or later.** This ADR adds no registry rows, because the PR is a document only. Each sub-PR adds its own row with its `Waiting` list, as listed above. Would you rather have the three rows added now, in their own small PR, so the public roadmap shows the gap before the work lands?

## Amendment (2026-09-30): sub-PR 2 as built (#1732)

Sub-PR 2 is the last of the four, and with it the ADR's scope is done. It follows §1's "Readers" paragraph, with four details the paragraph did not settle:

- **One resolver.** `Game.DelvedCardsForEffect(refs)` turns a delve link into the cards still in exile as the objects delve put there (CR 400.7). `CastCounts.Delved`, Soulflayer's static and Ethereal Forager's trigger all read through it, so the rule is written once.
- **Last-known information carries the link.** `PermanentInfo.Delved` copies `CastProvenance.Delved` into the CR 608.2h record. Ethereal Forager's 2020-04-17 ruling is that its trigger still finds the cards after the Forager has left, and `ctx.SourcePermanent()` is where it finds them. Additive within v7, like `CastProvenance.Delved`; the new corpus board is `delve_linked_permanents.json`.
- **The layers are told when a linked card leaves exile.** `StaticAbility.DependsOnExile` is a fifth conditional invalidation, in the mould of `DependsOnHandSize`: a departure from exile to a hand, a library or the stack bumps nothing else, and Soulflayer would keep a keyword it had lost.
- **The grant is a `Spec` bit.** `Spec.SpellsYouCastHaveDelve` is read off the caster's permanents in `DelveForLocked`, keyed by `CatalogAbilityKey`, so a Teval that has lost its abilities grants nothing. CR 607.2q links only a delve ability printed on the spell, and every card that reads the link prints delve, so the payment record does not note where the delve came from.

A CR 707.10 copy of a delve spell still links to nothing, as sub-PR 1 decided. CR 707.10's sentence about "objects used to pay its costs" could be read to give a token copy of Murktide Regent the original's cards; no ruling says so, and reading it that way would be stronger than the engine can prove, so the weaker reading stands. Soulflayer ships with one caveat: the engine has no "hexproof from" keyword (ADR 0038 §6), so a creature card with one gives it nothing.

Temporal Trespass, listed above as waiting on extra turns, ships in this sub-PR, because ADR 0059's extra turns have landed. Still waiting on other text: Tasigur, the Golden Fang, Afterlife from the Loam and Sorcerous Squall (the Delve row); Hogaak, Arisen Necropolis ("You can't spend mana to cast this spell"); and Necropolis Fiend (a variable exile on an activated ability, the #1297 remainder).

## Amendment (2026-10-07): reveal and behold branches (#2555, slice either-or)

Sub-PR 3 left two branch components open, each to arrive with its first card (ADR 0021 §1): "reveal a card from your hand" (9 cards) and "behold" (6). This amendment adds both as one component, `AdditionalCost.Reveal *RevealCost{Subtype, Behold}`, and ships all fifteen cards on it. The other open components (tap an untapped artifact, exile two cards from your graveyard, forage, "choose a creature you control or reveal a creature card") are unchanged.

- **One component, one pick.** The caster names exactly one card on `cast_spell.reveal_ids`. For reveal the candidates are the cards in their hand with the printed creature type, other than the spell itself (CR 601.2a has moved it to the stack). For behold they are also the permanents they control with that type (a changeling has every creature type in every zone, `Card.HasSubtype`). `Game.RevealCostOptionsForEffect` is the single walk; the validator, the view's `reveal_options` and the bot enumerator all read it (#544), and `additionalCostPayableLocked` calls a branch payable when it is not empty.
- **Reveal shows, it does not move.** Paying reveals a hand card with `RevealForEffect` (CR 701.20a: the whole table sees it, one `EventRevealCards`, the card stays in hand and stays known) after the spell is on the stack. A permanent chosen to behold is not revealed, because choosing it shows nothing the battlefield did not. Nothing is recorded on `PaidCost`: none of the fifteen cards reads which card was shown.
- **Only as a branch, beside mana.** `Register` refuses `Reveal` outside an either/or branch and on an optional cost, and refuses an empty `Subtype`. Every printed card is "reveal/behold X or pay {N}", so the shared constructors are `effects.RevealOrPay(article, subtype, mana)` and `effects.BeholdOrPay(…)`, which build the two-branch cost; the components are `RevealCardCost` and `BeholdCost`.
- **Wire.** `cast_spell.reveal_ids` (exactly one, refused when the announced branch has no such component, and refused for a card not among the options); `additional_cost.branches[].reveal`, `behold` and `reveal_options`. The auto-tap preview does not read it: revealing costs no mana and shows no card the tapper could spend.
- **Bots.** The enumerator offers the reveal branch only when the seat has a card to show, names a permanent in preference to a hand card when beholding (it shows nothing new), and otherwise the first matching hand card. Revealing keeps the card, so the policy has nothing to choose between two of them.
- **Client.** The chosen branch opens the one-pick sheet the blight creature uses (`castRevealCost`), over the hand and the battlefield.

Cards: Daring Buccaneer, Flamekin Bladewhirl, Goldmeadow Stalwart, Sadistic Skymarcher, Silvergill Adept, Squeaking Pie Sneak, Surtland Elementalist, Thunderherd Migration, Wren's Run Vanquisher (reveal); Caustic Exhale, Kinsbaile Aspirant, Lys Alana Dignitary, Mudbutton Cursetosser, Silvergill Mentor, Soulbright Seeker (behold). All fifteen ship `full`.

## Amendment (2026-10-30): either/or on an activated ability, a may-pay and a ward (#4566)

§2 put the either/or cost on a cast. Marvel Super Heroes prints the same choice in three more places, and each had one payment where the card prints two:

- an **activated ability's cost**: Bullseye, Death Dealer's "{3}, {T}, Sacrifice an artifact or discard a nonland card: Bullseye deals 2 damage to any target";
- a **resolution-time "you may"**: Bullseye's enters trigger ("you may sacrifice an artifact or discard a nonland card. When you do, …"), K'un-Lun Warrior, Contract Hero and Vision of Love ("… or discard a card. If you do, …");
- a **ward**: Titania, Rugged Rumbler's "Ward—Discard a card or pay {2}".

The rules are the ones §2 cites. CR 602.2b runs CR 601.2b–h for an ability, so the activator announces the branch with the rest of the activation (CR 601.2b), pays it at CR 601.2h, and can't choose a branch they can't pay (CR 118.3). A resolution-time "you may [pay]. If you do" is a cost paid as the ability resolves (CR 118.12); "when you do" creates a reflexive trigger (CR 603.12). Ward is "counter that spell or ability unless that player pays [cost]" (CR 702.21a), the same thing as "that player may pay [cost]; if they don't, counter it" (CR 118.12a).

### 1. The activation cost: plain-data branches, folded at announce

- **Declaration.** `game.AbilityCost.Either []AbilityCostBranch`. A branch is plain data: `{Kind: sacrifice | discard, Count, Label, Of PermanentQuery, Nonland bool}`. It is not a nested `AbilityCost`, because a sacrifice or discard clause holds a predicate func, and a new field of that type would be a new route from `Game` to a closure (ADR 0041's ratchet, `closure_fields.txt`). The card side is `effects.OrCost(SacrificeBranch(…), DiscardBranch(…))`, composed with `Plus`.
- **The announcement.** `ActivateAbilityParams.CostBranch *int`, on the wire as `activate_ability.cost_branch`. It is required on a branched ability and refused on any other (`ErrAbilityCostBranch`, an `ErrInvalidParam`), the posture §2 gives `cast_spell.cost_branch`: no branch is ever guessed.
- **The fold.** `game.ChosenAbilityCost(cost, branch)` builds the chosen branch into the ordinary `SacrificeOther` or `DiscardCards` clause and clears `Either`. `ActivateCatalogAbility` folds right after it has found the row and before any gate, so every validator and payer reads one ordinary cost. The enumerator (`legal.expandCostBranches`) and the view fold the same way, one row per branch. A branch that can't be paid offers no move, and with neither payable the ability isn't offered (CR 118.3).
- **Guards.** `effects.Register` (`checkOrCost`) refuses fewer than two branches, a rest of the cost that has its own sacrifice or discard clause (the fold would replace it), a branch with no count or no words, and a mismatched branch shape.
- **The record.** `PaidCost.CostBranch` is the chosen index plus one, the field and encoding §2 gave a cast. It is on the stack item, so a restore point, and an undo that restores one, keeps it.
- **Wire and view.** `ActivatedAbilityView.cost_branches[]` has one `{label, payable, sacrifice_label, sacrifice_options, discard_cost_n, discard_cost_label, discard_cost_options}` per branch, each from the folded cost's own candidate walk. The discard branch's hand cards and its verdict are the controller's alone (#1369, `publicCostBranches`).
- **Client.** An ability with `cost_branches` asks for the branch first, with the branch picker built on the mode picker (an unpayable branch is disabled). It then runs the chosen branch's own sacrifice or discard picker, exactly as for a row printing that clause alone, and sends `cost_branch` with the activation.
- **Bot.** Each branch is a separate move. The policy prices the sacrifice and the discard as it already prices those clauses, so the cheaper branch wins: a spare Treasure goes before a real spell.

### 2. The may-pay and the ward: ADR 0187's either payment, made available to both

ADR 0187 §5 already has one offer with several ways to pay: `PayAction{Kind: either}`, answered with `pay_option`, with `pay_either[]` on the wire, one move per payable branch, and a client button per branch. #4566 makes that payment available to the two remaining callers and adds the two branch shapes they need:

- **`effects.MayPay.Pay`** takes a non-mana `UpkeepPayment` in place of `Cost`. `effects.SacrificeAnArtifactOrDiscard(nonland)` is the shared "sacrifice an artifact or discard a [nonland] card". When no branch can be paid at all, MayPay asks nobody and "if you do" is false (CR 118.3). The pay branch runs only after the chosen branch has been paid. Bullseye's "when you do" is a `ReflexiveTrigger` created from that branch, and it picks its target as it goes on the stack (CR 603.3d).
- **`PayAction.Nonland`** narrows a discard to nonland cards, so a land is never an option.
- **`game.PayActionMana`** (`"mana"`, `PayAction.Mana`) is a mana payment as a branch. It names no cards, `answerPayUnlessLocked` pays it through the prompt's own mana path (pool, then the auto-tapper), and a "yes" that can't be funded is a decline, as for every mana pay-unless. It is payable when `payCostLocked` would pay it on a clone (`canPayCostLocked`); the enumerator asks its usual mana probe. `effects.EitherPayment` still refuses mana: only a ward builds this branch.
- **`game.CounterUnlessPaidPrompt.Action`** lets the guarded counter-unless-paid prompt carry a payment action. **`effects.WardEither(WardDiscard(1), WardMana("{2}"))`** is Titania's ward: one guarded prompt with an either payment, a decline counters, and a caster who can pay neither branch is countered with no prompt. A ward branch may be mana, life or a chosen discard.
- **Bot.** `eitherPaymentValue` prices a discard branch by the card's worth on the same curve as a sacrifice, prices a mana branch at 0.88 (below damage, above every card branch), and applies the land floor only to a move that sacrifices a land. A Treasure sacrificed to Bullseye isn't a land the seat needs.
- **Snapshot.** `PayAction.Nonland` and `PayAction.Mana` are additive in schema v9 (`json:",omitempty"`), recorded with `-update-shape`. No fixture changes. The new keys (`pay-unless/bullseye-death-dealer-damage`, `pay-unless/contract-hero-pump`, `pay-unless/vision-of-love-draw-two`, `body bullseye-death-dealer/damage`) are appended to the ledger. The closure ratchet is unchanged: `AbilityCostBranch` holds no func.

Cards, all Full: Bullseye, Death Dealer; K'un-Lun Warrior; Contract Hero; Vision of Love; Titania, Rugged Rumbler.

## Amendment (2026-11-05): "behold a Kithkin and exile it" on the mandatory slot (#4687)

The 2026-10-07 amendment allowed behold only as a branch beside mana, because every card printed then paired it with "or pay {N}". Lorwyn Eclipsed prints a cycle of five Champions whose whole additional cost is "As an additional cost to cast this spell, behold a Kithkin and exile it. (Exile a Kithkin you control or a Kithkin card from your hand.)", with "When this creature leaves the battlefield, return the exiled card to its owner's hand." The rules: behold a [quality] is "reveal a [quality] card from your hand or choose a [quality] permanent you control on the battlefield" (CR 701.4a); the cost is paid with the spell on the stack (CR 601.2h) and its card can't pay another cost too (CR 118.3); and CR 607.2q links "an ability printed on [a permanent spell] that allows one or more cards to be exiled while paying a cost to cast it" to the permanent's ability that refers to those cards: "the second ability refers only to cards exiled to pay the cost of the spell that became that permanent."

- **One flag on the component.** `RevealCost.Exile` marks the exiling form. `effects.BeholdAndExileCost(article, subtype)` builds it, alone on `Spec.AdditionalCost`. Everything else is the behold the branches already use: the one pick rides `cast_spell.reveal_ids`, `RevealCostOptionsForEffect` is the single walk (a matching permanent the caster controls or a matching card in their hand, a changeling included, never the spell), and `validateRevealLocked` checks it. `Register` allows a mandatory reveal only in this form (behold, a creature type, no colour, nothing else on the slot) and refuses `Exile` on a branch, an optional cost, an alternative cost's behold and an ability's reveal.
- **The card is spent.** `validateBeholdExileSpent` refuses a pick that another component of the same cast also names (CR 118.3), and the card joins the list of cards a cost moves, so a card an effect has paused on its way out can't pay it. `payRevealLocked` exiles it with the spell on the stack (`payBeholdExileLocked`), through the ordinary exile route with the commander's CR 903.9 answer: a commander goes to exile and is offered the command zone afterwards (CR 903.9a), which ends the link.
- **The link rides the card, not a record.** The exile route stamps `Card.ExiledWith` with the SPELL object, `{instance, stack epoch}`. As the spell becomes a permanent, `landEntryLocked` calls `relinkCostExilesLocked`, which moves every link naming that spell object to the permanent object, after the CR 400.7 reset and before `EventETB`. The leave trigger (`effects.ReturnTheExiledCardToHand`) reads `ExiledWithForEffect` on its own source object, the reader Angel of Serenity already uses. So the questions the issue lists answer themselves: a countered Champion's card stays in exile linked to a spell object that no longer exists, and nothing returns it (the cost was paid); a second Champion's card is linked to the second Champion only; a card that left exile has lost the link (`MoveCard` clears it) and is not pulled back; a Champion that left and returned is a new object with no claim; and a CR 707.10 copy of the spell is another object that exiled nothing, so its token links to nothing. This is the weaker reading of CR 707.10's "objects used to pay its costs", the one the 2026-09-30 amendment took for delve.
- **Why not a `PaidCost` field.** Delve carries its link as `PaidCost.Delved` → `CastProvenance.Delved` → `PermanentInfo.Delved`, three additive snapshot fields, because its readers count the cards in layers and read them after the permanent has gone. A Champion's only reader is "return the exiled card", which is exactly what `Card.ExiledWith` already answers, and the snapshot already carries that field. No snapshot field, no shape change and no new closure route.
- **Castability.** `AnyAdditionalCostBranchPayableLocked` answers false for a card whose mandatory behold has nothing to behold (CR 601.2h), so the view's `castable_here` and the cast agree. The cast itself is refused when `reveal_ids` is missing, names a card of another type or an opponent's permanent, or names more than one card.
- **Wire.** `additional_cost.behold_exile: true` beside `reveal`, `behold` and `reveal_options` (additive). The client asks for the card on every cast (a cost with no branches is its own chosen branch to `castRevealCost`), and the one-pick sheet's verb is "Exile".
- **Bots.** The enumerator names one card (`beholdExilePick`): a hand card with the lowest mana value first, since it keeps the board; then the weakest token; and only then the nontoken permanent with the lowest mana value. The policy prices that card as the other exile costs price theirs: a permanent like a sacrificed one and a hand card like a discarded one. A plain behold still costs nothing.

Cards: Champion of the Clachan and Champions of the Perfect (both Full). Champions of the Shoal and Champion of the Path need only their other abilities written; Champion of the Weird also waits on its "Pay 1 life, Blight 2" ability cost.

## Amendment (2026-11-20): an optional cost may pay life (#5782)

§2 added the fixed `PayLife` component for the either/or branches, and `Register` refused it on every optional cost, so no kicker or buyback could pay life. Nothing in the rules asked for that limit. Buyback and kicker are optional additional costs (CR 118.8a, CR 601.2b), and paying either "follows the rules for paying additional costs in rules 601.2b and 601.2f–h" (CR 702.27a, CR 702.33a). A cost may include paying life, and a player may pay an amount of life greater than 0 only if their life total is at least that amount (CR 119.4, CR 118.3). Printed cards need it: Slaughter's "Buyback—Pay 4 life", Phyrexian Scuta's "Kicker—Pay 3 life" and Flowstone Flood's "Buyback—Pay 3 life, Discard a card at random".

**Owner decision (2026-11-16, on #5782).** Amend this ADR: an optional additional cost such as buyback or kicker may include paying a fixed amount of life, offered only when the player's life total is at least that amount. A real printed card outranks the ADR's limit.

- **Declaration.** `PayLife` may sit on an entry of `Spec.OptionalCosts`. The constructors are `effects.BuybackPayLife(n)` ("Buyback—Pay N life") and `effects.KickerPayLife(n)` ("Kicker—Pay N life"). `Register` still refuses a negative amount, an optional cost with branches of its own, and a repeated life payment: `CardsDemanded` already counts `PayLife`, so a multikicker that pays life is refused with the other non-mana repeats (ADR 0073 §4). No printed card repeats one.
- **Engine.** Nothing new. The plan already sums every entry's fixed life (`planLife`), so the validator's CR 119.4 check (`CanPayLifeToCastOrActivateLocked`, which also honours "players can't pay life to cast spells") and the payer read one total for the mandatory cost, the chosen branch and each announced optional cost. The life is paid with the rest of the total cost once the spell is on the stack (CR 601.2h). The Defiler cycle's granted "you may pay 2 life" (#5659) was already paid this way; this amendment only lets a printed optional cost carry the same component.
- **Wire.** `optional_costs[].pay_life` is the amount, and `optional_costs[].life_short: true` means the viewer can't pay it now (a life total below it, or a rule that stops them paying life). Both are additive and omitted at zero. The client greys the toggle, and its title says why.
- **Bots.** The enumerator offers an optional set whose life the seat can pay (the same CR 119.4 reader), and, as the branches' life already does (§6, `castCostBranches`), never one that would leave the seat at 0 life, since the next state-based check would end its game (CR 704.5a). The life an announced optional cost pays now rides `MoveCost.Life` beside the offer's and the branch's, so the policy prices a bought-back Slaughter at 4 life rather than as free.
- **Snapshot.** No change. `PaidCost.OptionalCosts` already records the announcement, and the life is gone once it is paid.

Cards: Slaughter and Phyrexian Scuta (both Full). Flowstone Flood still waits on a random discard as a cost, which the cast path does not have (CR 601.2h pays costs with random elements after the others).

## Amendment 2026-11-30 — "Sacrifice X" in an alternative cost (#5458, S82)

Firecat Blitz: "Flashback—{R}{R}, Sacrifice X Mountains." §3 kept the variable sacrifice on the cast's mandatory
additional cost, and Register refused "sacrifice X" in an alternative cost because no printed one had it. One does.

- **The rule.** CR 107.3a: an alternative cost "with an {X}, [-X], or X in it" has its X announced as the spell is
  cast, so CR 107.3b does not lock it at 0. The caster announces X and names exactly X permanents they control that
  match the clause, on `alt_cost_ids`; they are sacrificed as the cost is paid (CR 601.2h). X = 0 sacrifices nothing.
- **Engine.** `AlternativeCost.CardCountFromX` (#6122's "exile X cards from your graveyard") now also reports a
  `Sacrifice` clause with `CountFromX`, so `PaymentDefinesX`, the X ceiling (`AltCostXCeilingForEffect`, the matching
  permanents), the payable check and the bot's one-payment-per-X ladder all read it with no new code. The payment
  validator hands the announced X to `validateSacrificeCostLocked` (`SacrificeCountLegal`: named == X).
- **Register.** `CheckSacrificeClause` allows X on an alternative cost; `checkAltCostExileX` holds it to the #6122
  rules (the card reads X, no `{X}` in the offer's mana, no counter X beside it) and refuses a set, mana-value or
  emerge rule on it. Build it with `effects.FlashbackSacrificeX(mana, label, preds...)`.
- **Client.** The alternative cost's sacrifice picker (`SacrificeCostModal`) takes `count_from_x` as the cast's
  sacrifice picker does, sends the count as `x_value`, and `altCostPayDefinesX` skips the X prompt.
- **Snapshot and wire.** No change: `sacrifice_options.count_from_x` already exists on the view.

Also here, for the same flashback family: `effects.FlashbackExileXMatching` narrows #6122's "Exile X cards" to a
clause (Flash of Insight's "X blue cards from your graveyard"); the spell is on the stack as the cost is paid (CR
601.2a), so it can never exile itself.

Cards: Firecat Blitz and Flash of Insight (both Full). Tests: `game/x_sized_cost_components_test.go` and the two cards'
tests.

## Amendment 2026-11-30: keywords read off exiled cards with a counter (#5458, Rayami)

**Rayami, First of the Fallen:** "If a nontoken creature would die, exile that card with a blood counter on it instead. As long as an exiled creature card with a blood counter on it has flying, Rayami has flying. The same is true for first strike, double strike, deathtouch, haste, hexproof, indestructible, lifelink, menace, protection, reach, trample, and vigilance."

Soulflayer's static reads the keywords of the cards exiled with it; Rayami's reads every creature card in exile with a blood counter, whoever owns it and however it got there.

- `Game.KeywordsOfExiledCreatureCardsWithCounterLocked(counter, keywords, protection)` (`game/exiled_counter_keywords.go`) is the read: the listed keyword tokens any such card has, what it prints plus a keyword counter (CR 122.1b), and every protection token with its quality (CR 702.16a). A face-down card gives nothing (CR 406.3). It walks exile only, so a layer 6 pass (CR 613.1f) can call it.
- The static declares `DependsOnExile`, so a card leaving exile recomputes the layers. A card arriving from the battlefield or a graveyard, and the blood counter put on it, already bump.
- The replacement is Dauthi Voidwalker's `ReplacementEvent.ExileCounter` over every nontoken creature (CR 614.1a, 700.4). No engine change was needed for it.
- No snapshot, protocol or client change.

## Amendment 2026-12-28: delve pays a two-mana hybrid announced as {2} (#9404)

`DelveBudget` counts a `{2/B}` as two generic mana (CR 601.2b, 702.66a). Which hybrids the cards pay is chosen by what the
rest of the mana can pay (`delveRemainders`; [ADR 0040](0040-mana-pipeline.md), amendment of 2026-12-28). The plain generic
mana is still paid first.
