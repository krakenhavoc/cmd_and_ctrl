# Removal at the source of a pending exile (#9449, S75)

2026-12-28 UTC, develop `63507cc23d` and this change. Switch:
`Config.CreditUndoneExiles` (`heuristic/undone_exiles.go`), on in `DefaultConfig`, off in
`BaselineConfig`; off = `heuristic-without:CreditUndoneExiles`.

Bronzebeak Foragers' trigger exiles "until this creature leaves the battlefield". If the
Foragers leaves first, the trigger exiles nothing. The engine does this already
(`TestUntilThisLeavesExilesNothingOnceItsSourceIsGone`). The bot did not know it: removal
at the Foragers now earns what the trigger would take from the bot or its teammate.

## Which cards

The row declares `exiles_until_leaves`, a new purpose fact on the wire. About 90 cards
declare it, and `TestUntilExilesDeclareIt` holds the catalog to it both ways. Shire Shirriff
and Auron exile from a reflexive trigger with no row to declare it on, so they are listed as
exceptions and are not credited.

The issue named Oblivion Ring as having the same gap. It doesn't: its second trigger, "when
this leaves the battlefield", resolves before the exile, which then happens and lasts. It is
not declared and earns nothing
(`TestRemovalGoesAtTheSourceOfAPendingExile`, "the older wording exiles anyway").

## The issue's board

`TestRemovalGoesAtTheSourceOfAPendingExile`, Pongify in hand:

| the trigger's pick | switch off | switch on |
|---|---|---|
| Omo, the bot's commander | Pongify at Omo (3.15), Foragers −0.20 | at the Foragers (2.10), Omo −4.45 |
| Colossal Dreadmaw | Pongify at the Dreadmaw (3.15) | at the Foragers (8.50) |
| Dreadmaw, under Banisher Priest | pass, the Priest −2.69 | at the Priest (6.01) |
| Omo, under Oblivion Ring's wording | Pongify at Omo (3.15) | the same |

A commander's loss is capped at its tax and its power, so on price alone the 3/3 would still
beat keeping Omo. While a move that undoes the exile is on offer and clears
`InstantThreshold`, the commander is not read as lost (as `SalvageYieldsToOwnAnswer` does for
a counter).

## Suite

`strength --no-games`: 2790 / 2979 before and after, the same line for line; its recorded
views have no `exiles_until_leaves`. The new position `undone-exile-3d34e81d-1-s1` is this
board built with the test engine; the bot now passes it, and the pinned bot does not.

## Games

On against off, `boteval arena --rotate --lockstep --block-grace 0 --turn-budget 40`, chairs
a,b,a,b and then b,a,b,a on the same seeds. The null is 1/2.

| decks | seeds | with the switch |
|---|---|---|
| lcc-veloci-ramp-tor, m3c-tricky-terrain, dsc-miracle-worker, lcc-blood-rites | 9449000–9449023 | 24 / 48, 50.0% (95% CI 36.4%–63.6%); all 24 deals split |

Three of the decks hold an exile of this kind (Bronzebeak Foragers twice, Grasp of Fate,
Summon: Ixion), and Tricky Terrain holds Omo and Pongify.

Every logged decision with something on the stack (20,005) was asked again with the switch on
and off. 13 games ran past the
decision log's size cap, so their last 3,571 decisions were not asked. The answer differed in
three deals, in both games of each:

| seed | turn | switch off | switch on |
|---|---|---|---|
| 9449003 | 7 | pass | Beast Within at the Foragers (7.09) |
| 9449017 | 4 | Pongify at its own Omo (3.15) | at the Foragers (1.84) |
| 9449023 | 11 | Pongify at its own Omo (3.15) | at the Foragers (4.42) |

**No strength result is claimed.** The switch changed the play in 3 of 24 deals, and the
games only check for a regression.

The issue's seed, 13690302, was played again on this develop with the switch off. That game
no longer reaches the window.

## Not covered

- A spell that declares only `remove` is read as destroying, as the rest of the bot reads
  it. The few that leave the permanent there (Turn to Frog) are credited wrongly.
- The bot's own triggered removal gets no credit at its target prompt.

The card dump is partial: the arena decks' cards, tokens and basics.
