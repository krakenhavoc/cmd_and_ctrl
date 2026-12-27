# A gift goes to the player who should have it (#9157, S75)

2026-12-27 UTC, develop `ee9ce25d3` plus #9072 and the branch. Switch:
`Config.GiftsPickWhoGains` (`heuristic/gift_to_player.go`, in `config_choices.go`;
off = `heuristic-without:GiftsPickWhoGains`). On in `DefaultConfig`, off in
`BaselineConfig`.

A card that gives a chosen player something was priced as harm to that player, with
the leader premium, when it did not declare the gift. The issue's seven cards all
went on the leader. Now:

- **Any player may take it: the bot does, or the card is held.** Three new target
  fields (`life_gain_per_x`, `life_gain_per_creature`, `untaps_basics`), and
  `enchanted_player_upkeeps` beside `aura` `benefit` for an Aura on a player.
  Counted life is priced as the same life printed as a number, untapped lands by
  what the hand casts with them, an Aura by the bot's own declared upkeep rows and
  its extra cards.
- **Only an opponent may take it: the seat it helps least does.** The triggers
  declare `tokens` or `draws` on their target, which `PriceTriggerTargets` already
  priced. That keeps the gift off the strongest seat, and the switch breaks the tie
  between the others by their share of the opponents' threat. Before, the first
  listed got it.

Card data: a partial dump (one printing of each arena deck's card, its tokens and
the basics, from Scryfall's collection API), so these games may not replay move for
move on a full one.

## What the games can show

Of the cards declared here, the arena decks hold only Bloodroot Apothecary, in
`blc-animated-army`, `blc-peace-offering` and `blc-squirreled-away`. **The issue's own
seven cards were in no game**: tests cover them, not measurements. The tie-break also
reaches other triggers that give an opponent something (Ms. Bumbleflower).

Bloodroot's declaration is card data, so the switch does not turn it off. The
measured binary carried one extra line, not committed, that ignored it with the
switch off, so that side plays as before the branch.

| run | result |
|---|---|
| `strength --no-games`, before and after | 2768 / 2959 both, the same misses |
| on against off, `blc-animated-army`, `-family-matters`, `-peace-offering`, `-squirreled-away`, seeds 9157000–9157023, 48 games | 24 / 48, 50.0% (95% CI 36.4%–63.6%) |
| on against off, `blc-animated-army` twice with `-peace-offering`, `-squirreled-away`, same seeds, 48 games | 25 / 48, 52.1% (38.3%–65.5%) |
| both | 49 / 96, 51.0% (41.2%–60.8%) |

**No strength difference shows**, and 96 games could show only a large one. 29 of the
48 deals ended differently between the two seatings (another chair or another turn).
In 13 deals one side won both: 7 with the switch on, 6 with it off.

A first pair of the same runs, before the tie-break, gave 50 / 96. It sent Bloodroot's
Treasure to a seat with 17 power over one with 11, both behind the leader, which is why
the tie-break was added. Its tally files are not committed.

## Where Bloodroot's Treasure went

`arena --lockstep --rotate --pressure --block-grace 0`, 8 games, seeds
9157200–9157207, all four seats with the switch on, then all four with it off. Four
windows came up in both runs, and the pick moved in all four:

| seed, turn | switch off | switch on |
|---|---|---|
| 9157200, 5 | 22 life, 12 power, 11 permanents | 12 life, 11 power, 7 permanents |
| 9157200, 6 | 40 life, 13 power, 15 permanents | 29 life, 17 power, 8 permanents |
| 9157202, 6 | 9 life, 3 power, 9 permanents | 40 life, 1 power, 6 permanents |
| 9157203, 5 | 31 life, 5 power, 11 permanents | 34 life, 0 power, 5 permanents |

## Not covered

- **Life is cheap to the bot** (0.12 a point), so it holds Stream of Life or
  Congregate above 10 life unless the gain is about 12 or more. That is the price
  Natural Spring's printed 8 already had, and it is unchanged.
- An extra upkeep is worth only what the catalog declares as `fires: your_upkeep`. A
  bot whose upkeep triggers declare nothing holds Paradox Haze, and one whose upkeep
  hurts it is not charged for the second. Shadow of the Second Sun's extra untap step
  is not priced.
- A gift of creature tokens is counted a token each, whatever their size.
- Spells and activated abilities that give an opponent something have no tie-break:
  behind the strongest seat, the first listed still gets it.
