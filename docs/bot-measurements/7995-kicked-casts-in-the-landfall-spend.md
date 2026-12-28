# Kicked casts count in the landfall spend search (#7995, S75)

2026-12-27 UTC, develop plus #9157 (`71d1c70e8`) and the branch. Switch:
`Config.LandfallSpendCountsKicks` (`heuristic/landfall_kicks.go`, in
`config_lands.go`; off = `heuristic-without:LandfallSpendCountsKicks`). On in
`DefaultConfig`, off in `BaselineConfig`. This is the issue's second row; the first
is [its own write-up](7995-the-landfall-payoff-that-spends-most-first.md).

**Change.** `LandfallPayoffFirst` casts a landfall payoff before the land drop when
the turn then spends at least as much mana. That search read every card at its
printed cost. Now it also reads a card with a kicker or multikicker at the kicks the
bot would pay: mana only, payable this turn, and priced above every cheaper cast of
the card. A kick on the payoff itself is charged too.

**The turn** (seed 7507404 turn 7; the deck is `otc-desert-bloom`, not
`jund-landfall` as the issue says). Five lands and Sol Ring make 7 mana, 8 with the
Forest. Marshal's Anthem is {2}{W}{W} with multikicker {1}{W}, and Lotus Cobra adds
one mana of any colour for the Forest.

| order | read at printed costs | read with the kick | what the bot casts |
|---|---|---|---|
| Forest first, 8 mana | Anthem 4 + Beast Whisperer 4 = 8 | 8 | Anthem kicked 6 + Cobra 2; Elves stay in hand |
| Cobra first, 7 − 2 + 1 + 1 = 7 left | Cobra 2 + 5 = 7, so refused | 2 + Anthem kicked 6 + Llanowar Elves 1 = 9 | Cobra, Forest, the same Anthem, Elves |

The kicked Anthem needs three white. Dune Chanter was in play, so every land made any
colour. (Without her, only Cobra's mana could be the third white, after Spectator
Seating and Cactus Preserve.)

**Tests.** `aiseat/landfall_kick_game_test.go` plays that board through the runner and
the engine: Cobra, Forest, Anthem with its creature back, Elves. With the switch off it
plays the game's Forest, Anthem, Cobra. With no creature card to return, the bot pays no
kick and the turn is the same either way. `heuristic/landfall_kicks_test.go` covers a
single kicker, a multikicker paid twice, a kick only the landfall mana's colour pays, a
colour nothing pays, a kick that does nothing, a kicker that also costs life, no kicker,
a kick only the land's mana covers, which keeps the land first, and the payoff's own kick.

## Games

Card data: a partial dump (one printing of each arena deck's card, its tokens and the
basics), so these games may not replay move for move on a full one. Only three arena
decks hold both a landfall payoff and a kicker card: `otc-desert-bloom` (the Anthem),
`dsc-death-toll` (Tear Asunder) and `dsc-jump-scare` (Inscription of Abundance).
`jund-landfall` has the landfall mana and no kicker, so the switch does nothing in it.

| run | result |
|---|---|
| `strength --no-games`, before and after | 2769 / 2960 both, the same report |
| on against off, `otc-desert-bloom, jund-landfall` twice, seeds 7995000–7995023, 48 games | 24 / 48, 50.0% (95% CI 36.4%–63.6%) |
| on against off, `otc-desert-bloom` twice with `dsc-death-toll`, `dsc-jump-scare`, seeds 7995100–7995123, 48 games | 24 / 48, 50.0% (36.4%–63.6%) |

**The switch changed nothing in these games.** In all 48 deals both seatings ended with
the same chair winning on the same turn. The intervals are the usual ones for 48 games,
but the two sides played alike, so they say nothing about strength.

**How often it changes a move: never, here.** `arena --lockstep --rotate --block-grace 0`,
turn budget 40, three `otc-desert-bloom` and a `jund-landfall`, 24 games, seeds
7995200–7995223, with every logged decision asked again with the switch on and off:

| | count |
|---|---:|
| decisions | 51,272 |
| own-turn windows with a land to play | 1,038 |
| spend searches for a payoff before the land | 68 |
| searches with a kick to count | 0 |
| moves changed | 0 |

The issue's seed was replayed too (seeds 7507400–404 on `jund-landfall,
m3c-tricky-terrain, jund-landfall, otc-desert-bloom`, 12,037 decisions, 0 changed). It
reaches turn 7 with the same hand and lands, but today's bot finds a kill with the Anthem
there and plays the Forest for that, and its graveyard has no creature card. So the row is
shown by the runner test, not by the seed.

It is kept because it fixes a wrong order the issue found in a real game and changed
nothing else measured.

## Cost

Asked again as above, the 51,272 decisions took 58.2 s with the switch on and 58.0 s with
it off, which is noise: no search had a kick to count. Where one does, the search is
repeated for each kick. With ten cards in hand (the most it reads) one search takes 0.10 ms,
0.38 ms with three kicks on one card, and 1.6 ms at the cap of 16 combinations. A payoff
needs two of them.

## Other readers of the same search

`spendCards` and `maxSpendSet` are unchanged, so these still read printed costs:

- `landRaisesSpend` (`LandDropBySpend`): whether an untapped land buys a play.
- `shockBuysNoMore` (`PainlessLandBeforeShock`): the painless land before a shockland.
- `taplandNowOverTwoTurns` (`LandDropTwoTurns`): the tapped land now or next turn.
- `landNextTurnScore` (`LandDropNextTurnCasts`): the tie between untapped lands.

They run while the moves are being priced, before a kicked cast has a price to judge it by,
and no game here showed one going wrong. `mostSpendPayoff` (`LandfallPayoffMostSpend`)
compares the totals this change computes, so it counts kicks too.

## Not covered

- Offspring, squad, replicate, buyback, a kicker with {X} and one that costs more than mana
  are read at the printed cost.
- A card whose printed cost is {0} (Everflowing Chalice) is still left out of the search.
- A kick on a card the bot can't yet cast unkicked is not read.
- The search counts the most mana the turn could spend. With the land first the bot may
  still choose two cheaper casts over the kicked one it counted.
