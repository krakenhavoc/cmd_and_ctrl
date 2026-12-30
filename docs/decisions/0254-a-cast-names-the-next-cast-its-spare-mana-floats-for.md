# ADR 0254 — A cast names the next cast its spare mana floats for

**Status:** Accepted (owner decision, 2026-12-30) · 2026-12-30 · Sprint: S75 — Agents at the table: a current seat, quieter turns, sharper bots.
**Issue:** [#10161](https://github.com/krakenhavoc/cmd_and_ctrl/issues/10161) (split from #9941).
**Extends:** the mana keep's lock seam (`legal.Options.KeepManaSources`, #6677, #6678, #8821) and the held-card judge's float credit (#7905).
**Numbering:** checked with the [README sweep](README.md) on 2026-12-30 after `git fetch --prune origin`, across all 1,663 remote refs, `origin/develop`, `origin/main` and every `feat/bot-r11-*` lane branch among them. The highest number in use is 0253, so this ADR takes **0254**.

## Context

A turn plan of two casts sometimes needs one source's mana split between them. Seed 14710203 (four-seat T2, round 3,
seat 1) has Sol Ring, Arcane Signet, Simic Growth Chamber and Command Tower, and the plan Runic Armasaur `{1}{G}{G}` →
Vorel of the Hull Clade `{1}{G}{U}`. The only payment that keeps Vorel castable taps Command Tower and the Signet for
`{G}{G}` and Sol Ring for the `{1}`. Sol Ring's second `{C}` then floats and pays Vorel's `{1}` beside the Chamber's
`{G}{U}`. Floating is legal: the pool empties only between steps and phases (CR 500.4).

The bot's mana keep speaks to the auto-tapper through locks (`locked_sources`), and a lock leaves a source untapped
whole. No lock can say "tap Sol Ring now and keep half of it". The engine's held-card judge already counts what a plan
leaves floating toward a card castable this step (`heldScore.floatPayable`), but it weighs every held card alike, so a
held `{C}{C}` card that Sol Ring alone keeps payable wins over the plan's Vorel.

**Owner decision (Ian, 2026-12-30, on #10161): "yes, float it."** Build the seam: a multi-mana source's surplus may float
for the turn plan's next member, through a new `legal.Options` field and auto-tapper support.

## Decision

1. **The wire.** A cast move carries an optional `float_for`, the instance ID of the card the caster casts next
   (`game.CastSpellParams.FloatFor`). It is read only with `auto_tap`, and only as an order.
2. **The engine.** The cast's payment carries it in its spend context (`ManaSpendContext.floatFor`, like `locked`). When
   it names a card the player still holds, the held-card judge weighs that card alone (`autotap_float_for.go`), so the
   plan that floats a source's spare mana for it wins. A name that is no held card changes nothing.
3. **The enumerator.** `legal.Options.FloatSpareFor` names the card; every cast move of another card carries it. Nil,
   the default and every non-bot caller's, names nothing.
4. **The bot.** The heuristic's turn plan names its next member (`aiseat.Decision.FloatFor`, `plan_float.go`) when it
   makes the plan's first cast, the member is castable this step, and the keep made no lock (`Config.PlanCastFloatsNext`,
   on in DefaultConfig, off in BaselineConfig). The runner makes the same cast again with `FloatSpareFor` set, as it does
   for the keep's prices (`aiseat/plan_keep.go`).

**Ordering only.** The judge chooses among plans of the same cost from the same candidates, and a changed plan is carried
out on a clone first (`planFundsLocked`), so a payment that was funded stays funded and which costs can be paid doesn't
change. The floated mana empties at the step's end like any other if the next cast is never made: that is the cost of
the choice, and the plan made it. Manual payment, and every client that sends no `float_for`, are unchanged.

## Consequences

- Seed 14710203's board pays Armasaur with Sol Ring and casts Vorel after it
  (`tests/a/autotap_own_pool_float_for_test.go`; the heuristic's `TestPlanFloatsSolRingsSpareForTheNextCast`, which
  replaces `TestPlanKeepCannotSplitSolRingAcrossTwoCasts`).
- A player's client could send `float_for` too; none does yet. A "float for" affordance in the client would need its own
  design.
- The plan-order alternative (bot299's note on #9941: reorder the plan so the rock pays the member that uses all of its
  mana) is not built.
