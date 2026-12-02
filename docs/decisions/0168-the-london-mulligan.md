# ADR 0168 — The London mulligan: cards to the bottom after keep, and the free first mulligan

**Status:** Accepted · 2026-10-13 · S72 — Smoother table play
**Issue:** [#2799](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2799) (found by the shuffle-fairness work, #2787 and #2788).
**Numbering:** first claimed as **0166** on #2799, which collided with Word of Command's 0166 when that landed on develop; 0167 was taken on another head. The AGENTS.md §4 sweep on 2026-10-13 (13 remote heads) found **0167** the highest, so this is **0168**, re-claimed on #2799.
**Builds on:** the turn-ordered mulligan window of `game/mulligan_order.go` (#2237), [ADR 0088](0088-ordered-library-placement.md) (ordering a pile headed to the bottom of a library), the chained-choice prompts Brainstorm uses (`effects/library_order.go`), and [ADR 0133](0133-opening-hand-actions.md) (prompts raised as the window closes).

---

## Context

### The rules

From the Comprehensive Rules effective September 25, 2026:

- **CR 103.5.** Each player draws their starting hand size, normally seven. To take a mulligan, a player shuffles their hand into their library, draws a new hand of their starting hand size, "then puts a number of those cards equal to the number of times that player has taken a mulligan on the bottom of their library in any order". A player who keeps may take no further mulligans. "A player can take mulligans until their opening hand would be zero cards, after which they may not take further mulligans."
- **CR 103.5c** (and **CR 800.6**). "In a multiplayer game and in any Brawl game, the first mulligan a player takes doesn't count toward the number of cards that player will put on the bottom of their library or the number of mulligans that player may take."
- **CR 100.1a / 100.1b.** A two-player game begins with only two players; a multiplayer game begins with more than two.

### What the engine does today

- `game.Mulligan(player, handSize)` shuffles the hand away and draws `handSize` cards. Nothing goes to the bottom, ever.
- The client's Mulligan button always sends `hand_size: 7`, so a human's mulligans are free and unlimited in effect.
- The legal-move list offers bots and the MCP seat "Mulligan to 7, 6, 5…", a shrinking hand, so bots pay a cost humans don't.
- The turn order is right already: `mulligan_order.go` (#2237) has each seat decide in turn from the starting player, round after round.

## Decisions

### 1. Inside the window, a mulligan always draws seven

While `MulligansOpen`, `Mulligan` draws the starting hand size (seven) whatever `hand_size` says. It is refused with `ErrNoMoreMulligans` once the seat's counted mulligans reach seven, the point where the opening hand would be zero cards (CR 103.5). The free first mulligan of a multiplayer game does not count toward that limit (CR 103.5c).

Outside the window, `mulligan` with a hand size stays what it was: the ⋯ menu's sandbox "Mulligan to N", which is not a rules action.

### 2. The cards go to the bottom when the seat keeps

N is the seat's mulligans taken, less one in a game that began with more than two players. When a seat keeps with N > 0, the engine asks it to put N cards from its hand on the bottom of its library, in an order it chooses.

The rule's own order bottoms as part of each mulligan, before the next keep-or-mulligan declaration. Bottoming once, at keep, is what Arena and MTGO do. It leads to the same games: either way the player looks at the same seven cards, chooses the same N to give up, and the cards bottomed after an earlier mulligan are shuffled away by the next one. The difference is only that a player who mulligans again does not first sort cards that are about to be shuffled away.

### 3. Two prompts, the Brainstorm pair

The keep raises the same two prompts Brainstorm's put-back uses, both private to the seat (its hand is a hidden zone):

1. A `choose_cards` prompt over the hand: exactly N cards. Skipped when N is the whole hand. It declares its destination, `library_bottom` (a new value of the open `ChooseDestination` vocabulary), so the client's sheet says where the cards go instead of the generic "what happens to them is the card's business".
2. A `put_in_library` prompt with the bottom lane (ADR 0088) to order them. Skipped for a single card, which has no order.

Bots answer both through their existing scoring: a `choose_cards` over the bot's own hand keeps the most valuable cards (`valueKeptInHand`), and the library order prompt is scored as it already is. The MCP seat gets both prompts through the legal-move list, unchanged.

### 4. The window waits for the bottoms; the other seats don't

A seat that keeps is done deciding, so the next seat's decision is offered at once and the table does not wait on a sorting player. The window closes, and CR 103.6's opening-hand actions are offered (ADR 0133), only once every live seat has kept **and** finished bottoming. A per-seat flag, set at keep and cleared when the cards are on the bottom, says which seats are still bottoming.

A seat that leaves mid-prompt drops its prompts and no longer gates the window, as for a seat that leaves before deciding.

### 5. What the table sees

- The seat's view gains `mulligan_bottom`: how many cards a keep would put on the bottom now. The opening-hand sheet says it under the buttons ("Keep: put 1 card on the bottom"), and so does the mulligan's cost line.
- The legal-move labels say the same: "Keep hand (put 1 on the bottom)" and "Mulligan (draw 7, then put 2 on the bottom)". The mulligan move's `hand_size` parameter is now the opening hand that mulligan leads to (seven less what it would bottom), which is what the bot's keep rules reason about. The engine ignores it inside the window.
- The bottomed cards are face down to everyone. Their owner knows them, as ADR 0088 decision 3 says for any ordered placement.

## Calls made here (for owner review)

- **A two-player Commander table gets no free mulligan by default.** CR 103.5c gives it to multiplayer games only, and a two-player game is not one (CR 100.1). Many playgroups grant it in every Commander game, so it is a host table setting (see the amendment below).
- **Bottoming at keep** rather than after each mulligan (decision 2).

## Amendment, 2026-10-13: the free first mulligan as a table setting (#3387)

The owner's call: the default follows the CR, and the host can turn on a free first mulligan for a two-player table.

- **The setting.** `TableSettings.FreeFirstMulligan` (wire `free_first_mulligan`, ADR 0075 §2.2), off by default. When it is on, `freeMulligansLocked` is 1 whatever the seat count, so everything that reads the count follows it: the keep's bottom count, the mulligan limit, the view's `mulligan_bottom`, the legal-move labels and `hand_size`, and the bots' keep rules. A multiplayer table has the free mulligan by the rules either way, so the setting changes nothing there.
- **Fixed at Start.** The mulligan window opens at Start, and a cost that changed while a seat was deciding would be unfair. A change after Start is refused with `ErrFreeMulliganLocked` (HTTP 422), the same rule and status as starting life, and the panel disables the control with the same "already been dealt" hint.
- **Where it shows.** The table settings panel has a checkbox for it. The log says "made the first mulligan free" or "made the first mulligan cost a card". A saved setup carries it, and an LFG post lists it when it is on. The client's mulligan cost line treats the first mulligan as free when the table has more than two seats or the setting is on.
- **Snapshot.** An additive field, `settings.freeFirstMulligan`, omitted when false. An older snapshot reads as off, which is the rules. No schema bump (the `snapshot_shape` rule for additive fields).

## Amendment, 2026-10-14: free mulligans as a count

The owner widened the switch above into a count.

- **The setting.** `TableSettings.FreeMulligans` (wire `free_mulligans`) replaces the bool: `0`, the default, is the rules; `N` (1 to 7, `MaxFreeMulligans`) makes each seat's first N mulligans free at any table size; `-1` (`FreeMulligansUnlimited`) makes every mulligan free. `freeMulligansLocked` is the larger of the rules' count and the setting, so a multiplayer table never drops below its CR 103.5c free mulligan, and unlimited is `math.MaxInt`. Free mulligans count toward neither the cards bottomed nor the zero-card limit, so with unlimited a seat may mulligan as often as it likes, and nothing goes to the bottom.
- **Fixed at Start,** as before, with `ErrFreeMulliganLocked`.
- **Where it shows.** The panel has a number field with an ∞ chip, like take-backs. The log says "made the first mulligan free", "made the first 3 mulligans free", "made every mulligan free" or "set mulligans to follow the rules". The cost line under Mulligan says how many free mulligans are left. Setups and LFG posts carry the count.
- **Snapshot.** `settings.freeMulligans` is additive (no bump). The bool's key `settings.freeFirstMulligan` stays in the shape, decoded into `LegacyFreeFirstMulligan`: a snapshot from the day it existed reads as one free mulligan through `EffectiveFreeMulligans`, and the next `free_mulligans` patch clears it. The bool only ever reached develop.

## Out of scope

- CR 103.5b, actions "any time you could mulligan" (Serum Powder). Nothing in the catalog prints one. (Superseded: see the 2026-12-02 amendment.)
- Vanguard hand modifiers (CR 103.5a) and the shared team turns option (CR 103.5d).
- A different starting hand size. Nothing in the catalog changes it, so the engine keeps seven as a constant.

## Snapshot impact

None persisted. `MulligansTaken` and `MulligansOpen` are already in the snapshot. The bottoming flag is dropped, not persisted: it is set only while the two prompts are open, and their continuations are counted in `ContinuationCensus.ChoiceResumeFrames`, so a table waiting on them is not a restore point. A deploy in that moment restores to before the keep, and the seat decides again.

## Delivery

One PR: this ADR, the engine (count, limit, prompts, the window's close), the view field, the legal-move labels and parameter, the bot's keep rules, the client's copy, and tests for each.


## Amendment 2026-10-24 — the bottoming prompts are keyed, so the window is a restore point (#4301)

"Snapshot impact" above no longer holds: the bottom pick is a keyed `choose_cards` prompt (`choose-cards/london-mulligan-bottom`; the seat is the prompt's chooser, `LiveZone: ZoneHand` keeps the hand re-check, an answer or an unanswered end both order what was picked) and the order of the cards is a keyed `put_in_library` prompt whose tail is `london-mulligan/cards-down` (its `Player` is the seat). Neither holds a closure, so a table waiting on a keep's bottoming is a restore point, and a deploy in that moment no longer sends the seat back to deciding.

`Player.mulliganBottoming` is **written** (`seats[].mulliganBottoming`, `omitempty`, an additive field within v9): without it a restored window would close as soon as the other seats had kept, with the first keeper's cards still to put down (decision 4). The pick is still `PendingChoice.private`, which is written since #4298, so it stays private to its chooser across a restore.

The view had a hole this exposed: `FilterViewFor` returned from its private-prompt branch before its `choose_cards` redaction, so every other seat was sent the keeper's hand as the pick's `options` (names included). A private `choose_cards` prompt now loses its options and bounds for every viewer but its chooser, the same as an unprivate one. **Tests** (`protocol/mulligan_bottom_view_test.go`): the pick is restored private, its view for both seats is identical before and after and the other seat's names no card in the hand; a keeper's order is restored and the window stays open until it is answered even though the other seat has finished; an unknown key is refused. **Back-outs:** the pick's `ThenKey` back to a closure fails the first two tests; the order's `ThenTail` back to a closure fails the second; not writing `mulliganBottoming` fails the second; the view change reverted fails the first.

## Amendment 2026-12-02 — Serum Powder, an action "any time you could mulligan" (#6126)

"Out of scope" named CR 103.5b's actions "any time you could mulligan" because nothing in the catalog printed one. Serum Powder does: "Any time you could mulligan and this card is in your hand, you may exile all the cards from your hand, then draw that many cards. (You can do this in addition to taking mulligans.)"

- **A third answer in the window.** Beside `keep_hand` and `mulligan`, the wire verb `mulligan_exile_hand`, params `{card_id}` (the card in hand that offers it). The catalog declares the clause as `Spec.MulliganExileHand` (`CardDef.MulliganExileHand`, read through `game.CatalogMulliganExileHand`), plain data with no closure.
- **"Any time you could mulligan"** is the seat whose decision it is (`MulliganDeciderLocked`, decision order unchanged) while a mulligan is still on offer to it (`MulliganAllowedLocked`, decision 1's limit). It is refused, like the other two, during the opening roll, a pending deal or Backup Plan hands, out of turn (`ErrNotYourMulligan`), after the seat has kept or outside the window (`ErrMulligansClosed`), and for a card that is not in the hand or lacks the clause (`ErrNoMulliganExileCard`).
- **What it does.** Every card in the hand, the Powder too, goes to exile face up; the seat draws as many off the top of its library, unshuffled (a short library draws what it has, as the window's mulligan does). It is not a mulligan: `MulligansTaken` does not move, so decision 2's bottom count and the free mulligans are unchanged, and `MulliganDecided` stays false, so the same seat decides again on the new hand — keep, mulligan, or another Powder it drew.
- **Legality on the wire.** The enumerator (`legal.mulliganMoves`) offers it as a `kind: "mulligan"` move whose `source` is the first such card in hand (two Powders do the same thing), so it reaches the client in the deciding seat's own `legal_moves`. The opening-hand dock shows its button only when that move is there. The bot declines it (its keep rules pick keep or mulligan; the move is never chosen).
- **Snapshot.** Nothing new: the cards are in ordinary zones and no state is added to `Game` or `Player`.
