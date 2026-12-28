# ADR 0113 — Small seams for the S58 deck requests

**Status:** Accepted · 2026-10-03 · S58 — Deck requests, October batch (tracker [#2077](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2077))
**Owner decisions:** both questions answered on 2026-10-03; see [Owner decisions (2026-10-03)](#owner-decisions-2026-10-03). Everything else below is settled by the rules or by an earlier owner decision, and is written as decided.
**Issues:** [#2072](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2072) (a spell that reads what its sacrifice cost took), [#2073](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2073) (annihilator), [#2074](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2074) (statics that set or change a maximum hand size), [#2075](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2075) (undying and persist).
**Numbering:** checked with the AGENTS.md §4 sweep on 2026-10-03. I ran `git fetch --all --prune` and read the `docs/decisions/` file names on all 36 remote heads (`origin/develop`, `origin/main` and 34 chore, docs, feat, fix, repro and wip branches). The highest number anywhere is 0112. This one takes **0113**.
**Amends:** [ADR 0100](0100-delve-either-or-and-variable-sacrifice-costs.md) (owner decision 5: Corpse Cobble's list of sacrificed permanents, §1 here). A pointer line goes into it with the first implementation PR.
**Builds on:** [ADR 0014](0014-combat-keywords.md)'s 2026-09-24 amendment (prowess, the first keyword derived from the ability list), [ADR 0106](0106-five-small-seams-from-the-s50-rechecks.md) §3 (evolve, the second) and owner decision 6 (a PR lands every card its seam unblocks), [ADR 0056](0056-infect-wither-toxic.md) (toxic, the numbered keyword token), [ADR 0109](0109-rule-gates-land-types-mana-and-cost-components.md) §8 (a payment fact reaches the effect), [ADR 0041](0041-game-persistence.md) phase 3 (keyed bodies and restore points), [ADR 0093](0093-abilities-granted-to-other-permanents.md) (abilities granted by a layer-6 static) and [ADR 0033](0033-ai-bot-seat.md) §1 (the legal-move enumerator).

This ADR was written plan-first. No engine code changed with it. The engine and card changes land in the PRs listed under [Delivery](#delivery).

---

## Context

The S58 triage of the seven October deck requests found 48 class B cards: each needs one small or medium engine change. Four of those changes unlock 12 requested cards between them, and each is one rule the engine does not express yet. They are grouped here because they are small and independent.

The seams doc runs stale, so every claim below was checked in the code on `origin/develop` at `f6444416`. Every rule was checked against the pinned Comprehensive Rules (`MagicCompRules 20260925.txt`, effective September 25, 2026). Rulings are Scryfall's, read on 2026-10-03. Card counts come from the local Scryfall dump, counted by oracle ID, Commander-legal only.

The triage report was right about the gaps and wrong about four details:

- **#2072 is not about variable counts.** Fling, Kazuul's Fury, Momentous Fall and Tend the Pests each sacrifice exactly one creature. Their gap is that a spell cannot read the creature its cost took. Only Corpse Cobble's count is variable. The registry row's slug, `variable-sacrifice-cast-cost`, stays, but its summary changes (§1).
- **Extus, Oriq Overlord is not unlocked by #2072.** ADR 0100 left it waiting on its magecraft ("cast or copy") and its Avatar token's attack trigger, not on this record. §1 lands it only if those turn out to exist; otherwise it moves to the row for its real blocker.
- **Unstoppable Slasher is not in the catalog.** The triage cited it as the existing user of `ReturnFromGraveyardWithCountersForEffect` and `LastKnownCountersForEffect`. The actual users are Perennation, Makeshift Mannequin, Resourceful Defense and the Ozolith-style "if it had counters" readers. The pair exists; the precedent doesn't.
- **The Eldrazi shuffle trigger does not exist yet.** Only its body does (`finaleShuffleGraveyardIntoLibrary`). No catalog card has "When this is put into a graveyard from anywhere". The closest helper is `WhenThisIsPutIntoYourGraveyardFromYourLibrary`. §2's PR adds the from-anywhere form.

### Sizing

| § | Seam | Engine change | Requested cards | Seam pool (Commander-legal) | PR size |
|---|---|---|---|---|---|
| 1 | #2072 a spell reads what its sacrifice took | one `PaidCost` field, filled at three payment sites, carried by two copy paths | Fling, Kazuul's Fury, Momentous Fall, Tend the Pests (+ Corpse Cobble, waiting since ADR 0100) | 34 spells that read their sacrificed permanent | S engine, M with the pool |
| 2 | #2073 annihilator | a numbered keyword token and one engine trigger | Kozilek, Butcher of Truth; Ulamog, the Defiler; Ulamog, the Infinite Gyre | 13 print annihilator, 5 grant it or have it by text | M |
| 3 | #2074 maximum hand size | one `Spec` slot, a timestamp-ordered fold, one `Player` field | Jin-Gitaxias, Core Augur; Null Profusion; Price of Knowledge | 19 set or change it, 4 give other players no maximum | S engine, M with the pool |
| 4 | #2075 undying and persist | two keyword tokens, the leaves-the-battlefield harvest learns keyword triggers | Gleeful Arsonist, Persistent Constrictor (+ Murderous Redcap's caveat) | 23 undying, 25 persist, 14 grant one | M |

---

## 1. A spell that reads what its sacrifice cost took (#2072)

### What exists, what is missing

- **The count exists.** `PaidCost.Sacrificed` (`game/paid_cost.go`, #1213) is how many permanents a sacrifice component took. It is filled at three sites: a spell's additional cost (`paidWithSacrifices`, `game/mutations.go`), an activated ability (`game/activated.go`) and a mana ability (`game/mutations.go`'s mana path). Readers use `ctx.Sacrificed()`.
- **Which permanents is not recorded.** Nothing on the record names the sacrificed objects. Activated abilities work around it: `b17PermanentSacrificedToPay` (`cards/effects/batch17_helpers.go`) scans the event log backwards from the announcement for an `EventSacrifice`. It finds one permanent, and only for an activated ability. A spell has no equivalent.
- **Last-known information exists.** `Game.lastKnownPermanents` (`game/permanent_lki.go`, #1379) keeps one `PermanentInfo` per departed permanent object for the rest of the turn, keyed by instance ID and told apart by `ObjectEpoch`. `PermanentForEffect(ObjectRef)` answers live while the object is on the battlefield and from the record once it has left. Clone and the snapshot carry it.
- **The record already has the precedent.** `PaidCost.TappedOthers` (ADR 0071) and `PaidCost.Delved` (ADR 0100) record objects a payment touched as identity plus epoch. `Exiled` and `Discarded` record cards by instance ID.
- **A spell copy drops the count.** `CopySpellForEffect` (`game/spell_copy.go`) carries `OptionalCosts`, `GiftOpponent`, `CostBranch` and `Discarded`, but not `Sacrificed`. A copied Vicious Betrayal reads zero. An ability copy (`game/ability_copy.go`) does carry `Sacrificed`.

### The rules

- **CR 601.2b / 118.8:** an additional cost is announced while the spell is cast and paid with the rest of the total cost (CR 601.2h).
- **CR 400.7j:** "If the cost of a spell or ability causes an object to move to a public zone, that spell or ability's effects can find that object."
- **CR 608.2h:** an effect that needs information from a specific object that has left its zone "uses the object's last known information". The rulings say the same for each card: Fling uses "the sacrificed creature's power as it last existed on the battlefield" (2024-04-12), and Momentous Fall checks "the sacrificed creature's last known existence on the battlefield … to determine its power and its toughness" (2010-06-15).
- **CR 707.10:** "If an effect of the copy refers to objects used to pay its costs, it uses the objects used to pay the costs of the original spell or ability." The Tend the Pests ruling (2021-04-16): copies "use the power of the creature sacrificed for the original spell".
- **CR 107.1b:** a calculation may use a negative value, but one "that would determine the result of an effect" and yields a negative number uses zero. So Corpse Cobble sums the powers, negatives included, and floors the total at zero. Fling with a −1 power creature deals no damage.

### Decision

1. **The record.** `PaidCost.SacrificedObjects []ObjectRef` (`json:"sacrificedObjects,omitempty"`): every permanent the payment sacrificed, as the battlefield object it was (instance ID and `ObjectEpoch`), in the order named. It records exactly the set `Sacrificed` counts, so `len(SacrificedObjects) == Sacrificed` on every new record. An alternative cost's sacrifice (`AltCostIDs`, flashback "sacrifice three creatures") is not counted by `Sacrificed` today and is not recorded here either: no printed card reads it.
2. **Where it is filled.** At all three payment sites, so spells, activated abilities and mana abilities have one record. The refs are read before `payCostSacrificesLocked` moves the permanents, the way `PaidTap` is read before the tap. `IsZero` and `clonePaidCost` learn the field.
3. **Copies.** `CopySpellForEffect` carries `SacrificedObjects` and, fixing the gap above, `Sacrificed` (CR 707.10). `ability_copy.go` carries `SacrificedObjects` beside the `Sacrificed` it already carries.
4. **The reader.** `ctx.SacrificedPermanents() []game.PermanentInfo`: each ref through `PermanentForEffect`, so each answer is the object as it last existed on the battlefield (CR 608.2h). A ref with no record (the object left by a route that bypasses the battlefield exit, CR 800.4a) is skipped, which errs weaker. Two conveniences sit on top: `ctx.SacrificedPower()` (the first one's power, floored at zero) and `ctx.SacrificedTotalPower()` (the sum, floored at zero after summing, CR 107.1b). Momentous Fall reads `Toughness` off the same `PermanentInfo`.
5. **The log scan.** `b17PermanentSacrificedToPay` reads the record first. It keeps the log scan only as the fallback for a stack item with `Sacrificed > 0` and no refs, which only a restore point written before this field can produce. The fallback's comment says it can be deleted once no such restore point can exist.
6. **Lifetime.** The record outlives nothing it refers to. `lastKnownPermanents` lasts the turn, and a spell or ability on the stack cannot outlive the turn, because a step ends only with an empty stack. A token's record survives the token ceasing to exist (CR 704.5d): only leaving the game forgets a record.

### Snapshot impact

Additive within schema v7. `sacrificedObjects` appears under `stackMeta[].paid`, `pendingTriggers[].paid` and `lastKnownStack[].item.paid`, recorded with `-update-shape`. Since #1497 a binary refuses a stack-item field it does not know, so a rollback refuses a file that has one: the rollback case, needing no bump. A new corpus board, `sacrifice_cost_objects.json` (Fling on the stack after its cost was paid), is written with `-write-corpus`, which adds a board without touching the existing files.

### Wire, client and bot

No wire change: the payment record is not on the wire. The enumerator already offers every candidate as its own move for a one-permanent sacrifice (`sacrificePayments`, N = 1), so a bot casting Fling already chooses which creature to throw. A variable clause keeps ADR 0100's "zero plus up to three counts, cheapest fuel first".

### Cards

- **Fling, Kazuul's Fury // Kazuul's Cliffs, Momentous Fall, Tend the Pests: Full**, each verified against its oracle text and rulings. Kazuul's Fury is a front face: its land back is already in `mdfc_lands.go`, so the face gets its own file in the shape of `agadeems_awakening.go`. Tend the Pests creates `PestToken`, which exists.
- **Corpse Cobble: Full** (owner decision 5 of ADR 0100, closed by this record). Its flashback still pays the additional cost (2021-09-24 ruling), and that path already works.
- **Extus, Oriq Overlord:** checked in the PR. It lands only if its magecraft on a copy and its Avatar token's attack trigger are expressible; otherwise it moves to the row for that blocker, with the reason.
- The rest of the pool follows ADR 0106 owner decision 6, per [owner decision 2](#owner-decisions-2026-10-03): Thud, Eldritch Evolution, Neoform, Carrion, Life's Legacy and the rest of the 34 spells that read their sacrificed permanent.

### Tests

- Fling: an anthem's bonus and +1/+1 counters on the sacrificed creature count, and a −1 power creature deals 0. Nobody can respond between the choice and the sacrifice (the 2019-10-04 ruling), so the power is the one it had as the cost was paid.
- Momentous Fall reads both power and toughness from the same record.
- Corpse Cobble with zero, one and three creatures; with a −2 power creature among them; and cast with flashback.
- Copies: a copied Tend the Pests makes the original's number of Pests, and a copied Vicious Betrayal now reads the original's count.
- A sacrificed token and a sacrificed commander are both read.
- The activated path: Greater Good and Jarad read the record, and a hand-built item with `Sacrificed: 1` and no refs still finds its permanent through the fallback.
- A snapshot round trip with Fling on the stack.

### Registry

`variable-sacrifice-cast-cost` goes to **Implemented**. Its summary gains "and a spell can read the permanents it sacrificed, like Fling's power". `Missing` is emptied, Corpse Cobble leaves `Waiting`, Extus moves as above, `Rules` gains 608.2h, 400.7j and 707.10, `Issue` becomes 2072, and `Examples` gains Fling and Corpse Cobble.

---

## 2. Annihilator (#2073)

### What exists, what is missing

- **Nothing for annihilator.** It is not in `canonicalKeywords` (`game/keywords.go`), so the deck importer drops Scryfall's "Annihilator", and no trigger exists.
- **The models exist.** Prowess and evolve (`game/prowess.go`, `game/evolve.go`) are canonical tokens. `keywordTriggersFor` hands `TriggersForCard` one engine `TriggeredAbility` per token, with a keyed body, so a printed, token-carried or layer-6 granted instance works with no catalog entry. Toxic (`game/infect_wither_toxic.go`) is the numbered precedent: the family key `toxic`, tokens `toxic N` minted by `CanonicalToxicToken`, and the importer's oracle-line scan supplies the number Scryfall's `keywords` array leaves out.
- **The sacrifice exists.** `PermanentsPickedThenForEffect` with min = max = N, then `SacrificeAllThenForEffect`, is Lotus Field's "sacrifice two lands": one choice, one simultaneous exit, with CR 903.9 commander answers handled on the way.
- **The defending player exists.** `DefendingPlayerForAttackerForEffect` reads CR 508.5 for an attacker, including one whose planeswalker or battle has left combat (#1364).

### The rules

- **CR 702.86a:** "Annihilator is a triggered ability. 'Annihilator N' means 'Whenever this creature attacks, defending player sacrifices N permanents.'"
- **CR 702.86b:** "If a creature has multiple instances of annihilator, each triggers separately."
- **CR 508.3a:** "Whenever [a creature] attacks" triggers when it is declared as an attacker, and not when it is put onto the battlefield attacking.
- **CR 508.5 / 508.5a:** the defending player is the player the creature is attacking, the controller of the planeswalker it is attacking, or the protector of the battle. If it is no longer attacking, it is the one it was attacking "before it was removed from combat". In multiplayer it is determined per creature.
- **CR 701.21a:** a player sacrifices only permanents they control. Told to sacrifice four with three, they sacrifice three.
- Rulings (2010-06-15, repeated on every Eldrazi): the trigger resolves in the declare attackers step and the permanents are sacrificed before blockers are declared. A planeswalker being attacked may be sacrificed, and the attacker keeps attacking and deals no combat damage if unblocked. Ulamog, the Defiler (2024-06-07): use the +1/+1 counters on it "at the time its annihilator ability resolves".

### Decision

1. **The token.** `KeywordAnnihilator = "annihilator"` joins `canonicalKeywords` as a family key, exactly like toxic: the tokens are `annihilator N`, minted by `CanonicalAnnihilatorToken`, and `CanonicalKeywords` refuses a bare `annihilator`. It is **cumulative** (`KeywordIsCumulative`, CR 702.86b), so `AppendKeywordAbility` keeps a granted `annihilator 2` beside a printed `annihilator 4`.
2. **The importer.** `deck.printedKeywordsForFace` treats "Annihilator" as it treats "Toxic": the array marks it wanted and the oracle-line scan supplies the number ("Annihilator 4"). A card whose lines name no number stamps nothing, which errs weaker. Ulamog, the Defiler's Scryfall array has no "Annihilator", so the importer never stamps it.
3. **The trigger.** `keywordTriggersFor` returns one annihilator trigger per token, after prowess and evolve. It watches `EventAttack` for its own source declared as an attacker (CR 508.3a; the same predicate `ThisAttacked` uses card-side, so a creature put onto the battlefield attacking does not trigger). `Build` makes a keyed item, body `annihilator/sacrifice`, with `Params.Amount = N` and `Params.Player` = the defending player at the time it triggered.
4. **The resolution.** The body reads the defending player again: if the source is still the same object and still attacking, `DefendingPlayerForAttackerForEffect`; otherwise the recorded player (CR 508.5's "before it was removed from combat"). That player chooses min(N, permanents they control) permanents in one prompt, and they are sacrificed as one simultaneous exit. A player who has left the game is skipped (CR 800.4a). The source leaving the battlefield does not stop the ability: it has no "if" clause.
5. **Several instances.** Each instance is its own trigger (CR 702.86b). They are not marked `Commutes`: the attacking player orders them (CR 603.3b), because each sacrifice's dies triggers land between them. Two instances on one creature share a label, so the existing same-source, same-label rule skips a prompt that means nothing.
6. **Ulamog, the Defiler.** "Ulamog has annihilator X" has no fixed N, so it is not a token. Its catalog file declares a triggered row through `effects.AnnihilatorCounted(label, count)`, which uses the same `annihilator/sacrifice` body with the amount read at resolution: the +1/+1 counters on Ulamog, or on its last-known information if it has left (CR 608.2h).
7. **The Eldrazi shuffle.** `effects.WhenThisIsPutIntoAGraveyardFromAnywhere`, the library-mill helper's shape widened to every source zone (battlefield, hand, library, stack, exile), scoped to the graveyard and over `finaleShuffleGraveyardIntoLibrary`. "Its owner shuffles" is the owner of the card, which is who the graveyard belongs to.

### Snapshot impact

A new keyed body, `annihilator/sacrifice`: an on-disk identity, never renamed or reused. A binary from before this change refuses a restore point naming it (`ErrUnknownEffectKey`), which is the rollback case. No shape change: `Params.Player` and `Params.Amount` already exist. While the defending player is choosing, the table holds the same pick prompt Lotus Field's does, with the same restore-point class. A new corpus board, `annihilator_trigger_pending.json`.

### Wire, client and bot

The token reaches the card view as `annihilator 4`, and the client's keyword badge row shows its three-letter text badge (no icon, like toxic). The defending player's choice is the existing pick dialog. The enumerator already answers Lotus Field's choose-two prompt; a choose-four is the same prompt kind, so the legal-move list needs no change. The tests check that the move it offers is one set ordered cheapest first (ADR 0020 addendum §15), not every combination. The attack heuristic does not learn to value annihilator in this PR.

### Cards

- **Kozilek, Butcher of Truth and Ulamog, the Infinite Gyre: Full.** Cast trigger (Kozilek, the Great Distortion's shape; the Gyre's "destroy target permanent"), indestructible for the Gyre, the token, and the shuffle trigger.
- **Ulamog, the Defiler: Full.** Cast trigger (Peer into the Abyss's half, rounded up, on a target opponent), `WardSacrificeN(2)`, entry counters equal to the greatest mana value in exile, and `AnnihilatorCounted`.
- Creatures whose only text is annihilator and other canonical keywords need no card file (Ulamog's Crusher). The rest of the pool follows ADR 0106 owner decision 6, per [owner decision 2](#owner-decisions-2026-10-03): Artisan of Kozilek, Pathrazer of Ulamog, It That Betrays, Eldrazi Conscription and the others.

### Tests

- One trigger per instance; a granted `annihilator 2` on a printed `annihilator 4` triggers twice.
- No trigger for a creature put onto the battlefield attacking.
- Four players, three attackers with annihilator at three different players: each trigger's defending player is its own attacker's.
- The defending player has fewer than N permanents; sacrifices a planeswalker that is being attacked; or loses the game first.
- The attacker is removed from combat, or leaves the battlefield, before the trigger resolves.
- Ulamog, the Defiler with a +1/+1 counter added in response.
- Kozilek milled, discarded, killed and countered: the graveyard is shuffled in each case.
- A snapshot round trip with the trigger on the stack and with the pick open.

### Registry

A new keyword row: `annihilator`, **Implemented**, `Rules` 702.86, 508.3a, 508.5, `Keywords` `[game.KeywordAnnihilator]`, `Probe` `hasKeyword(game.KeywordAnnihilator + " ")`, `Printed` `printedLine("Annihilator")`, `Issue` 2073, this ADR.

---

## 3. Statics that set or change a maximum hand size (#2074)

### What exists, what is missing

- **One shape exists.** `EffectiveMaxHandSizeLocked` (`game/effect_hooks.go`, #338) returns `NoMaxHandSize` if the player's own `Player.MaxHandSize` is `NoMaxHandSize`, or if they control a permanent whose catalog entry sets `Spec.NoMaxHandSize` (with its designation gate, `NoMaxHandSizeWhen`). Otherwise it returns `Player.MaxHandSize`. Nothing reads an opponent's permanent, nothing sets a number, nothing modifies one, and nothing is ordered.
- **The player-level grant has no timestamp.** `SetMaxHandSizeForEffect` writes `Player.MaxHandSize` for Finale of Revelation and Sea Gate Restoration ("for the rest of the game"), and the sandbox `set_max_hand_size` action writes the same field. The read checks it first, so it always wins.
- **The consumers are right already.** The cleanup discard (`populateDiscardPendingLocked`, `game/game.go`) asks for the ACTIVE player's effective maximum only, and the player view's `max_hand_size` is the same call. Both treat −1 as "no maximum".
- **Timestamps exist.** `Card.layerTimestamp()` is the CR 613.7 timestamp the layer engine sorts by.

### The rules

- **CR 402.2:** "Each player has a maximum hand size, which is normally seven cards."
- **CR 514.1:** "if the active player's hand contains more cards than their maximum hand size … they discard enough cards to reduce their hand size to that number." Only the active player, against their own maximum. The Jin-Gitaxias ruling (2017-11-17): the maximum "isn't checked at any time other than their own cleanup step", and Jin-Gitaxias "doesn't affect the maximum hand size of its controller".
- **CR 613.11:** effects that modify a player's maximum hand size "are applied after all other continuous effects", and "in timestamp order". The Null Profusion ruling (2009-10-01) gives the example: Spellbook, then Null Profusion, is a maximum of two; the other order is no maximum.
- **CR 613.7a / 613.7b:** a static ability's effect has its object's timestamp; a resolved spell's effect has the timestamp of its creation.
- **CR 107.1b:** a calculation uses a negative value if it needs to, and a result that "would determine the result of an effect" is zero if negative. So Jin-Gitaxias twice is 7 − 7 − 7 = −7, and that player discards their whole hand. The Jin-Gitaxias ruling: alone, it makes a maximum of zero.
- **CR 102.3:** opponents are all players not on your team. In free-for-all Commander that is every other player.

### Decision

1. **The declaration.** `Spec.HandSize []game.HandSizeStatic`, a new `Spec` slot (the four edits of docs/adding-cards.md "Adding a `Spec` slot"). `HandSizeStatic{Players, Kind, N, When}`:
   - `Players`: `HandSizeYou`, `HandSizeEachOpponent` or `HandSizeEachPlayer`, relative to the permanent's controller.
   - `Kind`: `HandSizeNoMaximum`, `HandSizeSet` (to N ≥ 0) or `HandSizeModify` (by N ≠ 0).
   - `When`: the designation gate, as `NoMaxHandSizeWhen` has now.

   `Spec.NoMaxHandSize` stays as the card-side shorthand for eight cards; `buildDef` folds it into the list as `{HandSizeYou, HandSizeNoMaximum, When: NoMaxHandSizeWhen}`. `Register` refuses a `Set` with N < 0 and a `Modify` with N = 0. `game.CatalogNoMaxHandSize` becomes `game.CatalogHandSize(key) []HandSizeStatic`.
2. **The fold.** `EffectiveMaxHandSizeLocked(p)` collects every entry that applies to `p`: each battlefield permanent's statics, read through `CatalogAbilityKey` (so a permanent that has lost its abilities gives nothing, CR 613.1f) with its gate, at the permanent's `layerTimestamp()`; and the player's own grant, when `Player.MaxHandSize` is not the default, at `Player.MaxHandSizeAt`. It sorts them by timestamp, with the layer engine's tie-break. It folds from 7: `NoMaximum` makes it unbounded, `Set` makes it N, and `Modify` adds N to a number and leaves "unbounded" unbounded. Intermediate values are not clamped (CR 107.1b). The result is `NoMaxHandSize` or max(0, value), so the −1 sentinel can never be produced by arithmetic.
3. **The player grant's timestamp.** `Player.MaxHandSizeAt int64` (`json:"maxHandSizeAt,omitempty"`), stamped by `SetMaxHandSizeForEffect` and by the sandbox action from the same clock as `EnteredBattlefieldAt`. Finale of Revelation's grant then sorts by when it resolved (CR 613.7b), so a Null Profusion that enters after it sets two. A restore point written before this field has no stamp, so its grant sorts first. That changes an answer only for a player who has a Finale grant and controls, or is the opponent of, a set or reduce permanent, which no known restore point holds.
4. **Which player discards.** Unchanged: the active player, against their own effective maximum (CR 514.1). Jin-Gitaxias's controller is never reduced.

### Snapshot impact

`players[].maxHandSizeAt` is additive within v7, recorded with `-update-shape`. The `Spec` slot is catalog data and is never serialised. Nothing new is reachable from `Game` that holds a func, so the closure ratchet does not move. A new corpus board, `max_hand_size_grant.json`: a player with a stamped Finale grant.

### Wire, client and bot

No protocol change: `max_hand_size` is still the effective value, −1 or a number from 0 up. The client shows it only in the discard prompt today; the seat panel also shows a changed maximum as a badge ([owner decision 1](#owner-decisions-2026-10-03)). The bot answers the cleanup discard prompt as it does now.

### Cards

- **Jin-Gitaxias, Core Augur: Full.** Flash, the end-step draw seven, and `{HandSizeEachOpponent, Modify, −7}`.
- **Null Profusion: Full.** "Skip your draw step" (`skip_draw_step.go`), "whenever you play a card, draw a card" (a land played or a spell cast, never a copy: the 2007-02-01 ruling), and `{HandSizeYou, Set, 2}`. The PR verifies that the play-a-card trigger exists without Prosper's from-exile filter; if it doesn't, the PR adds it.
- **Price of Knowledge: Full.** `{HandSizeEachPlayer, NoMaximum}` and the each-opponent upkeep damage equal to that player's hand size, counted at resolution (2013-10-17 ruling).
- The rest of the pool follows ADR 0106 owner decision 6, per [owner decision 2](#owner-decisions-2026-10-03): Gnat Miser, Locust Miser, Cursed Rack (a chosen opponent, set to four), Anvil of Bogardan and the others.

### Tests

- The Null Profusion ruling in both orders, with Spellbook.
- Jin-Gitaxias: each opponent at 0, the controller at 7; two Jin-Gitaxias give −7, which the view reports as 0 and the cleanup reads as "discard everything".
- Jin-Gitaxias then Reliquary Tower is no maximum; Reliquary Tower then Jin-Gitaxias is also no maximum.
- Price of Knowledge lifts every player's maximum, including an opponent under Jin-Gitaxias, in either order.
- Finale of Revelation's grant, then a Null Profusion: two.
- A Null Profusion that has lost its abilities gives nothing.
- A snapshot round trip with a stamped grant.

### Registry

A new seam row: `max-hand-size-statics`, "Maximum hand size", **Implemented**, `Rules` 402.2, 514.1, 613.11, `Issue` 2074, this ADR, `Examples` Jin-Gitaxias, Core Augur, Null Profusion and Price of Knowledge.

---

## 4. Undying and persist (#2075)

### What exists, what is missing

- **Neither keyword exists.** `persist.go` is the sorcery Persist. Murderous Redcap ships with the caveat "Persist is not implemented".
- **The leaves-the-battlefield harvest reads only the catalog.** `harvestLTB` (`game/triggers.go`) takes the triggers from `TriggersForKey(oracle, source)` and returns early when the key is empty. `keywordTriggersFor` is not asked, so a keyword trigger on a dying permanent cannot fire, and a token with no catalog key fires nothing at all.
- **Last-known counters exist.** `snapshotLKILocked` writes `lastKnownCounters` before every battlefield exit, and `harvestLTB` deletes it only after the harvest, so a trigger's `AppliesTo` can read what the permanent had. `PermanentInfo.Counters` keeps the same counters for the rest of the turn.
- **Return with counters exists.** `ReturnFromGraveyardWithCountersForEffect` puts the counters on the entry event, so a CR 614 counter replacement sees them (Perennation, Makeshift Mannequin). `returnThisCreatureFromGraveyard` (`duration_grants.go`) is the nearest body, but it does not check that the card in the graveyard is still the same object.
- **SBA 704.5q exists** (`game/mutations.go`).

### The rules

- **CR 702.93a:** "'Undying' means 'When this permanent is put into a graveyard from the battlefield, if it had no +1/+1 counters on it, return it to the battlefield under its owner's control with a +1/+1 counter on it.'"
- **CR 702.79a:** persist is the same with -1/-1 counters.
- **CR 603.10a:** leaves-the-battlefield abilities look back in time: whether the permanent had the ability, and what counters it had, is read as it last existed on the battlefield. The persist rulings: a creature with +1/+1 counters that gets enough -1/-1 counters to die still had -1/-1 counters "at that point", so persist doesn't trigger.
- **CR 603.4:** the intervening "if" is checked when the event occurs and again on resolution. Here both checks read the same last-known information, so the second can't fail.
- **CR 603.3a:** the trigger is controlled by whoever controlled the permanent when it left. The card returns under its OWNER's control.
- **CR 400.7e:** an ability that triggers on a zone change "can find the new object that it became in the zone it moved to when the ability triggered". A card that has left the graveyard since is a new object, and the rulings say it won't be returned.
- **CR 113.2c:** "If an object has multiple instances of the same ability, each instance functions independently." The Redcap ruling: each triggers, and once one has returned the card the rest do nothing.
- **CR 111.7 / 704.5d:** a token in the graveyard ceases to exist. The ability triggers, but there is nothing to return (Redcap ruling, 2013-06-07).
- **CR 122.6:** counters an object is given as it enters count as being put on it, so Hardened Scales and Vizier of Remedies apply to the returning creature.
- **CR 704.5q:** if a permanent has both +1/+1 and -1/-1 counters, N of each are removed. A creature that came back with undying's +1/+1 counter and then got a -1/-1 counter has neither, so undying can return it again. This is the Mikaeus, the Unhallowed and Triskelion loop, and the persist ruling (2024-09-20) says the same of persist.

### Options

- **A. Engine keyword tokens, like prowess and evolve (chosen).** `undying` and `persist` join `canonicalKeywords`. The leaves-the-battlefield harvest derives one trigger per token from the permanent's LAST-KNOWN ability list. A printed instance (stamped by the importer from Scryfall's array, no catalog entry needed), a token template's and a layer-6 grant (Mikaeus, the Unhallowed; Cauldron Haze; Rhys, the Evermore) all work. A Clone that copied a persist creature has the token in its last-known list (layer 1), so it returns, as itself, and copies again.
- **B. A catalog constructor, `effects.Persist()`.** Every card needs a file, and the 14 cards that grant one of the two keywords reach nothing. It is less faithful to how the cards are printed and granted, for the reason ADR 0106 §3 gives for evolve.

### Decision (A)

1. **The tokens.** `KeywordUndying = "undying"` and `KeywordPersist = "persist"` join `canonicalKeywords`, both cumulative (CR 113.2c), so a granted instance on a printed one is two triggers.
2. **The harvest.** `harvestLTB` asks `ltbKeywordTriggersFor(lki)` for the keyword triggers in the last-known characteristic's ability list, before the empty-key early return, and appends the catalog's triggers when there is a key. It reads the LKI list, never the card, so a creature that died having lost all abilities (CR 613.1f) has none, and one that died wearing a grant has it (CR 603.10a).
3. **The condition.** `AppliesTo` holds when the event put the card into a graveyard (`NewZone == ZoneGraveyard`; a creature exiled instead by Rest in Peace triggers nothing) and `lastKnownCounters[card]` has no `+1/+1` counters (undying) or no `-1/-1` counters (persist). The permanent need not be a creature (Redcap ruling: persist works on a permanent that stopped being one).
4. **The item.** A keyed item, body `undying/return` or `persist/return`, built for the LKI controller (CR 603.3a). Its `SourceObject` is the card's new graveyard object, the object CR 400.7e lets it find.
5. **The resolution.** The body re-reads the condition off `PermanentInfo.Counters` for the departed object (CR 603.4; the same answer). Then, if the card is in a graveyard and its `ObjectEpoch` still matches `SourceObject`, it returns the card under its owner's control with one counter of the keyword's kind on the entry event. Otherwise it does nothing, and `ErrCardNotFound` is swallowed, so a token or a moved card is not an `EventEffectError`.
6. **Ordering.** The triggers are not marked `Commutes`. Several creatures returning in different orders get different timestamps and different entry triggers, so CR 603.3b's choice is a real one. Two instances on one creature share a source and a label, so the existing rule skips that prompt.
7. **Commanders.** A commander with persist that dies triggers. If its owner moves it to the command zone (CR 903.9a), the graveyard object is gone and the trigger does nothing. The engine's existing commander answers decide which happens; this seam does not change them.

### Snapshot impact

Two new keyed bodies, `undying/return` and `persist/return`: on-disk identities, refused by an older binary (the rollback case). No shape change. A new corpus board, `persist_trigger_pending.json`.

### Wire, client and bot

The tokens reach the card view, and the badge row shows the three-letter text fallback. No prompt is added: the return has no choice. No legal-move change. Teaching the bot's sacrifice-fuel order to prefer a persist creature with no -1/-1 counter is out of scope.

### Cards

- **Gleeful Arsonist: Full.** The opponent-casts-a-noncreature-spell trigger is Kambal, Consul of Allocation's shape; the damage is its power at resolution, or its last-known power (2024-09-20 ruling). Undying is `PrintedKeywords`.
- **Persistent Constrictor: Full.** At each opponent's upkeep, that player loses 1 life and up to one target creature they control gets a -1/-1 counter. Per the 2024-09-20 ruling, an illegal target means no life is lost either. Persist is `PrintedKeywords`.
- **Murderous Redcap: Caveats → Full.** The caveat goes, and `PrintedKeywords` gains `persist`.
- Creatures whose only text is undying or persist and other canonical keywords need no file (Young Wolf, Butcher Ghoul, Safehold Elite). The rest of the pool follows ADR 0106 owner decision 6, per [owner decision 2](#owner-decisions-2026-10-03): Kitchen Finks, Glen Elendra Archmage, Strangleroot Geist, Geralf's Messenger, Mikaeus, the Unhallowed, Cauldron Haze and the others.

### Tests

- Undying returns a creature with a +1/+1 counter; persist with a -1/-1 counter; neither triggers when the creature had that counter.
- 704.5q: an undying creature that came back and then got a -1/-1 counter has no counters, dies again and returns again. A persist creature with a +1/+1 counter that dies to -1/-1 counters does not return (the ruling).
- A token with persist triggers and returns nothing, with no `EventEffectError`.
- A nontoken Clone copying Kitchen Finks returns as a Clone and chooses again.
- The card is exiled from the graveyard in response: nothing returns. It is exiled and put back: nothing returns (CR 400.7).
- A stolen Redcap returns under its owner's control; the trigger was the thief's.
- Hardened Scales: undying returns it with two +1/+1 counters.
- Two instances: the second does nothing.
- A board wipe with persist creatures on two sides: APNAP order.
- A snapshot round trip with a persist trigger on the stack.

### Registry

Two new keyword rows, `undying` (Rules 702.93) and `persist` (Rules 702.79), both **Implemented**, both with 603.10a and 400.7e, `Keywords`, `Probe` `hasKeyword(…)`, `Printed` `printedKeyword(…)`, `Issue` 2075, this ADR. Murderous Redcap's `Caveats` entry goes.

---

## Delivery

One PR per seam. Each lands its engine change, its registry rows, its corpus board and its cards together, and each closes its issue.

1. **#2072, the sacrificed-objects record.** `PaidCost.SacrificedObjects`, the three fill sites, the two copy paths (with the `Sacrificed` copy fix), the readers, the `b17PermanentSacrificedToPay` migration, Fling, Kazuul's Fury, Momentous Fall, Tend the Pests and Corpse Cobble. The pointer line in ADR 0100.
2. **#2074, maximum hand size.** `HandSizeStatic`, the fold, `Player.MaxHandSizeAt`, Jin-Gitaxias, Null Profusion and Price of Knowledge.
3. **#2073, annihilator.** The token, the importer, the trigger and its body, `AnnihilatorCounted`, the from-anywhere shuffle trigger, Kozilek, both Ulamogs.
4. **#2075, undying and persist.** The tokens, the harvest change, the two bodies, Gleeful Arsonist, Persistent Constrictor, Murderous Redcap.

PRs 1 and 2 touch nothing the others touch, so they can go in parallel with everything. PRs 3 and 4 both add to `canonicalKeywords`, `keywords.go`'s cumulative list and the registry, so whichever lands second merges `develop` in first. Each PR follows AGENTS.md §7: oracle fixtures for its own cards only, `go test ./internal/roadmap/ -update` for the docs, and every card it skips goes on its row's `Waiting` list with the reason.

## Consequences

- A payment record now names every permanent its sacrifice took. Any new "the sacrificed …" reader uses `ctx.SacrificedPermanents()`, never the event log.
- Annihilator, undying and persist are the third, fourth and fifth keywords derived from the ability list. The leaves-the-battlefield harvest now reads keyword triggers too, so a later dies keyword (modular's second half, for one) has a place to go.
- A maximum hand size is a timestamp-ordered fold, not a flag. A future "your maximum hand size is increased by one" is one more `HandSizeStatic`.
- Spell copies now carry the sacrifice count, which changes a copied Vicious Betrayal, Devouring Greed and Devouring Rage from zero to the original's count (CR 707.10).

## Out of scope

- Phyrexian Obliterator's "that many permanents" is still asked as N one-at-a-time prompts (`b17PlayerSacrificesN`). §2 uses one choice and one simultaneous exit. Moving the older helpers onto §2's shape is a separate change.
- An alternative cost's sacrificed permanents (§1 decision 1), and a permanent that reads what the spell that became it sacrificed (CR 400.7d). No printed card in either pool needs them.
- Emerge, devour and the other costs that sacrifice and read a creature as part of a keyword. Devour has its own row.
- Teaching the attack heuristic to value annihilator, or the sacrifice-fuel order to value persist and undying.

---

## Owner decisions (2026-10-03)

1. **Showing a changed maximum hand size (§3): yes.** The seat panel shows a small badge when a player's effective maximum is not seven ("Hand max 0", "No hand max"), from the existing `max_hand_size`. No protocol change. Rejected: no client change.
2. **How many cards each PR lands: the whole pool.** ADR 0106 owner decision 6 applies as before: each seam PR also lands every other catalog-pool card that the seam alone unblocks, each verified against its full oracle text; anything that needs more goes on a `Waiting` list with the reason. A seam may split into a seam PR plus pool PRs. Rejected: named cards only, the rest in one batch after the four seams.

---

## Amendment 2026-10-07 — "Discard X cards" as a cost, and a free play of what was exiled (#2527)

**Why it lands here.** §1 is this ADR's variable-cost-component section, and the issue names "Discard X cards" as the discard twin of the variable sacrifice. Variable sacrifice (`SacrificeX`) and variable tap (`TapXUntapped`) already exist, from [ADR 0100](0100-delve-either-or-and-variable-sacrifice-costs.md) §3 and #1421, with their guards in [ADR 0109](0109-rule-gates-land-types-mana-and-cost-components.md) §9. This amendment adds the third owner of the same shape and changes no earlier decision.

### What exists, what is missing

- **X can already come from a cost component.** `AbilityCost.DemandsX` is true for an `{X}` in the mana component, for `SacrificeCountFromX` and for `TapOthersCountFromX`. The activator announces X at CR 602.2b, the engine locks it onto `StackItem.XValue`, and the effect reads it with `ctx.X()`.
- **A discard component exists, with a fixed count.** `game.DiscardCost` (`discard_cost.go`) has `N`, a `Match` predicate, `Random` and `Hand`. `validateDiscardCostLocked` demands exactly `N` distinct matching cards in the activator's hand, and the payer moves them through the one discard door with `DiscardCauseCost`. Nothing lets the count be the announced X, so Gix's "Discard X cards" could be written only as a fixed number (a different card) or not at all (a free one).
- **The free play exists.** `ExileTopWithPermission` exiles the top N of a library and grants a `game.CastPermission`; `Cost: "{0}"` is "without paying its mana cost" (Urza, Lord High Artificer, cascade). `WhileExiled` makes the grant last as long as the card stays in exile.

### The rules

- **CR 107.3a / 602.2b:** X is announced as part of activating, before costs are paid, and a cost that mentions X uses that value. A cost of "X cards" at X = 0 is paid by discarding none (CR 118.3: the whole of an empty payment is paid).
- **CR 601.2h (via 602.2b):** the discards are paid with the ability on the stack, so a discard payoff triggers above it and resolves first.
- **CR 118.9a:** casting "without paying its mana cost" still owes additional costs.
- **CR 608.2g / Gix's ruling (corrected 2026-12-27, #9256):** the text names no duration, so the lands are played and the spells cast as the ability resolves, or not at all. This entry first said the permission lasts for as long as the card stays in exile, which was wrong: see [the 2026-12-27 amendment](#amendment-2026-12-27--gixs-cards-are-played-as-the-ability-resolves-9256).

### Decision

1. **The component.** `DiscardCost.CountFromX bool`, with `DiscardCountFromX(*DiscardCost)` beside `DiscardsHand`. `N` is 0 and is never read. `Match` still narrows the cards ("X creature cards"). `Random` and `Hand` are refused beside it. Built with `effects.DiscardX(label, match...)`.
2. **The announcement.** `AbilityCost.DemandsX` is also true for `DiscardCountFromX`. `validateDiscardCostLocked` takes the announced X and, for a `CountFromX` clause, demands exactly that many ids, each distinct, in the activator's own hand and matching. `XSlots` is not widened: the X buys cards, not generic mana, so the mana cost is the printed one whatever X is. A mana ability passes 0 and `Register` refuses the component there (CR 605.3b: no stack item to carry X).
3. **Boot-time guards** (`effects.Register`): one announced X cannot pay two clauses, so `{X}` in the mana cost, a sacrifice-X clause or a tap-X clause beside "Discard X cards" panics. So does another component that spends a card out of the hand (discard this, put a card from the hand on top, exile a card from the hand): no printed cost combines them, and the enumerator's ladder assumes it.
4. **The wire.** `ActivatedAbilityView.DiscardCostCountFromX` (`discard_cost_count_from_x`), public. `discard_cost_n` is absent, `demands_x` is set, and `discard_cost_options` is the controller's hand as before (controller-only, #1369). The picks come back as `discard_ids` and their number is `x_value`. The client always opens its discard picker (any number of the offered cards, none included, with the confirm naming how many) and skips the X stepper, exactly as it does for "Sacrifice X".
5. **The bot.** No new prompt: the cost is part of the activation's params. The enumerator offers a ladder, `variableDiscardPayments`: the cheapest 1, 2 and 3 cards by the seat's own opinion (`cheapestFuelFirst`), capped by `maxEnumeratedVariableCounts`. The floor is `enumeratedXFloor`, so a card that declares `XMatters` is never offered at the X = 0 no-op (#810), and an empty hand offers nothing (#544). Every move carries `x_value` equal to the cards named. The ladder shares the sacrifice loop through `sacrificeDiscardPairs` rather than nesting a second loop. The heuristic already prices `discard_ids` (`discardsCost`), so it weighs the cards it would throw away against `ActivateBase`.
6. **The free play.** `ExileTopWithPermission.Free` sets `Cost: "{0}"` on the grant. Gix passed `Free` and `WhileExiled` until 2026-12-27; now it offers the cards as the ability resolves (see the amendment of that date). A card is exiled "this way" only if it reached exile, so a commander that takes the command zone (CR 903.9) is not offered; the offer is made from the exile's continuation.

### Cards

- **Gix, Yawgmoth Praetor: Full** (its caveat is gone). It was stronger than printed until 2026-12-27, when the late plays were removed (#9256). `XMatters` is set: everything the ability does scales with X.
- The Commander-legal pool printing "Discard X cards" or a similar variable discard as an activation cost is this card alone, counted from the local Scryfall dump on 2026-10-07 (the three other matches discard as a trigger, not a cost).

### Tests

The engine contract is pinned in `cards/effects/gix_discard_x_test.go` (count must equal X in both directions, repeats and foreign cards refused with nothing paid, X = 0, a short library, the free play of a spell and a land with strict payment (as the ability resolves, since 2026-12-27), the boot-time guards), the ladder in `legal/discard_x_cost_test.go` and the wire in `protocol/discard_x_view_test.go`.

### Snapshot impact

None. `DiscardCost` is catalog data, not game state, and the announced X rides `StackItem.XValue`, which already exists.

### Out of scope

- "Discard X cards" as a cast's additional cost or as a mana ability's cost (no printed card). `Register` refuses the mana-ability form; the additional-cost form has no constructor.
- Teaching the heuristic what a good X is for Gix. It prices the discards and the activation base like any other cost-paying move.

---

## Amendment 2026-10-07 (second) — "Discard a card with mana value X" as a cost (#2190)

**Why it lands here.** Kozilek, the Great Distortion is on the Sami Whammy deck request (S58). Its second ability needs the one thing the previous amendment's component cannot say: a discard whose CARD is constrained by the same number the target is. This is the same family (a discard component that feeds the announced X), so it lands beside "Discard X cards" and changes no earlier decision.

### What exists, what is missing

- **The target bound exists.** `TargetSpec.ManaValueEqualsX` ("with mana value X", #1723) is bound at announce from the activation's X and re-checked from `StackItem.XValue` as the ability resolves (CR 608.2b). Lazav, the Multifarious and Helios One use it with an `{X}` or an energy X.
- **The discard exists, with no say about the card.** `DiscardCost.Match` is a predicate on one card, and X is not an input to it. Nothing lets the discarded card's mana value be the announced X, and X is not paid for here: there is no `{X}`, no count, no energy.
- **A stack spell's mana value was read without its X.** `boundStatValue` took `Card.ParsedManaValue`, which counts {X} as zero, so a clause bounding a spell on the stack by mana value would have judged a Fireball cast for X=3 as mana value 1.

### The rules

- **CR 602.2b:** the choices an activation makes are made as it is activated, before costs are paid. Kozilek's text mentions X in the cost and in the target, and the two are one X because they are one ability's. The engine models that one number as the activation's announced X (the slot every other X cost uses), chosen by picking the card. This is a modelling choice, not a quoted rule: no rule text here says how a bare "X" in a cost with no `{X}` symbol is chosen.
- **CR 202.3e:** a spell on the stack has the mana value its announced X gives it; anywhere else {X} is zero. The discarded card is in a hand, so its {X} is zero.
- **CR 118.3 / 602.2b:** a cost is paid in full or not at all, and a refused activation pays nothing.

### Decision

1. **The component.** `DiscardCost.ManaValueX bool` with `DiscardManaValueX(*DiscardCost)`. `N` is 1. `Match`, `Random`, `Hand` and `CountFromX` are refused beside it. Built with `effects.DiscardCardWithManaValueX(label)`.
2. **The announcement.** `AbilityCost.DemandsX` is also true for it. `validateDiscardCostLocked` demands one hand card whose `ParsedManaValue` equals the announced X; a card whose cost cannot be read (a joined split-card cost) does not match, so it cannot pay. `XSlots` is not widened, so the ability's mana component, if it ever had one, is the printed one.
3. **The target side.** No change to the clause: `TargetSpell(...).WithManaValueEqualsX()`. `boundStatValue` now reads `Game.ManaValueForEffect` (CR 202.3e), through a new `xBoundAdmitsIn(g, c)`; for a card in any other zone it is the same answer as before, so the existing clauses (Agadeem's Awakening, Lazav, Chthonian Nightmare, Helios One, The Mycosynth Gardens) are unchanged. The view's `mana_values` for a stack spell counts its X the same way.
4. **Boot-time guards** (`effects.Register`): one announced X cannot pay two clauses, so `{X}` in the mana cost, X energy, a sacrifice-X or tap-X clause beside it panics, as does another component that spends a card out of the hand. A mana ability cannot carry it (CR 605.3b).
5. **The wire.** `ActivatedAbilityView.DiscardCostManaValueX` (`discard_cost_mana_value_x`), public. `discard_cost_n` is 1, `demands_x` is set, and `discard_cost_options` is the controller's readable hand cards (controller-only, #1369). The client does not open the X stepper: the card picked is the announcement, so it sends that card's mana value as `x_value` and narrows the target clause by it. It reads the mana value off the printed cost the wire already carries (`discardedManaValue`), which now counts a monocoloured hybrid `{2/W}` as 2 as the engine does.
6. **The bot.** No new prompt. The enumerator offers one payment per distinct mana value in the hand (`manaValueDiscardPayments`), the card the seat would miss least (`cheapestFuelFirst`) standing for its value, because two cards of one value announce the same X and admit the same spells. The announcement's X is that value; the unbound target sets are judged against it by `TargetsWithinBoundForEffect`, so the move list holds only (card, spell) pairs the engine accepts (#544), and an empty stack or a hand with no matching value offers nothing.

### Cards

- **Kozilek, the Great Distortion: Full** (its caveat is gone).
- The Commander-legal pool printing this cost is this card alone, counted from the local Scryfall dump on 2026-10-07.

### Tests

The engine contract is `cards/effects/kozilek_discard_mana_value_test.go` (the counter, every disagreement between card, X and target refused with nothing paid, an X spell on the stack, X = 0, an unreadable cost, an empty stack, completeness, and the boot-time guards), the move list in `legal/discard_mana_value_cost_test.go`, the wire in `protocol/discard_mana_value_view_test.go` and the client's X in `client/src/lib/discardCostX.test.ts`.

### Snapshot impact

None. `DiscardCost` is catalog data and the announced X rides `StackItem.XValue`.

### Out of scope

- The form as a cast's additional cost or a mana ability's cost (no printed card).
- Teaching the heuristic when to spend a card to counter a spell. It prices the discard and the activation base like any other cost-paying move.

---

## Amendment 2026-10-08 — A maximum hand size changed by a spell, or for a while (#2108)

**Why it lands here.** §3 built the maximum hand size as a timestamp-ordered fold and said, in its consequences, that "a future 'your maximum hand size is increased by one' is one more `HandSizeStatic`". Its player-level half was deliberately one value (`Player.MaxHandSize`, stamped by `Player.MaxHandSizeAt`), enough for "no maximum for the rest of the game". This amendment adds the missing half without changing §3's fold or its battlefield declarations.

### What exists, what is missing

- **One player grant.** `SetMaxHandSizeForEffect` writes one number and one timestamp. A second write replaces the first, so it cannot hold a reduction, two reductions, or an effect with a duration.
- **Durations on a player already exist.** `PlayerStatic` (`player_statics.go`) is the slice of things a player has for a CR 611.2 duration, with a payload per kind, swept by `sweepPlayerStaticsLocked` through `durationExpiredLocked` and carried by the snapshot. It has eight payloads and none is a hand size.

### The rules

- **CR 402.2 / 613.11.** Effects that change a maximum hand size apply "in timestamp order", after all other continuous effects. **CR 613.7b**: a spell's or ability's effect takes the timestamp of its creation. **CR 611.2a / 611.2b**: it lasts for its stated duration ("for the rest of the game", "until your next turn").
- **Cleave (CR 702.148).** Inspired Idea's reduction is in square brackets, so the cleaved spell does not make it.

### Decision

1. **A ninth `PlayerStatic` payload.** `PlayerStatic.HandSize` is a `game.HandSizeGrant{Active, Kind, N, At}`: the same `HandSizeKind` vocabulary as §3 (no maximum, set, modify), the creation timestamp, and `Active` as the presence bit (the zero kind is "no maximum", so the zero value cannot mean "nothing"). The duration is the entry's own `Duration`.
2. **One writer.** `Game.GrantHandSizeForEffect(player, kind, n, label, source, duration)` refuses a Set below zero and a Modify by zero, the two declarations `Register` refuses. Any number of grants live at once.
3. **One reader.** `EffectiveMaxHandSizeLocked` gathers each live grant (testing `durationExpiredLocked` itself, not leaving it to the sweep) as an entry at `HandSize.At`, beside the player's single grant and the battlefield statics, and folds them in the same stable timestamp order. §3's tie-break is unchanged: the player's own grant, then the stored grants in the order made, then the battlefield.
4. **`SetMaxHandSizeForEffect` and the sandbox action are unchanged.** Finale of Revelation and Sea Gate Restoration keep their single "rest of the game" grant.

Rejected: a list on `Player` next to `MaxHandSize`. It would need its own sweep, clone and snapshot field and a second reading of `Duration`, which is the argument that put the cast ban, the life lock and the rest on `PlayerStatic`.

### Cards

- **Inspired Idea: Full.** Draw three; unless cleaved, a Modify of −3 for the rest of the game. Cleave `{3}{U}{U}` skips it.
- **Enter the Infinite: Full.** A no-maximum grant until the caster's next turn, then a draw of the library's size and a Brainstorm-style put-back of one card.

### Tests

`game/max_hand_size_grants_test.go` (the reader tests the duration with no sweep; grants stack; a clone owns its own list) and `cards/effects/max_hand_size_grants_test.go` (both cards, cleave, two Ideas, timestamp order against Null Profusion, the duration ending as the caster's turn begins, an empty library).

### Snapshot impact

Additive: `seats[].statics[].handSize.{active,kind,n,at}`, recorded in `snapshot_shape/v7.txt`. No new closure is reachable from `Game`. An older restore point has no such entry, which reads as none.

### Out of scope

- A grant that reaches another player or that a permanent's leaving ends: those are `HandSizeStatic`s on a permanent (§3).
- Showing a granted change in the seat badge: the badge already reads the effective maximum.

## Amendment 2026-10-08 — "Enters from a graveyard" triggers (#2135)

**Why it lands here.** §4 is the undying and persist section, and the issue was found landing it: a creature returned by undying is the first permanent a card text can name by where it came from. This amendment adds an event field and changes no earlier decision.

### What exists, what is missing

- **`EventCast` already says where a spell was cast from** (`OldZone`, S22). `EventZoneMove` says where a card moved from. `EventETB` named only the new permanent, so a trigger could not tell a creature returned from a graveyard (undying, persist, reanimation) from one that was cast.

### The rules

- **CR 603.6a:** an enters-the-battlefield ability triggers on the event of a permanent entering, and the event knows the zone the object came from (CR 400.7 makes it a new object, but the move is a single event).
- **CR 603.10a:** it looks at the event, not at the object afterwards, so the origin has to ride on the event.

### Decision

1. **Two fields on `game.Event`, `EnteredFrom` (zone kind) and `EnteredFromOwner` (the zone's owner), stamped on `EventETB`** by the two sites that emit it for a card that moved: `announceEntryLocked` (from `entryLanding.srcKind` / `srcOwner`, read where `landEntryLocked` takes the card out of its zone) and the sandbox `MoveCardByID`. A token and a spawned card come from no zone and leave both empty. They are new fields, not `OldZone` / `NewZone`: the layer listener and the turn tally key on the zones an event names, and an ETB carrying `OldZone` would be counted as a second zone move beside the `EventZoneMove` that already announces it (the snapshot corpus caught exactly that: an extra layer-version bump).
2. **`effects.EnteredFromAGraveyard` and `EnteredFromYourGraveyard`** are the two `When` conditions. "Your graveyard" compares `EnteredFromOwner` with the trigger source's controller. Both read the event only, so they compose with `Self` and `AllOf`.
3. **No new prompt, no wire change.** The fields are on the event log (additive, `omitempty`, recorded in `testdata/snapshot_shape/v7.txt`, no schema bump); the public log projection copies named fields and does not carry these.
4. **Bots.** Nothing to add: these are ordinary triggers, and the existing target prompts (Flayer's "any target", Pit-Dweller's "target opponent") already have enumerator coverage.

### Cards

- **Treacherous Pit-Dweller: Full.** The control change is indefinite (CR 611.2a) and pinned to the object that entered.
- **Flayer of the Hatebound: Full.** Triggers on itself or another creature entering from the controller's own graveyard; the entering creature is the damage source.
- **River Kelpie: Full.** Draws on any permanent entering from any graveyard, and on any spell cast from a graveyard (`EventCast.OldZone`).

### Tests

`cards/effects/enters_from_graveyard_test.go`: the event's origin after undying and after a sandbox move, each card's positive and negative case (a cast Pit-Dweller keeps its controller, a cast creature draws nothing, an opponent's graveyard does not trigger Flayer). Back-outs: dropping `EnteredFrom` fails four of them, dropping `EnteredFromOwner` fails two, dropping the sandbox stamp fails the sandbox test.

### Snapshot impact

Additive `entered_from` and `entered_from_owner` on the events inside the snapshot (and the triggers that carry one). A binary without them drops the keys and loses nothing it reads.

### Out of scope

- The evoke sacrifice's synthetic harvest event, which is not an entry.

---

## Amendment 2026-10-08 (third) — A searched-for card that enters with counters (#2098)

**Why it lands here.** §1's sacrifice pool made the sacrificed creature's mana value readable, and Neoform was the one card of that pool still held back, by its put-onto-the-battlefield clause. It is the same family as §1 (a card read off the payment, then fetched), and it changes no earlier decision.

### What exists, what is missing

- **Entry counters exist.** A token's `TokenEntryOptions.Counters` and a mana rider's counters are seeded on the entry event as `ReplacementEvent.EntersWithCounters` (#762). The settled map is applied through the CR 614 counter pipeline before `EventETB` fires, and a paused entry's resume reads it back off the event.
- **A search to the battlefield had no way to seed them.** `SearchLibrarySpec` carried `TappedOnEntry` for the fetching effect's tapped clause and nothing for counters. The only spelling of Neoform was to add the counter after the creature entered, which is a different event: an ability that triggers as the creature enters and reads its counters would see none, and a Doubling Season would see a counter placed on a permanent instead of one it enters with.

### The rules

- **CR 614.1c:** "enters with counters" is a replacement effect on the entry, not a later instruction.
- **CR 122.6:** a permanent that enters with counters has them as it enters, so a trigger on its entry sees them.
- **CR 608.2h:** the sacrificed creature's mana value is the one it last had on the battlefield (§1).

### Decision

1. **One option.** `SearchLibrarySpec.EntersWithCounters map[string]int`, mirrored on the `effects.SearchLibrary` primitive. Meaningful only for `Dest: ZoneBattlefield`.
2. **Seeded, not stamped.** `searchEnterBattlefieldLocked` copies the map onto the entry event (`copyCounterMap`, so the event owns its map and the spec, which a pending prompt shares, is never mutated), the way it already seeds `EntersTapped`. A resume therefore keeps the counters with no help from the search.
3. **"Additional".** The fetched card's own enters-with clauses add on top of the seeded ones.

### Wire, client and bot

None. There is no new prompt and no new field on the wire; the counters are on the permanent the snapshot already shows. The enumerator and the bot see the same search prompt as before.

### Cards

- **Neoform: Full.** Sacrifice a creature, search for a creature of mana value exactly one more, and it enters with a +1/+1 counter. A sacrificed token that is no copy is mana value 0, so the search is for mana value 1.

### Tests

`game/search_enters_with_counters_test.go` (the counter is placed before `EventETB`, the spec's map is not consumed, no option means no counters) and `cards/effects/neoform_test.go` (exactly one more, the token case, Doubling Season doubling the counter).

### Snapshot impact

None. The option lives on a spec and the entry event, neither of which is persisted.

### Out of scope

- Counters on a card put into a hand, graveyard or exile by a search: they would be lost on the move (CR 122.2), so the option is ignored for any other destination.

## Amendment 2026-10-08 (fourth) — Mana spendable only on noncreature spells (#2136)

**Why it lands here.** Nardole, Resourceful Cyborg was found landing §4's undying pool. Its amount (one {U} per counter) is a `ProducedFunc`; its spend clause had no tag. This adds the tag and changes nothing in [ADR 0040](0040-mana-pipeline.md)'s production or spend paths.

### What exists, what is missing

`game/mana_restriction.go` reads a closed vocabulary of `ManaToken.Restrictions` tags, all positive ("the object has this type") but one purpose-aware negative, `not:nonartifact-spell`. "Noncreature spell" is the negation of a type and had no spelling. An unknown tag is a deny, so a card that guessed one would have been unspendable, not unrestricted.

### The rules

- **CR 106.6 / 601.2h.** Restricted mana can pay only the cost the restriction names. "Spend this mana only to cast noncreature spells" is about casting: it does not pay an activated ability's cost or an unlock cost, whatever the source.
- **CR 205.2a.** A spell's card types come from the card; an artifact creature spell is a creature spell.

### Decision

1. **`ManaRestrictNotType(types...)`** builds `nottype:<T1>|<T2>`. `matchesRestriction` admits it only for a cast (`SpendPurposeCast`) whose spend context has none of the named types, case-insensitively. An activation, an unlock and an unknown purpose are refused. Unlike the positive keyed tags, `|` means "none of these", so it is decided before the alternation loop, not inside it.
2. **Cards still name the purpose.** A card writes `ManaRestrictCast` as well, like every type-keyed restriction (#2059); the nottype tag is also refused for an activation by itself, so a card that forgot cannot ship stronger than printed. `TestRestrictedManaNamingAnObjectPropertyAlsoNamesAPurpose` now counts `nottype:` as an object tag.
3. **Nothing else changes.** The spend context, the solvers, the auto-tapper and the enumerator already thread `ManaSpendContext`, so they honour the tag with no edit. The spend context reads the spell's effective types, as the positive tags do.

### Cards

- **Nardole, Resourceful Cyborg: Full.** Undying (`PrintedKeywords`), one {U} per counter of any kind, noncreature-only. Doctor's companion is a deck-construction rule that needs nothing on the card (the Partner precedent: Thrasios, Triton Hero); the validator's one-commander limit is the same for every partner pair.

### Tests

`game/mana_restriction_nottype_test.go` (cast admitted, creature and artifact creature refused, activation refused with and without the cast tag, unknown purpose refused, several types) and `cards/effects/nardole_resourceful_cyborg_test.go` (the pool, a creature spell refused, an activation refused, an instant and an artifact paid, no counters adds nothing).

### Snapshot impact

None. The tag is an opaque string already carried on `ManaToken.Restrictions`.

### Out of scope

- Doctor's companion in the deck validator.
- A positive "noncreature" predicate for targets: those are `Not(Creature())` and already exist.

## Amendment 2026-10-13 — A hand-size change that ends with a source ("for as long as you control this Saga") (#3247)

**Why it lands here.** The 2026-10-08 amendment (#2108) built the missing half of §3: a maximum-hand-size change a resolving spell makes, stored as the ninth `PlayerStatic` payload with its own `Duration`. The Great Synthesis chapter I is the one card whose duration is tied to its own source, and it shipped caveated (#3237, deck request #3212) because the engine was believed not to have that shape. It does, and no engine change is needed. This amendment records the decision and the card.

### What exists, what was missing

- `GrantHandSizeForEffect` takes any `Duration`, and `EffectiveMaxHandSizeLocked` tests each grant's duration itself through `durationExpiredLocked`, which already evaluates the source-bound kinds (`ForAsLongAs` with `WhileYouControlSource`, `SourceEnteredAt` pinning the CR 400.7 object) that exile permissions use (#3211). The snapshot already carries `seats[].statics[].handSize` and the duration's source fields.
- The card, not the engine, was the gap. It declared `NoMaxHandSize: true` on the Saga face, a static derived from the battlefield. A static applies whether or not chapter I resolved, so a countered or stifled chapter I still lifted the maximum.

### The rules

- **CR 611.2b.** A continuous effect from a resolving ability with a "for as long as" duration lasts while the condition holds, and one whose condition is already false as it would begin never begins. Chapter I's grant therefore starts only if the Saga is on the battlefield under the controller when the ability resolves.
- **CR 701.6b / 113.7a.** A countered ability does nothing; a resolving ability's effect needs the ability to resolve. A static of the Saga would apply regardless.
- **CR 400.7.** Chapter III exiles and returns the Saga as a new object, so "this Saga" is gone and the effect ends.

### Decision

1. **The chapter I effect creates the grant.** After the draw, it asks `DurationWhileYouControlSource(ctx, item.SourceCardID, item.Controller)` and, when that returns a duration, calls `GrantHandSizeForEffect(controller, HandSizeNoMaximum, 0, label, source, d)`. `false` (the Saga has left, or is a new object, #1432) registers nothing.
2. **No static on the face.** `NoMaxHandSize` is removed from The Great Synthesis; its `Caveats` go, and the card is `CompletenessFull`.
3. **No new record, reader or wire field.** The reader, the cleanup discard and the view's `max_hand_size` all go through `EffectiveMaxHandSizeLocked`, so the grant ends exactly when its duration does, with nothing swept by the card.

### Cards

- **The Great Synthesis (Jin-Gitaxias back face): Full.**
- **Praetor's Counsel: Full** and **Wisdom of Ages: Full.** "Return … from your graveyard to your hand, … you have no maximum hand size for the rest of the game, exile this": the player-level grant (`SetMaxHandSizeForEffect`), the same one Finale of Revelation and Sea Gate Restoration use. They were the other uncatalogued spells in the dump that make a hand-size effect when they resolve and need nothing else.
- Not done, and why: Spirit Water Revival (an optional waterbend additional cost that switches the whole effect), Choice of Fortunes (seek, which has no primitive), Power Without Equal and Your Puny Minds Cannot Fathom (schemes), Undercity Reaches (chaos ensues).

### Tests

`cards/effects/great_synthesis_hand_size_test.go`: resolved means no maximum in the view and no discard at cleanup; the Saga leaving restores seven and the cleanup discards; chapter III's flicker ends it; a countered chapter I leaves nothing; a Saga gone before chapter I resolves starts nothing; `Clone` and a JSON snapshot carry the grant with its source-bound duration. `cards/effects/graveyard_hand_size_cards_test.go` for the two spells.

### Snapshot impact

None. The grant and the duration are existing, recorded shapes.

## Amendment 2026-10-13 — An exile return that enters with counters (#3213)

**Why it lands here.** The Darkness Crystal (Kuja deck, slice kuja-b) puts a creature card exiled with it "onto the battlefield tapped under your control with two additional +1/+1 counters on it". `ReturnFromGraveyardWithCountersForEffect` (above) had no exile twin, so the counters could only be added a beat after the entry, which an enters trigger and a counter doubler would both see wrongly. It changes no earlier decision.

### Decision

1. **`Game.ReturnFromExileWithCountersThenForEffect(card, controller, tapped, counters, then)`**, the exile return with the counters seeded onto the entry event as `EntersWithCounters` (CR 614.1c), the way the graveyard door does. `returnFromExileToBattlefieldLocked` takes the map; the two existing doors pass nil. `then` is the same exactly-once continuation, told the new object's ID.
2. **`effects.ReturnFromExile.Counters`**, which routes to it when set.

### Wire, client and bot

None.

### Tests

`cards/effects/kuja_b_crystal_test.go` (`TestDarknessCrystalReturnsAnExiledCreatureTappedWithCounters`: tapped, under the caster's control, with two +1/+1 counters, the unlinked exiled creature not offered).

### Back-out

Remove `EntersWithCounters: copyCounterMap(counters)` from the entry event in `returnFromExileToBattlefieldLocked`: the counters test fails (zero counters).

### Snapshot impact

None. The counters ride the entry event, which is not persisted.

## Amendment 2026-10-16 — "When this is put into a graveyard from anywhere, shuffle it into its owner's library" (#2038)

**Why it lands here.** §2 decision 7 built the Eldrazi titans' "When ~ is put into a graveyard from anywhere" as a graveyard trigger over a body that shuffles the whole graveyard. Seven Commander-legal cards print the same trigger over a different body: "shuffle **it** into its owner's library" (the Judgment Incarnations Hostility, Purity, Vigor, Dread and Guile; Serra Avatar; Worldspine Wurm). Hostility, Purity and Vigor waited on it since ADR 0108 §8 (#1906) shipped their prevention statics. It changes no earlier decision.

### What exists, what was missing

- **The trigger exists.** `effects.WhenThisIsPutIntoAGraveyardFromAnywhere` watches from the graveyard for the card's own arrival by a zone move, a mill, a discard or a counter, one event per route, so an arrival triggers once; the Kozilek tests prove every route. A card a replacement keeps out of the graveyard (Rest in Peace) is not there to be harvested.
- **The body was missing.** Nothing moved "it", the card itself, from a graveyard into its owner's library and shuffled, and nothing told the card the trigger is about from a card that left the graveyard and came back while the trigger waited.

### The rules

- **CR 603.6c.** An ability that triggers when a card is put into a zone "from anywhere" is never a leaves-the-battlefield ability, even when the card came from the battlefield. **CR 603.10a** lists the zone-change triggers that look back in time, and this is not one: the ability is the card's in the graveyard, so it triggers even if the creature had lost its abilities on the battlefield.
- **CR 400.7.** The card that arrives in the graveyard is a new object. If it leaves the graveyard and returns before the trigger resolves, it is a different object, and "it" no longer names it.
- **CR 701.24c**, whose example is Guile: an effect that would shuffle specific objects into a library shuffles that library even if the objects are not in the zone they are expected to be in. Exiled in response, the Incarnation stays in exile and its owner still shuffles.
- **CR 903.9b.** A commander put into a library may go to the command zone instead, so the move can pause.

### Decision

1. **`effects.WhenThisIsPutIntoAGraveyardFromAnywhereShuffleItIn(label)`**: decision 7's trigger with a fill-in `Build` (ADR 0041 P9) that stamps the graveyard object on `Params.Object`: the card's ID and its `ObjectEpoch` as the harvest found it in the graveyard. The stack item's own `SourceObject` cannot answer this, because for a death it names the permanent that left (the dies-trigger reading).
2. **The body.** If the card is in a graveyard with the stamped epoch, `TuckToLibraryThenForEffect` puts it into its owner's library and the shuffle is the tuck's continuation, so a CR 903.9b pause finishes before the library is shuffled. Otherwise the owner's library is shuffled alone (CR 701.24c). An item with no stamp keeps the plain "is it in a graveyard" reading.
3. **Hostility's "if a spell you control would deal damage".** `effects.FromASpellYouControl`, a prevention static's source filter over the new `Game.DamageSourceSpellControllerForEffect`: the damage source is a spell on the stack or the one resolving (CR 608.2n), and its controller is the static's. A permanent's damage, or a card's in a graveyard, is not a spell's. The filter type gains the `*game.Game` it needs.
4. **Vigor's "another creature you control"** is `ToAnotherCreatureYouControl`, a prevention static recipient.

### Cards

- **Full:** Hostility, Purity, Vigor, Dread, Serra Avatar (a layer 7a characteristic-defining ability over its controller's life total, its owner's off the battlefield, CR 604.3, 113.6a) and Worldspine Wurm.
- **Full, the replacement form** (Blightsteel Colossus's `ShuffleIntoOwnersLibraryInstead`, already shipped): Darksteel Colossus, Progenitus and Legacy Weapon. It is a static ability's replacement, not a CR 614.15 self-replacement, so against Rest in Peace the card's controller, or its owner when it has none, chooses (CR 616.1); a commander Progenitus sent to the library is then offered the command zone (CR 616.2, 903.9b).
- **Not done:** Guile. Its "If a spell or ability you control would counter a spell, instead exile that spell and you may play that card without paying its mana cost" needs a replacement window on countering a spell, which the engine does not have (#4056).

### Snapshot impact

None to the shape: `EffectParams.Object` already exists. One new on-disk body key, `hostility/elemental-shamans` (Hostility's prevention follow-up); Purity reuses `prevention/gain-life-equal` and Vigor `prevention/counters-on-it-per-prevented`. A table with the trigger on the stack is a restore point.

### Tests

`cards/effects/shuffle_itself_from_graveyard_test.go`: killed, discarded, milled and countered, once each; each of the six cards killed; exiled in response (stays in exile, library shuffled); a new object in the graveyard (stays, library shuffled); Rest in Peace (no trigger); lost all abilities on the battlefield (still shuffled in); a JSON restore with the trigger waiting; and each card's other lines. `cards/effects/shuffle_into_library_instead_cards_test.go`: the replacement cards discarded and milled, Darksteel Colossus against Rest in Peace in both orders, a commander Progenitus offered the command zone, and Legacy Weapon's exile.

## Amendment 2026-10-19 — "If a spell or ability you control would counter a spell, instead exile that spell" (#4056)

**Why it lands here.** The previous amendment shipped the Judgment Incarnations and left one out: Guile's middle line, "If a spell or ability you control would counter a spell, instead exile that spell and you may play that card without paying its mana cost", had no event to be a replacement of. It changes no earlier decision.

### What exists, what was missing

- **A window on the move existed.** A countered spell's trip to the graveyard goes through `routeCardToZoneLocked`, so a replacement of the *move* sees it. That is the wrong event. CR 614.1a puts the replacement on the act of countering (CR 701.6a), and a move replacement leaves the spell countered: "can't be countered" and "whenever a spell is countered" would read it wrong, and the move does not know who is countering, which Guile's "you control" and its free play both need.
- **`RepEventCounter` was no help.** It is counters placed on objects.
- **Nothing was missing downstream.** The free play is the resolution-time grant every "you may cast it without paying its mana cost" already takes (`free_cast_hand.go`, ADR 0099 §4).

### The rules

- **CR 701.6a.** To counter a spell is to cancel it, removing it from the stack; a countered spell is put into its owner's graveyard. **CR 614.1a.** A replacement effect that uses "instead" replaces the event. The spell is exiled and was never countered, so nothing keyed to "countered" sees it.
- **CR 616.1.** Two replacements of one event are ordered by the *affected object's controller*: the countered spell's controller, not the player doing the countering. CR 616.1f: after one applies, only effects that would now apply are considered, so a second "instead exile that spell" has no counter left to replace.
- **A spell that can't be countered** is not countered, so there is nothing to replace (CR 101.2); the window does not open for it. A countered *ability* is not covered: "counter a spell".
- **CR 903.9.** A commander spell exiled this way may go to the command zone instead; it is not in exile, so no free play is offered.

### Decision

1. **A new replaceable event, `RepEventCounterSpell`** (`"counter_spell"`, `game/counter_spell.go`). It carries the spell (`CounterSpellID`), who is countering (`CounterBy`, also the event's `Actor`, the controller of the resolving spell or ability, CR 113.8) and the countering source (`CounterBySource`). `Watches` it with the existing `EventCounterSpell` key, the way `RepEventMill` watches `EventMill`: no new sentinel. The move the counter would make rides the event's `zoneRoute` (no new field reaches a closure from `Game`, so the closure ratchet does not move).
2. **It opens in the three effect counter verbs** (`CounterTargetForEffect`, `CounterTargetToZoneForEffect`, `CounterSpellToLibraryThenForEffect`), after the "can't be countered" gate and before the spell leaves the stack. That covers a hard counter, a *declined* "counter unless pays" (the decline calls `CounterTargetForEffect`), a ward, and the destination counters (Hinder, and the cards to come: Remand, Memory Lapse). It does not open for the sandbox's counter action (`Game.CounterSpell`), which is not a spell or ability, nor with nothing resolving.
3. **It can pause.** Two replacements that disagree are a CR 616.1 ordering prompt, put to the countered spell's controller (`affectedPlayerForEvent`). Nothing has moved while it is open. The resume, the cancel and the abandon each reach the one finisher, `finishCounterSpellLocked`, which is also what the unpaused path runs. A cancel leaves the spell on the stack and tells the caller's continuation it was not countered; an abandoned prompt does the same.
4. **The answer.** `Game.ExileCounteredSpellInsteadForEffect(ev, mayPlayFreeBy, source, sourceName)` declares, from a Replace callback, that the event is no longer a counter: the spell is exiled without being countered (`exitSpellFromStackLocked` with `countered` false, so flashback's CR 702.34a exile and CR 903.9 still apply), and the named player may cast it free. `ev.CounterSpellStillCounters()` is the `AppliesTo` guard that makes a second answer inapplicable. The free cast is `Game.FreeCastFromExilePermission`: `{0}` (X is 0), any timing (CR 608.2g), cast-only (a spell is never a land), closing on that player's next priority pass with the card staying in exile. (Since #4286 the cast is made during the countering spell's resolution, through the `resolution_cast` prompt, with this permission behind it; see ADR 0066's 2026-10-24 note.) It is granted only if the card landed in exile, to the *countering* player.
5. **Card side.** `effects.ExileSpellsYouWouldCounterInstead()` is the `ReplacementEffect`: `AppliesTo` is `ev.CounterBy == src.Controller` on a still-counter event, so an opponent's counterspell is untouched by your Guile.

### Cards

Guile (Full). It is the only card in the Scryfall dump that replaces the act of countering a spell. The cards that print "If that spell is countered this way, exile it instead" (Dissipate, Syncopate, Devious Cover-Up and the like) are the counterspell's own instruction, not a replacement of someone else's counter, and The Countering Runner's "spells you cast that would counter a spell cost {U}{U} less" is a cost reduction, not a replacement.

### Snapshot impact

None. The event is never persisted; an undo snapshot taken across the ordering prompt copies the answer (`cloneReplacementResume`). No effect key is added.

### Same simplification as every resolution-time free cast

The play is an ordinary `cast_spell` taken after the counterspell finishes resolving, not a frame inside the resolution, and closes on that player's next priority pass (ADR 0066, ADR 0091).

### Tests

`game/counter_spell_test.go`: the window opens for a resolving spell's counter and names who is countering; a cancel leaves the spell on the stack and tells the continuation; nothing resolving opens no window; a spell that can't be countered never opens it; the three verbs exile instead and grant the free cast, with no `EventCounterSpell`; two replacements are ordered by the spell's controller, in both orders, with nothing moved while the prompt is open; an abandoned prompt still tells its continuation. `cards/effects/guile_test.go`: Guile against a real Counterspell, a declined Spell Pierce, a Hinder, an uncounterable Carnage Tyrant, a Guile on the wrong side, and two Guiles.

### Back-out

Replace `counterSpellByEffectLocked` in `CounterTargetForEffect` with `counterSpellLocked` (the old direct route): the Guile tests and `TestAReplacedCounterExilesTheSpellUncounteredAndGrantsTheFreeCast` fail. Drop the `CounterBy == src.Controller` guard in `ExileSpellsYouWouldCounterInstead` and `TestGuileOnTheCounteredSpellsSideChangesNothing` fails.

## Amendment 2026-12-27 — Gix's cards are played as the ability resolves (#9256)

**This reverses the earlier reading in this ADR.** The 2026-10-07 amendment said Gix's permission lasts for as long as the cards stay exiled, because the text has no "this turn". The official ruling of 2022-10-14 on [Gix, Yawgmoth Praetor](https://scryfall.com/card/bro/95) says the opposite: the exiled cards are played as the last ability resolves, and they can't be kept to play later. X is 0 for a spell cast this way. A land can be played only on your own turn, with a land play left.

That is CR 608.2g, and it is how every "you may play" or "you may cast" with no duration works when a resolving effect offers it.

**The change.** The ability exiles the cards with no permission (`ExileTopKeyedForEffect`) and offers them through `effects.OfferFreePlaysFromExile`, the offer Brilliant Ultimatum uses ([ADR 0066](0066-granted-cast-and-play-permissions.md), its 2026-12-27 amendment). The player plays the land and casts the spells one after another, in any order, or stops. A land is offered as each of its land faces (CR 712.12). A card not played stays exiled for good.

**Compatibility.** The new on-disk key is `gix-yawgmoth-praetor/offer-plays`. A game saved with the old permission keeps it, and it still plays the card.

**Other users of `WhileExiled`.** Their printed texts were checked. All but one say how long the permission lasts, or on which turns it opens. The exception is Dungeon of the Mad Mage's Runestone Caverns ("Exile the top two cards of your library. You may play them."), which is not changed here.

Tests: `cards/effects/tests/g/gix_discard_x_test.go`, `aiseat/play_or_cast_among_bot_test.go`.
