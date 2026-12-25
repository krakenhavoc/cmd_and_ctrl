# An opponent's tax against the turn plan (ADR 0136, 2026-10-09)

An opponent's Rhystic Study asks "pay {1}?" when the bot casts a spell,
and Smothering Tithe asks "pay {2}?" when it draws. Both prompts arrive
between two casts of the bot's turn plan, after the first cast and
before the next. With `PlanWeighTaxes` on (`tax.go`), the bot checks two
things when one of these taxes would leave the plan's next cast
unpayable this turn, and when declining would leave it payable:

- **What declining gives the opponent.** This is read from the triggered
  ability rows that the prompt's source declares
  (`purpose.draws` or `purpose.tokens` on the row). It is priced like any
  gift to an opponent (`giftsValue`): `Hand` for each card and
  `TokenWeight` for each token, a Treasure included, weighed by the
  opposition weights. In the arena a card for one opponent cost the bot
  0.40 to 1.80: more when that opponent is the strongest seat, or one of
  fewer opponents.
- **What the next cast is worth.** This is its price in the window that
  chose the plan.

If the cast is worth more, the bot declines the tax. Otherwise it pays,
as it did before. The bot also pays as before when paying still leaves
the cast payable, when the source declares no gift, and when no plan
was chosen this phase. Rhystic Study, Mystic Remora, Esper Sentinel,
Smothering Tithe and Kazuul declare their gift. A ward prompt is never
weighed this way, because its decline counters the bot's own spell.

The tax prompt offers only "pay" and "decline", so the window that
answers it cannot rebuild the plan. The policy therefore remembers the
plan's members from the window that chose it, until the phase ends.
This is the only part of the plan the policy keeps between decisions.
Replaying a tax window offline from the decision log answers it as if
no plan was chosen, unless the plan window before it is replayed first
on the same policy.
