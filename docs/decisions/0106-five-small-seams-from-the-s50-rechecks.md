# ADR 0106 — Five small seams from the S50 re-checks

**Status:** Accepted · 2026-10-01 · S50 — Seams from the deck re-checks (tracker [#1784](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1784))
**Owner decisions:** 2026-10-01. All six open questions are answered; see [Owner decisions](#owner-decisions-2026-10-01) at the end. Five took the recommended option. Question 4 took the larger option (c), so §4 covers four shapes and ships in two PRs.
**Issues:** [#1793](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1793) (abilities any player may activate), [#1794](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1794) (a creature that can't attack its owner), [#1805](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1805) (evolve), [#1806](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1806) (a permanent that makes your other spells uncounterable), [#1807](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1807) (targets from a single graveyard).
**Numbering:** checked with the AGENTS.md §4 sweep on 2026-10-01. I ran `git fetch --all --prune` and read every `docs/decisions/` file name on all 36 remote heads (`origin/develop`, `origin/main` and 34 feature, chore, docs, fix, repro and wip branches) and all 522 local branches, and listed every name ever committed on any of them (`git log --all --name-only -- docs/decisions/`). The highest number anywhere is 0105. No open PR carries an ADR. This one takes **0106**.
**Builds on:** [ADR 0033](0033-ai-bot-seat.md) §1 (the legal-move enumerator), [ADR 0105](0105-legal-action-highlights.md) (the `legal_actions` digest), [ADR 0102](0102-entering-under-another-players-control.md) (Xantcha's entry), [ADR 0104](0104-gaining-control-of-a-spell.md) (a spell's controller and its caster), [ADR 0045](0045-combat-restrictions.md) and its 2026-09-24 amendment (attack requirements), [ADR 0080](0080-attack-taxes.md), [ADR 0014](0014-combat-keywords.md)'s 2026-09-24 amendment (prowess, the first keyword trigger), [ADR 0019](0019-structured-targeting.md)'s 2026-09-24 amendment (the target set rule), [ADR 0072](0072-protection.md)'s 2026-09-22 amendment (player statics), [ADR 0093](0093-abilities-granted-to-other-permanents.md) (ability refs), [ADR 0009](0009-smart-priority-autopass.md) (autopass) and [ADR 0041](0041-game-persistence.md) (restore points).

This ADR was written plan-first. The engine and card changes land in the PRs listed under Delivery.

---

## Context

The S50 deck re-checks and the discover batch (#1112) left five small seams. Each blocks one named card, and each is a single rule the engine does not yet express. They are grouped here because they are small, and because two of them (#1793, #1794) are the last two things Xantcha, Sleeper Agent waits on.

The seams doc runs stale, so every claim below was checked in the code on `origin/develop` at `79a87b57`. Every rule was checked against the pinned Comprehensive Rules (`MagicCompRules 20260819.txt`, effective August 7, 2026). Card counts come from the Scryfall dump of 2026-09-24, counted by oracle ID, Commander-legal only.

Two things the registry says are wrong, and the PRs below correct them:

- The `evolve` row says "CR 702.100b compares the entering creature's power and toughness". It doesn't. The comparison is in **CR 702.100a**, and it is checked twice because of **CR 603.4** (the intervening "if"). 702.100b defines "evolves".
- The `cant-be-countered-grant` row says a static can't reach a spell "because the layer system does not apply to objects on the stack (ADR 0012)". Since ADR 0104 the layer pass does have a stack step, for layer 2. But that is beside the point. "Spells you control can't be countered" is not a layer effect at all (§4).

---

## 1. Abilities any player may activate (#1793)

### What exists, what is missing

- **The activation path refuses a non-controller.** `activateCatalogAbilityLocked` (`game/activated.go`) returns `ErrCardCallerMismatch` when `source.Controller != playerID` on the battlefield. `actions.Dispatch` does not gate `activate_ability` on the controller, so this is the only refusal.
- **Everything after that check already takes the activator.** The board-wide gate (`ActivationGateLocked`), the timing read (`ActivationTimingOpenLocked`), `ab.Condition(g, playerID, cardID)` and the cost payment all take `playerID`. The stack item is pushed with `Controller: playerID`. So "you" in the effect is already the activator, and "Xantcha's controller" is already `ctx.SourcePermanent().Controller` (CR 608.2h last-known information if Xantcha has left).
- **The enumerator skips other players' permanents.** `activatedMoves` (`legal/abilities.go`) does `if source.Controller != e.seat { continue }`.
- **The view stamps rows for the controller only.** `ActivatedAbilityView`'s `condition_unmet` and `timing_closed` are "evaluated once with the ability's CONTROLLER as 'you' and sent to every viewer".
- **The client shows nothing on a permanent you don't control.** `canOverride` (`contextMenu.logic.ts`) gives a non-controller an empty menu, and the click router answers `"none"`.
- **`ActivatedAbility` has no field for who may activate.**

### The rules

- **CR 602.2:** "Only an object's controller (or its owner, if it doesn't have a controller) can activate its activated ability unless the object specifically says otherwise."
- **CR 602.1b:** text after the colon "may state which players can activate that ability … This text is not part of the ability's effect. It functions at all times."
- **CR 602.1a:** "An ability's activation cost must be paid by the player who is activating it."
- **CR 602.2a / 113.8:** the ability's controller on the stack "is the player who activated it". **CR 109.5:** for an activated ability, "you" "is the player who activated the ability".
- **CR 602.5b:** a restriction on use ("Activate only once each turn") "continues to apply to that object even if its controller changes".
- **CR 113.7a:** once activated, the ability exists independently of its source.
- Xantcha's rulings (2018-07-13, quoted in #1793): whoever activated it draws, and Xantcha's controller may activate it too.

### Options

- **A. A declaration on the ability (chosen).** `ActivatedAbility.AnyPlayer bool`, mirrored on `game.ActivatedAbilityShape`. The controller check becomes "the controller, or anyone if `AnyPlayer`". Everything downstream already reads the activator. This is CR 602.1b exactly: the permission is part of the ability, so a copy of the ability or a layer-6 grant of it carries the permission with it, and an ability-removal effect removes it.
- **B. A per-player permission** ("player P may activate abilities of permanent X"), in the shape of a cast permission. It fits no printed card. Every one says it of its own ability, and a separate record could outlive or miss the ability it describes.

### Decision (A)

1. **The declaration.** `AnyPlayer bool` on the catalog row. Register refuses it on a mana ability (the mana path is separate, and Mana Cache, the one legal any-player mana ability, also needs "only during their turn before the end step"). Register also refuses it with a `{T}`, `{Q}`, loyalty, crew or self-sacrifice cost component. No printed any-player card has one, and who may tap another player's permanent would be a rule nobody has tested.
2. **The gate.** One function, `mayActivateLocked(player, source, ab)`, is used by the activation path, the enumerator and the view. On the battlefield it answers `source.Controller == player || ab.AnyPlayer`. Off the battlefield the CR 108.4a owner check is unchanged, because no printed any-player ability functions from a hidden zone. Arrest's `CanActivateAbilities` still applies to every player: it restricts the object, not the activator.
3. **What the activator does.** Costs, X, targets and modes are the activator's (CR 602.1a, 601.2c via 602.2b). The stack item's `Controller` and `BaseController` are the activator (CR 113.8). The once-per-turn and exhaust tallies stay keyed by object and label, not by player (CR 602.5b).
4. **The enumerator.** `activatedMoves` visits every battlefield permanent. For one the seat does not control, it offers only `AnyPlayer` rows, through the same body (`abilityMovesForSource`), so the timing, condition, gate and cost checks are the activator's.
5. **The digest and the view.** ADR 0105's digest needs no change. It is built from the seat's own move list, and keyed by source instance ID, so another player's Xantcha appears under the activator's key with `abilities: ["own:0"]`. The digest stays "own seat only": it describes the viewer's moves, not the permanent's controller's. `ActivatedAbilityView` gains `any_player: true`. The shared row's stamps stay the controller's. A non-controller's verdict (is this row usable by *me* right now) comes from the digest (`legalGate`), and the activator's charged price rides the per-seat carrier the way cast stamps do.
6. **The client.** A permanent with an `any_player` row is clickable by every seat. The click opens the ability popover, which lists only the `any_player` rows for a non-controller. The rows are enabled exactly when the digest lists their ref. ADR 0105's bolt pip appears on an opponent's permanent when the digest says so. The log line names both players: "Bob activated Alice's Xantcha, Sleeper Agent".
7. **Autopass** (owner decision 1). An any-player ability on the table is a legal move for every seat at every priority window, and `hasResponse` counts any activate move in `legal_moves`. So `classifyMove` (`responseWindow.ts`) classes an activate move whose source the viewer does not control as neither a response nor a play, and smart autopass passes over it. The ready pip still shows on frames where the viewer stops for another reason.
8. **The bot** (owner decision 2). An any-player row may declare a `Purpose` for the activator, in the shape of ADR 0102's entry purpose. Xantcha's is "you draw a card; its controller loses 2 life", and the heuristic values it as a draw plus life loss for that controller, scored only when the controller is an opponent. A row with no purpose is never chosen by a seat that does not control its source, so the generic positive `ActivateBase` never pumps an opponent's Flailing Ogre. The model tiers see the move in their list, labelled with the permanent's controller ("Xantcha, Sleeper Agent — controlled by Alice").

### Snapshot impact

None. The flag is catalog data and is not serialised. The stack item already records its controller and its `AbilityRef`, and restore rebuilds the effect from the catalog row.

### Cards

Xantcha, Sleeper Agent, once §2 lands too: **Full**. 38 other Commander-legal cards print "Any player may activate this ability"; none is catalogued. Per owner decision 6, every one that needs nothing else lands with it, each verified against its full oracle text. Each gets a declared `Purpose`, or the bot leaves it alone. Any that needs more goes on the row's `Waiting` list with the reason.

---

## 2. A creature that can't attack its owner (#1794)

### What exists, what is missing

- **Requirements exist; per-target restrictions do not.** `Characteristic.AttackRequirements` carries CR 508.1d requirements, and `AttacksEachCombat()` writes Xantcha's first half. The CR 508.1c restrictions are a `Restriction` bit (can't attack at all), count limits (`AttackLimit`) and taxes (`AttackTax`). None names a defender by its relation to the attacker.
- **Target legality ignores the attacker.** `canAttackTargetLocked(attackerController, target)` and `AttackTargetsForEffect(attackerController)` take only the controller. The declaration verbs (`mutations.go`), the CR 508.1d reach search (`attackRequirementCandidatesLocked`), the enumerator (`legal/combat.go`) and the view all list targets per seat, not per creature.
- **The client already gates per attacker.** Since ADR 0105 sub-PR 5, a click on a defender is checked against the selected attacker's digest `attack_targets`. A narrower enumerator reaches the client with no client change to the gate itself.

### The rules

- **CR 508.1c:** "If any restrictions are being disobeyed, the declaration of attackers is illegal."
- **CR 508.1d:** requirements are counted only "without disobeying any restrictions". So "attacks each combat if able" yields: with only its owner and the owner's planeswalkers to attack, Xantcha does not attack. A battle the owner protects is still a legal target, and attacking it obeys the requirement.
- **CR 508.4c:** a creature "put onto the battlefield attacking … isn't affected by requirements or restrictions that apply to the declaration of attackers". **CR 508.7b:** the same while reselecting what a creature attacks.
- **CR 108.3 / 111.2:** the owner is who started the game with the card, or a token's creator. A Clone copying Xantcha is owned by the Clone's owner.

### Options

- **A. A data restriction on the characteristic (chosen).** `Characteristic.AttackTargetRestrictions []AttackTargetRestriction{Source, SourceName, NotOwner, NotOwnersPlaneswalkers}`, written by an ordinary layer static like `AttackRequirements`, and only ever appended to. One predicate, `canAttackTargetWithLocked(attacker, target)`, is the old controller check plus this list. Every declaration-time caller moves to it.
- **B. A `Restriction` bit, `CantAttackOwner`.** It is smaller, but a bit cannot say "and planeswalkers its owner controls", which Xantcha has and Alexios does not. It also cannot be granted by a resolved effect (Elrond's "This creature can't attack its owner"), which ADR 0041 phase 3 says must be data.

### Decision (A)

1. **The predicate.** `canAttackTargetWithLocked(attacker *Card, target)` refuses an attack on `attacker.Owner`, and, with `NotOwnersPlaneswalkers`, on a planeswalker the owner controls. Battles are never refused by it. The owner is read live, so a copy uses its own owner.
2. **Who calls it.** Both declaration verbs, `attackRequirementCandidatesLocked` (so CR 508.1d's maximum is computed over restriction-legal targets), and the enumerator's attack loop, which walks a new per-attacker `AttackTargetsForAttackerForEffect`. The digest's `attack_targets` is built from those moves, so it follows.
3. **Who does not call it.** `attack_reselect.go` (CR 508.7b) and the "put onto the battlefield attacking" path (CR 508.4c) keep the controller-only check, because the rules exempt them.
4. **The view.** `Turn.AttackTargets` stays per seat: it prices taxes and limits, which are per target. The per-attacker answer is the digest's. The card gets a restriction chip naming the owner, "Can't attack Alice", beside the greyed target ring (owner decision 3). It is drawn from the restriction on the card view, not from the client's own reading of the rule.
5. **Ability removal.** Xantcha's own static is applied only while `CatalogAbilityKey` answers (CR 613.1f), exactly as its "attacks each combat" requirement is. A creature that loses all abilities may attack its owner.

### Snapshot impact

`AttackTargetRestrictions` reaches the snapshot only through `lastKnownBattlefield`, as `AttackRequirements` does. It is additive. The shape file is updated with `-update-shape` under the current schema version.

### Cards

Xantcha (with §1). Alexios, Deimos of Kosmos still waits on "can't be sacrificed", which the engine does not have. Elrond of the White Council waits on secret council and on a `ScopedEffect` mod kind that grants this restriction. Neither is in scope.

---

## 3. Evolve (#1805)

### What exists, what is missing

- **Nothing for evolve.** It is not in `canonicalKeywords` (`game/keywords.go`), so the deck importer drops Scryfall's "Evolve" and no trigger exists.
- **The model to copy exists.** Prowess (`game/prowess.go`) is a canonical token. `keywordTriggersFor` turns each token into one engine `TriggeredAbility` with a keyed body (`prowess/pump`), so a printed, token-template or layer-6 granted prowess all work without a catalog entry, and a table with one on the stack is a restore point.
- **Last-known information exists.** `PermanentForEffect` and `ctx.TriggeringPermanent()` read the entered creature live while it is on the battlefield and as it last existed once it has left (#1379).
- Dinosaur Egg is catalogued with the caveat "Evolve isn't implemented".

### The rules

- **CR 702.100a:** "Evolve is a triggered ability. 'Evolve' means 'Whenever a creature you control enters, if that creature's power is greater than this creature's power and/or that creature's toughness is greater than this creature's toughness, put a +1/+1 counter on this creature.'"
- **CR 702.100b:** "A creature 'evolves' when one or more +1/+1 counters are put on it as a result of its evolve ability resolving."
- **CR 702.100c:** "A creature can't have a greater power or toughness than a noncreature permanent."
- **CR 702.100d:** "If a creature has multiple instances of evolve, each triggers separately."
- **CR 603.4:** the intervening "if" is checked when the event occurs and again on resolution; if false then, the ability does nothing.
- **CR 603.6a:** permanents entering together see each other enter.
- **CR 608.2h:** an object no longer in its zone is read by its last-known information.

### Options

- **A. An engine keyword trigger, like prowess (chosen).** `evolve` joins `canonicalKeywords` and is cumulative (702.100d). `keywordTriggersFor` returns one evolve trigger per token. A printed, granted (Tyranid Prime, Propagator Drone) or token-carried evolve works with no catalog entry.
- **B. A catalog constructor, `effects.Evolve()`, on `Spec.Triggered`.** Each evolve card needs an entry, and a granted evolve reaches nothing. This is less faithful to how the cards are printed and granted.

### Decision (A)

1. **The trigger.** It watches `EventETB`. `AppliesTo` holds when the entered permanent is a creature under the source's controller, the source is a creature, and the entered creature's power or toughness (counters included, among them any it entered with) is greater than the source's. Comparing with a noncreature on either side is false (702.100c).
2. **The resolution check.** A keyed body `evolve/grow` re-runs the same comparison (603.4). It reads the entered creature through the item's carried trigger object, live or last-known (608.2h). It reads the evolving creature live, and does nothing if that object has left or changed (CR 400.7, the prowess rule). If the check holds, it puts one +1/+1 counter through the ordinary counter path, so Hardened Scales and "can't have counters" apply.
3. **"Evolves".** The body emits `EventEvolved{CardID}` when at least one counter was actually put on (702.100b). Renegade Krasis and Watchful Radstag watch it. It ships in the same PR as the keyword (owner decision 5).
4. **Commuting.** Evolve triggers do not commute the way prowess triggers do. Each one changes the power and toughness another one's condition reads, so ordering is a real choice (CR 603.3b) and the prompt is kept.

### Snapshot impact

No new fields. `evolve/grow` is a new keyed body: an on-disk identity, never renamed. An older binary refuses a file naming it with `ErrUnknownEffectKey`, which is the designed rollback case.

### Cards

- Dinosaur Egg drops its caveat: **Full**.
- Seven creatures whose only text is evolve plus canonical keywords play with no catalog entry: Adaptive Snapjaw, Battering Krasis, Clinging Anemones, Cloudfin Raptor, Crocanura, Gluttonous Slug and Shambleshark.
- 14 more Commander-legal evolve cards need entries for their other lines, and Propagator Drone grants evolve. Every one that needs nothing else lands in the evolve PR (owner decision 6). Any that needs more goes on the row's `Waiting` list with the reason.

---

## 4. A permanent that makes your other spells uncounterable (#1806)

### What exists, what is missing

- **One gate, two sources.** `spellCantBeCounteredLocked` (`game/cant_be_countered.go`) reads the spell's own printed rider (`CatalogCantBeCountered`) and the mana that paid for it (#1547). Every counter verb goes through it, and the view's chip (#1553) reads it.
- **No other source exists.** Nothing on the battlefield, nothing granted to a player, and nothing marked on one spell reaches the gate. Chimil, the Inner Sun is catalogued with the caveat "Chimil doesn't stop your spells from being countered."
- **There is no "the next spell you cast" machinery of any kind.** No one-use promise exists in `game/` for any effect.
- **The pattern for the player half exists.** `Player.Statics` holds abilities a player has for a duration (Teferi's Protection, Emergence Zone's timing). Its rule is that a *derived* statement is read off the battlefield on every query, and only a *granted-for-a-duration* one is stored. `PermissionFilter` is a data spell filter already used by cast bans and timing statements.

### The rules

- **CR 613.11:** "Some continuous effects affect game rules rather than objects. … These effects are applied after all other continuous effects have been applied."
- **CR 611.3a:** a static's effect "isn't 'locked in'; it applies at any given moment to whatever its text indicates."
- **CR 611.2c:** a resolving spell's effect that does not modify characteristics or control "modifies the rules of the game, so it can affect objects that weren't affected when that continuous effect began." Veil of Summer and Insist both cover a spell cast after they resolved.
- **CR 514.2:** in the cleanup step, "all 'until end of turn' and 'this turn' effects end."
- **CR 601.2i:** after the casting steps, "the spell becomes cast." That is the moment "the next spell you cast" is decided.
- **CR 707.10:** "a copy of a spell isn't cast". **CR 707.2:** a copy takes the copiable values (printed text) and the choices made for it, not other effects. So a copy never uses up a "next spell" promise, and it does not inherit a mark that an effect put on the original. It does keep a printed "This spell can't be countered".
- **CR 400.7:** a spell that leaves the stack is a new object with no memory, so a mark on it ends there.
- **CR 101.2:** "can't" beats "can". **CR 701.6a:** to counter is to remove from the stack.
- ADR 0104's split: "Spells you **control**" is the spell's current controller; "spells you **cast**" (Cunning Nightbonder, Thryx, Domri's +1, and every "next spell you cast") is the caster (`StackItem.BaseController`, zero meaning `Controller`).

So every form of "can't be countered" is a rule-modifying effect, read when something tries to counter. It is not a characteristic of the spell, and it does not belong in the layer pass.

### The four shapes the owner put in scope

| Shape | Printed example | Duration and ending | Stored in |
|---|---|---|---|
| A static on a permanent | Chimil, "Spells you control can't be countered" | While the permanent is on the battlefield with the ability (CR 611.3a) | Nowhere: catalog data, read off the battlefield |
| A grant for a turn | Veil of Summer, "Spells you control can't be countered this turn" | Until cleanup (CR 514.2) | `Player.Statics` |
| A one-use promise | Insist, "The next creature spell you cast this turn can't be countered" | Used up by the first matching spell its player casts, or ended at cleanup, whichever comes first | `Player.Statics` until used up, then a mark on that spell |
| A mark on one spell | Vexing Shusher, "Target spell can't be countered" | While that object is on the stack (CR 400.7) | `StackItem` |

### Options

- **A. More sources at the one gate (chosen).** Each shape is data, stored where its duration lives, and `spellCantBeCounteredLocked` asks all of them. The gate is CR 613.11's own shape, and it is the gate every counter verb already uses.
- **B. Stamp a "can't be countered" bit on stack items in the layer pass's stack step.** It treats a rules effect as a characteristic (wrong under 613.11). It widens ADR 0104's layer-2-only stack step for no rule's sake. It still needs a separate answer for "you cast", for a promise that is used up, and for a copy that must not inherit the bit.

### Decision (A)

1. **The static (derived).** `Spec.SpellsCantBeCountered []CounterShield{Label, Whose, Spell}`:
   - `Whose` is `YouControl` (the zero value, and the narrower reading), `YouCast` or `AnyPlayer` ("Creature spells can't be countered", Gaea's Herald).
   - `Spell` is a predicate over the spell card on the stack (creature, green, power 5 or greater, Dragon).

   It is read through an accessor that drops a shield when `CatalogAbilityKey` answers empty (CR 613.1f) or the permanent is phased out, as `AttackTaxesForCard` does. It is catalog data, so a predicate is allowed here.
2. **The grant for a turn.** A `PlayerStatic` payload, `CantBeCountered CounterShieldGrant{Filter PermissionFilter, Whose, NextOnly, Except ObjectRef, Source, Label}`, with an until-end-of-turn duration. `Whose` is `YouControl` (Veil of Summer) or `YouCast` (Domri, Anarch of Bolas's +1). `Except` names the spell that created the grant, for "Other spells you control …" (Bound // Determined). It is read live at the gate, so it covers spells cast after it began (CR 611.2c). Cleanup ends it through the existing duration sweep (CR 514.2).
3. **The one-use promise.** It is the same payload with `NextOnly: true`, and it is always `YouCast`. It is not read at the gate. It is used up at cast:
   - At CR 601.2i, in `CastSpell` just before `EventCast` is emitted, each of the caster's live `NextOnly` grants whose `Filter` matches the spell is removed from `Player.Statics` and written onto that spell's stack item as a mark (decision 4).
   - It is spent by the first matching spell whether or not the spell needed it. A spell that does not match (a sorcery under Insist) leaves it in place.
   - Two promises that match the same spell are both spent on it. Each becomes its own mark.
   - A copy is not cast (CR 707.10), so it spends nothing. A land is not cast, so it spends nothing. A spell cast from any zone, by any route, does.
   - A promise nobody uses ends at cleanup (CR 514.2) like any "this turn" grant.
4. **The mark on one spell.** `StackItem.CantBeCountered []CounterShieldMark{Source, SourceName, Label}`. It is written by "Target spell can't be countered" when it resolves (Vexing Shusher's ability is an ordinary target-spell activation), and by decision 3's promise. It goes when the item goes: resolved, countered by a verb that ignores the gate, or moved, and a new object has none (CR 400.7). Spell-copy code clears it on the copy, because an effect is not copiable (CR 707.2). A test writes that first. A stolen spell keeps it (ADR 0104), because the mark is on the object, not the player.
5. **The gate.** `spellCantBeCounteredLocked` asks five sources in order and stops at the first yes:
   1. the printed rider;
   2. the mana rider;
   3. the item's marks;
   4. the battlefield statics, judged against the spell's current controller or its caster as each says;
   5. the "this turn" grants of that controller or caster, skipping `NextOnly` and the `Except` object.

   The view's chip and every counter verb follow with no change. The chip is already drawn from this gate (#1553).
6. **What the table sees.** A live grant or an unused promise is listed on its player's panel ("Your next creature spell this turn can't be countered — Insist"). This is a new `counter_shields` line on the player view, read from `Player.Statics`. A marked spell shows the existing stack chip.
7. **What it doesn't do.** "Can't be countered" does not make a spell an illegal target. Counterspell can still target it, and does nothing on resolution. That is already how the printed rider behaves. The bot's enumerator and policy are unchanged.

### Snapshot impact

- The static is catalog data: no snapshot change.
- The grant and the promise add one additive payload field to `seats[].statics[]` (`cantBeCountered`, all plain data), recorded with `-update-shape` under the current schema version.
- The mark adds one field to the stack item (`cantBeCountered`), which also reaches `lastKnownStack`. AGENTS.md §5: every stack-item field unknown to a binary is refused for a file of the current schema, so an older binary refuses a file carrying a mark. That is the designed rollback case, and it needs no bump.
- No closure route is added. A promise that has been used up is a mark, which is data, so a table with either on it is still a restore point.

### Cards

- Chimil drops its caveat: **Full**.
- Printed statics: about 20 Commander-legal permanents. None is catalogued.
- Grants for a turn: Veil of Summer, Bound // Determined and Domri, Anarch of Bolas.
- One-use promises: Insist, Overmaster and Mistrise Village.
- Marks: Vexing Shusher.
- Each is verified against its full oracle text in its PR (owner decision 6). Savage Summoning stays on the row's `Waiting` list: its "next creature spell can be cast as though it had flash" and "enters with an additional +1/+1 counter" are two more one-use promises the engine does not have.

---

## 5. Targets that must come from a single graveyard (#1807)

### What exists, what is missing

- **The difference rule exists; its opposite does not.** `TargetSpec.Different *TargetDifference` (`game/target_set.go`) is a key no two picks may share. It has four readers: the announce gate, the CR 608.2b re-check (`setRuleConflictLocked`), the enumerator (`legal/cast.go`) and the client picker (`targeting.ts`, from the view's `different: {label, keys}`). It also feeds `fillableCountLocked` and the retarget narrowing (`withoutSetRuleConflictsLocked`).
- **"From a single graveyard" needs every pick to share a key:** the graveyard's owner.

### The rules

- **CR 601.2c** (via 602.2b for abilities): the player announces the targets, and the chosen set must meet the targeting text.
- **CR 400.3 / 404.1:** a card in a graveyard is always in its owner's graveyard, so the key is the card's `Owner`.
- **CR 608.2b:** each target is re-checked at resolution. A card that left and came back is a new object and illegal on its own.
- **CR 115.7d / 115.7e:** when choosing new targets, a changed target "must not cause any unchanged targets to become illegal", and "only the final set of targets is evaluated". So moving every target to another graveyard at once is legal.

### Options

- **A. A sibling set rule, `TargetSpec.Same *TargetSameness{Label, Key}` (chosen).** The same four readers each gain a "share" branch. The wire gains `same: {label, keys}` beside `different`. It is additive, and no existing clause changes.
- **B. Generalise `TargetDifference` into one `TargetSetRule` with a kind.** It means the same work plus renaming the type, the wire field and three catalog constructors, with no behaviour gained.
- **C. Ask for a graveyard first, then for cards from it.** The graveyard's owner becomes an extra announced choice that the card does not print. The graveyard's owner is not a target, and nothing printed asks anyone to choose a graveyard. It also does not match CR 115.7e's retarget, where only the final set is judged. It is less faithful.

### Decision (A)

1. **The constructor.** `effects.FromASingleGraveyard()` returns a `TargetSameness` keyed on the card's owner, labelled "come from a single graveyard".
2. **The four readers:**
   - The announce gate refuses a set with two keys.
   - The re-check judges the surviving picks. With an owner key they cannot diverge, but the branch is written generally, with the weaker reading `setRuleConflictLocked` already uses.
   - The enumerator builds sets within one key group.
   - The picker greys candidates outside the first pick's group.
3. **Counts.** `fillableCountLocked` answers the largest key group, so an exact "four target cards" (Pestilent Cauldron) is not offered when no graveyard holds four.
4. **Retargeting.** The offer narrows against the keys of slots that stay. `retargetCheckLocked` judges the final set (115.7e), so changing every slot to another graveyard is accepted.
5. **Not in scope.** Costs that exile or move "two cards from a single graveyard" (Night Soil, Jötun Grunt) are costs, not targets.

### Snapshot impact

None. The clause is rebuilt from the catalog row on restore. A `pick_target` pause carries no live frame after a restore, and the announce gate still enforces the rule on the answer, as it does for `Different`.

### Cards

Digsite Conservator: **Full** (its discover half is ADR 0099's). 24 other Commander-legal cards target "from a single graveyard", and two more pay a cost from one; none is catalogued. Several look as if they need nothing else, for example Decompose, Carrion Beetles, Rag Dealer, Famished Ghoul, Griffnaut Tracker and Scarab Feast. Per owner decision 6, every one that does lands with Digsite Conservator, each verified against its full oracle text, and the rest go on the row's `Waiting` list with the reason.

---

## Shared machinery

- **Xantcha needs §1 and §2 together.** The card lands only in the second of the two PRs, and then as **Full**. Control comes from ADR 0102's entry (control: an opponent), ownership from CR 108.3 (owner: the player whose deck it came from). §1 reads "may this player activate", where the controller is just one of the players who may. §2 reads the owner, never the controller.
- **The enumerator is the source of truth for both.** Per ADR 0033 §1 and the #544 rule, every gate is one function shared by the engine verb and `internal/legal`: `mayActivateLocked` for §1 and `canAttackTargetWithLocked` for §2. ADR 0105's digest is built from the enumerator, so the client's ready pips (§1) and per-attacker attack rings (§2) follow without a second rule in the client.
- **The client's popover on another player's permanent** (§1) is the one new client surface. §2's client work is a chip.
- **Snapshots.** Only §2, §3 and §4 touch the snapshot: §2 adds one `lastKnownBattlefield` field, §3 one keyed body, and §4 one player-static field and one stack-item field. All are additive or keyed within the current schema version, and none adds a closure route.

## Delivery

Each PR lands its engine change and its cards together, test first. Each also flips its registry row to implemented, adds a closed-seam fragment under `docs/engine-seams/closed/`, and corrects the row's stale notes (see Context). They are independent except where noted.

Every PR lands its named card plus every other card of its seam that needs no other missing primitive, each verified against its full oracle text. Any that needs more goes on the row's `Waiting` list with the reason (owner decision 6).

1. **Single graveyard (#1807).** The sameness rule, its four readers, the wire field and the picker. Digsite Conservator (Full), plus the plain exilers.
2. **Uncounterable, part 1: statics (#1806).** The gate is restructured into its five-source order, and the battlefield static is added. Chimil (Caveats → Full), plus the printed statics. The registry row stays partial.
3. **Uncounterable, part 2: grants, promises and marks (#1806).** It needs PR 2.
   - The `CounterShieldGrant` player-static payload, for the turn grant and the one-use promise.
   - The promise's spend at CR 601.2i.
   - The stack-item mark, and clearing it on a copy (test first).
   - The two snapshot fields.
   - The `counter_shields` player-view line.

   Cards: Veil of Summer, Bound // Determined, Domri, Anarch of Bolas, Insist, Overmaster, Mistrise Village and Vexing Shusher. The row flips to implemented here. Savage Summoning goes on its `Waiting` list.
4. **Evolve (#1805).** The token, the trigger, `evolve/grow`, `EventEvolved`, and the keyword-only creatures. Dinosaur Egg (Caveats → Full), plus the evolve cards that need nothing else, including Tyranid Prime, Propagator Drone, Renegade Krasis and Watchful Radstag if their other lines check out.
5. **Can't attack its owner (#1794).** The restriction, the predicate and its callers, the per-attacker target list and the owner chip. No card lands yet: Xantcha also needs PR 6.
6. **Any player may activate (#1793).** The flag, the gate, the enumerator, the view field, the client popover, the autopass classification and the bot's declared purpose. **Xantcha, Sleeper Agent** lands here (Full), plus the any-player cards that need nothing else.

PRs 1, 2 and 4 are small and touch nothing in combat or priority, so they can go in parallel. PR 3 follows PR 2. PR 5 goes before PR 6 so that Xantcha can land in PR 6.

## Consequences

- An activated ability is no longer always its controller's to activate. Any new code that asks "may this player activate this" must go through `mayActivateLocked`.
- Attack target legality becomes a question about a creature, not just a seat. `AttackTargetsForEffect(seat)` stays for the per-target view (taxes, limits). Legality per attacker comes from the new per-attacker list.
- Evolve is the second engine-derived keyword trigger. Printed evolve creatures with no other text need no catalog entry.
- "Can't be countered" has five sources, read at one gate: the printed rider, the mana, a mark on the spell, a static on the battlefield, and a player's grant for the turn. It stays outside the layer pass, by CR 613.11.
- The engine gains its first one-use "the next spell you cast" promise. It is stored as data on the player and turned into a mark on the spell at CR 601.2i. Later one-use promises (Savage Summoning's flash and its entry counter) can use the same spend point.
- The target set rule gains its opposite, and every future "from a single …" or "that share a …" clause uses it.

## Out of scope

- Any-player **mana** abilities (Mana Cache), and any-player abilities on a spell (Lightning Storm). Both shipped in the 2026-10-16 amendments below (#1864, #1865).
- A ScopedEffect mod kind that grants "can't attack its owner" (Elrond), and "can't be sacrificed" (Alexios).
- Savage Summoning's other two one-use promises ("can be cast as though it had flash" and "enters with an additional +1/+1 counter"). It waits on the `cant-be-countered-grant` row.
- "Can't be countered by blue or black spells" (Autumn's Veil), which depends on the counterer. Shipped in the 2026-11-25 amendment below (#6263).
- Costs from a single graveyard (Night Soil, Jötun Grunt).

---

## Open questions for the owner (answered)

These are the questions as asked. The owner's answers follow.

1. **Autopass and another player's Xantcha (#1793).** While Xantcha is out, every seat with {3} open has a legal instant-speed activation at every priority window.
   - **(a) Recommended:** an ability on a permanent you don't control does not count as a response for smart autopass. You see its ready pip only on frames where you stop anyway.
   - (b) It counts like your own abilities, so every such seat stops at every window.
   - (c) A per-player setting that defaults to (a).
2. **The bot and other players' abilities (#1793).**
   - **(a) Recommended:** the heuristic activates an ability on a permanent it does not control only when the row declares a purpose for the activator. Xantcha's would be "you draw a card; its controller, an opponent, loses 2 life". Rows with no purpose are never chosen. The model tiers see the move labelled with the permanent's controller.
   - (b) Score it like the bot's own abilities. The generic `ActivateBase` is positive, so the bot would pump an opponent's Flailing Ogre or put counters on an opponent's Feral Hydra.
   - (c) Never activate another player's ability.
3. **Showing Xantcha's restriction (#1794).**
   - **(a) Recommended:** a restriction chip on the card, "Can't attack Alice", naming the owner, beside the existing greyed target ring.
   - (b) Only the greyed ring and the refusal toast.
4. **What makes spells uncounterable (#1806).**
   - **(a) Recommended:** the printed statics (Chimil and about 20 others, "you control", "you cast" and "any player" forms), **and** the "this turn" grants (Veil of Summer, Bound // Determined, Domri, Anarch of Bolas's +1) as a player static. Both are data, read at the same gate.
   - (b) Printed statics only. The "this turn" family waits on the row.
   - (c) (a) plus the one-use "next spell you cast" promise and "target spell can't be countered". These are two more shapes, each with its own duration and ending.
5. **How far evolve goes (#1805).**
   - **(a) Recommended:** the keyword, its trigger and the CR 702.100b "evolves" event in one PR. Granted evolve (Tyranid Prime, Propagator Drone) and "whenever this creature evolves" (Renegade Krasis, Watchful Radstag) work from day one.
   - (b) The keyword and trigger only. The "evolves" cards wait.
6. **How many cards each PR lands.**
   - **(a) Recommended:** the named waiting card, plus every other card of that seam that needs no other missing primitive. Each is verified against its full oracle text in the PR, and any that turns out to need more goes on a `Waiting` list with the reason. The pools are about 38 any-player cards, 24 single-graveyard cards, 15 evolve cards with other text (Propagator Drone included) and about 20 uncounterable statics.
   - (b) Only the named waiting cards (Xantcha, Digsite Conservator, Dinosaur Egg's and Chimil's caveats). The rest are listed on each row's `Waiting` list for later batches.

---

## Owner decisions, 2026-10-01

The owner answered the six open questions on 2026-10-01. Five answers were the recommended option. Question 4 was not: the owner chose (c), the largest scope.

1. **Autopass.** An ability on a permanent you don't control does not count as a response for smart autopass (§1, decision 7).
2. **The bot.** The heuristic activates another player's ability only when the row declares a purpose for the activator. The model tiers see the move labelled with the permanent's controller (§1, decision 8).
3. **Xantcha's restriction.** A restriction chip naming the owner ("Can't attack Alice") sits beside the greyed target ring (§2, decision 4).
4. **Uncounterable: option (c).** The scope is:
   - the printed statics;
   - the "this turn" player grants;
   - the one-use "next spell you cast can't be countered" promise;
   - "target spell can't be countered".

   §4 covers all four shapes: their durations and endings, where each is stored, and how each reaches `spellCantBeCounteredLocked`. The work is split across Delivery PRs 2 and 3.
5. **Evolve.** The keyword, its trigger and the CR 702.100b "evolves" event ship in one PR (§3, decision 3).
6. **Cards.** Each PR lands its named card plus every other card of its seam that needs no other missing primitive, each verified against its full oracle text. Any that needs more goes on the row's `Waiting` list with the reason.

---

## Amendment (2026-10-01): §4 delivery PR 3 as built (#1806)

§4 shipped as decided. Four details differ from the text above, none of them in behaviour:

- **Names.** The printed static is `game.CounterShieldStatic` (PR 2), because `game.CounterShield` is the shield counter. The player-static payload is `game.CounterShieldGrant` and the mark is `game.CounterShieldMark`, as decided.
- **The grant's fields.** `CounterShieldGrant` is `{Active, Whose, Filter, NextOnly, Except, Text}`. `Active` is the presence bit, because the zero grant (every spell, "you control") is Veil of Summer's real one, the argument `CastBanRule.Kind` makes. `Text` is the printed clause, for the player panel. `Source` and `Label` are the `PlayerStatic`'s own fields, as on every other payload, not copies inside the grant.
- **Savage Summoning's row.** Decision 6 and Delivery put it on this row's `Waiting` list while the row flips to implemented, and the registry refuses an implemented row with cards waiting on it (`TestWaitingCardsAreNotComplete`). It is on a new missing row, `next-spell-promises`, with the reason. The five printed-static cards PR 2 left on the row moved to rows for their real blockers: Spider-Punk to `riot`, and new rows `damage-cant-be-prevented` (Frenzied Baloth), `rebound` (Taigam, Ojutai Master), `disturb` (Malevolent Hermit // Benevolent Geist) and `more-than-meets-the-eye` (Goldbug). The new rows are tracked on the S50 tracker, #1784, until each has an issue of its own.
- **Veil of Summer** is Caveats, not Full: "hexproof from blue and from black" is not a keyword the engine has (ADR 0038 §6), so that sentence grants nothing, which is weaker than printed.

The player view's `counter_shields` line is public, like `end_gates`, and the client shows it as a NO COUNTER badge on the seat.

---

## Amendment (2026-10-01): §1 delivery PR 6 as built (#1793)

§1 shipped as decided. These details differ from the text above, none of them in behaviour:

- **The gate's name.** It is `game.MayActivate(player, source, zone, ab)`, exported and lock-free: it reads only the card and the row, so the enumerator and the view call it as they are, without a `Locked` twin. The activation path asks it after the index lookup, so the answer is about the row named. Before the lookup it keeps the cheap refusal for a non-controller when the permanent has no any-player row at all (`HasAnyPlayerAbility`), so a refused activation still costs nothing and names nothing.
- **The purpose's shape.** `game.ActivationPurpose{Draws, ControllerLosesLife}`, the printed amounts, on the wire as the row's `purpose: {draws, controller_loses_life}`. The zero value is "no purpose". Register refuses a purpose on a row that is not `AnyPlayer`.
- **The per-seat row.** Decision 5 said the shared row's stamps stay the controller's and the activator's price rides a per-seat carrier. As built, every seat that does not control the permanent gets its own copy of each `AnyPlayer` row, re-stamped with that seat as the activator (price, life, condition, timing, exhaust, the board-wide gate's reason, and the cost-option lists), through the #1369 `abilityOffers` carrier, so a discard option out of that seat's hand reaches that seat alone. The other rows on that copy are the controller's public ones. Whether the row is live is still the digest's answer.
- **The move label.** The enumerator's label for a row on a permanent the seat does not control is "Xantcha, Sleeper Agent (controlled by Alice): {3}: …".
- **The log line.** A new public log kind, `activate_across`, narrates only an activation of another player's permanent. `EventActivateAbility` carries that permanent's controller in `Target` for it, and `uuid.Nil` for every ordinary activation, which stays off the log as before.
- **ADR 0105 §2's "never mark opponents' cards"** now has one exception: a permanent another player controls lights exactly when the viewer's own digest lists it, which happens only for its any-player rows.

---

## Amendment (2026-10-07): "the next spell you cast" promises beyond uncounterability (#1852)

§4 decision 3 built the one-use promise for "can't be countered" and left the rest of the family open. It shipped as one data payload, `PlayerStatic.NextSpell` (`game.NextSpellPromise`), spent at the same CR 601.2i moment by `spendNextSpellPromisesLocked`, which `castSpellLocked` calls beside `spendCounterShieldPromisesLocked`. The two promise kinds stay separate: Insist and Overmaster keep `CounterShieldGrant{NextOnly}`, and a new card that wants uncounterability alongside another rider sets `NextSpellPromise.CantBeCountered`, which spends into the same `StackItem.CantBeCountered` mark.

The riders are read at three different times, which is why the promise is data and not a callback:

- **Flash is read before the cast.** `castTimingVerdictLocked` folds a live matching promise into the verdict a per-player timing statement already feeds, so `CastSpell`, the enumerator and `castable_here` agree through `CastTimingOpenLocked`. It is spent by any cast the filter matches, including one made at sorcery speed.
- **A cost reduction and affinity are read while pricing.** `activeCostModifiersLocked` binds each live matching promise as one more CR 601.2f reduction (generic mana only, floored at the generic component). Affinity counts the permanents of a card type the caster controls when the cast is priced. Pricing never spends the promise, so a cast that cannot be paid for leaves it.
- **An extra counter is read after the cast.** The spend writes a `PromisedCounter` onto the spell's stack item, and `applyCastEntryCountersLocked` seeds it into the entry event, so Doubling Season and Hardened Scales see it. Like the other marks it lives on the object: a copy never has it (CR 707.10) and it ends with the item (CR 400.7).

A rider none of these covers registers a body with `RegisterCastFollowUp` and names it in `NextSpellPromise.FollowUp`; it runs once the spell is on the stack and `EventCast` is out. A promise lasts until end of turn unless it is granted `IndefiniteDuration` (an effect with no stated end, such as Xho Cai's).

The snapshot carries the promise on `seats[].statics[].nextSpell` and the mark on `stack[].promisedCounters`, both additive; a binary from before the field refuses a file carrying a mark, the designed rollback case. Cards: Savage Summoning, Quicken, Hardened Berserker, Kaza, Roil Chaser, Saheeli, the Gifted.

---

## Amendment (2026-10-07): "Only your opponents may activate this ability" and "Only this creature's owner may activate" (#1947)

§1 decision 1 made the permission part of the ability and left the other direction open: a row only the controller's opponents may use (Clergy and Knight of the Holy Nimbus), and a row only the owner may use (Personal Incarnation, whose controller can be a thief). Both ride the predicate decision 2 already made single.

- **Two more bits beside `AnyPlayer`**: `ActivatedAbility.OpponentsOnly` and `OwnerOnly`, mirrored on `game.ActivatedAbilityShape`. At most one of the three is set. A copy or a layer-6 grant carries them, and ability removal takes them, for the same reason `AnyPlayer` does.
- **`game.MayActivate` reads them on the battlefield**: opponents-only is every player but `source.Controller`; owner-only is `source.Owner` alone. So the controller of a stolen Incarnation is refused and its owner is not. Off the battlefield CR 108.4a is unchanged. `HasAnyPlayerAbility`, the enumerator's and the activation path's fast negative, now means "some row names an activator other than the controller" (`ActivatedAbilityShape.ReachesAcross`); the named row is still held to `MayActivate`, so a controller visiting its own Clergy is offered nothing.
- **Registration** shares `checkAnyPlayerAbility`: two named activators on one row, the `{T}` / loyalty / crew / sacrifice-this components and a non-battlefield zone are refused as for `AnyPlayer`, and so is a `Purpose` on an opponents-only row, which the bot never reads (the heuristic reaches across only for an any-player row that declares one, decision 8; a bot that owns a stolen Incarnation therefore never activates it, which is weaker than printed, never stronger).
- **Wire**: `opponents_only` and `owner_only` on `activated_abilities[i]`, additive. The per-seat copy a non-controller receives (decision 5) is filed for these rows exactly as for `any_player` rows. The controller's own opponents-only row (and a thief's owner-only row) is the client's to grey, from the card's `controller` and `owner` (`rowOpenToViewer`); whether a row is live for a seat is still only the digest's answer.
- **Bots and models**: the enumerator offers the row to exactly the seats `MayActivate` names, so a model tier sees a Clergy it may activate against, labelled with the controller as for any-player rows, and `legal`'s dispatch test pins that the engine accepts every offered move (#544).
- **`effects.RedirectToSourceOwner`** is Personal Incarnation's "is dealt to its owner instead" (ADR 0108 §9's `RedirectTo`), read from the source object's owner at resolution.

Not shipped here: Martyrdom's granted "Only you may activate this ability". Its activator is whoever cast the granting spell, which is not the creature's controller once the creature has changed hands, and an `AbilityGrant` bundle is registered by key with no per-grant player. Shipping it on the creature's controller would let a creature stolen after Martyrdom resolved hand its new controller the ability, which is stronger than printed. It shipped in the 2026-10-09 amendment below.

Cards: Clergy of the Holy Nimbus, Knight of the Holy Nimbus, Personal Incarnation.

---

## Amendment (2026-10-09): "Only you may activate this ability" on a granted ability (#1947)

The 2026-10-07 amendment left Martyrdom for the one thing it lacked: a granted row's "you" is the player who cast the granting spell, and nothing recorded that player. This closes it with the smallest extension, a fourth activator beside the other three.

- **`GrantedAbility.Activator`.** The layer pass already writes one `GrantedAbility{Key, Source}` per grant. It now also records the granting effect's "you": the static source's controller for a granting permanent's static, and for a duration grant (`ModGrantAbilities`, ADR 0093 PR 4) the `ScopedEffect.Controller` the record was registered with, read once when the spell resolved (CR 611.2c). `Characteristic.GrantAbility` takes it as its third argument, the one writer. It is the "you", not a reference to a card, because the spell has gone to the graveyard by the time anyone asks. `AbilityOrigin` carries it as `Activator` on each granted row.
- **`ActivatedAbility.GrantorOnly`**, mirrored on `game.ActivatedAbilityShape`: the row's only activator is that recorded player. `game.MayActivate` gains an `AbilityOrigin` parameter and answers `origin.Granted() && origin.Activator == player` for such a row, and nobody when the origin records no one (weaker than printed, never stronger). The three callers (`ActivateCatalogAbility`, the enumerator's `abilityMovesForSource`, and the view through the digest) pass `origins.At(index)`, the same origin list they already held for the row's `ref`. `ReachesAcross`, and so `HasAnyPlayerAbility`, includes it, so the engine's and the enumerator's fast negative still lets a player who does not control the creature reach it.
- **A control change** is the point of the design. The recorded player does not move with the creature: a Martyrdom creature stolen after the spell resolved is not activatable by its new controller, and the caster can still activate it. Likewise the activation puts the ability on the stack under the activator (CR 602.2a, 113.8), so "you" in the effect is the caster, and the damage goes to the creature whoever controls it.
- **Registration.** `GrantorOnly` counts with the other named activators (at most one per row), is refused beside `{T}`, loyalty, crew, sacrifice-this, exert and a non-battlefield zone, and is refused with a `Purpose` as opponents-only is. It is also refused on a card's own row (`checkGrantorOnlyIsGranted`): only a bundle's row has a grantor. A bundle named by a copy's "except it has" clause has no layered grant to read a player from, so a `GrantorOnly` row there is open to nobody. No card does that today.
- **Wire**: `grantor_only` and `activator` (the player ID) on `activated_abilities[i]`, additive. The per-seat copy is filed for the row as for the other named activators. The client's `rowOpenToViewer` opens it to the viewer whose ID is `activator`, so the creature's controller sees it greyed ("not open to you") and the caster, who may not control the creature, sees it live.
- **Bots**: unchanged. The enumerator offers the row to exactly the seat `MayActivate` names, so a bot that cast Martyrdom on its own creature is offered the redirection through the ordinary own-permanent path. The heuristic reaches across to a permanent it does not control only for a row that declares a `Purpose`, and a grantor-only row declares none, so a bot whose Martyrdom creature was stolen never activates it, which is weaker than printed.
- **The redirection** needs nothing new. `effects.RedirectDamage{Protect: ShieldClause(0), Amount: 1, To: RedirectToThis}` protects the clause's target (a creature, planeswalker or player, `targetCreaturePlaneswalkerOrPlayer`) and deals the damage to the creature that has the ability: the reverse of Personal Incarnation's direction, in the same primitive.

Cards: Martyrdom (Full).

---

## Amendment (2026-11-25): "Only the player this creature is attacking may activate this ability" (#6170)

Capricopian names a fifth activator: the player the creature is attacking. It rides the same predicate with nothing stored.

- **`ActivatedAbility.DefendingPlayerOnly`**, mirrored on `game.ActivatedAbilityShape`. `game.MayActivate` answers `source.AttackingTarget == player` (and never the controller) for such a row. `Card.AttackingTarget` names a seat only while the creature attacks a player, so a creature that is not attacking, or attacks a planeswalker or a battle, or attacks nothing after its target left combat (CR 506.4c), has no activator. A reselection (CR 508.7) moves the activator with the attack, and the row closes when combat ends. `ReachesAcross` includes it, so the activation path's and the enumerator's fast negative lets the attacked seat reach the permanent.
- **Registration** counts it with the other named activators (at most one per row) and refuses it beside `{T}`, loyalty, crew, saddle, sacrifice-this, exert, a non-battlefield zone or a `Purpose`, as for opponents-only.
- **Wire**: `defending_player_only` on `activated_abilities[i]`, additive. The per-seat copy is filed as for the other named activators. The client's `rowOpenToViewer` opens the row to the viewer whose seat is the card's `attacking_target` with an `attacking_target_kind` of player; every other viewer, the controller included, sees it greyed or not at all. Whether it is live is still the digest's answer.
- **Bots**: the enumerator offers the row to exactly the seat `MayActivate` names. A defending-player row declares no `Purpose`, so the heuristic never reaches across to activate it, which is weaker than printed.
- **"Reselect which player"**: `game.ReselectAttackPrompt.PlayersOnly` narrows the CR 508.7 prompt's options to players as it is built. Nothing about it is stored on the prompt.

Cards: Capricopian (Full).

---

## Amendment (2026-10-07): §5's held cards, one released (#1807)

§5 shipped with four cards of the "from a single graveyard" family held for their other text. One of those holds has lapsed without any change to this ADR's machinery: Qutrub Forayer waited on "target creature that was dealt damage this turn", and the engine has recorded that since Covert Cutpurse (#1855, `DealtDamageThisTurn`, which reads the turn's damage events and treats a creature that entered afterwards as a new object, CR 400.7). The card is built on the two halves that exist: a modal enters trigger (CR 700.2) whose first bullet targets a damaged creature and whose second bullet is the `Same` clause (`upToNCardsFromASingleGraveyard(2)`). Each bullet reads its own target group by occurrence (`ModeTargets`), so the second bullet's `exileTheModesTargetCards` re-checks each pick at resolution (CR 608.2b) and the sameness rule is judged at announce exactly as for a spell. A bullet with no legal target cannot be chosen (CR 603.3c), so with no damaged creature on the table only the graveyard bullet is offered; the enumerator and the bot take the mode through the existing mode-pick path, so no new choice exists. Full, no caveat.

Still held, each for text outside this ADR: Martyr of Bones (a "reveal X black cards" activation cost), Feral Deathgorger // Dusk Sight (Omen, CR 720.3d) and Spellweaver Helix (casting a copy of an exiled card).

---

## Amendment (2026-10-16): "Any player may activate this ability" on a mana ability (#1864)

§1 decision 1 refused `AnyPlayer` on a mana ability and listed Mana Cache under Out of scope: the mana path asked the CR 602.2 controller question on its own, and Mana Cache also needs "only during their turn before the end step". This closes it on the same option A: a bit on the row, read through one gate.

- **The declaration.** `effects.ManaAbility.AnyPlayer`, mirrored on `game.ManaAbilityShape`. CR 602.1b makes the permission part of the ability, so a copy or a grant of the row carries it and ability removal takes it, as on the CR 602 row. `Register` refuses it beside a `{T}`, sacrifice-this, exert, put-a-counter or exile-this component and on a row that functions off the battlefield, for decision 1's reason: no printed any-player mana ability has one, and who may tap another player's permanent would be an untested rule.
- **The gate.** `game.MayActivateMana(player, source, zone, ab)`, `MayActivate`'s twin for the CR 605 list: on the battlefield the controller, or anyone when the row is `AnyPlayer`; off it the CR 108.4a owner. `ActivateManaAbility` asks it after the index lookup and keeps the cheap refusal before it for a permanent with no any-player mana row (`HasAnyPlayerManaAbility`). The enumerator's `manaMoves` visits another player's permanent only for such a row and holds each row to the same gate, so the bot and the client are offered exactly what the engine accepts (#544). Arrest and the board-wide gate still apply to everyone: they restrict the object, not the activator.
- **What the activator does.** The activator pays the cost (CR 602.1a). A counter cost in the self form ("Remove a charge counter from this enchantment") names the source whoever controls it, so the counter-cost validator lets a player who may activate the row remove counters from that source and from nothing else of another player's (`counterCostPayerMayUse`). The mana goes into the activator's pool (CR 106.4), the `Condition`'s `controller` argument is the activator (CR 109.5), so Mana Cache's "their turn" is `IsYourTurn(g, controller)`, and the exhaust and once-per-turn tallies stay keyed by object (CR 602.5b).
- **The view and the digest.** `mana_abilities[i].any_player`, additive. Every seat that does not control the permanent gets its own copy of the mana rows through the `abilityOffers` carrier, with each `AnyPlayer` row re-stamped for that seat (condition, counter options, price), as decision 5's amendment does for the CR 602 rows. ADR 0105's digest needs no change: the enumerator's mana move lands under the permanent's ID in `mana_abilities` for the activator alone.
- **The client.** A seated viewer's click on another player's permanent with a live any-player mana row taps it for mana as its own source would be tapped, and its popover and override menu list only those rows; the action is sent as the viewer. ADR 0105's drop pip lights on that permanent when the viewer's digest lists the row. Smart autopass is unchanged: a mana move is never a response unless it interacts (#2853), and this one does not.
- **The log.** `EventManaAbilityActivated` carries the permanent's controller in `Target` when somebody else activated its any-player row, exactly as `EventActivateAbility` does, and the public log tells it as `activate_across` ("Bob activated Alice's Mana Cache"). Every other mana activation stays off the log (CR 605.3b).
- **The auto-tapper and the bot.** The auto-tapper plans only a source with `{T}`, a sacrifice-this or a declared once-each-turn free row, so it never spends Mana Cache's counters, for its controller or anyone else: the activator floats the mana from the board, as with Pentad Prism. This is the planner's existing posture, not a new limit: it costs the player a click, not an option. The heuristic never chooses a bare mana move (`ManaFloat` is priced below passing), so decision 8's "no purpose, no reach" holds without a purpose on the row; the model tiers see the move, labelled with the controller.

Snapshot impact: none. The flag is catalog data, and the event field is the same `Target` the log projection already reads.

Cards: Mana Cache (Full).

---

## Amendment (2026-10-16): abilities of a spell on the stack (#1865)

"Out of scope" above listed two any-player cards, and the amendment above took Mana Cache. This one takes Lightning Storm, whose ability belongs to a spell. "Lightning Storm deals X damage to any target, where X is 3 plus the number of charge counters on Lightning Storm. Discard a land card: Put two charge counters on Lightning Storm. You may choose a new target for it. Any player may activate this ability but only if Lightning Storm is on the stack." It is the only card that prints an activated ability working on the stack: a search of the Scryfall dump of 2026-10-13 for "only if/while … is on the stack" and "activate … on the stack" finds it alone. The rest of this section is checked in the code on `origin/develop` at `e2466a70` and against the pinned Comprehensive Rules (September 25, 2026).

### The rules

- **CR 113.6:** "Abilities of an instant or sorcery spell usually function only while that object is on the stack." The card's activation instruction says so of this one, and **CR 602.1b** makes that instruction (and "Any player may activate this ability") part of the ability, functioning at all times.
- **CR 602.2:** only an object's controller may activate its ability "unless the object specifically says otherwise". **CR 112.2:** "A spell's controller is, by default, the player who put it on the stack. Every spell has a controller." So the battlefield's rule (decision 2) applies to a spell unchanged.
- **CR 602.1a / 109.5 / 113.8:** the activator pays the cost (their own land card), controls the ability, and is its "you": the player who activated it chooses the new target, not the spell's controller. The issue text said the spell's controller; the rules say otherwise.
- **CR 115.7d:** "choose new targets" lets the chooser leave a target unchanged; a changed target must be legal. Legality is the spell's, so hexproof and protection are judged against Lightning Storm and its controller.
- **CR 122.1 / 400.7 / 707.2:** counters sit on the spell object, cease to exist when it changes zones, and are not copied. A copy of Lightning Storm starts with none.

### What existed

The source of an activation is already found in whatever zone holds it (`findCardAndZoneLocked`, ADR 0062), the stack included. `Card.Controller` on the stack is layer 2's answer (`stackControlPassLocked`, ADR 0104). Counters can be put on any card in any zone through the replacement window (`AddCounterByForEffect`). CR 115.7's retarget, with the item's own legality and a chooser who is not the item's controller, is `game.OfferRetargetForEffect` (ADR 0019's amendments, `effects.ChangeTargets`), and its prompt is data, so a table waiting on it is a restore point. The spell card on the stack, its counters included, is already in the snapshot.

### Decision

1. **Declaration.** A row declares `Zones: []game.ZoneKind{game.ZoneStack}`, as a cycling row declares the hand. `effects.Register` now allows `AnyPlayer` (and the other named activators) on a stack row; every other non-battlefield zone is still refused. The cost components that need a permanent are refused there as for any non-battlefield zone.
2. **Who may activate.** `game.MayActivate` answers for `ZoneStack` exactly as for the battlefield: the spell's controller, or anyone for an `AnyPlayer` row. `ActivateCatalogAbility` gains the stack arm beside the battlefield one: a non-controller is let past only when the spell has a row that reaches across, and the named row is then held to `MayActivate`. Arrest-style "its activated abilities can't be activated" restricts a permanent and is not asked of a spell; the board-wide gate (Pithing Needle naming it) is asked as for every activation. The announce event's `Target` names the spell's controller when somebody else activated it, so the log reads "Bob activated Alice's Lightning Storm".
3. **The effect acts on the spell only while it is the same object.** `game.AbilitySourceSpellForEffect(item)` is the spell the ability came from while it is still on the stack with the epoch the ability was activated from (CR 400.7). Countered or resolved in response, the ability does nothing: no counters on the card in the graveyard, and no prompt.
4. **The enumerator** walks the stack after the other zones, through the same `abilityMovesForSource`: the seat's own spells, and another player's for the rows that reach across. The fast negative is `game.HasStackAbility`, since almost no spell has such a row. The label names the spell's controller for a non-controller, as for a permanent.
5. **The view.** `stampStackAbilities` puts each seat's own copy of the rows on the stack card's `zone_abilities`, stamped with that seat as the activator (its price, verdicts and the land cards in its own hand), through `castOffers`; `FilterViewFor` now promotes the viewer's copy on the stack as it does in exile. Only the rows `MayActivate` opens to that seat are filed, and a spectator gets none. ADR 0105's digest needed no change.
6. **The client.** Every stack surface (the docked card and the four lane styles) draws a button per row beside Counter (`StackAbilityButtons`, labelled `L.stackAbility`), live while the viewer holds priority, and hands the row to Board's announce chain, which asks for the land card as it does for cycling. The spell's counters are a chip ("2 charge").
7. **Autopass.** The row declares `Answers: AnswerPrevent` (it redirects damage, ADR 0142), which is threat-gated (the ADR 0009 amendment of #3555): it counts as a response only for a seat an opponent's item threatens, which is the player the storm is aimed at. Decision 7's "another player's permanent is never a response" is about a permanent that sits on the table for the rest of the game; a spell's ability exists only while the spell waits, so it is a real response window and is classified like any other move. The client's `activatesAcross` reads battlefield controllers only, so it needed no change.
8. **The bot.** Decision 8 applies to a spell as to a permanent: the heuristic reaches across to another player's spell only for a row whose `Purpose` it prices, and Lightning Storm's declares no draws or life loss, so a bot never pumps an opponent's storm (which may be aimed at it). On its own storm it prices the activation as any other row: the flat activation value less what the discarded land is worth to it. Redirecting a storm aimed at the bot is a follow-up.

### Snapshot impact

None. `Zones`, `AnyPlayer` and `Purpose` are catalog data. The ability item names its catalog row (ADR 0041 P9) and restores from it; the counters ride the spell card, which the stack zone already carries.

### Cards

Lightning Storm (Full).

---

## Amendment (2026-10-16): attacking certain players as though it didn't have defender (#1936)

Weathered Sentinels: "This creature can attack players who attacked you during their last turn as though it didn't have defender." ADR 0108 §6 shipped the condition (`AttackedYouDuringTheirLastTurn`). What was missing is a waiver of defender that names WHOM the creature may attack. It is §2's per-target shape turned the other way: §2 forbids some targets to a creature that may otherwise attack, and this permits some targets to a creature that may otherwise attack nothing.

### The rules

- **CR 702.3b:** "A creature with defender can't attack."
- **CR 609.4:** an "as though" effect "applies only to the stated effect … For all other purposes, treat the game normally." The creature keeps defender: a card that counts creatures with defender still counts it, and only the refusal of this attack is lifted.
- **CR 508.1c / 508.1d:** defender is a restriction on the declaration, so CR 508.1d's maximum is counted "without disobeying" it. A goaded Sentinels attacks if able (CR 701.15b), and it is able only at a player the waiver reaches.
- **CR 508.1b:** each attacker attacks a player, a planeswalker or a battle. An attack on a planeswalker or a battle is neither an attack "on you" for the condition (ADR 0108 §6 already reads it so) nor an attack on "a player" for the permission.

### Options

- **A. A waiver on the characteristic, asked per target (chosen).** `Characteristic.DefenderWaivers []DefenderWaiver{Source, SourceName, OnlyPlayersWhoAttackedYou}`, written by an ordinary layer-6 static and only ever appended to. One function, `defenderRefusalLocked(attacker, target)`, is CR 702.3b: nil without defender, or when a waiver covers the target.
- **B. Lose the keyword while the condition holds**, as Stalked Researcher and Ghalta write the every-target form. It cannot be per target: the condition is about the defending player, and a creature either has the keyword or does not. In Commander it would let the Sentinels attack every opponent once any one of them had attacked you, which is stronger than printed.

### Decision (A)

1. **Where defender is asked.** `AttackerEligible` knows no target, and is the one attacker-side list that the bulk verb, the enumerator and the CR 508.1d search share (#544). It lets a creature with defender through only when the creature has a waiver. `canAttackTargetWithLocked` asks `defenderRefusalLocked` last, after CR 506.2 and the creature's restrictions, which is where the single verb has always refused defender. `AttackTargetsForAttackerForEffect` and `attackRequirementCandidatesLocked` drop a target it refuses. So both declaration verbs, the enumerator, the ADR 0105 digest's `attack_targets`, the client's per-attacker gate and the bot all read the one answer, and no client or bot code changes.
2. **The condition** is read live at declaration, per target: `AttackedYouDuringTheirLastTurn(target, attacker.Controller)`. "You" is the creature's current controller, so a stolen Sentinels answers to its new controller's history.
3. **The refusal.** A creature with defender and no waiver keeps the bare `ErrDefender`. One whose waivers miss the target gets a `*DefenderWaiverError` wrapping it: "Weathered Sentinels has defender: it can attack only players who attacked you during their last turn."
4. **The every-target form for a turn** is a `ScopedEffect` mod kind, `waiveDefender` (`WaiveDefenderMod`, layer 6), which appends a waiver with no clause. Hightide Hermit's "Pay {E}{E}: This creature can attack this turn as though it didn't have defender" is an until-end-of-turn record of it (CR 514.2). It is an effect, not an ability the creature gains, so a "loses all abilities" leaves it. The cards that already lift defender by losing the keyword keep doing so: they differ only to a card that counts creatures with defender, and moving them is not in scope.
5. **Ability removal.** The Sentinels' waiver is its own static, applied only while it has its abilities, and a creature that loses all abilities loses defender with them.
6. **The view** carries nothing new. Whom the creature may attack is the digest's per-attacker answer, as in §2.

### Snapshot impact

`DefenderWaivers` reaches the snapshot only through `lastKnownBattlefield`, as `AttackTargetRestrictions` does, and `waiveDefender` is a new mod kind. Both are additive under the current schema version.

Cards: Weathered Sentinels, Hightide Hermit (Full).

---

## Amendment (2026-10-16): abilities that can't be countered (#2014)

§4 built the gate for spells only. To counter an *ability* is the same act, "cancel it, removing it from the stack" (CR 701.6a), and Spider-Punk's "Spells and abilities can't be countered" says that can't happen to any activated or triggered ability (CR 101.2). Stifle, Disallow, Tale's End, Voidslime, Sublime Epiphany's second mode and every ward trigger counter abilities today, so the clause has something to stop. This extends §4 on its own option A: one more source at the one gate, not a characteristic stamped on the stack item.

- **The declaration.** `game.CounterShieldStatic.Abilities bool`: the battlefield static covers activated and triggered abilities on the stack as well as spells. `effects.SpellsAndAbilitiesCantBeCountered(label)` builds Spider-Punk's any-player form. It rides `Spec.SpellsCantBeCountered`, so it is catalog data read live off the battlefield and keyed by `CatalogAbilityKey`, like every §4 static: it ends when its source leaves, phases out or loses its abilities (CR 611.3a, 604.2, 613.1f).
- **The gate.** `abilityCantBeCounteredLocked(item)` is the ability half of the gate. It asks the battlefield statics with `Abilities` set. `Whose` is judged against the ability's controller: "any player" covers every ability, "you control" covers its controller's, and "you cast" covers none, because an ability is activated or triggered, never cast. `Spell` narrows the spell half only. It has no other source, because no card prints a rider, a turn grant or a mark for an ability.
- **The verbs.** `CounterTargetForEffect`, `CounterTargetToZoneForEffect` and `CounterSpellToLibraryThenForEffect` ask it for an activated or triggered item before `counterAbilityLocked`. The counter-unless-paid decline (ward included) goes through `CounterTargetForEffect`, so it follows. As with a spell, a covered ability stays a legal target: the Stifle resolves and does nothing, and it does not fizzle. The sandbox's manual `CounterAbility` is the table's override and, like `CounterSpell`, asks nothing.
- **What the table sees.** `StackItemView.cant_be_countered` is now set on an ability item too, from the same gate, and the stack lane's chip is worded for an ability. The field already existed, so the wire change is a value it can now carry, not a new field.
- **A mana ability** never reaches the stack (CR 605.3b), so nothing about it changes.

Snapshot impact: none. The flag is catalog data.

Cards: Spider-Punk (Full). Its riot, "Other Spiders you control have riot" and "Damage can't be prevented" already worked (ADR 0109 §10, ADR 0107 §5). The riot grant is not narrowed to creatures: "Spiders" names a creature type, which a kindred permanent shares (CR 205.3m). No other Commander-legal card prints "abilities can't be countered".

## Amendment (2026-10-29): "creatures with flying can't attack you" (#4601)

§2's restriction list had a fixed-player clause (`NotPlayer`, #3400) that also covers the player's planeswalkers, and a per-player static for the Arboria shape (`PlayerMustHaveActedLastTurn`, #1997) that filters nothing about the attacker. Storm, Windrider prints "Creatures with flying can't attack you": the player alone, and only attackers with a characteristic. No registered card said it. This extends the same list rather than adding a second mechanism, so every declaration-time reader (both verbs, the CR 508.1d search, the enumerator and the bot's attack targets, the digest) follows with no new call site.

- **`NotPlayerOnly bool`** narrows `NotPlayer` to the player alone. A planeswalker or battle that player controls stays a legal target.
- **`OnlyAttackersMatching []PermanentQuery`** makes the whole restriction bind only an attacker that matches any query, judged on its effective characteristics when attackers are declared (CR 508.1c). The static writes the restriction onto every creature, any controller's, and this filter chooses, rather than the static's `AppliesTo`, which runs inside the layer pass where a granted keyword may not have landed yet. A creature that gains or loses flying before the declaration is judged as it then stands. Plain data, so the characteristic stays snapshot-safe.
- **`effects.CreaturesMatchingCantAttackYou(label, queries...)`** is the card-side constructor. "You" is the controller of the printing permanent, read when the layers run. The source is that permanent, so the restriction ends with it, and a creature losing all abilities keeps it.
- **The view.** `viewOfAttackTargetRestrictions` leaves a filtered restriction out, because it needs the board. `DefenderRefusalsForEffect` adds its row (player only, reason "it's a creature with flying") only while the filter binds that creature, so a creature that loses flying drops the chip.

Snapshot impact: two additive fields on `AttackTargetRestriction` (`NotPlayerOnly`, `OnlyAttackersMatching`), recorded with `-update-shape` under the current version. A file written before restores with both zero, which is the old behaviour.

Cards: Storm, Windrider (Full). Its block clause is Chaosphere's blocker-side rule scoped to the controller's creatures, and its cast trigger records the targeted creatures as objects, as Orvar does.

## Amendment (2026-10-30): a power bound on the attacker filter, gated on the crown (#4659)

Queen Mother Ramonda prints "As long as you're the monarch, creatures with power 2 or less can't attack you." That is the #4601 shape (players only, a filter on the attacker) with two more facts: the filter reads a power, and the whole static applies only while its controller holds the crown. Both reuse what is there.

- **`PermanentQuery.PowerAtMost` and `PowerAtLeast`, each with a `Has…` flag.** A closed, plain-data bound on a permanent's power, read live by `matchesLocked` off `PowerForComparison`: the layers and the P/T counters, not clamped (CR 208.1, 613.4). A flag beside the number because zero is a real bound and a `ScopedEffect` holds no pointers (`TestScopedEffectIsPureData`); `WithPowerAtMost(n)` and `WithPowerAtLeast(n)` set a pair. They work in any `PermanentQuery` reader, so the attack filter judges the attacker's power when attackers are declared (CR 508.1c): a creature pumped to 3 before the declaration may attack, one shrunk to 2 may not. `Equal`, `Noun` ("creature with power 2 or less", which is the chip's reason) and `clonePermanentQueries` carry them. `matchesCharacteristic`, the snapshot-of-a-characteristic matcher the damage-prevention filters use, never matches a bounded query, as it never matches `Enchanted`: a characteristic has no counters, so it can't say a power.
- **The monarch condition is the static's, not the restriction's.** `effects.CreaturesMatchingCantAttackYouWhile(label, while, queries...)` takes a `func(*game.Game, you uuid.UUID) bool` and gates the static's `AppliesTo` on it, the way Entourage of Trest's extra block is gated (`YoureTheMonarch`). The condition is a layer input read when the layer pass runs, and `EventMonarchChanged` already invalidates the layers, so the restriction follows the crown with no creature moving. `CreaturesMatchingCantAttackYou` is the same constructor with no condition. The attacker's power is not part of the layer pass: it stays the filter's, read at declaration, for the reason given in the #4601 amendment.
- **No new engine call site.** Both declaration verbs, the CR 508.1d search, the enumerator, the bot's attack targets and the digest already go through `canAttackTargetWithLocked`, and the chip through `DefenderRefusalsForEffect`; a view test pins the chip and the digest for a power bound.

Snapshot impact: four additive optional fields on `PermanentQuery`, which a snapshot carries inside `AttackTargetRestriction.OnlyAttackersMatching`, a scoped effect's mod queries and the damage filters. Recorded with `-update-shape` under the current version; a file written before restores with both nil, which is the old behaviour. No closure field is added.

Cards: Queen Mother Ramonda (Full).

## Amendment (2026-11-18): a resolved "can't attack those players this combat" (#5897)

Chaos Dragon prints "At the beginning of combat on your turn, each player rolls a d20. If one or more opponents had the highest result, this creature can't attack those players or planeswalkers they control this combat." §2 covered restrictions written by a static. A resolved effect on one creature already existed as data: `ModCantAttackPlayer` (#3400, Promise of Loyalty), a layer-6 scoped-effect mod that appends §2's `AttackTargetRestriction{NotPlayer}`, so both declaration verbs, the CR 508.1d search, the enumerator the bot plays from, the digest and the chip already read it. Chaos Dragon reuses it with an until-end-of-combat duration (CR 511.2). Two things were missing:

- **An effect is not an ability.** `ModCantAttackPlayer` attributes the restriction to the record's source. When that source is the restricted creature itself, `dropSelfAttackTargetRestrictions` treats it as the creature's own ability, so a later "loses all abilities" took it. That is right for a granted ability (Veiled Serpent), but Chaos Dragon's restriction is the continuous effect of a resolved trigger (CR 611.2a), not an ability the Dragon has (CR 613.1f), so it must stay. `AttackTargetRestriction.NotAnAbility bool` marks it, the removal keeps a marked restriction, and `game.CantAttackPlayerByEffectMod(player)` writes one: a `ModCantAttackPlayer` whose `Amount` carries a second bit (`cantAttackPlayerByEffect = 2`). The `Amount` is now read as bits, so the existing value 1 (`CantAttackPlayerOrPermanentsMod`) means what it did.
- **Each player rolls separately.** The card chains one `game.RollDiceThenForEffect` per player, in turn order from the active player, so every replacement of a roll (Pixie Guide, Squid Fire Knight's sticker) applies to that player's roll alone, and a roll that pauses for a question is a restore point. The running highest result and the players who reached it ride the keyed tail as data (`N` and `Carry`; key `dice/chaos-dragon-each-player-rolls`). Every opponent whose result equals the highest is protected, so ties protect each opponent in them, including a tie with the Dragon's controller.

Snapshot impact: one additive optional field on `AttackTargetRestriction` (`NotAnAbility`), recorded with `-update-shape` under the current version. A file written before it reads false, which is the old behaviour. A binary before it reads `Amount` 2 as a plain `ModCantAttackPlayer`, so the restriction still applies and only a later "loses all abilities" would wrongly remove it. The new tail key is ledgered.

Cards: Chaos Dragon (Full).

## Amendment (2026-11-24): "with equal toughness" (#6100)

V.A.T.S. prints "Choose any number of target creatures with equal toughness". It is §5's sameness rule with a second key: `game.TargetShareToughness`, the creature's toughness after the layers (CR 208.1, CR 613.4), built with `effects.WithEqualToughness()`. Nothing else changes: the announce gate refuses a set with two toughnesses (CR 601.2c), the CR 608.2b re-check judges the surviving picks together, so a creature whose toughness changed in response is illegal and so is every pick it now disagrees with, while a pick that left the battlefield is skipped and the rest stay legal; `fillableCountLocked`, the retarget offer, the enumerator and the view's `same` keys read the new key through the same `keyOf`. A non-creature has no key, as a card with no owner has none.

Snapshot impact: none. The key is a new value of an existing enum, appended after `TargetShareOwner` and never renumbered.

Cards: V.A.T.S. (Full).

## Amendment 2026-11-25: can't be countered by spells of a colour (#6263)

Autumn's Veil prints "Spells you control can't be countered by blue or black spells this turn". The turn grant (§4 decision 2) gains `CounterShieldGrant.ByColors`, the colours as a string ("UB"), so the grant stays comparable and its value copy is a deep copy. The gate reads the counterer from the resolving slot (`resolving_item.go`): the grant applies only when the item resolving is a spell that has one of those colours, read as the stack held it. A colourless or red spell and any ability (Mystic Snake's trigger is not a spell) still counter. With nothing resolving, the grant does not answer "can't be countered", so the stack chip never claims a blanket shield. The Veil's second clause, "creatures you control can't be the targets of blue or black spells this turn", is a ScopedEffect over `ScopeYourCreatures` with the new `ModCantBeTargetedBySpellsOfColors` mod (`cantBeTargetedBySpellsOfColors`, an on-disk identity). `canBeTargetedBy` reads it for spells only.

Snapshot impact: additive under v9 (`seats[].statics[].cantBeCountered.byColors`; the mod kind is a new string value).

Cards: Autumn's Veil is built by its OLD batch (b452).

---

## Amendment (2026-11-25): "You may tap lands you don't control for mana" (#6204)

Piracy: "Until end of turn, you may tap lands you don't control for mana. Spend this mana only to cast spells." CR 602.2 lets only an object's controller activate its abilities "unless the object specifically says otherwise"; here an effect says otherwise, for a player rather than for a row, so this is not the `AnyPlayer` bit. The owner decided (2026-11-24) to build it, with the auto-tapper and the client tap affordance reaching another seat's lands.

- **The state.** `Game.TapForeignLandsThisTurn`, a set of players, written by `AllowTapForeignLandsThisTurnForEffect(player)` and flushed at the turn boundary with the other "this turn" sets. Snapshot: additive (`tapForeignLandsThisTurn`). Data, no func field, so the closure census is unchanged.
- **Which rows.** "Tap … for mana" is activating a mana ability with `{T}` in its cost (CR 106.12), so a land's `{T}` rows and nothing else; a row that also sacrifices the land is refused (CR 701.21a: you can sacrifice only what you control). Lands only, read live, so a land that changes hands this turn is covered. A row the card already opens to any player keeps its own, unrestricted, answer.
- **The gate.** `Game.MayActivateManaLocked(player, source, zone, ab)` is `MayActivateMana` widened by the permission, and `MayReachManaAcrossLocked` is the fast negative. `ActivateManaAbility`, the enumerator's `manaMoves` and the view ask them, so the bot and the client are offered what the engine accepts (#544). Word of Command's "only from lands that player controls" refuses another player's land.
- **What the activator does.** As for an any-player row: the activator pays and gets the mana (CR 106.4), and controls the ability (CR 113.8), so a painland's "deals 1 damage to you" hits the activator.
- **"Spend this mana only to cast spells."** `restrictionsFor`, the one reader every mint uses (the click, a colour pick, the auto-tapper's executor), adds `ManaRestrictCast` to mana a player makes with a land they don't control under the permission. Tags are ANDed, so a land's own restriction stays.
- **The auto-tapper.** For a cast only (the payment whose spend context the restriction admits), another player's land under the permission is a candidate, marked restricted so the restricted-first ranking applies; never for an activation, the costed pass or a prompt's payment. The executor re-asks the permission and the row before it taps.
- **The view and the client.** The holder's per-seat copy of the land (the `abilityOffers` carrier) marks its `{T}` rows `any_player`, which the client reads as "this viewer may activate it", with the `purpose:cast` tag on the row. The existing any-player click and popover then tap it as the viewer. No wire field is added.
- **Bots.** No new prompt. A bot's casts go through the auto-tapper, which now plans the lands; the heuristic never takes a bare mana move.

Cards: Piracy (OLD b701, built by its batch on `AllowTapForeignLandsThisTurnForEffect`).

## Amendment 2026-11-30 — defined cost values and the enchanted creature's controller (#5458, S82)

Four printed cards define a cost's value from the board rather than letting the player choose it (CR 107.3c: "the
value of X is defined by the text of that spell or ability ... The controller of that spell or ability doesn't get
to choose the value").

### Decision 1 — X as one opponent's count

Bargaining Table ("{X}, {T}: Draw a card. X is the number of cards in an opponent's hand") and Spoils of War ("X is
the number of artifact and/or creature cards in an opponent's graveyard as you cast this spell") let the player
choose an opponent, and the opponent matters for nothing but the number. So the choice is modelled as the choice of
one of the per-opponent counts: `game.DefinedX` (plain data: a kind and, for the graveyard, card types) on
`AbilityCost.DefinedX` or on the card definition (`Spec.DefinedX`, read through `CatalogDefinedX`).
`DefinedXValuesLocked` lists one count per opponent still in the game, distinct and ascending. The announced X must be
one of them, checked with the other announce-time X checks before anything is paid (`checkDefinedXLocked`, in
`ActivateCatalogAbility` and `castSpellLocked`), and the {X} is paid at it. No opponent left leaves nothing to
announce. The legal-move enumerator offers only those values (the activated ability walks its X ladder over them; a
spell's announced X is capped at the largest count and kept only when it is one). The view sends `x_values` on the
activated row and on the caster's card (per viewer, cleared for others like `x_max`), and the client's X picker offers
exactly those values.

### Decision 2 — "Pay enchanted creature's mana cost"

Merseine's cost is the mana cost of the permanent it is attached to, read as the ability is activated
(`AbilityCost.ManaFromAttachedHost`, priced by the one pricer `AbilityManaCostAtXForEffect`), with {X} as 0 (CR
107.3h). A host with no mana cost, or no host, is an unpayable cost (CR 118.6): the activation refuses it
(`ErrUnpayableCost`), the enumerator offers nothing and the view greys the row.

### Decision 3 — "Only the controller of the enchanted creature may activate this ability"

A sixth named activator, `ActivatedAbilityShape.EnchantedControllerOnly`, beside AnyPlayer, OpponentsOnly, OwnerOnly,
GrantorOnly and DefendingPlayerOnly, and refused beside them. It needs the board, so every caller of `MayActivate`
(the activation, the enumerator, the view) now asks `Game.MayActivateForEffect`, which answers it from the source's
attachment and defers to `MayActivate` for everything else. The view names that controller in the row's `activator`
(as for a granted row's grantor), and the client opens the row to that seat alone.

Chromatic Armor's "{X}: … X is the number of sleight counters on this Aura" needed nothing new: it is
`AbilityCost.ManaPerCounter` (Skeleton Scavengers' "Pay {1} for each counter"), a cost of {1} per counter that asks
nothing.

**Snapshot and wire impact.** New optional fields only (`DefinedX`, `ManaFromAttachedHost`, `EnchantedControllerOnly`
on catalog shapes; `x_values` and `enchanted_controller_only` on the view). No closure: all data.

**Cards.** Bargaining Table, Spoils of War, Merseine and Chromatic Armor (Full). Tests:
`game/defined_cost_values_test.go` and the four cards' tests.

## Amendment 2026-11-30 — {X} defined by counters times N and by the targeted spell (#5458, S82)

Two more printed costs whose X the text defines (CR 107.3c), built on the per-counter component above
(S82 seam `defined-x-from-board`).

### Decision 4 — N mana per counter

Voodoo Doll's "{X}{X}, {T}: … X is the number of pin counters on this artifact" is `AbilityCost.ManaPerCounter` with
`ManaPerCounterTimes: 2`: two generic mana per counter of that kind on the source as the activation is announced. Zero
keeps the old one per counter. Effects builder: `XXIsTheNumberOfCountersOnThis(kind)`.

### Decision 5 — N times the targeted spell's mana value

Reflecting Mirror's "{X}, {T}: Change the target of target spell with a single target … X is twice the mana value of
that spell" is `AbilityCost.ManaFromTargetSpellManaValue: 2`. CR 602.2b runs CR 601.2c (targets) before 601.2f (the
total cost), so the one pricer (`AbilityManaCostAtXForEffect`) reads the mana value of the first announced target that
is a spell on the stack, its announced X counted (CR 202.3e), and charges that many times it; before a target is
chosen it prices {0}. `AbilityPriceReadsTargetsForEffect` answers true for it, so the legal-move enumerator prices each
target on its own and the view stamps `target_charged_mana_costs` per legal target (the #1296 path). It is the whole
mana component of an ability that targets: `effects.Register` refuses it beside another mana component or without a
target clause. Effects builder: `XIsTimesTheTargetSpellsManaValue(n)`.

**Snapshot and wire impact.** Two new optional `AbilityCost` fields; no wire field. No closure: all data.

**Cards.** Voodoo Doll and Reflecting Mirror (Full). Tests: `game/defined_x_from_board_test.go`,
`legal/defined_x_from_board_test.go` and the two cards' tests.

## Amendment 2026-12-09 — activating another player's abilities II (S82 GAP11 seam S11-13, #6479)

S10-04 (First Officer (Rank), `other_rank_activation.go`) opened another player's rank to an activator through a turn permission. S11-13 adds the battlefield half and two neighbours, each data on the catalog row; no field of `Game` holds a func, and nothing new is snapshotted.

1. **Opponents' artifacts, as though you controlled them** (The Fearsome Flock's LEVEL 4+). `CardDef.ActivatesOpponentsArtifacts` (`game.OpponentsArtifactActivation`, gated on the source's own counters, here four level counters, CR 711.2b) is read live off the battlefield through the permanent's ability key, so an ability-removing effect (CR 613.1f) or a drop below the band ends it. `MayActivateForEffect` and `MayActivateManaLocked` ask the row's ordinary activator question of the artifact as though the activator controlled it (CR 609.4), so an owner-only or opponents-only row keeps its own named activator; the fast negatives (`HasAnyPlayerAbility`, `MayReachManaAcrossLocked`) and the enumerator admit the artifact; the view files the seat's per-seat copy with every plain row marked `any_player` (docs/protocol.md). "As though" covers the activation, and paying its costs is part of it (CR 602.2h), so "{T}, Sacrifice this artifact" is payable: the Treasure case the card is printed for. The auto-tapper does not plan an opponent's artifact, as it does not plan an any-player mana row.
2. **Split second on an activated ability** (the Flock's "split second level up"). `ActivatedAbilityShape.SplitSecond` stamps `StackItem.SplitSecond`, the fact every split-second gate already reads (ADR 0007's amendment of 2026-09-24); a copy of the ability has it too (CR 707.10).
3. **An effect that activates another permanent's ability** (The Kinnan Hirer). `Game.ActivateAbilityCostingForEffect` runs each row of the named mana cost through the ordinary activation path for the effect's controller, paid again from the pool and then by the auto-tapper, under the owner's Q30 reading (docs/rulings/un-readings.md); a row the path refuses is not activated and costs nothing.
