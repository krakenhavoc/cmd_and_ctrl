# ADR 0170 — Choosing other permanents as a permanent enters

**Status:** Accepted · 2026-10-13 · S58 — Deck requests (October batch)
**Issue:** [#1893](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1893) (Phylactery Lich; Sin, Unending Cataclysm from deck request #3246).
**Numbering:** the AGENTS.md §4 sweep on 2026-10-13 (every remote branch's history under `docs/decisions/`, plus the files of every open PR: #3412, #3409, #3356, #3329) found **0169** the highest, so this is **0170**.
**Builds on:** [ADR 0098](0098-discard-as-a-permanent-would-enter.md) (`EntryCardChoice` with an `Action`, the paused entry and its resume), [ADR 0013](0013-replacement-effects.md) §5z (the reveal-land prompt it grew from), #2525 (proliferate's `ChooseSuggested`) and [ADR 0107](0107-state-triggers-rebound-disturb-and-damage-prevention.md) §1 (state triggers).

---

## Context

Two cards make a choice of OTHER permanents as they enter, and act on them:

- **Phylactery Lich:** "As this creature enters, put a phylactery counter on an artifact you control. When you control no permanents with phylactery counters on them, sacrifice this creature."
- **Sin, Unending Cataclysm:** "As Sin enters, remove all counters from any number of artifacts, creatures, and enchantments. Sin enters with X +1/+1 counters on it, where X is twice the number of counters removed this way."

**CR 614.1c** makes "as [this] enters" a replacement effect. **CR 614.12** applies it before the permanent is on the battlefield, so the choice and what it does happen before anything can see the permanent, and **CR 614.13a** forbids choosing the permanent itself or anything entering with it.

`Spec.AsEnters` chooses a colour, a type, a name, a player or an option, but it runs after the permanent has arrived (the engine-wide as-enters simplification), and it chooses no permanent. ADR 0098's `EntryCardChoice` is the pre-push form, with a card choice inside the paused entry, but its three actions (reveal, discard, sacrifice) each DO something to the named cards. Its `Then` callback never saw the entering event, so it could not give the permanent counters.

## Decisions

### 1. A fourth action, `EntryCardChoose`

`EntryCardChoice.Action` gains `EntryCardChoose`. It names permanents on the battlefield and the engine does nothing to them; the declaration's `Then` is the whole effect. It is asked through a new prompt kind, **`entry_choose_permanents`**, which joins the other three everywhere they are listed: `isEntryCardChoiceKind` (so the stale-candidate prune and chained resolver leave it alone), `isCardSetPickKind` (the bounds, candidate and live-zone checks), the table-blocking gate, the leave-game table (its frame rides `replacementResume`, as its siblings' do), the action router and the enumerator.

The new kind, rather than reusing `entry_sacrifice`, is for the same reason ADR 0098 gave each action its own kind: the sign differs for a bot (a named permanent is not spent), and the client's sentence differs.

There is no "if you don't" branch. The declaration's `Replace` is nil. With fewer candidates than the floor, or an entry that cannot be resumed (the sandbox `move_card` verb, ADR 0098 owner decision 6), nothing is asked and the permanent simply enters. Phylactery Lich with no artifact enters with no phylactery anywhere, and its state trigger sacrifices it.

### 2. Who may be chosen

By default the candidates are the permanents the chooser controls ("an artifact you control"). `AnyController` widens them to every permanent on the battlefield ("any number of artifacts, creatures, and enchantments"). `Matches` filters, as before, over the permanent's effective characteristics. `AnyNumber` gives a floor of `Min` (normally 0) and a ceiling of every candidate, as devour's does.

The entering permanent and every member of its simultaneous entry are excluded by the existing CR 614.13a rule in `entryChoiceCandidatesLocked`.

### 3. `Then` is handed the entering event

`EntryCardChoice.Then` becomes `func(g *Game, ev *ReplacementEvent, picked []uuid.UUID) error`, for every action. With the event, `Then` can change how the permanent enters: `ev.AddCounterAtETB` is "enters with X counters", so Doubling Season and Hardened Scales apply to them (CR 614.1c). This also unblocks Indominus Rex, Alpha's follow-on on the ADR 0098 row. No card used `Then` before, so nothing else changes.

### 4. `Then` settles inline

`Then` runs while the entry is paused, inside the prompt's resolver. What it does to OTHER objects must settle there: counter placements and removals use the `MustSettleNow` forms (`AddCounterByMustSettleNowForEffect`), which apply a CR 616 order in the gathered order rather than asking. A pausing primitive would let the entry finish before its own nested prompt was answered. This is the posture every other `mustSettleNow` path takes: weaker than printed only when two counter replacements would otherwise need ordering, never stronger.

### 5. A suggested answer

`EntryCardChoice.SuggestKey` (optional) names an `EntryChoiceSuggestion` filed at init with `game.RegisterEntryChoiceSuggestion`, which returns the declaration's recommended pick as the prompt is queued; the pick is filtered to the candidates. It is a key and not a func for the reason state triggers are (ADR 0107 §1): the declaration gains no closure for the ADR 0041 ratchet. It rides the prompt as `ChooseSuggested`, proliferate's existing field (#2525), which is already snapshotted, cloned and shipped on the view. The client pre-selects it, the enumerator always offers it first (`withSuggestedFirst`, so an "any number" walk that hits the expansion cap still reaches it), and the heuristic bot scores overlap with it (`proliferateValue`). It is a default, never a rule.

- Phylactery Lich suggests the artifact least exposed to removal: a noncreature before an artifact creature, a nontoken before a token.
- Sin suggests every candidate an opponent controls, plus its controller's own permanents whose counters are all harmful (`game.HarmfulCardCounter`, proliferate's table).

### 6. Restore points

The open prompt holds a resume frame, so like its ADR 0098 siblings it is not a restore point. The undo clone carries it. No snapshot field is added.

## Cards

- **Phylactery Lich** (Full). The counter is placed by the artifact's controller. The sacrifice is a CR 603.8 state trigger (`WhenState`) over permanents its controller controls with a phylactery counter.
- **Sin, Unending Cataclysm** (Full). Only permanents with a counter are offered: naming one with none is legal and does nothing. Every kind comes off, and X is read back from the board, so a counter that can't be removed (#1824) is not counted. The dies trigger puts Sin's last-known counters (CR 603.10) on the target, then tucks Sin from its owner's graveyard into the library and shuffles. If Sin has left the graveyard, the ability does not find it (CR 400.7).

## Consequences

- One new prompt kind on the wire (`entry_choose_permanents`), documented in `docs/protocol.md` and rendered by the client's card-set grid and board pick.
- A future "as this enters, choose a permanent" card is a declaration: `AsEntersChoosePermanents` plus a `Then`.

## Amendment 2026-11-30: a card from any graveyard (#5458, Dermotaxi)

**Dermotaxi:** "Imprint — As this Vehicle enters, exile a creature card from a graveyard. Tap two untapped creatures you control: Until end of turn, this Vehicle becomes a copy of the exiled card, except it's a Vehicle artifact in addition to its other types."

"A graveyard" is any player's. The as-enters exile is Mimeoplasm, Revered One's (`Spec.AsEnters` queuing a keyed choose-cards pick whose answer is exiled linked to the object, CR 406.6 and 607.2a), but that pick's live-zone re-check (`ChooseCardsPrompt.LiveZone`, #4291) held a per-player zone to one owner, `FromPlayer`. So a pick over several graveyards could not be re-checked.

- `ChooseCardsPrompt.AnyOwner` widens the re-check to every player's copy of the live zone: a candidate stays live while it is in SOME graveyard, and is refused (and the prompt withdrawn once every candidate has gone) when it has left the graveyards. False keeps the old one-owner rule, so no existing pick changes.
- It is plain data on the pending choice, `PendingChoice.ChooseAnyOwner`, snapshotted as `chooseAnyOwner` (additive within v9), so a table waiting on the pick stays a restore point.
- The pick is mandatory (Min = Max = 1): it is not a "may", and with no creature card in any graveyard nothing is asked. It runs after the permanent has arrived, the engine-wide as-enters simplification above.
- The copy is ADR 0043's duration copy (`effects.BecomeCopy`) of the card exiled with the object, with the except clause adding Artifact and Vehicle (CR 707.9b). No protocol or client change: the pick is an ordinary `choose_cards` whose options are public graveyard cards.

## Amendment 2026-11-30: cards from exile, none or exactly N (#5458, Ulamog's Despoiler)

**Ulamog's Despoiler:** "As this creature enters, you may put two cards your opponents own from exile into their owners' graveyards. If you do, this creature enters with four +1/+1 counters on it."

The choice is CR 614.1c / 614.12's, so it belongs in the paused entry, not after the permanent has arrived: the counters are on it as it enters. `EntryCardChoice` had hand and battlefield actions only.

- A fifth action, `EntryCardExileToGraveyard`, picks from exile (CR 400.1: one zone, shared by all players) and puts the named cards into their owners' graveyards as one move (`PutCardsIntoGraveyardKeyedForEffect`). The move can pause on a replacement's prompt, so the entry is frozen behind it exactly as a discard's is (Decision 3 of ADR 0098), and "if you do" is every named card really reaching a graveyard: under Rest in Peace nothing does, and `Then` does not run.
- `OpponentsOwn` narrows the candidates to cards an opponent of the chooser owns (read off `Owner`; a card in exile has no controller).
- `AllOrNone` is "you may put TWO": the answer is none or exactly `Max`. The prompt's floor stays 0, so the decline is still the enumerator's always-legal answer, and a partial set is refused by the one acceptance check (`checkChooseCardsPicksLocked`, so `ChooseCardsPickLegalLocked` never offers it). With fewer than `Max` candidates nothing is asked.
- One new prompt kind, `entry_exile_to_graveyard`, joins its four siblings in every table: entry kinds, card-set picks, the table gate (it blocks: the entry waits on it), leave-game (dropped, as its siblings), the action router, the enumerator, the bot (it does it when it can) and the client's card-set grid, which enables its confirm only for none or exactly `choose_max`. Its candidates are cards in exile, public unless face down, so it is not redacted beyond the per-card knower filter every `options` list passes.
- No snapshot change: the kind is a string and the declaration is regathered on restore like its siblings'.

## Amendment 2026-12-01: exile exactly X from your graveyard, then a counter per card (#5458, Frankenstein's Monster)

**Frankenstein's Monster:** "As this creature enters, exile X creature cards from your graveyard. If you can't, put this creature into its owner's graveyard instead of onto the battlefield. For each creature card exiled this way, this creature enters with a +2/+0, +1/+1, or +0/+2 counter on it."

The whole sentence is one CR 614.1c replacement, so every choice in it is made while the entry is paused (CR 614.12) and the counters are on the creature as it arrives. Two things were missing: an action that exiles from the chooser's own graveyard with a count read off the spell, and a way for the entry to wait on a chain of prompts after the action (a `Then` must settle inline).

- A sixth action, `EntryCardExileFromGraveyard`, picks from the chooser's own graveyard (CR 404.2: public) and exiles the named cards as one move (`ExileCardsKeyedForEffect`, CR 701.13a). It is not a "may": like a sacrifice, Min = Max and the bounds are not clipped to the candidates, so with fewer candidates than the count the offer applies `Replace` (the "if you can't" branch, Lotus Vale's graveyard-instead) without asking. Once asked, "for each card exiled this way" counts what really reached exile; a card a replacement sends elsewhere is not one, and there is no "you didn't" branch after the answer.
- `CountIsX` sets Min = Max = the X of the spell the permanent was (`EntryCastCountsForEffect(ev).X`; CR 107.3m: an entry replacement that refers to X uses the spell's X). An entry that was not a resolving spell has X = 0 (CR 107.3g), and a count of 0 asks nothing and applies neither branch: exiling no cards is always possible, so the creature enters with no counters.
- `CounterPerCard` is the list of counter kinds a card may buy, each a P/T counter (`ParsePTCounter`, CR 122.1a). After the exile, one new prompt, `entry_counter_kind`, asks which kind once per card that really moved: each answer adds one counter to the paused entry (`ReplacementEvent.AddCounterAtETB`, so the ordinary counter window sees it), and the prompt is queued again with one fewer left (`Count`) until the last, which re-enters the apply-loop. An entry that cannot pause, or a chooser who has left, takes the first kind for every card.
- The counter prompt's frame carries the event alone, as `aura_host`'s does (`keyedPromptNeedsApplicable` is false for it): its effect has already applied (CR 614.5) and the resolver reads only the event, the option labels (each the counter's name) and `Count`. So it is a keyed restore point with no snapshot change; a test restores a table between two answers.
- Two new prompt kinds, `entry_exile_from_graveyard` (card-set, joins its five siblings in every table) and `entry_counter_kind` (option index, entry_read_ahead's shape): entry kinds, card-set picks, the table gate (both block), leave-game (dropped), the action router, the enumerator (the counter's first kind is the always-legal answer), the bot (any exile set; the +1/+1 counter), the protocol's `pick_options` projection and the client's card-set grid and option buttons.

## Amendment 2026-11-30: an entry followed by a sacrifice (#5458, Land Equilibrium)

**Land Equilibrium:** "If an opponent who controls at least as many lands as you do would put a land onto the battlefield, that player instead puts that land onto the battlefield then sacrifices a land of their choice."

CR 614.1a makes it a replacement effect, and CR 614.6 makes the entry-then-sacrifice the event that happens instead. A trigger would be weaker than printed: it uses the stack, so a player could respond between the entry and the sacrifice, and the land's own abilities could be used in between. The replacement seam had no way to run an action after an entry it modified.

- `Game.SacrificeLandAfterReplacedEntryForEffect(ev, source, player)` declares, from a `Replace` callback, "then `player` sacrifices a land of their choice" on the battlefield entry being modified (`ReplacementEvent.sacrificeAfterEntry`). It is the entry-side sibling of ADR 0188's `TakeExtraTurnAfterReplacedMoveForEffect`: `Replace` must not queue a prompt while the window is open, and the entry may still pause or be redirected.
- The entry's finisher asks it once the permanent has landed and been announced (`runEntryHooksLocked`, which every entry door runs: a single entry, a simultaneous batch and a routed entry). The question is an ordinary `sacrifice` prompt (CR 701.21a), which blocks the table, so no player gets priority and no trigger is put on the stack until it is answered. The land just put onto the battlefield is one of the choices. A player with no land to sacrifice is not asked (CR 614.6: an impossible instruction is ignored).
- A later replacement that redirects the entry (CR 616.2) leaves the declared sacrifice standing, and the redirect branch of `executeEntryToBattlefieldLocked` asks it too.
- The declaration is plain data (a source and a player), carried by a paused entry's resume frame, cloned for undo, and snapshotted as `sacrificeAfterEntry` (additive within v9).
- What "put a land onto the battlefield" covers: playing a land (CR 305.1, "the player simply puts the land onto the battlefield"), an effect putting a land card onto the battlefield, and creating a land token (CR 701.7a, "put the specified number of tokens ... onto the battlefield"). "That player" is the player the land would enter under (`ev.Actor`). The land count is read as the event would happen, before the land arrives, on both sides.
- Ordering inside a resolving effect: the prompt is asked as the entry finishes, and anything the same effect does afterwards that asks nothing (a search's shuffle) happens before the answer. No card's outcome depends on that order.

Land Equilibrium ships Full on it.

## Amendment 2026-12-10: exile a card from your graveyard or hand, and a borrowed back face (S82 GAP12, #5465, Werewhat)

**Werewhat:** "As Werewhat enters the battlefield, you may exile a creature card from your graveyard or hand. If you do, that card becomes this creature's back face and that back face has nightbound. If you exiled a card from your hand this way, draw a card." Owner answer Q36 (`docs/rulings/un-readings.md`): the exiled card stays in exile the whole time; the back face uses that card's face; when Werewhat leaves the battlefield the card stays in exile and Werewhat leaves alone.

- A seventh action, `EntryCardExileFromGraveyardOrHand`, picks from the chooser's own graveyard and hand and exiles the named cards as one move (`ExileCardsKeyedForEffect`, CR 701.13a). It is a "may" (0..Max, clipped to the candidates). As the answer is taken, before the exile, `ReplacementEvent.EntryExiledFromHand` counts the named cards that were in the hand, for "if you exiled a card from your hand this way". The prompt kind is `entry_exile_from_graveyard_or_hand`: it joins its siblings in every table (entry kinds, card-set picks, the table gate, leave-game, the action router, the enumerator, the bot), its live zone is the graveyard with hand candidates accepted beside it (`pickStillInPickZoneLocked`), and the wire redacts it for every other seat as a hand pick (its candidates include hand cards).
- "That card becomes this creature's back face" is `ReplacementEvent.EntersWithBackFace` (plain data: the exiled card and the keywords its face gains), set by the choice's `Then` and applied by the battlefield landing before any event about the entry (`applyEntersWithBackFaceLocked`, `game/borrowed_face.go`). The single-faced host takes ADR 0034's two-face shape while it is on the battlefield: `Layout` "transform", `Faces[0]` its own values, `Faces[1]` the exiled card's front face as it sat in exile. `Face.Borrow` records, on both faces, what that shape cannot say on its own: the back face's catalog row (the exiled card's own key, read by `CatalogKey`), its art printing (`CardFaceView.scryfall_id` on the wire, drawn by `cardImageURL`), the host's layout to restore, and each face's printed-text facts. Every double-faced reader then works unchanged (daybound and nightbound, CR 702.145; mana value from the front face, CR 712.8e). `MoveCard` drops the borrowed face on every move off the battlefield. A copy of the back face reads the borrowed card's row and art with no mana cost (mana value 0, CR 712.8e).
- `Face.Borrow` is a value with `omitzero` (a `Face` is plain data, so no pointer), allowlisted in the #1492 guard because the key is new: its zero value omitted is the on-disk shape every older binary wrote. The snapshot change is additive within v9.

Werewhat ships Full on it.
