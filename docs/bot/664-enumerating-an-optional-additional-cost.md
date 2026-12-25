# Enumerating an optional additional cost (#664)

A card with kicker, multikicker or buyback is not one cast, it is
several: an unkicked Burst Lightning and a kicked one are different
moves at different prices with different effects, and a bot only ever
offered the cheap one could never kick anything. Each announced set
walks the whole modes x targets x payments expansion on its own, so
the policy for choosing the sets is what keeps that product finite
([ADR 0073](../decisions/0073-optional-additional-costs-and-the-cast-gate.md)
§9):

- **Decline everything, or pay exactly ONE of the offered costs — or,
  on a card with two kicker costs, both.** "Kicker {R} and/or {W}"
  (Thornscape Battlemage, Archangel of Wrath, CR 702.33b) prints lines
  that need both paid, so the pair is one extra announcement (#2153).
  Any other pair of different optional costs (a kicker beside a
  buyback) is a power-set search whose every member needs its own
  affordability probe, and a bot does not take that line; it is never
  offered one it cannot pay for.
- **A repeatable cost is offered up to THREE times.** Multikicker is
  unbounded in paper, but an announcement has to be finite and a
  decision loop has to terminate. Three is a policy number, not a
  rule, and it lives in `legal.maxEnumeratedRepeats`.
- **Priced through the engine's own helper.** `game.AdditionalCostMana`
  (which replaced `AddOptionalCostMana` in ADR 0100 sub-PR 3) adds the
  claimed costs' mana at CR 601.2f, and both the cast path and the
  enumerator reach it through `PriceCast` — so a kicked line is never
  advertised at the unkicked price, which is the same #544 discipline
  the cost modifiers follow.
- **An either/or additional cost is one move per payable branch**
  ([ADR 0100](../decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)
  §6). "Sacrifice an artifact or discard a card" is at most three
  announcements, each carrying its `cost_branch` and priced with it, so
  Lightning Axe's "pay {5}" move costs `{5}{R}` and its discard move
  `{R}`. A branch the engine's `AdditionalCostBranchPayableLocked` says
  the seat cannot pay is not offered, and a card with no payable branch
  is not offered at all (CR 601.2h). Each branch's cards are paid by the
  ordinary payment search — the same discard, sacrifice and blight
  payments a mandatory cost gets. One policy on top of the rule: a
  "pay N life" branch is not offered to a seat at N life or less, the
  line the alternative cost's life already refuses (CR 119.4 would allow
  it, and the next state-based check would kill the bot). The life a
  branch pays rides `MoveCost.Life`, and the move label names the branch
  ("Cast Lightning Axe (Pay {5})").
- **An optional cost that pays life is offered only while the seat
  survives it** ([ADR 0100](../decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)'s
  2026-11-20 amendment, #5782). Slaughter's "Buyback—Pay 4 life" and
  Phyrexian Scuta's "Kicker—Pay 3 life" are announced like any other
  optional cost, but the set is dropped when the seat can't pay the life
  (CR 119.4, or a rule that stops it paying life) or would be left at 0,
  the branch policy above. The life rides `MoveCost.Life`, so the policy
  prices a bought-back Slaughter at 4 life.
- **A variable sacrifice on a cast is a short ladder of counts**
  ([ADR 0100](../decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)
  §6). "Sacrifice any number of creatures" (Vicious Betrayal, Torgaar)
  is offered at zero and then at up to THREE positive counts, smallest
  first, each a prefix of the seat's fuel order
  (`legal.castVariableSacrificePayments`, `maxEnumeratedVariableCounts`),
  so the counts nest. Each count is priced on its own through the one
  pricer with `CostQuery.Sacrificing` set, so Torgaar paid with three
  creatures is offered at `{B}{B}` and a count the seat cannot afford is
  not offered at all. "Sacrifice X lands" (Devastating Summons) is the
  same ladder with the count as the move's `x_value`, starting at one
  when the card's X is the whole of its effect (#810). "Sacrifice X
  creatures. Destroy X target creatures" (Eliminate the Competition)
  lets the TARGETS fix X, and X fixes the one payment: the first X of
  the fuel order. The move label names what is sacrificed
  ("... (sacrificing Bear, Bear)").
- **The move label names the kick** ("Cast Burst Lightning (Kicker
  {4})", "... (Multikicker {G} x3)"), so the kicked and unkicked casts
  of one card are distinguishable in the move list and in a bot-eval
  trace.
- **A gift is one move per opponent** (#1267, [ADR
  0089](../decisions/0089-gift.md)). Promising a gift names the opponent
  who receives it, so every set that promises one is expanded once per
  entry of `game.GiftOpponentsLocked` — the list the engine validates
  against — and each is targeted under the PROMISED clause (Long River's
  Pull counters any spell once promised). The unpromised cast is always
  offered beside them. The label names the recipient ("Cast Dawn's
  Truce (Gift a card) → Seat2"). Which opponent to feed is the policy's
  choice; the enumerator only makes sure it has one.

A NON-MANA optional cost (Constant Mists' "Buyback—Sacrifice a land")
is expanded through the same payment search the mandatory sacrifice
cost uses. A cast owing TWO card-shaped sacrifice clauses at once — a
mandatory one and a kicker's — is not enumerated, for the reason
escape's exile-from-graveyard cost is not: the two pools have to be
searched together into one flat list, and no card asks for it.

**A bot never splices** ([ADR 0202](../decisions/0202-splice.md) §8).
Splicing reveals a second card from the hand and adds its whole text
and its splice cost to an Arcane spell (CR 702.47). The enumerator
offers no `splices`: each splice card is another set of targets and
another price on top of the modes x targets x optional costs product,
and a bot holding both cards can still cast each on its own. A bot's
cast never names a `splice` target either.
