# Jacked Rabbit attacks for its Rabbits (#7381, S75)

`Config.AttackCountedTokens` (`attack_bounce_off.go`; off = `heuristic-attacktokensflat`). Jacked Rabbit's attack row declares `{fires: self_attacks, tokens_counted: source_power}` with 1/1 tokens, and the catalog check now takes `TokensCounted` on a self_attacks row. judged36's `judged-0dae6b33-650-s0` is in the suite as `judged-20d9b08a-650-s0` (blc-peace-offering, round 4; seed 951706 is its table's game 6, so blc-peace-offering is in chair 1). The 2/3 Rabbit attacks a seat whose blockers can't kill it. Its view carries the declared row. `TestJackedRabbitAttacksForItsRabbits` fails with the switch off. Neither the attack reserve (#7284) nor the crack-back kept the Rabbit home: its trigger was unpriced. Measured on develop `fcc5eb278` (roll-up 41) plus the change, lockstep, rotation, `BlockGrace` off, turn budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened. The window was recaptured by replaying its judged36 seed with decision logs (`boteval arena --decision-log`, then `boteval suite harvest`). The game id differs from judged36's, but the window is move for move the same.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-attacktokensflat`, judged36's table 17 (lcc-blood-rites, mkc-revenant-recon, blc-peace-offering, selesnya-tokens) | 953000–953015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --seeds 8` against the pin, develop then the branch | 954000–954007 | 48 | 28 / 20 → 29 / 19, 60.4% (46.3–73.0), Elo +73; 47 games the same winner on the same turn, 1 flip to today's bot |
| the same on table 17 | 955000–955007 | 16 | 12 / 4 both; all 16 the same winner on the same turn |
| strength suite | | 1847 positions | 1578 on the branch against develop's 1577 (the new window), the pin 605, no new miss |

The games cannot tell it from noise. It is kept because it removes a clearly wrong decision with no regression in the suite or the games.

## Aetherize held for a token board, not only a lethal one (#6770)

`Config.AttackBounceSweepsBoard` (`attack_bounce_hold.go`'s
`attackBounceBoardValue`). `Config.HoldAttackBounce` made an
attackers-only sweep a hold card only while an opponent could attack for
the bot's life. Aetherize names no defender, so it returns the attack
whoever it is at, and a returned token is gone (CR 111.7, CR 704.5d). In
`judged-ff35719f-804-s2` (judged31) the bot cast Fact or Fiction at
sorcery speed at 39 life with Aetherize in hand, against heuristic1's
twenty-odd creatures, most of them tokens. With the switch it holds:
"hold up: 4 mana for Fact or Fiction (+12.92) over cast spell (declared
purpose) (+1.80)", and the draw waits for the end step. The board is the
creature tokens of one opponent that can attack in its next turn (some
power, no defender), priced as `sweepValue` prices a bounce sweep, less
the card, at a 0.5 chance that opponent attacks. Nontoken creatures are
left out: they come back from the hand. A first version counted them at
`bounceShare` and leaned the wrong way (30 / 64 on the same tables, pairs
0 / 2 / 30), so it was narrowed to tokens. The arena seats the switch off
as `heuristic-attackbouncelethal`. `TestAetherizeIsHeldAgainstAWideTokenBoard`
(twelve 1/1 tokens at 30 life) and the suite's
`TestAetherizeIsHeldOverFactOrFiction` fail with the switch off;
`TestAetherizeIsNoHoldWithoutALethalAttack` (three nontoken 4/4s at 30
life) still casts the 4/4.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-attackbouncelethal`, mono-blue-artifacts, selesnya-tokens, izzet-spellslinger, mono-white-weenie, both seatings, rotated | 300000–300015 | 32 | 16 / 16; pairs 0 / 0 / 16 split |
| the same, esper-control, selesnya-tokens, mono-blue-artifacts, mono-black-aristocrats | 301000–301015 | 32 | 15 / 17; pairs 0 / 1 / 15 split |
| **both tables** | | 64 | **31 / 33, 48.4% (36.6–60.4); pairs 0 / 1 / 31 split** |
| `boteval strength` (curated) against the pin | 304000–304003 | 24 | 13 / 24, 54.2% (35.1–72.1), Elo +29; game for game the same as with the switch off |

Aetherize was held (for a lethal attack or a board) in 13 of the first
table's 32 games. The games cannot tell it from noise; the change is kept
because it removes a clearly wrong decision with no regression in the
suite or the games.

## A kept rock covers a London mulligan's fourth land (#6768)

`Config.OpeningRampCoversLand` (`opening_bottom.go`). The opening audit
on #3615 (224 mixed four-seat games, seeds 123000–123223) found the London
mulligan's bottom pick putting one-mana removal under cards that do less.
In seed 123048 (game `46c344ee`, seq 8, seat 0, boros-voltron) the
six-card keep held four lands (one a Boros Garrison), Sol Ring, Sword of
Vengeance and Swords to Plowshares, and Swords went to the bottom: every
one of four kept lands keeps `DiscardLandFloor` (2.5) in a six-card keep,
and Swords keeps its mana value (1.0). Sol Ring is a land drop's worth of
mana on turn 1, so with the switch a keep of six or more that holds ramp
its lands cast early counts that ramp as the last wanted land: the fourth
land is a surplus land (`landWantedValue`), and a Mountain goes to the
bottom, as the judge put it. A five-card keep is not changed. Removal's
own keep price is not changed either: two removal floors in the discard
were dropped at 45.8% and 48.6% (#6768). The arena seats the switch off
as `heuristic-rampnocover`. `TestOpeningRampCoversTheFourthLand` is the
window, and fails with the switch off; `TestOpeningWithoutRampKeepsFourLands`
keeps four lands and bottoms a spell when no ramp is kept. Seed 123160
(Path to Exile bottomed under Amulet of Vigor) is not this cause and
still misses.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-rampnocover`, boros-voltron, simic-ramp, mono-white-weenie, wubrg-dragons, both seatings, rotated | 302000–302015 | 32 | 16 / 16; pairs 0 / 0 / 16 split |
| the same, gruul-counters, orzhov-aristocrats, esper-control, mono-green-stompy | 303000–303015 | 32 | 16 / 16; pairs 0 / 0 / 16 split |
| `boteval strength` (curated) against the pin | 304000–304003 | 24 | 13 / 24, 54.2% (35.1–72.1), Elo +29; game for game the same as with the switch off |

Suite 1687 / 1991, as develop; no position changes (the window is not a
suite position). The switch changed no game in these 88: a six-card keep
with a rock and four lands is rare. It is kept because it removes a
clearly wrong pick with no regression.
