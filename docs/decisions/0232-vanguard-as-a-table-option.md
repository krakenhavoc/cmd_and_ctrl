# ADR 0232 — Vanguard as a table option (CR 902)

**Status:** Accepted · 2026-12-03 · S82 — Card coverage: sets outside Standard, newest first ([#6479](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6479), seam S7-20). Drafted in `s82/GAP7PLAN.md` on `work/s82-cards`; the owner answered its four questions as **Q5** on 2026-12-02: (a) build it; (b) the life modifier is added to Commander's 40; (c) the MTGO avatars are in the pool; (d) a deck list naming a vanguard is a later option.
**Numbering:** checked on 2026-12-03 after `git fetch` of every head, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 1,881 remote branches. `develop` ends at 0230 and `feat/s82-seam7-19-archenemy` holds 0231 (Archenemy), so this is **0232**.
**Builds on:** [ADR 0064](0064-emblems.md) (the second command-zone container), [ADR 0140](0140-eminence-statics-from-the-command-zone.md) (abilities that work from the command zone), [ADR 0168](0168-the-london-mulligan.md) (the London mulligan; a vanguard's hand modifier is its starting hand size), [ADR 0216](0216-planechase-as-a-table-option.md) (a lobby-only table option and a card source installed by `main.go`), [ADR 0227](0227-conspiracies-in-the-command-zone-and-hidden-agenda.md) (a card that starts the game in the command zone, and the starting-hand-size hook), [ADR 0075](0075-table-settings-and-host-controls.md) (table settings), ADR 0041 P3 (the closure ratchet) and #522 (snapshots additive within a version).

---

## Context

107 vanguard cards (the 1997–2002 Vanguard sets, the 74 MTGO avatars and one Mystery Booster 2 card) were uncatalogued, and `cards.isPlayablePrint` drops set type `vanguard`, so no deck or wish can name one. The rules, from the pinned text:

- **CR 313.2.** Vanguard cards remain in the command zone throughout the game. They're not permanents. They can't be cast. If a vanguard card would leave the command zone, it remains there.
- **CR 313.4, 902.7.** As long as a vanguard is in the command zone, its static abilities affect the game, its triggered abilities may trigger and its activated abilities may be activated.
- **CR 313.5, 902.6.** Its owner is the player who started the game with it in the command zone, and its controller is its owner.
- **CR 313.6, 902.5, 902.5a, 902.5b.** Its hand modifier is applied to its owner's starting hand size (the opening hand and every mulligan's new hand) and maximum hand size, both normally seven.
- **CR 313.7, 103.4b, 902.4.** Its life modifier is applied to its owner's starting life total. CR 902.4 is written for 20; owner answer Q5(b) puts it on top of Commander's 40.
- **CR 902.3.** Each player has one vanguard, face up, before the game begins.

## Decision

1. **The option.** `TableSettings.Vanguard bool` (`vanguard` on the wire and in `SettingsPatch`), lobby-only: a change after Start is refused with `ErrVanguardLocked`, as Planechase's is. `omitempty`, so a table without it has the snapshot and wire it had.
2. **Which vanguard.** Each seat is dealt one at random at Start from the **pool**: every vanguard card the card database has (`game.VanguardCards`, installed by `main.go` from `deck.Collection.VanguardCards`, the vanguard twin of `PlanarCards`) whose rules the catalog implements. A vanguard the catalog does not run would be a card whose text does nothing, so it is not dealt. The deal is one permutation on its own keyed stream (`vanguard_deal`), so the option moves no library's shuffle and a seeded game deals the same vanguards; no two seats share one while the pool lasts. A table whose pool is empty does not start (`ErrNoVanguardCards`, HTTP 409). A restart (CR 727) and a match's next game keep each seat's vanguard. Choosing a vanguard in the lobby, and naming one in a deck list (Q5(d)), are later slices.
3. **Where it is.** In `Player.Emblems`, the container ADR 0064 made "the rest of this player's command zone" and ADR 0227 already shares with conspiracies. No `ZoneRef` resolves to it and the card index does not cover it, so nothing can move, cast or target a vanguard: CR 313.2 is the container. Its statics already join the layer pass, its triggers the harvester, its cost modifiers and granted alternative costs the CR 601.2f pass, and its activated abilities (declared with `Zones: {ZoneCommand}`) the activation verb (#5868). So a vanguard needs **no new walk, no new container and no new route from `Game` to a func**: the closure census does not move. CR 800.4a's sweep of a leaving player's emblems takes their vanguard with them. `EmblemsForPlayer` leaves vanguards out, as it leaves out conspiracies.
4. **The modifiers.** `Card.HandModifier` and `Card.LifeModifier` (ints), stamped by the deck importer from Scryfall's `hand_modifier` / `life_modifier` (new optional fields on `cards.Card`), carried by the snapshot (`handModifier`, `lifeModifier`, additive within v9). Starting life is the table's starting life plus the life modifier (`beginPregameLocked`). The starting hand size, which the deal and every London mulligan read through `startingHandSizeLocked` (ADR 0227's hook), is seven plus the hand modifier, never below zero; a conspiracy that sets a smaller one still wins. The maximum hand size folds the hand modifier in as a modify entry at the vanguard's timestamp, which is the game's start, so it applies before every other effect (CR 613.7).
5. **The index.** `isPlayablePrint` is not changed: the vanguard printings stay out of decks, wishes and the outside-the-game pool. The collection's vanguard reader selects exactly the records whose type line is `Vanguard`, from any set, which includes the MTGO avatars (Q5(c)).
6. **Wire and client.** `PlayerView.vanguard` is `{ card, hand_modifier, life_modifier }`, public; the card's `zone_abilities` (what its owner may activate from the command zone) are the owner's alone, as a conspiracy's are. `TableSettingsView.vanguard` carries the option, and the log says "turned on Vanguard". `client/src/lib/protocol.ts` has the types; drawing the vanguard beside the commander and the lobby toggle are the client slice.
7. **Bot.** The legal-move enumerator walks the seat's vanguard as a command-zone ability source, so the bot plays its activated abilities through the ordinary activation search.

A command-zone source's static now also counts for the layer-cache invalidation hints (`staticOnBattlefieldLocked`): Goblin Warchief Avatar's "attacking creatures you control get +1/+0" declares `DependsOnAttackingStatus`, and before this an emblem or plane with such a hint never invalidated the cache.

## Consequences

- The vanguards of batches f226–f227 are catalogued on this shape, each one file in its shard with no zone declaration except `effects.VanguardZone` on an activated ability. The rest of the 107 follow the same recipe.
- Figure of Destiny Avatar needed a fourth X-bounded target statistic, `TargetSpec.PlusOneCountersLessThanX` ("with fewer than X +1/+1 counters on it"), a data flag beside `PowerEqualsX`; the wire ships no values for it, so a client shows the superset and the engine refuses an illegal pick, at announce and at the CR 608.2b re-check.
- Rank cards (S7-21, Q6) build on this shape.

## What this does not decide

- A lobby pick of a vanguard, and a deck list that names one (Q5(d)).
- "You begin the game with …" clauses (Elvish Champion Avatar): a start-of-game action from a vanguard is not built. The one start-of-game *choice* a vanguard makes, "At the beginning of the game, choose a creature type" (Seshiro the Anointed Avatar, GAP7 batch f231), is: `ConspiracyPregame.ChooseCreatureType` on the card's catalog entry, asked before the opening hands are drawn (`game/vanguard_pregame.go`) and stored as the vanguard's `NamedTribe`.

## Amendment 2026-12-06 — Rank cards (seam S7-21, owner answer Q6(a))

The Unknown Event's six Rank cards (Captain, First Officer, Navigator, Chief Engineer, Chief Medical Officer, Head of Security) are built on this shape, as owner answer Q6(a) decided ("a table option on the Vanguard shape: each player is dealt a random rank"). There are no Comprehensive Rules for ranks; each card's own text is the rule, read the way CR 902.7 reads a vanguard.

1. **The option.** `TableSettings.Ranks bool` (`ranks` on the wire and in `SettingsPatch`), lobby-only (`ErrRanksLocked`), `omitempty`. It is independent of Vanguard: a table may play both, and a seat then has a vanguard and a rank.
2. **The deal.** Each seat is dealt one rank at random at Start from every Rank card the card database has (`game.RankCards`, installed by `main.go` from `deck.Collection.RankCards`: the rows whose type line is `Rank`; their Scryfall layout is `planar`, so no deck, wish or planar deck ever serves one) whose rules the catalog implements. Its own keyed stream (`rank_deal`), so the option moves no library's shuffle and no vanguard deal. No two seats share one while the pool lasts; an empty pool refuses Start (`ErrNoRankCards`, HTTP 409). A restart and a match's next game keep each seat's rank.
3. **Where it is.** In `Player.Emblems` beside a vanguard (`IsRank`, `RankOf`, left out of `EmblemsForPlayer`), so every walk that serves a vanguard serves a rank: statics, triggers, replacement and prevention effects, the CR 601.2f cost pass, and activated abilities declared with `Zones: {ZoneCommand}` (`effects.RankZone`). "Activate only once" is the existing per-object `OnlyOnce` record. No new container, no new walk and no new route from `Game` to a func: the closure census does not move.
4. **The start of the game.** `CardDef.Rank` (`game.RankPregame`, catalog data): `StartingLife` ("You start at 50 life", in place of the table's starting life, a vanguard's life modifier still on top); `ChoosesStartingPlayer` ("You choose the starting player": the opening-roll window of ADR 0121 opens with the rank's owner already its chooser and no die to roll, and `choose_starting_player` answers it; on an Archenemy table the archenemy goes first, CR 103.1b, and a restart's starting player is CR 727.1a's); `StartingTokens` ("You start the game with a Treasure token": created under the owner's control as the hands are dealt, before the first turn).
5. **Wire.** `PlayerView.rank` (a public CardView whose `zone_abilities` are the owner's alone), `TableSettingsView.ranks`, and the log line "turned on Rank cards". The lobby toggle and drawing the rank beside the commander are the client slice.

First Officer is not built: "Second in Command — {2}: You may activate another player's rank ability this turn (even if they already have)" needs a player to activate an ability of a card in another player's command zone (the activation verb, the enumerator and the view all hold a command-zone source to its owner) and a ruling on whether that use spends the owner's "only once". It is left out until the owner decides, and so it is never dealt.


## Amendment 2026-12-27 — the client slice (#8970)

1. **Turning them on.** Vanguard and Rank cards are switches in the table settings panel, the new-table form and the schedule form, beside Planechase, and the settings line names them. `POST /games` and a scheduled table take `vanguard` and `ranks` as they take `planechase`: a missing or false field changes nothing.
2. **On the board** (`VanguardSlot`). Each seat's vanguard, with its hand and life modifiers in words, and its Rank card, drawn landscape as it is printed. Hovering either opens the full card. They cover no permanent. Another seat's stand under its commander, in the band the avatar already keeps clear of the back row (ADR 0204), so its hand keeps its width. Yours stand between your commander and the dock, where your hand gives up the width, or on a narrow board over your piles. On a phone they are in the player rail, which scrolls.
3. **Abilities.** One button per `zone_abilities` row, live while you hold priority. The server sends a row only to a player who may use it, so the client draws what it is sent, another player's rank under First Officer (S10-04) included.
4. **On the stack.** An ability from a vanguard, a Rank card or a commander in the command zone wears that card.
