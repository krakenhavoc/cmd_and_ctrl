# A miracle on top of the library is priced at its miracle cost (#9590, S75)

look16's audit of how the heuristic handles the top of its own library
(the #8362 look-ahead series). When the bot sets its library's top (scry,
surveil, a look at the top, a put-back, a clash, an explore), it prices
each card as its next draw with `drawValue`, at its mana cost. But the
first card a player draws in a turn may be cast for its miracle cost
(CR 702.94a), and the bot didn't know what that cost was: neither a printed
miracle (Terminus, {W}) nor a granted one. Aminatou, Veil Piercer's
"Each enchantment card in your hand has miracle. Its miracle cost is equal
to its mana cost reduced by {4}" is the `dsc-miracle-worker` precon's
commander.

- **aiseat** (`own_deck.go`): `DeckCard.Miracle` is the card's printed
  miracle cost, read off its catalog row as `Wipe` is (ADR 0247 §1).
  `DeckCard.MiracleBy` is the cost each card of the same deck that grants
  miracle would give it in hand, by the granter's name, from the engine's
  own pricing (`game.GrantedMiraclePriceForEffect`).
- **heuristic** `Config.TopReadsMiracle` (`miracle_top.go`): on in
  `DefaultConfig`, off in `BaselineConfig`. `drawValue` prices a card at the
  better of its mana cost and each cheaper miracle cost: the printed one, or
  a `MiracleBy` cost while the bot controls a permanent of the granter's
  name (Aminatou, Lorehold, Terminus End of the Line, Molecule Man). An
  opponent's grant reaches only that opponent's hand and is on no list the
  bot is told.
  `topStrandsLand` (#6764) doesn't count a card castable for its miracle
  cost as a stranded draw. Off: `heuristic-without:TopReadsMiracle`.

## Found

8 four-seat heuristic games on the `dsc` precon table (develop `9ba6824bd`
plus #9584's crash fix, seeds 1160000–1160007, `--lockstep --rotate
--block-grace 0 --decision-log-mode all --oracle-text`). Aminatou's upkeep
surveil 2 showed an enchantment 15 times. Develop's surveil keeps the cards
in the order seen, or bins one or both, so:

- game `5e24d1b2`, turn 6, three lands: it kept Glacial Fortress on top of
  Archetype of Imagination ({4}{U}{U}, so {U}{U} with Aminatou out);
- game `e379a906`, turn 9, six lands: it kept Plains on top of Athreos,
  Shroud-Veiled.

look11's queued `feat/bot-r11-look11-1` (#9141) lets a surveil reorder
what it keeps, ranked by `drawValue`. That fixes the Athreos case, because
Athreos is castable at its own cost. In the Archetype case, look11's
`topStrandsLand` prices Archetype over the land as a dead draw. With this
branch merged on top of look11, the surveil draws Archetype first.

## Measured

| run | games | switch-on wins | share (95% CI) | Elo | same winner, same turn |
|---|---:|---:|---|---:|---|
| `dsc` table, seeds 1000–1047, both seatings, develop `c573682e4` + this branch + #9584 | 96 | 48 | 50.0% (40.2–59.8%) | +0 (−69 to +69) | 48 of 48 deals |
| the same, with `feat/bot-r11-look11-1` merged in | 96 | 48 | 50.0% (40.2–59.8%) | +0 (−69 to +69) | 48 of 48 deals |
| curated, against the pin `7f9090ce8b6f`, `--seeds 4`, develop `c573682e4` + #9584 | 24 | 14 | 58.3% (38.8–75.5%) | +58 (−79 to +196) | |
| the same, this branch | 24 | 14 | 58.3% (38.8–75.5%) | +58 (−79 to +196) | all 24 games as develop |

`--rotate` turns the chairs, but each policy keeps its decks. So every
deal was played twice, once with the Miracle Worker deck on each policy:
seats `heuristic,heuristic-without:TopReadsMiracle,…` and then the reverse,
with the decks in the same order. The Miracle Worker deck won the same 8
of 48 deals both ways, 16.7% (8.7–29.6%), and the same 9 with look11 merged
in. 0 stalls. An earlier build of this branch, which read the granted cost
off Aminatou's row text, measured the same on develop `9ba6824bd`: 48 / 96
twice, every deal the same. The strength suite is
2776 / 2965 on develop and on the branch, with 0 new misses.

**Decisions.** A logged replay of seeds 1160000–1160007 with look11 merged
in, all four seats on against all four off, answered the same 35 scry,
surveil and look-at-top prompts the same way. A miracle card was never out
of reach at its mana cost at a top prompt in those games. The one case
seen (Archetype at three lands) is from develop's run.

**Kept on.** It shows no loss and no gain in games. It removes a clearly
wrong decision: a player puts the card they will cast for {U}{U} on top of
a land they don't yet need.

Tests: `heuristic/miracle_top_test.go` (Aminatou's grant puts Archetype of
Imagination over an Island with three Islands out, in a look at the top and
in a put-back; with no Aminatou, or an opponent's, the land goes first;
Metamorphosis Fanatic's printed {1}{B} is read off the decklist, and off a
decklist without it the land goes first),
and `aiseat/own_deck_test.go` (Terminus carries {W}; Aminatou in the deck
gives Archetype of Imagination {U}{U}, and another seat's Aminatou gives
this seat's list nothing).
