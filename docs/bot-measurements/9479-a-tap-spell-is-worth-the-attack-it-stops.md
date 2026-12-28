# A tap spell is worth the attack or the block it stops (#9479, S75)

2026-12-28 UTC, develop `bbb8a0a290` plus this change. Switch: `Config.PriceTapSpells`
(`heuristic/tap_spells.go`, in `config_answers.go`; on = `heuristic-with:PriceTapSpells`).
**It ships off** in `DefaultConfig` and `BaselineConfig`.

The reason is the head to head, a regression: with the switch on the bot won 37 of 96 games.

## Cause

The issue is half right. It says such a cast is worth 0.00, or -1.20 without the draw, at
any life. That is the price of a *declared* tap of a creature that is already *tapped*. An
untapped 5/5 before attacks was +1.45 (+0.25 without the draw), the same at 8 life and at
40, as the issue says. But no catalog spell declared its tap, so in a game each one was
priced as removal. The opponent's beginning of combat, a 5/5:

| | life | off | on |
|---|---:|---:|---:|
| untapped, with a draw | 8 | +8.70 | +4.35 |
| the same | 40 | +8.70 | +1.45 |
| untapped, no draw | 8 | +8.70 | +3.15 |
| the same | 40 | +8.70 | +0.25, held |
| already tapped, with a draw | either | +7.39 | 0.00, held |
| already tapped, no draw | either | +7.39 | -1.20, held |

So the change has two halves: 22 cards declare their taps, and the price counts the bot's
life and the attack a tap opens.

## Tests

`tap_spells_test.go`. The issue's "cast" positions also cast with the switch off, at the
removal price, so each offers a bigger, tapped creature beside the right one: off takes the
tapped one. With the switch forced off every test there fails except
`TestASecondTapOfTheSameCreatureStopsNothing`, a guard that the old price also passed.

## Strength suite

`strength --no-games`, 2978 positions: 2789 before and after, the same misses, 0 new. All
three switches of #9479, #9691 and #9469 were on.

## Off, nothing moves

With the switch off the 22 declarations are on the wire and change no decision. On develop
`5c2decf113`, against a develop build with only the arena deck added, the suite report is
byte for byte the same. Eight lockstep games (seeds 9479500-503 with `taps-battle`,
9479600-603 with a throwaway deck of 18 of the 22 cards), with #9691's and #9469's switches
off too, gave the same 14,738 decision records apart from the declarations themselves.

## Head to head

No arena deck holds a tap spell, so `taps-battle` (`botarena/taps_deck.go`) is new:
`BattleDeck` with four each of Pressure Point, Repel the Darkness, Hithlain Knots and
Downpour. Four of that deck, two on and two off, seeds 9479000-047, `--rotate --lockstep
--block-grace 0 --turn-budget 40`, 0 stalls:

| chairs | games | switch on | 95% CI |
|---|---:|---:|---|
| on, off, on, off | 48 | 15 (31.2%) | 19.9%-45.3% |
| off, on, off, on, the same deals | 48 | 22 (45.8%) | 32.6%-59.7% |
| both | 96 | 37 (38.5%) | 29.4%-48.5% |

The second run was added after the first came out low. How the spells were used in the first:

| | off | on |
|---|---:|---:|
| tap spells cast | 477 | 292 |
| on the bot's own turn before combat | 471 | 192 |
| on another player's turn | 6 | 88 |
| every pick already tapped | 102 | 11 |

The wasted casts went, but the bot also sat on the cards: in the two games read it
held 2.8 tap spells on average on turns 4 to 6, where the other side held 0 to 1.

Throwaway builds, not committed, played the same 48 deals to look for the cause:

| variant | switch on |
|---|---:|
| a drawing tap of an untapped creature on its own turn worth at least 0.3 / 1 / 3 (first chairs only) | 15 / 16 / 13 of 48 |
| no value on another player's turn (both seatings) | 29 / 96 |
| every untapped pick on its own turn worth at least 6 (both seatings) | 49 / 96 |

So the loss comes from the bot's own turn: at this table a tap before the attack is worth
more than `openedAttack` says. The 6 is not shipped. It was picked on these deals, it is
close to the removal price again, and one synthetic deck is no ground for a constant.

**What this can't show.** The deck is synthetic, with 16 tap spells and plain creatures. A
real deck holds one or none, and no built-in deck holds any of these four.

The runs were made while the switch was on by default, so in the tally `heuristic` is on
and `heuristic-without:PriceTapSpells`, no longer a valid name, is off.

The tally rows name `45d8df2d16d3`, a local commit made before the three changes were
split, which is not in the history. The variants and a two-game trial are not in the tally.
