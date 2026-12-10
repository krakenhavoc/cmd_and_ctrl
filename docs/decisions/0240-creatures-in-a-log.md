# ADR 0240 — Creatures in a log

**Status:** Proposed (draft) · 2026-12-10 · S82 — Card coverage: sets outside Standard, newest first (#6479, GAP12).
**Numbering:** checked on 2026-12-10 after fetching every remote branch (2,087 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0239, so this is **0240**.
**Builds on:** ADR 0065 (target clauses: `TargetRef.Slot` and `Mode`), ADR 0045 addendum Decision 13 (the block declaration validator), #5396 (the completion half of "can't block alone"), ADR 0041 (snapshots additive, the closure ratchet), ADR 0207 (Attractions).
**Owner answer:** Q37 (2026-12-10), recorded in [docs/rulings/un-readings.md](../rulings/un-readings.md#q37).

## Context

Log Flume (Unfinity) is an Attraction: "Visit — Choose up to four creatures you control. Those creatures jump in a log until end of turn. (Creatures in a log together can't be blocked unless they're all blocked. If a spell or ability you control targets one of them, it targets all of them.)"

The first run (GAP12, `feat/s82-gap12-log-flume`) skipped it. The designation and the block rule are small. The target rule is not: resolution bodies read their targets by position (`item.Targets[0]` is the first clause's pick, `[1]` the second's; `FirstLegalTarget`, `B16FirstLegalTargetCard`, `ClauseTarget`). Extra refs in `Targets` would be ignored by a one-target body, would be read as the next clause by a two-clause body, and would break the 784 `len(Targets)` checks in the catalog. Running the body once per creature is stronger than printed ("target creature gets +2/+2. Draw a card." would draw four times).

Q37 settles what an effect does with the rest of the log: every creature in the log becomes a target (ward, heroic and every "becomes the target" trigger see each of them); an effect that can apply to many objects (pump, destroy, bounce, damage, counters) hits every creature in the log; an effect that can affect only one object (an Aura spell, equip and attach, gaining control, fight) applies only to the creature the player picked.

## Decisions

1. **The designation is data on the Game.** `Game.Logs` is a list of `CreatureLog`, each the player whose visit made it (the "you" of the reminder text) and its creatures as objects (`ObjectRef`, CR 400.7: a creature that leaves and returns is not in the log). `JumpInALogForEffect` makes one from two or more creatures (a log of one changes nothing). The cleanup step ends every log (CR 514.2). Snapshot: `logs`, additive in v9.

2. **The extra targets sit beside the picks.** `StackItem.LogTargets` holds the creatures an item targets for being in a log with a creature it targets. It is stamped once, as the item is put on the stack: in `emitAnnouncedTargetsLocked`, the one site every cast, activation and placed trigger passes, and before `EventCast` on the cast path so "whenever you cast a spell that targets" (heroic) sees them. Each answers the clause of the pick it came with (same `Slot` and `Mode`). A creature is added when the item's controller is the log's player, the pick is in the item's own text (not a spliced text), it is a legal target for that clause (`targetLegalLocked`), and the item does not already target it under that clause. A clause judged as a set (different or same controllers, a total, a relation to another target) adds none: its rule is about the player's picks. `emitAnnouncedTargetsLocked` emits "becomes the target" for each, so ward triggers once per creature. A retarget (CR 115.7) restamps from the new picks. Snapshot: `stackMeta[].logTargets`, additive in v9. Wire: each is listed after the picks in the stack item's `targets`, marked `log`.

   Because `Targets` is untouched, every positional reader reads exactly what it always read, in a log or not. That positional read is also the right one for Q37's one-object effects (an Aura spell, attach, gain control, fight): the creature the player picked.

3. **The contract: a target clause's effect applies to every ref answering it.** A body whose clause can apply to many objects reads `Context.TargetAndLogMates(pick)` (the pick, then each creature of `LogTargets` answering the same clause that is still a legal target) and applies the clause to each; `EachTargetAndLogMate` is the loop. Outside a log it returns the pick alone, so a body moved onto it does exactly what it did before. Effects that read "does this item target X" read `StackItem.TargetsWithLog()` (heroic: `effects.Heroic`, `YouCastASpellThatTargetsThis`).

4. **The block rule is checked as a declaration completes.** Among the creatures of one log, a defending player may block one only if every other one is attacking and blocked by that player's creatures; creatures of the log attacking another player are ignored (CR 802.4b), and one not attacking can't be blocked, so it leaves the others unblockable (CR 509.1b). The board stages one block at a time (`declare_blocker`), so a block on part of a log is staged like any other and taken back as the declaration completes (`takeOutPartialLogBlocksLocked`, at both completion sites, before "can't block alone" and before any block tax), the way #5396 takes out a lone "can't block alone" creature. This is the one place Decision 13 ("the engine never holds a block it would refuse") gives way: the staged partial block was never announced, so nothing anyone saw is taken back. The option generator and the bot are unchanged; a bot that blocks part of a log loses that block.

5. **CR 608.2b counts the picks only.** A spell whose picks are all illegal does not resolve even if a creature of the log is still legal. Many bodies read their first pick without re-checking it, counting on the all-illegal test having found it legal; counting the log there would let them act on an illegal object.

## Migration

The catalog has 10,777 cards with a battlefield target clause and about 3,100 positional reads in hand-written bodies; there is no shape that moves them all at once (a mutation-level fan-out cannot tell a target clause's mutation from a loop's that hits the same creature, and a per-creature re-run repeats the non-target clauses). This ADR moves the shared single-target helpers whose clause can affect many objects: `DestroyTheTargetPermanent`, `DestroyTheTargetPermanentNoRegen`, `DestroyChosenPermanent`, `DestroyFirstLegalCardTarget`, `DestroyFirstLegalTarget`, `DestroyTheModesTarget`, `ExileFirstLegalCardTarget`, `TapChosenPermanent`, `UntapFirstLegalTarget`, `RegenerateTheTargetPermanent`, `BoostTargetUntilEOT`, `PlusOneCounterOnTheTarget`, `DamageToFirstTargetStep`, `DealDamageToTheTarget`, `SourceDealsOneToFirstTarget` and `DamageFirstTargetExileIfItDies`, and one card body (Giant Growth) as the per-card pattern. Every other body still affects the creature that was picked alone in a log: weaker than printed, never stronger. Log Flume ships with that caveat. A card PR that touches a single-target body with a many-object clause moves it onto `TargetAndLogMates`; when the positional many-object readers are gone, Log Flume's caveat goes with them.

## Consequences

- Snapshots: two additive fields (`logs`, `stackMeta[].logTargets`), recorded in `snapshot_shape/v9.txt`. No bump.
- No route from `Game` to a func: the closure census and transient counts do not move. One new effect key, `choose-cards/log-flume-jump-in-a-log`, ledgered in `effect_keys.txt`.
- Wire: `CardView.in_a_log_with` (the board's IN A LOG badge, `L.inALogBadge`) and `TargetRefView.log`, both additive and omitted when empty.
- No card changes outside a log: with no log, `LogTargets` is nil and `TargetAndLogMates` is the pick alone.
