# A card with {X} is priced by the bot's mana (#9420, S75)

2026-12-28 UTC, develop plus #9393 (`7eb4a4be8c`). Switch:
`Config.XCardsByMana` (`heuristic/x_by_mana.go`, in `config_cards.go`; off =
`heuristic-without:XCardsByMana`). On in `DefaultConfig`, off in `BaselineConfig`.

X is what the bot's mana sources pay past the rest of the cost, at least 1. A
creature gets the counters it declares for X; one that declares nothing and is a
printed 0/0 gets X/X. It is read for a card in hand (`handKeepValue`, which every
discard goes through) and for the next draw (`drawValue`: explore, clash, scry,
surveil, the library's top order).

A card put straight onto the battlefield stays at X = 0: `returnedPermanentValue`
and `cardValue` don't read it, and a test pins that. A pick out of the library or
a graveyard is not changed either. A first version hooked one level lower and did
change library picks; it was moved, because a tutor's pick is not this issue.

## The discard, traced

The Eldest Reborn's discard is a `choose_cards` prompt over the bot's own hand,
scored by the `handKeepValue` of what is kept. Genesis Hydra was a 0/0 for two
there: 1.35, the least of the six. It was not `cardValue`, as the issue guessed.

## The issue's windows

`mkc-revenant-recon, lcc-explorers-of-the-deep, blc-squirreled-away, dsc-death-toll`,
seed 9420030, replayed on the base.

| window | switch off | switch on |
|---|---|---|
| turn 9, explore reveals Walking Ballista | binned | kept on top |
| turn 5, forced discard, four mana | Genesis Hydra | Island |

The second is close. On four mana the Hydra keeps 4.00, between Ranging Raptors
(3.95) and Whiptongue Hydra (4.08), so the least of the hand is now the Island at
3.52, the price it had before. Whether a hand on four mana should give up its
only land is a question about the land's price, which is not changed here.

## Suite and games

`strength --no-games`: 2773 / 2964 before and after, and the same with this
switch, #9416's and #9419's all off. The report is identical line for line, so no
suite position shows any of the three.

The three switches were played together, on against
`heuristic-without:EnergyBuysUsableJumpStart+DevourCountsCounterRows+XCardsByMana`,
on the two tables the windows came from:

| table | seeds | result |
|---|---|---|
| mkc-revenant-recon, lcc-explorers-of-the-deep, blc-squirreled-away, dsc-death-toll | 9416000–9416011 | 12 / 24 |
| dsc-miracle-worker, m3c-graveyard-overdrive, otc-desert-bloom, mkc-deep-clue-sea | 9416000–9416011 | 11 / 24 |
| both | | 23 / 48, 47.9% (95% CI 34.5%–61.7%); 23 of 24 deals split |

The prompts are rare and the sample is small, so the games only check for a large
regression. **They show no gain and none is claimed.** How often each switch
changed an answer in them was not counted, and the one deal that did not split
(second table, seed 9416008, both games to the side without the switches) was not
read. The card dump held only the cards of the built-in decks, fetched from the
Scryfall API.
