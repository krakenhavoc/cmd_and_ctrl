# Activated removal on the stack takes its target (#9574, S75)

2026-12-28 UTC, develop plus #9556 (`37a4ec6394`) and this change. Switches, on in
`DefaultConfig` and off in `BaselineConfig`:

- `Config.StackActivatedRemoval` (`heuristic/activated_removal_doom.go`; off =
  `heuristic-without:StackActivatedRemoval`): an activated ability on the stack that
  declares `remove` and how it removes, `removes_by_exile` or `destroys_target`, takes its
  target, unless it destroys and the target is indestructible.
- `Config.MateCombatRemoval` (`heuristic/combat_removal_pending.go`): a teammate's pending
  Labyrinth of Skophos is read as the bot's own is (#8380). Nothing changes without a
  teammate. It has a unit test only: no game window showed it.

## Not every `remove`

The issue suggested counting every activated row that declares `remove`. 266 targeted rows
in the catalog do, and most don't take the target: they deal damage, bounce, tap, steal,
counter, strip counters or remove from combat. The rows that open by destroying or exiling
their targets for good now say which: 117 rows, granted ones included, held both ways by
`TestActivatedRemovalDeclaresHow`. A bounce, a steal, a flicker, "unless its controller
pays" and "at end of combat" are left out.

No field was added to the wire. Soul Snare, sacrificed as the cost, is in the graveyard with
its `ability_rows`, and the row is found there by the stack item's label.

## The issue's windows

The recorded views, with the new declaration added to the row.

| window | switch off | switch on |
|---|---|---|
| seed 9510070, turn 7, Soul Snare on the stack at Patron of the Vein | Labyrinth of Skophos at Patron (14.47) | at the 5/5 Vampire (8.92) |
| seed 9510010, turn 6, Stalking Leonin on the stack at Goldspan Dragon | Path to Exile at the Dragon (8.41) | at Aetherborn Marauder (4.33) |

The second still spends Path to Exile on a lesser attacker. Whether it should be kept is a
question about that price, not about the stack.

## Suite

`strength --no-games`: 2776 / 2965 before, after, and with both switches off; the reports
are the same line for line. The suite can't show the rule: its views were recorded before
the rows declared how they remove.

## Games

`StackActivatedRemoval` alone, on against off, `boteval arena --rotate --lockstep
--block-grace 0 --turn-budget 40`. Each table was played twice on the same seeds with the
two sides swapped. The null is 1/2.

| table | decks | seeds | with the switch |
|---|---|---|---|
| free-for-all, chairs a,b,a,b then b,a,b,a | mkc-deep-clue-sea, mkc-deadly-disguise, mkc-blame-game, lcc-ahoy-mateys | 9574000–9574011 | 12 / 24, 50.0% (95% CI 31.4%–68.6%); all 12 deals split |
| Two-Headed Giant, a,a,b,b then b,b,a,a | mkc-deadly-disguise, mkc-blame-game, mkc-deep-clue-sea, lcc-ahoy-mateys | 9574100–9574111 | 13 / 24, 54.2% (95% CI 35.1%–72.1%); 11 of 12 deals split |

Every logged decision with something on the stack (11,324) was then asked again with the
switch on and off. The answer differed in one window, met in both games of seed 9574100:
turn 6, the bot's own Soul Snare is exiling Skeleton Crew. Without the switch it casts
Beast Within at the same Skeleton Crew (4.00) and Soul Snare finds no target. With it, it
passes and keeps Beast Within. That is the deal that did not split. In the free-for-all
games the switch never changed an answer. One of those games ran past the decision log's
size cap in each half, so its last 383 and 389 decisions were not asked.

**No strength result is claimed.** The rule fires rarely, so the games only check for a
regression. Three of the four decks at each table hold Soul Snare and Stalking Leonin. The
new declarations are on for both sides; other readers of `removes_by_exile` (a sacrifice in
response to an exile, indestructible as an answer) now read these rows too, and that part
does not go away with the switch and was not measured apart.

The card dump held only the cards of the built-in decks, fetched from the Scryfall API.
