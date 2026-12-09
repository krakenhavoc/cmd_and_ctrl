# ADR 0239 — Windows that pause for a choice

**Status:** Proposed (draft) · 2026-12-09 · S82 — Card coverage: sets outside Standard, newest first (#6479, GAP11 seam S11-05).
**Numbering:** checked on 2026-12-09 after fetching every remote branch (2,058 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0237; the GAP11 plan reserves 0238 for S11-02 (Spells that become other cards), so this is **0239**.
**Builds on:** ADR 0208 (the dice door, `game/dice_roll.go`), ADR 0098 (entry choices and the frozen-entry frame), ADR 0041 P3 (the closure ratchet), the keyed replacement resume of #4253 (`game/replacement_resume_keyed.go`).

## Context

Some events settle inline today because the code that runs them has no way to wait: a damage event's CR 614 window, a token creation's, the trigger harvest, a mana ability. The GAP11 plan's S11-05 cards each need one of them to stop and ask:

- Goblin Bowling Team (ugl): "it deals that much damage plus the result of a six-sided die roll ... instead": a damage replacement that rolls through the dice door, which can pause (Squid Fire Knight's sticker).
- The No Mana Bard (unk): "If a player would create a Treasure token, instead an opponent of your choice loses 2 life" (Q27 reading: per Treasure): a token-creation replacement that asks a question per token.
- The Fish Brewer (unk): "tap any number of Fish you control. That ability triggers an additional time for each Fish tapped this way": a harvest that waits for a choice before the extra instances are made.
- Ham Sandwich (unk): "You may remove a counter from a permanent you control" inside a mana ability (CR 605.3a), and "whenever you untap ... outside of your untap step".

Entries already pause for their own questions (ADR 0098): the entry is frozen in `Game.frozenEntries`, the question rides a keyed prompt, and a registered tail thaws the entry and re-enters the apply-loop (`continueEntryAfterChoiceLocked`). The frozen frame is written to a restore point by the replacement-event mirror. S8-05's entry roll (`game/entry_roll.go`) already uses it to wait on the dice door.

## Decisions

1. **One shape for every window: freeze, ask by key, thaw.** A window that must wait for a choice freezes its event in `Game.frozenEntries` (the slot is not entry-only: it holds any `ReplacementEvent` whose kind the mirror keys), asks through a keyed prompt (an option pick, a dice door, a life change with a keyed tail), and resumes through a registered tail named by the event's ID. No func is stored on the `Game`, so the closure census does not move, and a table waiting on any step is a restore point whenever the event itself is data.
2. **Data on the replacement, not a Replace closure.** A replacement that asks declares what it asks as data on `ReplacementEffect` (as `EntryRoll` does): `DamageRoll` ("plus the result of a die roll") and `TokenLifeLossInstead` ("instead an opponent of your choice loses N life", per token). Both count as asking their own question (`asksItsOwnQuestion`), so no ordering shortcut fires them blind; both are dispatched by `offerOwnQuestionLocked`, the one dispatcher for the apply-loop and the CR 616 ordering answer.
3. **A chain that asks nothing settles inside the offer.** The offer freezes the event, starts the chain and takes the frame back. If the chain finished synchronously (no question was needed: one opponent, a roll nobody can modify), its last tail marks the frozen copy settled and the offer goes on with the live event, so nothing pauses and the window behaves as an inline one did. Otherwise the frame is marked waiting (`entryRollWaits`, already written to the snapshot) and the apply-loop bails with `errReplacementPending`.
4. **Mandatory clauses still happen in a window that cannot pause.** Neither clause is a "may": a `mustSettleNow` window rolls with `DiceRoll.Settle` and takes the first opponent in turn order, never a skip.
5. **A trigger's extra instances wait on a pick that carries the trigger.** A CR 603.2d modifier that asks before it adds (`TriggerDoubler.PerTappedSubtype`, The Fish Brewer) is not counted by `triggerDoublersLocked`. The harvest dispatches the ability's own instance and every fixed doubler's, then queues a choose_cards pick (`engine/trigger-tap-extra`) holding the trigger as the five things a "you may" frame holds (`PendingChoice.triggerExtra`, written as `pendingChoiceSnapshot.TriggerExtra` by its catalog row, additive). While it is open the trigger queue is held, as it is for a trigger's own "you may", mode or targets (`triggerAnnouncementOpenLocked`), so the extra instances join the same CR 603.3b batch. The answer taps what is still untapped and the chooser's, and dispatches one instance per tap.
6. **A "may" inside a mana ability is asked only on a manual activation.** As ADR 0074's 2026-11-30 amendment settled for Snowfall's "may add": a mana ability whose rider asks a question declares an opaque rider, which the auto-tapper never plans, so the question is only ever put to a player who chose to activate it (Ham Sandwich's "you may remove a counter from a permanent you control", a keyed pick, then a kind when there are several).
7. **An untap names who untapped.** `EventUntapCard` carries the player in a new `UntappedBy` field, the twin of the `TappedBy` a tap carries (its own field, so an untap event in an existing fixture reads back unchanged): a cost's payer, the resolving effect's controller, or the permanent's controller in the untap step's turn-based action (CR 502.3). It is what "whenever you untap a permanent ... outside of your untap step" reads.
8. **Keys are on-disk identities.** `engine/damage-roll`, `engine/token-life-loss-opponent`, `engine/token-life-loss-lost` and `engine/trigger-tap-extra` are ledgered in `testdata/effect_keys.txt`; never renamed, never reused.

## Consequences

- No wire change: every question is an existing prompt kind (dice, option pick, choose_cards). Two additive snapshot fields (`pendingChoices[].triggerExtra`, `events[].untapped_by`); the shape is re-recorded, and a binary from before it refuses the file because it does not register the pick's key.
- No new route from `Game` to a func: the census and transient counts do not move. The two new calls from the apply-loop into the dice door and the life-change chain go through package variables set in `init`, as `entryRollDoor` does, to avoid an initialization cycle.
- A combat damage event that waits on its die waits alone, as a combat event waiting on a CR 616 prompt already does (#4362): the rest of the step's damage is dealt.
- An auto-tapped payment never uses Ham Sandwich, as for every source with an opaque rider; its controller taps it by hand.
- Goblin Blastronauts (k016) waits on owner question Q30 and is not built here: it needs a roll event naming its cause and an ability copied from last-known information.
