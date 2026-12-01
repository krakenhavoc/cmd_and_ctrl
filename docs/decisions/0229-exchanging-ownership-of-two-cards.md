# ADR 0229 — Exchanging ownership of two cards

**Status:** Accepted · 2026-11-30 · S82 — Card coverage: sets outside Standard, newest first. **Decided by:** the owner, 2026-11-30, option (a) of the question in `s82/skipped.json` (group `ante-exchange-ownership`): "build it with 'may ante' always declined, matching #5724."
**Issue:** [#5458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5458) (S82 umbrella), the card's set issue [#5635](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5635).
**Numbering:** checked on 2026-11-30 after `git fetch --all --prune`, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 1388 remote branches. The highest number on any branch is 0228, so this is **0229**.
**Builds on:** the ante decision of 2026-11-16 (#5724, docs/adding-cards.md "Ante cards: built, with their ante text inert"), the zone router (`routeCardToZoneLocked`) and #522 (snapshots additive within a version).

---

## Context

Timmerian Fiends (Homelands): "{B}{B}{B}, Sacrifice this creature: The owner of target artifact may ante the top card of their library. If that player doesn't, exchange ownership of that artifact and Timmerian Fiends. Put the artifact card into your graveyard and Timmerian Fiends from anywhere into that player's graveyard. This change in ownership is permanent."

C2 never plays for ante (#5724), and nothing in the engine changed a card's owner. From the pinned rules:

- **CR 108.3.** "Legal ownership of a card in the game is irrelevant to the game rules except for the rules for ante."
- **CR 407.3.** The ante cards "are the only cards that can add or remove cards from the ante zone or change a card's owner."
- **CR 407.4.** "The owner of an object is the only player who can ante that object."
- **CR 701.12a.** "When such a spell or ability resolves, if the entire exchange can't be completed, no part of the exchange occurs."
- **CR 400.3.** "If an object would go to any library, graveyard, or hand other than its owner's, it goes to its owner's corresponding zone."

The card's rulings could not be read: this session's network refused api.scryfall.com.

## Decision

1. **"May ante" is always declined** (the owner's choice, matching #5724's reading of every ante instruction as impossible). No prompt is asked, so the exchange always happens.
2. **Ownership can change**, through one entry point only: `Game.ExchangeOwnershipAndPutIntoGraveyardsForEffect(actor, artifact, other)` (`game/ownership_exchange.go`). When the artifact is on the battlefield and the other card is anywhere in the game, the two swap `Card.Owner` (two cards with one owner swap nothing). If the other card is gone (a token that ceased to exist), no part of the exchange occurs (CR 701.12a).
3. **The puts follow.** The artifact goes from the battlefield to its owner's graveyard through the zone router (a plain put, not a destroy or a sacrifice), and the other card, from wherever it is, to its owner's graveyard. Read with CR 400.3 that is "your graveyard" and "that player's graveyard" as printed. An artifact no longer on the battlefield moves nothing (its target is gone, CR 608.2b).
4. **Persistence.** `Card.Owner` is already card data, so a snapshot, an undo entry and a clone carry the new owner; no field is added. "This change in ownership is permanent" is true for the rest of the game, which is all a C2 table has.

## Consequences

- Timmerian Fiends ships `Full`.
- `Card.Owner`'s comment no longer says ownership never changes. A reader that cached an owner at the deal (none today) would have to read it again.
- No snapshot field, no on-disk key, no closure-census line.

## Amendment 2026-11-30 — A card in a hand (Tempest Efreet, S82 #5458)

Tempest Efreet (Legends): "{T}, Sacrifice this creature: Target opponent may pay 10 life. If that player doesn't, they
reveal a card at random from their hand. Exchange ownership of the revealed card and Tempest Efreet. Put the revealed card
into your hand and Tempest Efreet from anywhere into that player's graveyard. This change in ownership is permanent."

Its ability is not an ante instruction: "may pay 10 life" is a real choice, asked of the target opponent as Wand of
Ith's life pay-unless is (CR 119.4: a player below 10 life can't pay). Only its first line ("Remove this card from your
deck …") is ante text, and it stays inert (#5724).

- **One entry point, two legs.** Decision 2's function becomes the general
  `Game.ExchangeOwnershipAndPutForEffect(actor, first, second OwnershipExchangeLeg)`: each leg names a card, the zone it
  must be in (the first leg always names one; the second may say "anywhere") and the zone it is put into, a graveyard
  or a hand. Nothing happens unless the first card is in its zone; the exchange happens only when the second card is
  there too (CR 701.12a); then the first card, and only after an exchange the second, goes to its owner's zone of that
  kind (CR 400.3). A card already in its owner's zone of that kind stays where it is. Timmerian Fiends'
  `ExchangeOwnershipAndPutIntoGraveyardsForEffect` is now that call with the artifact on the battlefield and two
  graveyards, unchanged in what it does.
- **Tempest Efreet** is the first leg in the opponent's hand bound for a hand, and the Efreet anywhere bound for a
  graveyard: the revealed card becomes yours and goes to your hand, the Efreet becomes theirs and goes to their
  graveyard. An empty hand reveals nothing and nothing is exchanged.
- Still no snapshot field, no on-disk key beyond the card's pay-unless branch (`pay-unless/tempest-efreet-exchange`), and
  no closure-census line.
