# ADR 0142 — Declared answers on catalog abilities

**Status:** Accepted · 2026-10-09 · S60 — Table clarity: a stack you can follow. The owner answered all seven [questions](#questions-for-the-owner-answered-2026-10-09) on 2026-10-09, each with the recommended option (a). No code changed with it. The changes land in the PRs under [Delivery](#8-delivery).
**Issue:** [#2872](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2872). Related: [#2871](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2871) (smart auto-pass: "stop only if I can respond", and combat abilities counted during combat), [#2853](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2853) / PR #2856 (where `interacts` came from).
**Amends:** [ADR 0126](0126-bots-that-play-their-decks.md) §6 (`Purpose` gains one field) and [ADR 0009](0009-smart-priority-autopass.md)'s [#2853 amendment](0009-smart-priority-autopass.md#amendment-only-real-interaction-stops-you-2853) (`interacts` reads the declaration first). Both ADRs keep their decisions; this one changes where one input comes from.
**Numbering:** the AGENTS.md §4 sweep on 2026-10-09 (`git fetch --all --prune`, then `docs/decisions/` listed on every remote head: `origin/develop`, `origin/main`, `pr/2326`, `origin/cost-ledger`, `origin/docs/issue-audit`, `origin/feat/2862-bestow`, `origin/feat/750-conditional-block-restrictions`, `origin/feat/one-cast-per-card-type`, `origin/feat/playmats`, `origin/fix/caddy-reload-admin-off`, `origin/wip/836-one-click-default`). The highest number on any of them is 0141 (`0141-bestow.md` on `origin/feat/2862-bestow`). This ADR takes **0142**.
**Builds on:** [ADR 0126](0126-bots-that-play-their-decks.md) §6 (a declared `Purpose`, never inferred), [ADR 0009](0009-smart-priority-autopass.md) (smart auto-pass and its response classes), [ADR 0033](0033-ai-bot-seat.md) §3 (a policy reads the view and the move list only), [ADR 0052](0052-bot-decision-harness-and-eval.md) (how a bot change is measured), [ADR 0093](0093-abilities-granted-to-other-permanents.md) (granted ability rows).

**Why a new ADR, not a fourth amendment to ADR 0126.** The field rides on `Purpose`, so it could be an ADR 0126 amendment. It is not one, for three reasons. Its first reader is smart auto-pass, not the bot, so it is an ADR 0009 change as much as an ADR 0126 one. It brings a ratchet test and a catalog sweep of about forty PRs' worth of rows, which is a programme, not a pricing tweak. And ADR 0126 is already 1,668 lines with three amendments, so a reader looking for "why does auto-pass stop for Albino Troll" would not find it there. Both ADRs get a one-line pointer here when the signal PR lands.

---

## Context

### The problem

[ADR 0009's #2853 amendment](0009-smart-priority-autopass.md#amendment-only-real-interaction-stops-you-2853) made smart auto-pass stop on an opponent's stack item only for real interaction. For an activated ability with no target, "real interaction" is the legal move's `interacts` flag, and `server/internal/legal/interacts.go` decides it by reading the ability:

1. its **cost**: sacrificing, exiling or returning a creature you control. The sacrificed object is read from the cost's printed label (`TargetSpec.Label`, "another creature", "a Goblin", "a Food"), because the filter itself is a `CardOK` closure;
2. its **declared purpose** (ADR 0126 §6): a pump, a combat-damage shield, damage to a creature, a sweep. Few activated rows declare one;
3. its **printed effect text**, the row's `Label` after the colon: about twenty phrases ("regenerate", "protection from", "prevent", "the next time a source", "monstrosity", "first strike"), a power/toughness regex, a pinging-sweep regex, "destroy" that is not "destroy this", a self-bounce and a blink.

The effect is a closure, so the text was the only description the enumerator had. That is the weakness the issue names. An audit at #2853 read the catalog's 706 untargeted instant-speed activated rows: 245 interact and 461 are value (`interacts_internal_test.go` pins a sample of each). Unusual wording can be misread either way:

- **A false yes is a pointless stop.** The first audit caught charge and storage counters ("put a charge counter" matched the counter rule), damage to each opponent, "destroy this enchantment", and Food, Treasure and land sacrifices. Each was fixed by narrowing a rule, and each narrowing risks the other error.
- **A false no is a missed window**, which is worse for the owner's goal. "Sacrifice this creature: …" rows are value to the text read (Sakura-Tribe Elder, Yavimaya Elder), though sacrificing a creature an opponent's spell targets is a standard answer. Combat grants ("gains flying", "can block an additional creature", "becomes an artifact creature until end of turn") are all "no" today; #2871 adds them as combat-only interaction, with another text read.

The owner's goal for auto-pass (2026-10-09): "make the autopass as smart as possible and as convenient as possible so most of the time players are not thinking why do I have to click to pass or thinking I missed my window to respond". A rule list over English is a parser nobody owns ([ADR 0126, Rejected alternatives](0126-bots-that-play-their-decks.md#rejected-alternatives)). It cannot get both halves right at once.

### What the bot cannot see

The bot has the same blind spot. A non-tap activated ability is priced at a flat `ActivateBase` (0.50; ADR 0126 owner decision 6). In a response window the bar is `InstantThreshold` (1.50). So the heuristic never regenerates Albino Troll in response to removal, never pumps a creature out of burn range, and never uses Selfless Spirit. It cannot tell a regeneration shield from Mind Stone's draw, because the wire carries neither. ADR 0126 §7's "dying anyway" price covers sacrifice outlets only, and only those whose cost the view names.

### What is already declared

`game.Purpose` (`server/internal/game/purpose.go`) is the catalog's declared description of what a spell, a mode, an alternative cost or an ability row does. It is declared by hand on the card file, never derived, projected into the view as `purpose`, and never read by the rules engine. It already carries the amounts the bot prices: draws, lands, tutors, tokens, sweeps, payoffs, `Pump`, `PreventCombatDamageToSelf`, `DamageToCreature` and per-target entries. It says **how much** an effect does, and only for the classes the bot prices. It does not say **what the ability answers**. A regeneration shield, hexproof, a fog, a sacrifice outlet and a "can't cast" lock have no amounts, so most interacting rows have nothing to declare there today.

---

## Decisions

### 1. The field: `Purpose.Answers`, a small declared set

`game.Purpose` gains one field:

```go
// Answers is what this ability (or spell) can do in response: the
// reasons a player would hold priority for it. Declared by hand, like
// every Purpose field. The zero value is "not declared", and the reader
// falls back to the printed-text read. AnswerValue declares "answers
// nothing".
Answers Answers
```

`Answers` is a bit set (`uint16`), so `Purpose` stays comparable and `IsZero` keeps working with `==`. The card file writes it with named constants:

```go
Purpose: game.Purpose{Answers: game.AnswerProtect},                       // Albino Troll: "{1}{G}: Regenerate this creature."
Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{...}},   // "{B}: This creature gets +1/+1 until end of turn."
Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},              // Mind Stone's "{1}, {T}, Sacrifice: Draw a card."
Purpose: game.Purpose{Answers: game.AnswerSacOutlet | game.AnswerValue}, // refused: value is alone
```

**The vocabulary.** Ten values in two tiers (eleven since the [2026-10-15 amendment](#amendment-2026-10-15--survive-splits-from-protect--accepted), which splits `protect`). The tier is fixed in code, per value. It is not declared.

| Value | Wire | Tier | Means | Examples |
|---|---|---|---|---|
| `AnswerProtect` | `protect` | stack | keeps a permanent of yours on the battlefield, or out of reach: regenerate, indestructible, hexproof, shroud, protection, phase out, a blink, returning itself to hand, granting persist or undying | Albino Troll, Selfless Spirit, Aethergeode Miner, Arcanis |
| `AnswerPump` | `pump` | stack | raises power or toughness: +N/+N, +1/+1 counters, monstrosity, adapt, a base power and toughness set until end of turn | Aetherwind Basker, Arbor Colossus, Allosaurus Shepherd |
| `AnswerPrevent` | `prevent` | stack | prevents or redirects damage, or sets a damage shield | Spore Frog, Opal-Eye, Aegis of Honor, Auriok Replica |
| `AnswerRemove` | `remove` | stack | removes, destroys, damages or shrinks other permanents with no target: damage to each creature, destroy all, −N/−N to each, an edict | Pestilence, Nevinyrral's Disk |
| `AnswerSacOutlet` | `sac_outlet` | stack | lets its controller sacrifice a creature at will, in its cost or its effect | Viscera Seer, Ashnod's Altar, Agency Coroner |
| `AnswerRestrict` | `restrict` | stack | stops what an opponent may do next: can't cast, can't activate | Ranger-Captain of Eos |
| `AnswerCombatGrant` | `combat_grant` | combat | grants a combat keyword or permission: flying, menace, trample, haste, lifelink, vigilance, reach, first strike, double strike, deathtouch, "can't be blocked", "can block an additional creature" | Afterthought Sentry, Endling, Anurid Swarmsnapper |
| `AnswerAnimate` | `animate` | combat | becomes a creature until end of turn: a creature land, a Vehicle that animates itself, crew | Foriysian Totem, Bespoke Battlewagon, every crew row |
| `AnswerMakesBlocker` | `makes_blocker` | combat | creates one or more creature tokens at instant speed | Dawn of Hope, Dragonkin Berserker |
| `AnswerValue` | `value` | — | declared: answers nothing. Draw, mana, ramp, a fetch, scry, a non-creature token, a counter that only counts | Mind Stone, Evolving Wilds, a Clue, cycling |

The brief's "protect, pump, sac outlet, prevent, remove or combat-grant" are all here. `restrict`, `animate` and `makes_blocker` cover the rows the audit's "yes" and #2871's combat list hold that none of those six describe. First strike, double strike and deathtouch move from the stack tier (today's text read counts them everywhere) to the combat tier. That is [Q2](#questions-for-the-owner-answered-2026-10-09).

**Rules for a declaration**, enforced by `effects.Register` at boot like every other `Purpose` check:

- `value` stands alone. It is refused beside any other answer.
- An answer is declared only where a reader exists (decision 2). Today that is an activated row, a granted activated row and a mana ability. A spell, a mode, an alternative cost or a triggered row with `Answers` is refused until a PR adds that slot's reader, so a declaration nothing reads fails at boot, as ADR 0126 §6 already requires for its fields.
- A row with a target clause and no untargeted mode does not declare one. Its move carries `has_targets`, which already stops you. The guard refuses it, so the sweep cannot waste effort there.
- A sorcery-speed row does not declare one either. It is never offered while a stack item is waiting.

**How it relates to the rest of `Purpose`.** `Answers` says **what kind** of answer, and the amounts say **how much**. They are declared side by side and say different things. A pump row declares `AnswerPump` and, where the bot prices it, its `Pump` amounts. A regeneration row has no amount, so it declares only `AnswerProtect`. Nothing derives one from the other: `Pump != nil` without `AnswerPump` is a declaration still to do, and decision 3's ratchet lists it. The one coupling is in the reader: decision 2's fallback keeps reading `Pump`, `PreventCombatDamageToSelf`, `DamageToCreature` and `Sweep` for an undeclared row, as `purposeInteracts` does today.

**Helpers declare for their rows.** A row built by a shared helper is declared in the helper, once. `cards/effects` has 46 functions that return an `ActivatedAbility`: monstrosity is `pump`, cycling, typecycling and basic landcycling are `value`, boast's rows are reviewed by effect. A crew row (`AbilityCost.Crew` set) is `animate`, and the guard requires it there. The card files that call a helper change nothing.

### 2. Where it lives, and who reads it

| Slot | Go field | Wire | Reader |
|---|---|---|---|
| Activated row (own) | `effects.ActivatedAbility.Purpose.Answers` → `game.ActivatedAbilityShape.Purpose.Answers` | `activated_abilities[].purpose.answers` | `legal.abilityInteracts`, the bot |
| Granted activated row (ADR 0093 bundle) | `AbilityGrant.Activated[].Purpose.Answers` | the same, on the granted row | the same |
| Token activated row | `token_catalog` `Activated[].Purpose.Answers` | the same | the same |
| Mana ability | `effects.ManaAbility.Answers` (only `sac_outlet` or `value`) | not on the wire | `legal.manaAbilityInteracts` |
| Spell, mode, alternative cost | `Spec.Purpose`, `ModeWithPurpose`, `CostWithPurpose` | `purpose.answers` | none yet: refused until [Q5](#questions-for-the-owner-answered-2026-10-09)'s follow-up |
| Triggered row | `TriggerWithPurpose` | `ability_rows[].purpose.answers` | none yet: refused until a bot PR reads an opponent's trigger on the stack |

An activated ability carried on a card instance (`Card.ActivatedAbilities`, built at run time by an effect) is not catalog data and has no declaration. It keeps the fallback. Decision 3 counts catalog rows only.

### 3. How `interacts` and `combat_interacts` read it

`legal/interacts.go` becomes one function with a declared path and a fallback path:

```go
// answersOf is what an untargeted activation can do in response.
func answersOf(ab game.ActivatedAbilityShape) (game.Answers, bool /*declared*/) {
	if a := ab.Purpose.Answers; a != 0 {
		return a, true
	}
	return fallbackAnswers(ab), false // today's cost, purpose and text reads, mapped onto the vocabulary
}

Interacts:       !hasTargets(targets) && answers.HasTier(game.TierStack),
CombatInteracts: !hasTargets(targets) && answers.HasTier(game.TierCombat), // #2871
```

- **A declaration wins outright.** A declared row is never read as text. A row declared `value` with a creature-sacrifice cost does not interact. The guard makes that safe: a row whose cost sacrifices, exiles or returns another creature must include `sac_outlet` or `protect` in its declaration, or it is refused at boot. That keeps today's cost rule true for every declared row, without a text read.
- **The fallback is today's code, unchanged**, wrapped to return the vocabulary: the cost read gives `sac_outlet`, the purpose read gives `pump`/`prevent`/`remove`, and the text read's phrases map to `protect`, `pump`, `prevent`, `remove` and `restrict`. #2871's combat text read (keyword grants, extra blocks, "becomes a creature") joins it as the fallback for the combat tier. If #2871 lands first, its text read moves into `fallbackAnswers` in the signal PR. If this lands first, #2871 reads `answersOf` from the start and adds only its fallback phrases.
- **The move flags do not change meaning.** `interacts` is still "this untargeted activation can answer the stack". `combat_interacts` is #2871's "…in a combat window". The client's classes in ADR 0009 are unchanged. Only the input is better.
- **Mana abilities** read `ManaAbility.Answers` first, then today's `sacrificeInteracts` on the cost label.

**The self-sacrifice case** ([Q4](#questions-for-the-owner-answered-2026-10-09)). "Sacrifice this creature: …" is an answer only when the creature is about to be lost. The enumerator knows when that is without a declaration. If the source is a creature, and it is a target of an item on the stack that its controller does not control, or it is attacking or blocking in a combat window, the move gets `interacts` (or `combat_interacts`) whatever its declaration says. That is read from game state, not text, so it is no part of the fallback, and the ratchet does not count it.

### 4. The ratchet: the fallback only shrinks

`TestAnswersFallbackOnlyShrinks`, in `internal/cards/effects` (it needs the registered catalog), modelled on `TestLegacyTriggerBuildsOnlyShrink`:

- **Scope:** every catalog activated row (own, granted bundle, token) that is not sorcery speed and has no target clause or an untargeted mode, and every mana ability with a sacrifice cost. Those are the rows the enumerator asks `answersOf` about.
- **The list:** `internal/cards/effects/testdata/answers_fallback.txt`, one line per undeclared row in scope: `<oracle_id>\t<card name>\t<ref>\t<label>`, where `<ref>` is ADR 0093's `own:<i>` / `grant:<bundle>:<i>:<n>` (or `token:<slug>:<i>`, `mana:<i>`).
- **It fails** on:
  - a row in scope that is neither declared nor listed. A new card's row must declare, so the fallback never grows;
  - a listed row that is now declared or gone. Delete the line, or run `-update-answers-fallback`, which only ever removes lines;
  - a line listed twice;
  - a list longer than `answersFallbackCeiling`, a constant in the test that each sweep PR lowers to the new count and nothing raises.
- **Bootstrap:** the signal PR writes the list whole, once, with the ceiling at its length. The #2853 audit counted 706 such rows; the PR records the measured number.

A second, non-failing file is the **review record**: `testdata/answers_disagreements.txt`, rewritten by `-update-answers-disagreements`. For every declared row whose declared tier differs from what `fallbackAnswers` would have said, it lists the row, the declaration and the fallback's verdict. A sweep PR regenerates it, so its diff shows exactly which verdicts the batch changed: a pointless stop removed, or a missed window closed. Reviewers read that diff, not 40 card files. A test checks it is current (the regenerate-and-compare shape of `TestLegacyTriggerBuildsOnlyShrink`), so a stale record fails CI.

`docs/adding-cards.md` gets a subsection under "Declaring what a card does": a row in scope declares `Answers`, the table above, and the guard's rules. A new card's PR that forgets fails the ratchet with a message that names the row and the doc section.

### 5. The sweep

**Order.** Helpers first, then the rows that interact (a misread there is a missed window), then the value rows, then the combat rows once #2871's reader exists.

| Phase | What | Rows (from the #2853 audit) | Batch size | PRs |
|---|---|---:|---:|---:|
| S0 | **Helpers and tokens.** The 46 `ActivatedAbility` helpers in `cards/effects` (cycling and its variants, monstrosity, boast, …), every crew row, and the token catalog's rows (Clue, Food, Treasure, Blood, Map, Powerstone). | measured in the signal PR | one PR | 1 |
| S1 | **The 245 interacting rows**, by answer kind, so a reviewer checks one kind at a time: pump and counters (about 85), prevent and redirect (about 80), protect (regenerate, indestructible, hexproof, phasing, blink, self-bounce; about 45), sacrifice outlets (about 35), remove and restrict (about 15). Some rows have two kinds; each goes in the batch of its first. | 245 less S0's | ≤ 40 rows | 6–7 |
| S2 | **The 461 value rows**, by card-file name, alphabetical, each declared `value` or, where the batch finds one, an answer the text read missed. | 461 less S0's | ≤ 80 rows | 6 |
| S3 | **Combat rows** once #2871's reader is in: the audit's 26 "no" rows that grant a combat keyword, an extra block or a body, and any that S2 declared `value` but that #2871 would count. | ~30 | one PR | 1 |
| S4 | **The fallback at zero** ([Q3](#questions-for-the-owner-answered-2026-10-09)): `answers_fallback.txt` is empty, the ceiling is 0, and the text read is retired as Q3 decides. Done 2026-10-10 ([amendment](#amendment-s4-the-text-read-deleted-2026-10-10)). | — | one PR | 1 |

**Sonnet-sized batches.** Every S1 and S2 batch is `tier:1-mechanical`: one answer kind (or one alphabetical slice), a recipe in `docs/adding-cards.md`, a sibling to copy, and the ratchet and disagreement record as its acceptance test. A batch touches at most about 60 card files and changes no behaviour except the verdicts the disagreement diff shows. The signal PR is `tier:3-design`, S0 is `tier:2-standard`, and the bot PR (decision 6) is `tier:3-design`. The batches touch only `Purpose` declarations, so they change no oracle fixture and no `Completeness`. Each still runs the real-dump audits (`go test ./internal/decks/ -run RealDump` with `CMDCTRL_SCRYFALL_DUMP`), as every catalog PR does.

**What a batch PR does when the declaration and the text read disagree.** It declares what the card does, never what the text read said, and lists each flip in the PR body under "Verdicts changed", from the disagreement diff. [Q6](#questions-for-the-owner-answered-2026-10-09) decides who reads that list before merge.

### 6. What the bot gains

The bot reads `activated_abilities[].purpose.answers` on the wire, like every purpose field. That stays inside ADR 0033 §3: no import of `internal/game`, no oracle text. One bot PR, behind a `Config` switch `PriceAnswers` that is on in `DefaultConfig()` and off in `BaselineConfig()` (ADR 0126 §9), measured with ADR 0052's report block.

- **Saving a creature in response.** In a response window, when an opponent's stack item targets one of the bot's creatures (or a declared sweep would remove it), an untargeted activation whose source is that creature is priced by what it saves:
  - `protect`: the creature's value × `RemovalConfidence`;
  - `pump`: the same, when the declared `Pump` toughness covers the item's declared damage (ADR 0126's per-target `damage`);
  - `prevent`: the same, against declared damage.

  Today all of these are the flat 0.50 under `InstantThreshold`, so the bot lets the creature die.
- **Sacrifice outlets the cost does not name.** ADR 0126 §7's "dying anyway" price applies to any `sac_outlet` row, not only those with a `sacrifice_cost` on the view.
- **Layer A can absorb more.** A response window where every non-pass move is declared `value` is a pass, with no model call. The model tiers spend their budget on windows that have an answer.
- **The prompt names the answer.** `boardtext` and the model prompt label a move "(answers: protect)", so the model tiers and the MCP seat ([ADR 0122](0122-an-agent-at-the-table-a-local-mcp-seat.md)) see what a human sees in the stop.

**Not covered:** pricing a combat grant (flying on a blocker) is the combat planner's business, and `CombatValue` stays body-only (ADR 0126 owner decision 3).

**Suite positions** are proposals for the owner to review in the bot PR, as every position is:

- `regenerate-the-targeted-troll`: an opponent's Murder targets the bot's Albino Troll; `{1}{G}` is open. Accept: regenerate. Reject: pass.
- `do-not-regenerate-into-nothing`: an opponent's Divination is on the stack. Accept: pass. Reject: regenerate.
- `sacrifice-the-elder-it-targets`: an opponent's Swords to Plowshares targets the bot's Sakura-Tribe Elder. Accept: sacrifice it for a land. Reject: pass.

### 7. Snapshot and wire impact

- **No snapshot change.** `Purpose` is catalog data projected into the view, not game state (ADR 0126 §6). Nothing new is captured. `SnapshotSchemaVersion` stays 7 and `testdata/snapshot_shape/v7.txt` does not change. `Answers` holds no func or interface, so `closure_fields.txt` does not change.
- **Wire, additive.** `PurposeView` gains `answers`: a list of the wire strings above in the table's order, omitted when not declared. `["value"]` is sent, so a reader can tell "declared value" from "undeclared". It rides wherever `purpose` already does on an activated row, and is projected and cleared with it. `docs/protocol.md` documents it under "Declared purpose", and `client/src/lib/protocol.ts` mirrors the type. Clients may ignore it.
- **No move change.** `interacts` keeps its name and meaning. `combat_interacts` is #2871's.
- **One trap, closed in the signal PR.** The heuristic treats a non-nil `purpose` as "purpose-priced" in places (`aiseat/heuristic/purpose.go`, the mode and alternative-cost lookups), and then drops the mana-value proxy. A row or a spell whose purpose holds only `answers` must not be priced as if it declared amounts that sum to zero. The signal PR gives `PurposeView` a `Priced()` method (any amount, sweep, payoff or target entry is set) and uses it at every such check. As ADR 0126 PR 6 did, it shows §8's run 1 and run 2 identical to `develop` apart from IDs and timings.

### 8. Delivery

| # | PR | Depends on | Acceptance |
|---|---|---|---|
| 1 | This ADR | — | docsguard; the owner's answers recorded here (done, 2026-10-09) |
| 2 | **The signal.** `game.Answers`, its constants and tiers, `Purpose.Answers`, `ManaAbility.Answers`, the guard (decision 1's rules and decision 3's cost coupling), `PurposeView.answers` and `Priced()`, `docs/protocol.md`, `protocol.ts`. `answersOf` and `fallbackAnswers` in `legal`. The fallback is today's code, so no verdict changes. The self-sacrifice rule if Q4 is (a). The ratchet, bootstrapped, and the empty disagreement record. `docs/adding-cards.md`. Pointer lines in ADR 0009 and ADR 0126. | 1 | Every `interacts` verdict on the catalog is unchanged (a test compares `answersOf` with the old `abilityInteracts` over every row in scope, then is deleted in S4). `interacts_internal_test.go` passes unchanged. Bot run 1 and run 2 identical. Branch E2E, because it touches the legal-move flags auto-pass reads. |
| 3 | **S0, helpers.** | 2 | The ratchet's list shrinks; the disagreement record shows every flip. |
| 4–10 | **S1 batches**, ≤ 40 rows each. | 2 (3 for helper-built rows) | As 3, plus the real-dump audits. |
| 11–16 | **S2 batches**, ≤ 80 rows each. Can run in parallel with S1 batches on different files. | 2 | As 3. |
| 17 | **The bot** (decision 6), behind `PriceAnswers`. | 2, and the S1 batches for the curated decks' cards | ADR 0052's report block, ADR 0126 §8's sub-PR bar, the three positions reviewed. |
| 18 | **S3, combat rows.** | #2871's reader, 2 | As 3. |
| 19 | **S4, the fallback at zero.** | all batches | `answers_fallback.txt` empty, ceiling 0; the text read retired per Q3. Branch E2E. **Done** 2026-10-10: see [Amendment: S4](#amendment-s4-the-text-read-deleted-2026-10-10). |

The bot PR can land any time after PR 2. It is placed after S1 because what it prices are the rows S1 declares, and the curated decks' rows can be pulled into the first S1 batch to unblock it.

---

## Consequences

- Auto-pass stops for what a card does, as declared by whoever added the card, not for what twenty phrases guess. A misread is fixed on one card, in one line, and does not move the rule for every other card.
- Every verdict the sweep changes is in a reviewable diff, with no hunting through card files.
- New cards cost one more declaration each. The ratchet makes forgetting it a CI failure, not a silent fallback.
- The bot can answer removal with an ability for the first time, and Layer A can skip windows where nothing answers.
- About 15 sweep PRs of catalog churn. They are mechanical and parallel, and each one is small.

## Rejected alternatives

- **Keep growing the text read.** Every fix narrows or widens a rule for the whole catalog. That is the #2853 experience, and it cannot reach "no missed windows" without a parser.
- **Derive answers from the effect closure** (run it on a scratch game and diff the board). ADR 0033 §3 and `moves.go` rule out cloning a game for a policy, and the enumerator would pay that cost on every priority window.
- **Infer from existing `Purpose` amounts alone.** Most interacting rows (regenerate, hexproof, a fog, a lock) have no amount to declare, so the field would still be empty for them.
- **A single boolean `Interacts` on the row.** It fixes auto-pass and leaves the bot and #2871 nothing: neither can tell a regeneration shield from a combat grant. It is [Q1](#questions-for-the-owner-answered-2026-10-09)'s option (b).
- **Making every undeclared row interact now.** Conservative, but it brings back the pre-#2853 stop on every Mind Stone until the sweep finishes. The fallback is today's behaviour, so nothing gets worse while the sweep runs.

---

## Questions for the owner (answered 2026-10-09)

Each question lists the recommended option first. The owner chose (a), the recommended option, on all seven. No section above changed. The answers are recorded under [Owner answers](#owner-answers-2026-10-09) below and bind the delivery PRs.

1. **Q1. The vocabulary.**
   - **(a) Recommended:** the ten values in decision 1: six stack answers (`protect`, `pump`, `prevent`, `remove`, `sac_outlet`, `restrict`), three combat answers (`combat_grant`, `animate`, `makes_blocker`), and `value`. Enough for auto-pass's two tiers and for the bot to price a save, with a short table a card author can apply.
   - **(b)** One declared boolean per tier (`interacts`, `combat_interacts`). Smaller to declare, and it fixes auto-pass. The bot learns nothing it can price.
   - **(c)** A finer list, one value per mechanic (regenerate, indestructible, hexproof, protection, phasing, blink, …). More precise for the bot, but slower to sweep and easier to get wrong, and auto-pass gains nothing over (a).
2. **Q2. First strike, double strike and deathtouch grants.**
   - **(a) Recommended:** combat tier only (`combat_grant`). They change nothing about a spell on the stack outside combat. Today's text read counts them everywhere, so a creature with "{B}: gains deathtouch" stops you on every opponent spell.
   - **(b)** Keep them in the stack tier, as today.
3. **Q3. When the fallback reaches zero.**
   - **(a) Recommended:** delete the text read. An undeclared row (only a run-time row carried on a card instance can be one) counts as interacting, following ADR 0009 §3's "a false-positive stop over a false-negative skip". The cost read stays only for mana abilities, which have no other source.
   - **(b)** Keep the text read forever as the fallback for run-time rows.
   - **(c)** Delete it, and treat an undeclared row as value. Fewer stops, and a missed window for any run-time row that answers.
4. **Q4. "Sacrifice this creature: …" when the creature is threatened.**
   - **(a) Recommended:** the move interacts whenever its source creature is a target of an item on the stack its controller does not control, and combat-interacts while the creature is attacking or blocking. This is read from game state, not declared. It closes the Sakura-Tribe Elder missed window without stopping you for every spell.
   - **(b)** Never, as today. A self-sacrifice row is whatever its effect declares.
   - **(c)** Always: every self-sacrifice creature row is `sac_outlet`. Simple, but a Sakura-Tribe Elder on the battlefield then stops you on every opponent spell.
5. **Q5. Spells.**
   - **(a) Recommended:** this ADR defines the field for spells, modes and alternative costs, but refuses it there until a follow-up decides how a castable instant declared `value` (Opt, Brainstorm) should be classed. Today any castable instant stops you, and changing that is its own ADR 0009 decision.
   - **(b)** Include it now: an instant declared `value` is classed like an untargeted value ability (off by default), and every instant and flash card in the catalog joins the sweep. Fewer stops sooner, and roughly double the sweep.
6. **Q6. Who reads a batch's changed verdicts before merge.**
   - **(a) Recommended:** each sweep PR lists every flip under "Verdicts changed" (from the disagreement diff) and merges on green under the standing develop rule. The owner reads the lists afterwards and reopens any flip with a one-line issue.
   - **(b)** The owner reviews every batch's flips before it merges, as suite labels are reviewed. Safer, and it puts about 15 PRs in the owner's queue.
7. **Q7. How far the sweep goes.**
   - **(a) Recommended:** to zero: the 245 interacting rows, then all 461 value rows, then the combat rows. The issue's "done" is the ratchet at zero, and an undeclared value row is a misread waiting to happen.
   - **(b)** The 245 interacting rows and the combat rows only. Value rows stay on the fallback, which already says "no" for them, and the ratchet stops at about 460.

### Owner answers (2026-10-09)

1. **The ten values.** `Purpose.Answers` uses decision 1's vocabulary: six stack answers, three combat answers and `value` (Q1 (a)).
2. **Combat only.** Granting first strike, double strike or deathtouch is `combat_grant` and counts only in combat windows (Q2 (a)).
3. **Delete the text read at zero.** When the fallback reaches zero, S4 deletes the text read, and an undeclared row counts as interacting (ADR 0009 §3). The cost read stays for mana abilities only (Q3 (a)).
4. **Self-sacrifice when threatened.** A "Sacrifice this creature: …" move stops you when its creature is a target of an item on the stack that its controller does not control, or is attacking or blocking in a combat window. This is read from game state, not declared, and it lands in the signal PR (Q4 (a)).
5. **Spells later.** The field is refused on spells, modes and alternative costs. How a castable instant declared `value` is classed is a separate, later decision (Q5 (a)).
6. **Merge on green.** Each sweep PR lists its flips under "Verdicts changed", taken from the disagreement diff, and merges on green under the standing develop rule. The owner reads the lists afterwards (Q6 (a)).
7. **Sweep to zero.** The sweep covers the 245 interacting rows, then all 461 value rows, then the combat rows, until the ratchet reaches zero (Q7 (a)).

### Sweep rulings (owner, 2026-10-09)

Rulings from the first sweep batches, for the rows the vocabulary table does not settle. They bind the remaining batches and any new card.

1. **Shrink effects are `remove`.** A row that gives a creature -X/-X or otherwise shrinks it (Flailing Manticore, Flailing Ogre, Flailing Soldier, Oona's Prowler) declares `remove`.
2. **Trades are `pump`.** A row that raises one of power and toughness while lowering the other (+2/-2, +1/-1, "+1/-1 or -1/+1": Multiform Wonder, Shipwreck Moray, Unliving Psychopath, Undulating Witness, Endling) declares `pump`.
3. **Turning off an opponent's protection is `restrict`.** A row that removes hexproof, indestructible or regeneration from what an opponent controls, or stops them regenerating (Arcane Lighthouse, Detection Tower, Shadowspear, Knight and Clergy of the Holy Nimbus), declares `restrict`.
4. **Modal, conditional and mixed rows declare the union.** A row whose modes or conditions can give different answers declares every answer any of them can give (Lost Jitte, Storm Elemental, Repeat Offender, Aerid Konstrari, Peema Trailblazer, Thran Weaponry, Gallia, and the mixed `protect|pump` and `protect|sac_outlet` rows).

Applied by analogy (owner, 2026-10-09): ruling 3 also covers a row that turns off its own controller's protection, so Glittering Lion and Glittering Lynx ("loses \"Prevent all damage that would be dealt to this creature\"", any player may activate) declare `restrict`.

Two more rulings (owner, 2026-10-10):

5. **A self-destroying lock lifter is `restrict`.** Aether Storm ("Pay 4 life: Destroy Aether Storm", any player may activate) declares `restrict`: destroying it changes what players can cast in response. Applied by analogy in S2 batch 1, Experimental Frenzy ("{3}{R}: Destroy this enchantment", which lifts its own "can't play cards from your hand") declares `restrict` too.
6. **A delayed return answers nothing.** Sakashima the Impostor's granted "Return this creature to its owner's hand at the beginning of the next end step" is `value`, not `protect`: the return is delayed, so it saves nothing on the stack. This flips the verdict S1 batch 5 declared.

Four more rulings (owner, 2026-10-10, S2 batch 2):

7. **A creature put onto the battlefield at instant speed is `makes_blocker` if it enters untapped, `value` if it enters tapped.** Talon Gates of Madara, Quicksilver Amulet, PuPu UFO, Proctor of Potential, Grim Repriser and Cauldron Familiar declare `makes_blocker`. A tapped token (Automated Assembly Line, Necromancer's Stockpile) is `value`: it cannot block this turn.
8. **Ending the turn is `remove`.** Sundial of the Infinite and Obeka, Brute Chronologist exile the whole stack, so they answer any item on it.
9. **Opponent hate is `restrict`; a shuffle is `value`.** Soul-Guide Lantern's graveyard exile, Scavenger Grounds, Silent Gravestone and Kill Switch declare `restrict`. Feldon's Cane (shuffle your own graveyard into your library) is `value`. *(Graveyard exile is its own kind, `graveyard`, since the [2026-10-31 amendment](#amendment-2026-10-31--graveyard-splits-from-restrict-4734-q5--accepted); Kill Switch stays `restrict`.)*
10. **Leftovers.** Fountainport's "Sacrifice a token: Draw a card" is `sac_outlet`. Aang, Swift Savior ("Waterbend {8}: Transform Aang") is `pump`. Elsewhere Flask, Terraformer and Roiling Vortex are `value`. Experimental Frenzy `restrict` and Master Transmuter `protect` (S2 batch 1) are confirmed.

Three more rulings (owner, 2026-10-10, S2 batch 3):

11. **"Your next spell can't be countered" at instant speed is `protect`.** Theorist's Proxy and Mistrise Village declare `protect`: activated in response, they keep the next spell off the counter.
12. **Plague Boiler is `remove`; Deadly Designs is `sac_outlet`.**
13. **The remaining value-looking rows are declared from their effect.** Each row the text read left as none (Emergence Zone, Armageddon Clock, Infinite Hourglass, Volrath's Dungeon, Codie, Magus of the Will, The Grim Captain's Locker, Multani, Captain Sisay, and any similar row) is declared from its effect using the table above, and defaults to `value`. A row whose effect truly fits two tiers is reported rather than guessed.

Three more rulings (owner, 2026-10-10, S3 batch 1):

14. **Freed from the Real, and damage doubling.** The tap row ("{U}: Tap enchanted creature") is `restrict`: tapping stops the creature attacking or blocking. The untap row ("{U}: Untap enchanted creature") is `combat_grant`, a vigilance-like effect. Doubling damage is `pump` (Goblin Goliath, Quest for Pure Flame).
15. **Token rows of unclear shape take the union of what they can do.**
    - Amass is `pump|makes_blocker` (Barad-dûr, Moria Scavenger).
    - Populate is `makes_blocker` (Vitu-Ghazi Guildmage, Trostani, Selesnya's Voice).
    - Currency Converter's "Treasure or 2/2" row is `makes_blocker`, since `value` cannot sit beside another answer.

Two more rulings (owner, 2026-10-10, S3 batch 2):

16. **"Loses a keyword", "must be blocked" and "must attack" rows are `combat_grant`.** Vintara Elephant, Zerapa Minotaur, Ribbon Snake, Anzrag and Bident of Thassa, and similar rows.
17. **Combat edge rows.**
    - Ingris Stingerquill is `makes_blocker|combat_grant`.
    - Sokenzan's channel and Aether Refinery are `makes_blocker`.
    - Goro-Goro's haste row is `combat_grant`.
    - Dalkovan Encampment is `value`: its tokens enter tapped and attacking and can never block.

---

## Amendment: S4, the text read deleted (2026-10-10)

S4 landed as planned: `answers_fallback.txt` was empty and its ceiling 0 after S3 batch 2 (#2933), so the text read is gone (Q3 (a)).

**What was deleted.** From `server/internal/legal`: `fallbackAnswers`, the cost/purpose/effect-text reads behind it (`purposeAnswers`, `effectTextAnswers`, the phrase list and its regexes), all of `combat_interacts.go` (#2871's combat text read), `answersOf` and the test-only exports `AnswersOf`, `FallbackAnswers`, `ManaAnswersOf`, `AnswerFlags` and `CombatKindForTest`. From `internal/cards/effects`: `answers_fallback.txt`, `answersFallbackCeiling` and `-update-answers-fallback`; `answers_disagreements.txt`, `TestAnswersDisagreementsAreCurrent` and `-update-answers-disagreements` (the record compared declarations with a fallback that no longer exists); and delivery row 2's agreement tests, `TestAnswersOfKeepsEveryInteractsVerdict` with its frozen `answers_legacy_test.go`, and `TestCombatFlagsKeepEveryCatalogVerdict`, as row 2 said.

**What stays.**

- The ratchet is now `TestEveryAnswersRowDeclares`: every catalog row in decision 4's scope declares, or the test fails naming the row. It has no list.
- A mana ability reads `ManaAbility.Answers`, else its sacrifice cost (`ManaCostAnswers`), the one cost read Q3 keeps.
- `CostAnswers` and `sacrificeInteracts` stay for the registration guard's cost coupling (decision 3). The guard is not a reader.
- Owner answer 4's self-sacrifice state read and `has_targets` are unchanged.
- An activated row that declares nothing sets `interacts` and no combat flag (Q3 (a), ADR 0009 §3).

**Where the plan's premise was not exact.** Q3 says only a row carried on a card instance can be undeclared. Two kinds of catalog row also reach the reader undeclared, because decision 1's guard refuses them a declaration and decision 4's scope leaves them out:

- **A sorcery-speed or loyalty row.** It is offered only in its controller's own main phase with an empty stack, where the client classes every activation as a play whatever `interacts` says. No change a player can see.
- **A row whose target clause allows no target** (`Min` 0, "up to N", "any number of"): the enumerator always offers the empty announcement beside the targeted ones. Eleven catalog rows have one: Cryogen Relic; Perpetual Timepiece; Famished Ghoul; Priest of Forgotten Gods; Rag Dealer; Cauldron of Souls; Martyr of Bones; Yawgmoth, Thran Physician; Stonespeaker Crystal; Unlicensed Hearse; Carrion Beetles. Their empty announcement now sets `interacts`. Whenever a legal target exists, the same source's targeted moves already stop you through `has_targets`, so this adds a stop only when the row has no legal target. The text read said `sac_outlet` or `protect` for three of them (Priest, Yawgmoth, Cauldron) and nothing for the rest.

S4 applies Q3 as written and adds no rule for these. If the owner wants the second kind declared, a follow-up would widen `hasUntargetedAnnouncement` (the guard and the scope) to a target clause with `Min` 0, and declare the eleven rows.

**What remains of the programme.** The bot PR (decision 6, `PriceAnswers`, delivery row 17) and the spell-side reader (Q5's follow-up).

## Amendment: up-to-one target rows declare (2026-10-10)

The follow-up S4 named is done (owner approved 2026-10-10). `hasUntargetedAnnouncement` (`cards/effects/answers.go`) now counts a target clause with `Min` 0 as no required target, so the registration guard accepts `Answers` on such a row and `TestEveryAnswersRowDeclares` requires it. A `CountFromX` clause still counts as a required target. The reader needed no change: `untargetedFlags` already read the declaration for the empty announcement, and a targeted move of the same row keeps `has_targets`.

The eleven rows are declared from their effect:

| Row | Answers | Why |
|---|---|---|
| Cryogen Relic | `value` | a stun counter does nothing this turn |
| Perpetual Timepiece | `value` | shuffles your own graveyard (ruling 9) |
| Famished Ghoul, Rag Dealer, Unlicensed Hearse, Carrion Beetles | `restrict` | graveyard exile, declared once in `ExileFromASingleGraveyardAbility` (ruling 9) |
| Stonespeaker Crystal | `restrict` | exiles players' graveyards; the draw is incidental |
| Cauldron of Souls | `protect` | grants persist |
| Priest of Forgotten Gods | `sac_outlet`, `remove` | sacrifices two creatures as its cost; its targets sacrifice a creature (an edict) |
| Yawgmoth, Thran Physician | `sac_outlet`, `remove` | sacrifices a creature as its cost; a -1/-1 counter shrinks a creature (ruling 1) |

Famished Ghoul sacrifices only itself, so its cost needs no `sac_outlet`.

## Amendment 2026-10-14 — loyalty rows a card opens at instant speed · Accepted

A bot arena replay (eight seeded four-seat games, every priority window put through the client's
`autopassDecision` on default settings) found Teferi, Master of Time's +1, a loot, stopping its controller on 57
opponent stack items, of which the bot acted on one. The guard treated every loyalty row as sorcery speed (CR
606.3): it refused the row a declaration and the ratchet left it out of scope. But Teferi, Master of Time and The
Wandering Emperor open their own loyalty abilities at instant speed, so the enumerator offers those rows while an
opponent's item waits on the stack. An undeclared row interacts (owner answer 3), so the +1 stopped him every
time.

1. **`game.ActivationTiming.OwnLoyalty`** marks a statement that opens its own source's loyalty abilities at
   instant speed. `effects.ThisSourcesLoyaltyAbilitiesAtInstantSpeed` sets it. `Covers` is still what the engine
   reads; the flag exists so the guard can know without running a closure.
2. **A loyalty row of such a card is in scope** (`sorcerySpeedRow`, `answersInScope`, `ownLoyaltyAtInstant`): it may
   and must declare. A statement that opens every planeswalker's loyalty abilities (Teferi, Temporal Archmage's
   emblem) is about other cards' rows and does not count.
3. **The declarations.** Teferi, Master of Time: +1 and −10 `value`. The Wandering Emperor: +1 `pump`,
   `combat_grant` (an "up to one" row, declared like any other); −1 `makes_blocker`. Rows that must name a target
   (Teferi's −3, the Emperor's −2) still declare nothing.

**Back-outs.** `TestTeferiMasterOfTimesLootDoesNotInteract` (internal/legal) fails without the declaration, and
`TestEveryAnswersRowDeclares` fails on the four rows without item 2's scope.


## Amendment 2026-10-15 — `survive` splits from `protect` · Accepted

Gap 1 of [#2939](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2939). `protect` put two different things under one name: regenerate and indestructible, which survive a Wrath of God, and hexproof, shroud and protection, which do not (a sweep names no target). The bot priced all of them as "saves it from anything" (decision 6), so it would hold up a hexproof activation against a sweep and lose the creature anyway. The owner answered the question on 2026-10-15: yes, split them.

**The choice: a finer kind, not a `Purpose` field.** Both shapes were on the table (a finer `Answers` kind, or a separate `Purpose` field such as `Purpose.Survives`).

- A kind fits the vocabulary. `Answers` is already "what kind of answer", a bit set whose tier is fixed per value, with a wire name, a registration guard and a boardtext label. A new bit gets all of that for free. A `Purpose` field would be a second place that says what an ability answers, with its own wire field, its own guard, and a "may both be set" rule between the two.
- The split is one of kind, not of amount. ADR 0142 §1 already keeps kind (`Answers`) apart from amount (`Pump`, `Draws`) and refuses to derive one from the other. "Survives a sweep" is kind.
- A row that does both (Bulwark Ox: hexproof and indestructible) declares both bits, which a bit set already allows. A field would have needed its own combination rule.
- Q1 (c) rejected a finer list "one value per mechanic" for the cost of sweeping 245 rows. This is one extra value, and only the 48 card files that declared `protect` are revisited. The other mechanic-level distinctions stay folded together.

**The vocabulary** is now eleven values. `survive` follows `protect` in the table's order and on the wire, and is stack tier.

| Value | Wire | Means |
|---|---|---|
| `AnswerProtect` | `protect` | out of reach of what *targets* it: hexproof, shroud, protection, "can't be countered". Nothing against a sweep |
| `AnswerSurvive` | `survive` | stays on the battlefield or comes back, whatever removes it: regenerate, indestructible (a grant or a counter), persist, undying, phasing out, a blink, returning itself to hand |

**The retag.** 42 of the 48 card files that declared `protect` now declare `survive` (the regeneration, indestructible, persist and undying, phase-out and self-bounce rows, the ninjutsu helper included). Bulwark Ox declares both. Six keep `protect` alone: Bristling Hydra, Hungering Puppetbeast, Glaring Spotlight and Hell-Bent Raider (hexproof or protection from a colour), and Mistrise Village and Theorist's Proxy ("can't be countered", which the vocabulary has always filed under `protect`). The registration guard's cost coupling accepts `survive` beside `sac_outlet` and `protect` for a row whose cost returns or exiles a creature.

**The bot** (decision 6, `answerSave`). Against a declared sweep on the stack, only `survive` is priced as an answer. Against anything that targets the creature, `survive` and `protect` both are. A sweep in the mix with a targeted item counts as a sweep, since one `protect` row cannot cover the sweep. `prevent` and `pump` are unchanged. A row declaring `pump | protect` (Bristling Hydra) still falls through to its pump price against a sweep.

**Known approximations**, kept from decision 6: `survive` is read as saving the creature from every kind of sweep, though an indestructible creature is still exiled, sacrificed or shrunk by one, and "can't be regenerated" (Wrath of God itself) beats a regeneration shield. The sweep's `How` is on the wire, so a later PR can narrow it; nothing here prevents that.

**Wire.** Additive. `purpose.answers` may now contain `"survive"`, listed after `"protect"`. A client that ignores `answers` sees no change. A reader that treated `protect` as "regenerate and indestructible" (the bot, `boardtext`'s "(answers: …)" label, the MCP seat's move list, which print the names as they come) is updated here or passes the name through. `interacts` is unchanged: `survive` is stack tier like `protect`. `SnapshotSchemaVersion` stays 7.

## Amendment 2026-10-15 — five stack answers are threat-gated (#3555) · Accepted

[ADR 0009's #3555 amendment](0009-smart-priority-autopass.md#amendment-a-free-answer-stops-you-only-for-a-threat-3555)
(owner, 2026-10-15) narrows what decision 3's stack tier means for `interacts`. `protect`, `survive` (split from
`protect` in the amendment above), `pump`, `prevent` and `sac_outlet` set `interacts` only while an item on the stack that the seat does not control targets the seat,
something it controls or an item it controls, or is an instant or sorcery spell with no target. Without one they set
`combat_interacts`, so they still count in a combat window, and a mana sacrifice outlet reads the combat step itself.
`remove` and `restrict` keep the stack tier as decision 1's table gives it.

The vocabulary, the tiers in `game/answers.go`, the declarations and the ratchet do not change: the gate is read from
the game in `internal/legal` (`stackThreatens`), like owner answer 4, which it leaves as it is.

[ADR 0009's #3825 amendment](0009-smart-priority-autopass.md#amendment-an-untargeted-wipe-from-an-activated-ability-is-a-threat-3825) adds one more threat: an opponent's activated ability whose row declares a `Purpose.Sweep` (or `remove`) that reaches something the seat controls. It reads the declarations above and changes none of them.

[ADR 0009's #3882 amendment](0009-smart-priority-autopass.md#amendment-a-sweep-or-an-edict-from-a-triggered-ability-is-a-threat-3882) reads an opponent's triggered row the same way. It lets a triggered row declare `AnswerRemove` (an edict), which §2 refused; no other answer is accepted off an activated row.

## Amendment 2026-10-15 — a pump that takes several activations (#2939 gap 2) · Accepted

Decision 6 priced a `pump` row only when one activation's declared `Pump` kept the creature alive. Evernight Shade's {B}: +1/+1 against a Lightning Bolt at a 2/2 takes two, so the bot never started either and the Shade died with its mana up.

**The price** (`Config.PriceRepeatedPumps`, on in `DefaultConfig()`, off in `BaselineConfig()`; needs `PriceAnswers`). For a row that declares `pump` with a `Pump` that adds toughness, and no `survive`, `protect` or `prevent`, the bot finds the fewest activations whose summed pump keeps the creature alive through the declared damage and −N/−N. The pumps it already has on the stack from that creature above the threat count toward them, and so do the ones its untapped mana can still pay for (a row that costs anything but mana counts as one). When the two add up, this activation is priced at what saving the creature is worth (decision 6), less a flat `ActivateBase` for each activation still to come after it. The first of three costs a point less than the last, so a deep pump starts later than a shallow one. When the pumps on the stack already cover the threat, or the mana cannot reach it, the row keeps the price it had. Any other row from the same creature above the threat still counts as having answered it.

**The declarations.** No activated row declared `Pump` before this; only exert rows did. The seven mana-only self pumps that add toughness now do: Evernight Shade, Knight of Dusk's Shadow, Nirkana Revenant, Restless Apparition, Basalt Gargoyle, Luminous Guardian and Mutant Surveyor. `Pump` is read only by the exert price and by this one, so no other price moves. `TestSelfPumpRowsDeclareTheirPump` holds every catalog row of the form "{cost}: This creature gets +N/+M until end of turn." to its declaration. Rows with a non-mana cost (energy, a discard, an any-player row) are left for a later pass.

**Wire.** None: `purpose.pump` already existed.

**Measurement** (ADR 0052; one tree built twice, the switch off then on, `boteval arena --rotate --lockstep --block-grace 0 --seed 1`, the synthetic `answers-battle` deck: `BattleDeck` with ten Basalt Gargoyles, the only deck with a pump creature of this kind). 0 stalls, 0 draws in every run.

- Four `heuristic` seats, 12 games with the decision log. The reason "answer: pump it out of range (2 activations)" was chosen 0 times off and 8 times on (16 activations); each of the eight Gargoyles was still on the battlefield after the Bolt. Of the Bolts aimed at a bot's own Gargoyle, 17 of 34 left it alive off and 22 of 35 on.
- Two `heuristic` against two `heuristic-baseline`, 160 games. `heuristic` won 87 of 320 (27.2%, 22.6%–32.3%) off and 89 of 320 (27.8%, 23.2%–33.0%) on: flat, as expected for a price that fires only on a Bolted Gargoyle. Gargoyle activations taken 1,672 off and 1,683 on.

## Amendment 2026-10-15 — a row that saves other permanents (#2939 gap 3) · Accepted

Decision 6 priced a `survive` or `protect` row only on the creature that carries it ("whose source is that creature"). Selfless Spirit's "Sacrifice this creature: Creatures you control gain indestructible" saves the rest of the team, so it was never priced on a Murder aimed at a Titan, nor on a sweep the Spirit lives through (Austere Command's big half). A Wrath of God it dies to as well already got it sacrificed, as a dying-anyway cost.

**The declaration.** `Purpose.Saves`, on an activated row that declares `survive` or `protect`: `{Matches, Partial}`, the class of its controller's permanents the row covers, in the same vocabulary as a sweep's `Matches` (`game.SweepMatches`). Nil is "its own source only", which every other survive and protect row is. A finer `Answers` kind was the wrong shape: the kind (`survive`) is right and the question is how far it reaches, so it is a field beside the kind, like `Pump` beside `pump`. `effects.Register` refuses it off an activated row, on a row declaring neither answer, and with an unknown class. Selfless Spirit, Dauntless Escort and Boromir, Warden of the Tower declare `creatures`; Ainok Strike Leader (tokens), Bulwark Ox (creatures with counters) and Dusk Legion Sergeant (nontoken Vampires) declare `creatures` with `Partial`.

**Wire.** Additive: `purpose.saves` is `{matches, partial?}`, absent for a row that covers only its source. Not an amount, so `Priced()` ignores it. `SnapshotSchemaVersion` stays 7.

**The price** (`Config.PriceSaveOthers`, on in `DefaultConfig()`, off in `BaselineConfig()`; needs `PriceAnswers`). For each permanent of the bot's in the declared class (other than the row's own source, when it is sacrificed to pay) that the stack would remove, the row is worth the chance the bot loses it times its value, halved for a partial class. A row that sacrifices its source pays the dying-anyway price for it, so the Spirit is free to sacrifice when the sweep takes it too and costs a card when it does not. The row is an indestructible-type answer, read narrowly where that is cheap: only a spell counts as the threat (declared damage, a declared sweep, or a spell that targets the permanent), so a planeswalker's "can't be blocked" is not taken for removal; a sweep that exiles, sacrifices, bounces or shrinks (Farewell) is no threat to it; and a targeted spell with no declared damage counts for half (`destroyShare`), since no wire field tells a Murder from a Swords to Plowshares. A `protect` row is not an answer to a sweep, as for a single creature. An ability already above the threats on the stack from the sacrificed source (or from the row's own source) counts as having answered them, so a second Spirit is not sacrificed for the same Wrath.

**Known approximations**, with the amendment above's: a targeted spell is still presumed to destroy half the time; a sweep's `How` is read but a regeneration-style "can't be regenerated" is not.

**Measurement** (ADR 0052; one tree built twice, `PriceSaveOthers` off then on, `boteval arena --rotate --lockstep --block-grace 0 --seed 1`; 0 stalls, 0 draws in every run).

- Curated, four `heuristic` seats on mono-white-weenie, boros-voltron, esper-control and mono-black-aristocrats, 120 games, decision log. The reason "answer: save N other permanents" was chosen 0 times off and 1 time on (a Damnation that would also have taken the Spirit). The first version of the price, which counted any targeted item as removal, fired 5 times in 60 games, three of them for an Oblivion Ring, a planeswalker's phase out and a "can't be blocked" ability, which is why only spells count. Wins by deck were identical off and on (boros-voltron 20, esper-control 33, mono-black-aristocrats 38, mono-white-weenie 29 of 120 seat-games each) and Selfless Spirit was taken 21 and 18 times in both.
- Synthetic `answers-battle` (`BattleDeck` with ten Basalt Gargoyles and eight Selfless Spirits), two `heuristic` against two `heuristic-baseline`, 160 games: identical off and on, `heuristic` 87/320. Its only removal is Lightning Bolt at creatures not worth a Spirit.

The price is a narrow one, in the games the pool plays: it needs a Spirit that the sweep or removal passes over, beside a creature worth more than the Spirit. The unit tests carry the cases.

## Amendment 2026-10-30 — spells declare what they answer (#2877) · Accepted

[Q5](#questions-for-the-owner-answered-2026-10-09) held the field back on spells, modes and alternative costs until a separate decision said how a castable instant declared `value` should be classed. That decision is [#2877](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2877). **Owner decision (2026-10-30): option (a).** A castable "value" instant (Opt, Brainstorm) does not stop smart auto-pass on an opponent's stack item by default, and a setting turns the stop back on. Combat and an opponent's end step keep stopping for it. A 2026-10-14 bot arena replay (eight seeded four-seat games, every priority window through the client's `autopassDecision` on default settings) found about 75 stops whose only responses were value instants (Altar's Reap, Entomb, Frantic Search, Dig Through Time), almost none of them acted on in response to a spell. The client side of the decision is [ADR 0009's #2877 amendment](0009-smart-priority-autopass.md#amendment-a-value-instant-does-not-stop-you-on-an-opponents-spell-2877); this section is the declaration and its reader.

**Where the signal lives: the server, on the cast move.** Decision 2's slot table gets the reader its spell row lacked. `internal/legal` reads the declaration for each cast announcement and sets `Move.ValueOnly` (wire `value_only`), as it sets `interacts` for an activation. Three reasons, the same as [ADR 0009 #3555](0009-smart-priority-autopass.md#amendment-a-free-answer-stops-you-only-for-a-threat-3555)'s Q3: what a cast answers depends on the announcement (the modes chosen, the alternative cost claimed, the creature a cost gives up), which the enumerator has and the client does not; the client, the bot and the MCP seat then all read one flag; and the client keeps only the question of *when* a non-answer may pass, which ADR 0009 §2 puts there.

| Slot | Go field | Reader |
|---|---|---|
| Spell (the card, or the face being cast) | `Spec.Purpose.Answers` | `legal.castAnswersOf` → `Move.ValueOnly` |
| A spell's mode | `ModeWithPurpose(…, game.Purpose{Answers: …})` | the same, per chosen mode |
| Alternative cost | `AlternativeCost.Purpose.Answers` | the same, for a cast claiming the cost |

**How a cast is read** (`server/internal/legal/cast_answers.go`):

- The answers are the card's, a chosen mode's in place of the card's for that mode, or the alternative cost's when the cost declares any. A mode that declares nothing is covered by the card's declaration; with none there, the whole cast is undeclared. An alternative cost that declares nothing leaves the card's effect, unless it makes the spell something else (a purpose of its own, overload's "each", a clause list of its own, a face-down cast, bestow), in which case the cast is undeclared. A fused split spell answers what both halves do, and an undeclared half leaves it undeclared (`Purpose.plus`).
- `value_only` is set when those answers are exactly `value`, the announcement targets nothing on the stack, and its costs sacrifice, exile or return no creature. The last is read from the announcement (the permanents the move names), like owner answer 4: a cast that gives up a creature is a sacrifice outlet whatever the card declares.
- **Only `value` changes anything.** Any other declaration, and none, keeps the cast an instant that stops you, as every instant did before. The tiers of decision 1 are not applied to casts, and #3555's threat gate is not either: its Q2 kept "instants and flash stopping as they do today", and this decision changes that for `value` alone. A follow-up could class a spell's other answers by tier or gate them; nothing here prevents it.
- A kicker adds nothing. A card whose kicked effect answers something declares the union on the card (sweep ruling 4), and `effects.Register` refuses `Answers` inside `Purpose.Kicked` and `Purpose.FaceUp`.

**The guard** (`effects.Register`, decision 1's rules extended):

- `Answers` is now accepted on the card, a spell's mode (a new slot, `purposeOnSpellMode`) and an alternative cost. It is still refused on an activated or triggered ability's mode, inside `Kicked` or `FaceUp`, and on a triggered row other than `remove`.
- Decision 3's cost coupling holds for spells (`checkSpellAnswers`): no slot of a spell whose additional cost sacrifices or exiles a creature (`legal.AdditionalCostAnswers`: Altar's Reap, Deadly Dispute) may declare `value`, nor an alternative cost that sacrifices or returns a creature instead of paying (`legal.AlternativeCostAnswers`).
- Decision 1's "a row that must name a target declares nothing" is not carried over. A cast move is classed an instant whatever `has_targets` says, so a targeted spell that answers nothing ("target player draws three cards") may declare `value`. A spell that targets the stack is a counter to every reader, so `value_only` is never set on such an announcement.

**The declarations in this PR.** Enough to make the behaviour real in the curated decks and the arena replay's list, and nothing more:

| Card | Answers | Why |
|---|---|---|
| Opt, Brainstorm, Fact or Fiction, Pull from Tomorrow, Sphinx's Revelation, Dig Through Time, Frantic Search, Entomb | `value` | card selection, draw, a loot, a self-mill tutor: nothing on the stack is answered |
| Mystic Confluence, its "Draw a card." mode | `value` | the draw-three announcement answers nothing; the counter mode targets the stack and the bounce mode is undeclared, so any cast with either stops you |
| Altar's Reap, Deadly Dispute | `sac_outlet` | the cost sacrifices a creature in response (decision 3); the guard refuses `value` here |

**How the rest are declared: a sweep, with a listing in place of a ratchet.** Decision 4's ratchet cannot be built for spells in CI: a `Spec` carries no type line, so "an instant or a card with flash" is known only from the Scryfall dump, which CI does not have. A failing ratchet would also break every card PR in flight that adds an instant. So the sweep runs on a review aid: `go test ./internal/decks/ -run RealDumpSpellAnswers -v` with `CMDCTRL_SCRYFALL_DUMP` lists every catalog instant and flash card that declares `Answers` in no spell slot. On 2026-10-30 that is **946 instants and 151 flash cards** (11 declared). An undeclared spell stops you as before, so a card the sweep has not reached costs a click and never a window (owner answer 3). The sweep follows §5's shape: alphabetical batches of about 80 card files, `tier:1-mechanical`, each declaring from the card's effect with the table in decision 1 and the sweep rulings (a creature with flash is a blocker, ruling 7, so never `value`), each quoting the listing's count before and after, merging on green (Q6). A ratchet can be added once the type line is in the checked-in oracle fixture, which this amendment does not do. *(Since #4734 finished the sweep on 2026-12-11, the dump-gated listing is that ratchet: it fails on any undeclared instant-speed card but Fog, and CI's `purpose-audit` job runs it on card PRs. See [ADR 0009's amendment of 2026-10-30](0009-smart-priority-autopass.md#amendment-of-2026-10-30-4734-a-held-answer-stops-you-only-when-it-can-answer-now).)*

**Wire.** Additive. `LegalMoveView` gains `value_only` (`docs/protocol.md`), and the wire cap's key gains it (`capLegalMoves`), so a capped list keeps a modal spell's draw-only announcement beside its others. `purpose.answers` may now appear on a card, a mode and an alternative cost; `PurposeView.Priced` already ignores it, so no price moves. `SnapshotSchemaVersion` stays 7; `Answers` holds no closure, so `closure_fields.txt` does not change.

**The bot** is unchanged. Its Layer A `valueOnly` rule still escalates any window with a cast in it, and the heuristic prices a spell by its amounts. `TestCuratedDeckPurposes` now reads "declares a purpose" as "declares something besides `Answers`", so a curated spell on its no-printed-amount list (Pull from Tomorrow, Sphinx's Revelation, Fact or Fiction) may declare what it answers and stay there.

**Back-outs.** `TestValueOnlyMarksADeclaredValueCast` and `TestValueOnlyReadsTheChosenModes` (`internal/legal`) fail without the declarations or the reader; `TestCastAnswersOf`, `TestCastValueOnly` and `TestFusedAnswersNeedBothHalves` pin the rules above; `TestAnswersGuardOnSpellCosts` and `TestAnswersRefusedInsideKicked` (`internal/cards/effects`) pin the guard.

## Amendment 2026-10-31 — `graveyard` splits from `restrict` (#4734, Q5) · Accepted

[ADR 0009's amendment of 2026-10-30](0009-smart-priority-autopass.md#amendment-of-2026-10-30-4734-a-held-answer-stops-you-only-when-it-can-answer-now) matches each declared kind to the window the seat is in. `restrict` there matches an opponent's upkeep or an opponent's spell, and never an opponent's ability. That was the owner's line for Ranger-Captain of Eos, but sweep ruling 9 had filed graveyard exile under `restrict` too, and graveyard exile does answer an ability: exiling the graveyard in response to an opponent's reanimation or regrowth trigger (Eternal Witness's, in the #4734 game) leaves its target illegal (CR 608.2b). The owner chose, on 2026-10-31 (Q5 (a)), to split the kind, as `survive` was split from `protect`. This is slice 9 of that amendment.

**The vocabulary** is now twelve values. `graveyard` follows `restrict` in the table's order and on the wire, and is stack tier.

| Value | Wire | Tier | Means | Examples |
|---|---|---|---|---|
| `AnswerGraveyard` | `graveyard` | stack | exiles cards from graveyards, which answers a reanimation or regrowth trigger: "exile each opponent's graveyard", "exile all graveyards", "exile up to N target cards from a single graveyard" | Soul-Guide Lantern, Scavenger Grounds, Silent Gravestone, Rag Dealer |

**What it matches** (`internal/legal/answer_window.go`, `answers_now`): an opponent's spell on the stack, a copy included, or an opponent's item, spell or ability, that targets a card in a graveyard (any player's; a trigger counts, read from `StackMeta`). It does not match an opponent's upkeep, and not an opponent's ability that targets nothing in a graveyard. `restrict` keeps the windows ADR 0009 decided. `interacts` is unchanged: `graveyard` is stack tier and not threat-gated, as `restrict` was.

**The retag.** The eight rows that exile from graveyards were `restrict` and declare `graveyard`: Soul-Guide Lantern, Scavenger Grounds and Silent Gravestone (no target), Stonespeaker Crystal (its "any number of target players' graveyards" allows zero targets), and Famished Ghoul, Rag Dealer, Unlicensed Hearse and Carrion Beetles, declared once in `ExileFromASingleGraveyardAbility`. Of the 25 rows that declared `restrict`, 15 stay: Ranger-Captain of Eos, the turn-off-protection rows (Shadowspear, Detection Tower, Arcane Lighthouse, Knight and Clergy of the Holy Nimbus, Bone Shaman, Nullhide Ferox, the Glittering pair), Aether Storm and Experimental Frenzy (ruling 5), Freed from the Real, Kill Switch and War Tax. The other two declare the union of every answer (Isochron Scepter, Baron Helmut Zemo) and gain `graveyard` beside `restrict`, since an instant can exile from a graveyard (Surgical Extraction). A graveyard exile that always names a target (Scavenging Ooze, Tormod's Crypt) still declares nothing: its move carries `has_targets`, which already stops smart auto-pass.

**The bot.** `defensiveAnswerOnly` (the rows held when the stack is empty) accepts `graveyard` beside `restrict`, so the eight rows are held as they were. Nothing else in the heuristic reads `restrict`.

**Wire.** Additive. `purpose.answers` may now contain `"graveyard"`, listed after `"restrict"`. A reader that prints the names as they come (`boardtext`'s "(answers: …)" label, the MCP seat's move list) passes it through; the client does not enumerate the kinds. `SnapshotSchemaVersion` stays 7; `Answers` holds no closure.

**Guards.** `TestGraveyardExileRowsDeclareGraveyard` pins the eight rows, `TestRestrictRowsAreNotGraveyardHate` fails on a row that declares `restrict` alone with a graveyard-exile label, and `TestUnionRowsDeclareGraveyard` pins the two unions (`internal/cards/effects`). The match is pinned by `TestAnswersNowByKind`, `TestAnswersNowGraveyardRowsOfTheCatalog` and `TestAnswersNowGraveyardUnion` (`internal/legal`), and four frames in `smart_pass_agreement.json` carry its stop and pass verdicts to the browser's and the seat's readers.

## Amendment 2026-11-05 — a targeted row may declare (#4734, Q2) · Accepted

Slice 7 of [ADR 0009's amendment of 2026-10-30](0009-smart-priority-autopass.md#amendment-of-2026-10-30-4734-a-held-answer-stops-you-only-when-it-can-answer-now). Decision 1 refused `Answers` on a row whose every announcement must name a target, because its move carried `has_targets` and that already stopped you. Under #4734 that stop is the problem: Mother of Runes, held all game, stopped its controller at every opponent item and every key window. The owner chose Q2 (a) on 2026-10-31: such a row may declare, optionally and with no ratchet, and a declared targeted move is matched by its kind.

**The guard** (`checkActivatedAnswers`) accepts `Answers` on a targeted row, under the same rules as any other row (the bits, the cost coupling, crew). It refuses `value` there: a `value` row gets no `answers_now`, and #2877's `value_only` is a cast's, so its move would still stop you through `has_targets` and the declaration would change nothing. An "up to one" row may still declare `value`, since its empty announcement reads it. `answersInScope` and `TestEveryAnswersRowDeclares` do not change: a targeted row is never required to declare, and an undeclared one stops as before.

**The reader** needed no change. `answer_window.go` already set `answers_now` on a targeted activation from `Purpose.Answers` (slice 2 built it for this), and the browser and the MCP seat read the verdict before `has_targets`. `interacts` and `combat_interacts` stay unset on a targeted move, so a reader that does not know `answers_now` stops as before.

**The declarations**, the six protective rows the slice names, each the union of what it gives its target (sweep ruling 4):

| Row | Answers | Why |
|---|---|---|
| Mother of Runes | `protect` | protection from a color |
| Liliana the Faultless | `protect` | hexproof |
| Plaza of Heroes | `protect`, `survive` | hexproof and indestructible |
| Skrelv, Defector Mite | `protect`, `combat_grant` | hexproof from a color; toxic 1 and "can't be blocked by" that color |
| Arwen, Mortal Queen | `survive`, `pump`, `combat_grant` | indestructible; a +1/+1 counter and a lifelink counter |
| Zack Fair | `survive`, `pump` | indestructible; his counters, a +1/+1 counter at least. Sacrificing himself is owner answer 4's, so no `sac_outlet` |

The remaining targeted pumps and prevents are later batches (`tier:1-mechanical`), declared from the effect with this ADR's table.

**Second batch (#4734 slice 7).** The targeted protective, pump and prevent rows declare too, 165 of them (the listing's targeted undeclared instant-speed rows fall from 1,110 to 945), each the union of what it gives its target: regenerate or indestructible `survive` (Yavimaya Hollow, Selfless Savior, Welding Jar), shroud, hexproof or protection `protect` (Hisoka's Guard, Sylvan Safekeeper, Wishmonger), +N/+N or +1/+1 counters `pump` (Timberwatch Elf, Wyluli Wolf, the Couriers), a damage shield or a one-creature fog `prevent` (Maze of Ith, Kor Haven, Oriss, Samite Sanctuary), and `combat_grant` beside a pump that also gives a combat keyword or evasion (Kessig Wolf Run, Rhonas). A cost that sacrifices another creature adds `sac_outlet` (Fain, Shidako, Dina, Goblin Chirurgeon); a row that sacrifices only itself does not, on Zack Fair's precedent (owner answer 4 reads it from the game). Two helpers now declare for every row they build: `preventsDamage` (formerly `preventsDamageUnlessTargeted`, which declared nothing on a targeted row) for the next-damage, source and redirection shields, and `untapAttackerToAndByRow` for the Maze of Ith family. `alsoAnswers` adds a kind to a helper's row: `sac_outlet` where the cost sacrifices a creature (Circle of Despair, Martyr's Cause), and `remove` where a redirection can send the damage to an opponent's creature or to any target (Soltari Guerrillas, Zhalfirin Crusader, Razia), so those keep their old stops. Dovin, Hand of Control's and Kiora, the Crashing Wave's loyalty rows share the to-and-by helper and declare nothing, as the guard requires. Left undeclared, so they stop as before: a trade or shrink that can be aimed at an opponent's creature (Flowstone Overseer, Skyshroud Archer, Chatterfang), whose `remove` would carry no verdict anyway, and a row that makes a permanent a creature for good (Case of the Filched Falcon, Titania). `TestTargetedPumpAndPreventRowsDeclare` pins every row of the batch. The bot's prices do not move (its save prices skip a move with targets), except that `tapRowUnlockable` now skips the batch's {T} pump rows when it weighs haste, as it already skipped every row that declares answers.

**The bot.** `answerSave`, `answerSaveOthers` and the held defensive row skip a move with targets, so their prices do not move. `tapRowUnlockable` (haste for a {T} row) already skips any row that declares answers, so it now skips Mother of Runes', Liliana's and Skrelv's tap rows too, as the defensive answers they are. `boardtext`'s "(answers: …)" label now shows on these moves.

**Wire.** None new: `purpose.answers` may now appear on a targeted row, and `answers_now` on its move. `SnapshotSchemaVersion` stays 7; `Answers` holds no closure.

**Guards.** `TestAnswersGuardOnTargetedRows` and `TestAnswersGuardOnActivatedRows` pin the guard, `TestProtectiveTargetedRowsDeclare` pins the six rows (`internal/cards/effects`), `TestAnswersNowDeclaredTargetedRow` pins the match (`internal/legal`), and three Mother of Runes frames in `smart_pass_agreement.json` carry a stop (an opponent's Murder on the seat's creature) and two passes (a Murder on another player's creature, an empty opponent end step) to the browser's and the seat's readers. Each of the three stops without the verdict (`smartPassAgreement.test.ts`).

## Amendment 2026-12-29 — targeted rows must declare (#10093) · Accepted

The owner chose [#10093](https://github.com/krakenhavoc/cmd_and_ctrl/issues/10093)'s option (b) on 2026-12-29: a catalog sweep. A row whose every announcement names a target and that declares nothing carries no `answers_now`, so smart auto-pass stopped its controller under every opponent's item, at every opponent's end step and in every combat. In 120 four-seat heuristic games (`boteval arena --autopass`, ap2's audit) nine such rows held 854 idle stops and were used in 24: Strip Mine 244, Walking Ballista 241, Heliod, Sun-Crowned 95, Lion Sash 84, Cathar Commando 78, Teysa, Orzhov Scion 37, Teferi, Master of Time's −3 33, Siege-Gang Commander 30 and Scavenging Ooze 12. Option (c), reading the target purpose in `answer_window.go`, was not taken: it would put a second source of truth beside the declarations.

**The declarations** follow this ADR's table and sweep rulings. Damage, destroy, exile, a shrink, a fight, a phase-out of an opponent's creature, gaining control and a counter are `remove`; a cost that sacrifices another creature adds `sac_outlet` (Siege-Gang Commander, Teysa, Blood Rites); a graveyard exile is `graveyard`, with `pump` where the exile grows the source (Lion Sash, Scavenging Ooze) and `makes_blocker` where it makes a creature token (Cemetery Reaper); a haste, lifelink or "can't be blocked" grant is `combat_grant`. A row that answers nothing (an untap, a regrowth, a tutor, a copy) stays undeclared, since the guard refuses `value` on a targeted row. A row that only deals damage (Walking Ballista's ping, the `{T}` pingers) stays undeclared for now: `remove` there would switch off #7457's pass in the seat's own declare blockers and first-strike damage steps, because `damageOnlyRow` (`answer_window.go`) reads only an undeclared damage row. So does Labyrinth of Skophos, whose undeclared row `TestAnswersNowRemovalOnYourOwnUnblockedAttacker` pins. Both wait for `damageOnlyRow` to accept a row declared exactly `remove`.

**The guard.** `TestTargetedRowsDeclareAnswers` (`internal/cards/effects/tests/a`) lists every undeclared targeting row in `internal/cards/effects/testdata/targeted_answers_undeclared.txt` and fails on a new one, on a stale line, and on a list longer than `targetedAnswersCeiling`, which each sweep lowers. The scope is the rows `answersInScope` leaves out: instant-speed rows whose every announcement names a target, less a row that only taps a creature (`TapsCreature`, #8258) and a `{T}` row whose every target is a player (#7758). A new card's row that answers nothing goes on the list with the ceiling raised by one, and its PR says why.

**What it changes.** A declared targeted row is matched by its kind like any other (Q2). `combat_grant` and `graveyard` rows now pass an idle opponent's end step and upkeep. A row that declares only `remove` keeps Q1's windows but for #10010's narrowing (ADR 0009's amendment of 2026-12-29): it passes an opponent's ability that does nothing to you. One that adds `sac_outlet` or another kind is #10094's question. `TestTargetedRowsMatchTheirKind10093` (`internal/legal`) pins Heliod, Lion Sash and Strip Mine, and `smart_pass_agreement.json` is regenerated for the `purpose.answers` its frames' views now carry (no `answers_now` changes).
