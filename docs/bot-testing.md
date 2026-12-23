# AI bot seat: the harness and its test knobs

The commands and the whole-game test gates for the bot seat. The seat itself is in [bot.md](bot.md).

## boteval commands

- `boteval suite run [--dir DIR] [--policy heuristic|assisted|strong] [--max-think 20s] [--think] [--max-tokens N] [--note text] [--parallel N] [--out report.json] [--md]` — asks a policy every labelled position in `server/internal/aiseat/suite/testdata/positions/` and reports agreement overall and per tag, plus reject-hits, malformed replies, out-of-range indices and timeouts. Exits non-zero on a gated miss. The `heuristic` run is also an ordinary Go test and runs on every CI run.
- `boteval suite harvest --from 'dir/*.decisions.jsonl' --to inbox/ [--escalated] [--disagree] [--fallback a,b] [--layer A,B,C] [--seat 0,1] [--tag block,attack] [--limit N] [--seed N]` — pulls candidate windows out of decision logs into an inbox of UNLABELLED positions. Deterministic under `--seed`.
- `boteval suite render --pos path/to/position.json [--deck ID]` — prints the exact prompt a model would see for one position and the move list with `<- accept / reject / heuristic / model@capture` markers. This is the labelling screen. See [docs/bot.md](bot.md#position-suite).
- `boteval strength [--tables curated|wide|precon|all|synthetic|LIST] [--seeds N] [--baseline heuristic-pinned] [--current heuristic] [--fail-elo N] [--no-games] [--out DIR]` — today's heuristic against the one pinned at `pinned.Commit`, and the strength suite's pass rate by area for both. `--current` seats another heuristic arena contestant in today's place (`--current heuristic-lookahead --baseline heuristic` is a head to head of a switch, #6642). See [Strength against the pinned baseline](#strength-against-the-pinned-baseline-3615-s75).
- `boteval arena --seats a,b,c,d [--decks …] --games N --rotate --out DIR [--think] [--max-tokens N]` — headless bot-vs-bot games with the report block ADR 0052 asks every bot PR to carry: win rate with a **Wilson 95% interval** against the table's null rate (1/seats), per policy and per policy-and-deck, ADR 0126's Cards section (each card's offers and uses, the `never` list, the A2/A3 canaries), the funnel's layer/escalation/timeout counters, and decision + model-call latency tails. Rotation seats contestant `k` at position `(k+i)%n` in game `i`, so turn order cancels. `heuristic-baseline` seats the heuristic frozen before S66 (`heuristic.BaselineConfig`, an arena name only). A model tier with **no endpoint is refused, not downgraded** (an `assisted` seat with no client plays the heuristic under a model tier's name). A stall is **reported, not fatal**. Artifacts land in `<out>/<RFC3339 start>/`: `summary.md`, `summary.json`, `games.jsonl` (streamed per game), `decisions/`, `replays/`. Wall clock: ~0.2 s per two-seat heuristic game, ~3.5 s per four-seat curated-deck game, 5–15 min per game with one local-model seat. See [docs/bot.md](bot.md#arena).

## "Can't block" priced by the attack it opens (#4977, S75)

"Can't block this turn" was declared as a bare harm, the same as Tragic
Slip's -X/-X, so each pick was priced as removal: Daring Discovery at
three 4/4s was 22.08, against 3.90 for the attack its three creatures
open (`TestDaringDiscoveryIsWorthTheAttacksItOpens`). The four
can't-block cards now declare `cant_block`, and `PriceCantBlock`
([bot.md](bot.md#purposes-what-a-spell-or-an-ability-does)) prices a move's can't-block picks by
the swing they open before blockers and by nothing after. It **ships
off**: the arena below found the price a loss. `heuristic-cantblock`
seats today's heuristic with it on. The position tests
(`heuristic/cant_block_test.go`) and the whole-engine test
(`aiseat/cant_block_bot_test.go`, the real Daring Discovery at both of an
opponent's 4/4s before the bot's two 3/3s swing for six) hold the price
itself: one blocker of three opens nothing, all three open the attack,
after blockers or on an opponent's turn it is worth nothing, it adds
`LethalBonus` when it opens the kill, and Tragic Slip and Duel Tactics'
kill keep their price with it on or off.

No curated deck holds a can't-block card, so the 2026-11-05 UTC runs
used develop `ee606a09` plus #4977 and the synthetic `--decks
cantblock-battle` (BattleDeck with four Daring Discovery and four
Untimely Malfunction in place of six Bears and two Ogres) at all four
seats, rotation and lockstep. Every game ended with a winner and none
stalled.

First, curated-arena.sh's shape (16 games, seeds 1000–1015) with all four
seats on one policy:

| Policy | Daring Discovery taken / offered | Untimely Malfunction taken / offered | Stranded own turns | Mean turns |
|---|---|---|---|---|
| price on | 46 / 166 | 68 / 2,057 | 70 of 786 (8.9%) | 15.5 |
| price off (today) | 61 / 63 | 79 / 194 | 14 of 758 (1.8%) | 14.1 |

Then one head-to-head with decision logs: two seats with the price on
against two without, seeds 2000–2047 (48 games). The four-seat null rate
is 25%.

| Policy | Wins / 96 seat-games | 95% CI | Daring Discovery cast at 0 / 1 / 2 / 3 creatures | Untimely Malfunction's third mode |
|---|---|---|---|---|
| price on (`heuristic-cantblock`) | 19, 19.8% | 13.1–28.9% | 11 / 73 / 0 / 0 | 40, 2 of them at declare attackers |
| price off (today's `heuristic`) | 29, 30.2% | 21.9–40.0% | 0 / 22 / 43 / 4 | 101 |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative; they overlap, so the
loss is a direction, not a result. Two of the decision logs' lines were
truncated and are not counted. The removal price casts Daring Discovery
in the first main phase it can, at the two or three biggest creatures
the enumerator offers; the attack price waits for a board where the
picks open a swing and then, among the twelve target sets the enumerator
offers (`legal.MaxExpansionPerSource`), most often finds one creature
whose absence lets an attacker through. It also holds Untimely
Malfunction, which sits in hand on most turns (the stranded mana above).
A swing priced across opponents, or a target-set walk that keeps the
pair a can't-block spell needs, is the next thing to measure before
turning the switch on. The heuristic, aiseat, botarena, protocol and
effects package tests and docsguard passed. Reports and decision logs
stayed on the authoring machine.

## A pump of the announced X (#4976, S75)

Tyvar's Stand, Hatred and Mishra's Command's last bullet now declare that
their +X/+X or +X/+0 is the announced X (`pump_power_is_x`,
`pump_toughness_is_x`), and so do Primal Might, Bionic Blow, Kessig Wolf
Run, Martyr of Spores, Secluded Starforge and Tovolar's back face.
`PriceXPumps` reads the move's X into the pump, so Tyvar's Stand at X=3 on
an attacker before blocks is priced as a printed +3/+3 with hexproof and
indestructible, and charges Hatred's X life
([bot.md](bot.md), [ADR 0126](decisions/0126-bots-that-play-their-decks.md)'s
amendment for #4976). It **ships off**: the arena below found no gain.
`heuristic-xpumps` seats today's heuristic with it on. The position tests
(`heuristic/pump_x_test.go`) and the real-engine Hatred test
(`aiseat/hatred_x_bot_test.go`) hold the price itself.

No curated deck holds these cards, so the runs use the synthetic
`--decks xpumps-battle`: BattleDeck in red and green with four Tyvar's
Stand, four Mishra's Command, two Primal Might, two Kessig Wolf Runs and
ten Forests in place of eight Bears, four Ogres and ten Mountains. All
four seats, rotation and lockstep, on develop `ee606a09` plus #4976, on
2026-11-05 UTC. Every game ended with a winner and none stalled.

First, curated-arena.sh's shape (16 games, seeds 1000–1015) with all four
seats on one policy, and decision logs. "Taken" counts decision windows
that cast or activated the card, out of the windows that offered it.

| | price on | price off (today) |
|---|---|---|
| mean turns | 14.3 | 16.7 |
| Tyvar's Stand | 56 of 1714, all in the first main phase | 39 of 3942: 35 first main, 4 declare attackers |
| Kessig Wolf Run's pump | 35 of 745: 34 first main, 1 declare blockers | 43 of 1409: 35 declare attackers, 7 declare blockers, 1 first main |
| Primal Might | 40 of 60 | 46 of 76 |
| Mishra's Command | 74 of 92 (the pump bullet in 5) | 82 of 99 (the pump bullet in 1) |

With the price on, the pump is worth the attack it adds before attackers
are declared, so it clears the bar in the first main phase and is cast
there, before the bot knows which attackers are blocked. With it off the
same cards wait for combat, where `CombatGrant` and the keywords price
them. The games are shorter with the price on.

Then one head-to-head: two seats with the price on against two without,
seeds 2000–2047 (48 games). The four-seat null rate is 25%.

| Policy | Wins / 96 seat-games | 95% CI |
|---|---|---|
| price on (`heuristic-xpumps`) | 23, 24.0% | 16.5–33.4% |
| price off (today's `heuristic`) | 25, 26.0% | 18.3–35.6% |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative. The difference is noise,
and there is no evidence the price helps, so the switch stays off. A
price that keeps the pump for combat when the attack does not need it to
be declared, or that compares the main-phase cast with the same cast
after blocks, is the next thing to measure before turning it on. The
package tests passed. Reports and decision logs stayed on the authoring
machine.

## Burnished Hart's land search by the turn (#5084, S75)

Burnished Hart's "{3}, Sacrifice Burnished Hart: Search your library for
up to two basic land cards" priced its two lands (2.00) plus a ramp
premium from the hand's deficit alone, against the Hart's board value
(about 3.30) and, a second time, the flat 0.30 for an untapped creature.
`PriceRampCurve` ([bot.md](bot.md#a-land-search-that-sacrifices-its-source-by-the-turn-5084))
prices such a row's lands up to the mana a deck on curve wants two turns
ahead while the round is below seven, and drops the double charge. It
**ships off**: the arena below found no gain. `heuristic-rampcurve` seats
today's heuristic with it on. The position tests
(`heuristic/ramp_curve_test.go`) and the real-engine regression
(`aiseat/ramp_curve_bot_test.go`) hold both sides: with the curve on, the
Hart is cracked in rounds 3 to 5 on curve and in round 6 a land behind,
with a castable hand (+1.10 against −0.20 to −1.20 off; the real card
+0.70), and two basic Islands enter tapped; it is kept from round 7, on
a stalled board facing two 7/7s, and a land or more behind. The default
keeps the Hart in every one of those positions. Ramp spells, rows that
declare no lands and a hand that already asks for the mana are priced as
before.

The 2026-11-05 UTC runs used develop `f01023882` plus #5084 and the
synthetic `--decks thopter-battle` at all four seats, rotation and
lockstep. Every game ended with a winner and none stalled. First,
curated-arena.sh's shape (16 games, seeds 1000–1015) with all four seats
on one policy:

| Policy | Hart activations (seat-games) | Hart windows offered | Wins |
|---|---|---|---|
| curve on | 10 (9 of 43) | 3,872 | 16 / 64 |
| curve off (today) | 9 (8 of 44) | 3,941 | 16 / 64 |

Fifteen of the sixteen games had the same length either way. Decision
logs of four of those games with the curve on show why: in 108 windows
of the Hart's controller's own main phase with an empty stack, 96 were
from round 7 on, when the curve has closed, and in the 12 earlier ones
the bot cast what it held, played a land or passed in round 6 with six
sources, where the curve adds one mana and the Hart prices −0.30.

Then head-to-head: two seats with the curve against two without, seeds
2000–2047 (48 games). The four-seat null rate is 25%.

| Policy | Wins / 96 seat-games | Hart activations (seat-games) |
|---|---|---|
| curve on | 21, 21.9% (14.8–31.1%) | 10 (10 of 65) |
| curve off | 27, 28.1% (20.1–37.8%) | 14 (14 of 66) |

Two seats of one policy share a game, so the intervals are conservative.
The intervals overlap and the curve seats made fewer Hart activations,
not more, so the gap is the games the change re-dealt, not the curve. On
this deck the Hart arrives late and its {3} competes with Drakes and
Ogres the turn plan prices higher, so the price is not what keeps it on
the battlefield. A ramp deck with big spells in hand, or the curated
decks, is the run to make before turning the switch on. The labelled
position suite (42/42), the heuristic, suite, botarena, boteval and
aiseat package tests and docsguard passed. With the switch off,
`DefaultConfig` plays exactly as before. Reports stayed on the authoring
machine.

## Mana sinks and graveyard exiles (#4559, S75)

`heuristic-nomanasink` is today's heuristic with `SinkManaLast` and
`PriceGraveyardExile` off. Compare it with `heuristic` on the same seeds
and rotated chairs; the curated `boros-voltron` and `mono-white-weenie`
decks hold Lion Sash. Decision logs show a sink taken last with the
reason suffix `mana sink last`; count Sash activations made while a cast
that cleared the bar was on offer, and the exiled card's owner and type.

The unit tests (`heuristic/mana_sink_test.go`) cast a cheap creature
before the Sash's exile, take the exile once nothing else clears its
bar, order exile picks as an opponent's creature, their land, the bot's
own creature, their instant, and cast a cheap instant before the sink in
the end step before the bot's turn, and hold the sink in the bot's own
upkeep for the main phase. The ungated whole-engine test
(`aiseat/mana_sink_bot_test.go`) gives the bot the real Lion Sash, two
Plains and Mother of Runes in hand: backed out, it exiles its own
Baneslayer Angel twice (priced +8.09 as recursion) and never casts
Mother; with the change it casts Mother, then exiles the opponent's Sun
Titan with the other {W} and the Sash gets its counter.

No arena comparison was run with the change: the curated decks need a
Scryfall dump the authoring machine did not have, and the synthetic
battle decks hold no graveyard-exile sink. The labelled position suite
kept its agreement.

## A counter on its own source (#5083, S75)

Hangarback Walker's "{1}, {T}: Put a +1/+1 counter on this creature."
declared only that it answers (`pump`), so it was priced at the flat
`ActivateBase` (0.50) less the blocker its tap costs (0.30): 0.20 on the
bot's own turn, under `PassThreshold` (0.25). The row now declares
`source_counters: 1`, and `PriceSourceCounters` prices each counter at
`Weights.Power` plus `Weights.Toughness` (1.45; [bot.md](bot.md#a-counter-on-its-own-source-5083)).
It **ships off**: the arena below found the price a loss.
`heuristic-sourcecounters` seats today's heuristic with it on. The
position tests (`heuristic/source_counter_test.go`) and the real-engine
regression (`aiseat/source_counter_bot_test.go`) hold both sides: with
the price on, the Walker grows in the bot's own main phase with two
spare Islands, keeps its attack when the attack is lethal, keeps its
block on an opponent's turn, and gives way to a castable 3/3 flier; with
it off the bot passes on its own turn. Both grow it in the end step
before the bot's untap.

The 2026-11-05 UTC runs used develop `f01023882` plus #5083 and the
synthetic `--decks thopter-battle` at all four seats, rotation and
lockstep. Every game ended with a winner and none stalled.

First, curated-arena.sh's shape (16 games, seeds 1000–1015) with all four
seats on one policy, and decision logs:

| Policy | Walker activations | When | Mean turns |
|---|---|---|---|
| price on | 185 | own precombat main 177, own postcombat main 8 | 15.1 |
| price off (today) | 67 | all in the end step before the bot's untap ("leftover mana") | 14.3 |

With the price on, 126 of the 177 precombat activations were made with no
cast on offer. The Walker was never grown on an opponent's turn, so it
was tapped through each of them.

Then one head-to-head: two seats with the price on against two without,
seeds 2000–2047 (48 games). The four-seat null rate is 25%.

| Policy | Wins / 96 seat-games | 95% CI |
|---|---|---|
| price on (`heuristic-sourcecounters`) | 17, 17.7% | 11.4–26.5% |
| price off (today's `heuristic`) | 31, 32.3% | 23.8–42.2% |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative. The seats that grew the
Walker before combat did worse. Grown on its own turn, the Walker stays
tapped through every opponent's turn; grown in the end step before the
bot's untap, it gets the same counter from the same mana and blocks all
round. The blocker price (0.30) is too small for a round of blocks
against a counter one window away, so the flat price's timing was the
better play. A price that waits for that end step, or one that counts
the blocks the opponents' turns would ask for, is the next thing to
measure before turning the switch on. The labelled position suite and
the package tests passed. Reports and decision logs stayed on the
authoring machine.

## Riders: scry, learn, discover, amass and the Ring (#4978, S75)

`heuristic-noriders` is today's heuristic with `PriceRiders` off: every
declared `scry`, `learn`, `discover`, `amass` and `ring_tempts` is
priced at nothing again. The position tests
(`heuristic/riders_test.go`) hold each rider's weight, the back-out, and
the issue's acceptance case: Preordain over a plain cantrip of the same
cost, and Claim the Precious over the same removal without its
tempting, with the proxy kept. `TestRiderPurposesMatchThePrintedCard`
(`cards/coverage`) holds the catalog's declarations to the card text.

The 2026-11-05 UTC runs used the #4978 branch at `734108a46` (on that
morning's develop, before its rebase), the standard pool (mono-red-aggro, simic-ramp,
esper-control, mono-black-aristocrats), seeds 2000–2047, `--rotate
--lockstep`, two seats of each policy. Rotation moves each chair's deck
with it, so a second run swapped the policies between the chairs, and
each policy played each deck 48 times. All 96 games ended with a winner
and none stalled.

| Deck | heuristic: wins / 48 | heuristic-noriders: wins / 48 |
|---|---|---|
| mono-red-aggro (Fiery Inscription) | 20, 41.7% (28.8–55.7%) | 20, 41.7% (28.8–55.7%) |
| simic-ramp (Preordain) | 6, 12.5% (5.9–24.7%) | 6, 12.5% (5.9–24.7%) |
| esper-control (Read the Bones) | 7, 14.6% (7.2–27.2%) | 8, 16.7% (8.7–29.6%) |
| mono-black-aristocrats (Read the Bones) | 14, 29.2% (18.2–43.2%) | 15, 31.2% (19.9–45.3%) |
| all four | 47 / 192, 24.5% (18.9–31.0%) | 49 / 192, 25.5% (19.9–32.1%) |

The four-seat null rate is 25%. The riders on these decks are small
(one scry 2 spell per deck, one tempting), and the win rate did not
move beyond noise in either direction. What moved is when the cards are
cast: priced, Read the Bones was taken in 7 of the 21 aristocrats windows
it was offered in (without the price, 7 of 48), and Preordain in 10 of 44
(11 of 58), each used in the same share of games. Fiery Inscription was
used in 6 of 6 games with the price and 5 of 6 without. Charming
Prince's bullet is on mono-white-weenie, which these runs did not seat;
its position test covers it. The labelled position suite kept its
agreement. Reports are local under `data/arena-4978/` (gitignored).

## Spare tokens for Sai's draw (#4991, S75)

Sai, Master Thopterist's "{1}{U}, Sacrifice two artifacts: Draw a card"
was never taken in the issue's 16 arena games of the curated
`mono-blue-artifacts` deck. Its row declared no draw, so it was priced
at the flat `ActivateBase` (0.50), and each sacrificed Thopter cost its
board value (2.95 for a 1/1 flier): about −5.70 against a pass. The row
now declares `draws: 1` (1.20). `PriceSpareTokens` prices a spare token
at the blocker it is ([bot.md](bot.md#sacrifices)), and it **ships off**:
the arena below found the trade a loss. `heuristic-sparetokens` seats
today's heuristic with it on. The position tests
(`heuristic/spare_token_test.go`) and the real-engine regression
(`aiseat/spare_token_bot_test.go`) hold both sides: with the price on,
four Thopters after combat trade two for a card and keep two; three
Thopters, Thopters before they attack, nontoken artifacts and a copy
with a counter are kept; with it off the bot passes.

The first runs used a synthetic deck: the curated deck needs a Scryfall
dump, and the authoring sandbox could not reach Scryfall. The curated
deck's run is in [its own section](#the-curated-deck-mono-blue-artifacts-4991).
The 2026-11-05 UTC runs used
develop `a2035a940` plus #4991 and the synthetic `--decks thopter-battle`
at all four seats (Sai, eight Ornithopters, six Memnites, four Hangarback
Walkers, four Burnished Harts, four Mind Stones and vanilla blue
creatures), rotation and lockstep. Every game ended with a winner and
none stalled. They were played while the price was still on by default,
with the off seats named `heuristic-nosparetokens`; those seats play
exactly as today's `heuristic`, and the on seats as `heuristic-sparetokens`.

First, curated-arena.sh's shape (16 games, seeds 1000–1015) with all four
seats on one policy, and decision logs:

| Policy | Sai activations (seat-games) | When | Paid with |
|---|---|---|---|
| price on | 42 (21 of 64) | 30 after combat, 3 before it, 9 after blockers | two Thopters 34, a Thopter or Memnite with an Ornithopter or Memnite 8 |
| price off | 5 (5 of 64) | all 5 after blockers | two Thopters 1, the other 4 a Memnite or Thopter with an Ornithopter |

With the price on, Sai was never activated outside combat while its
controller held three Thopters (1,908 windows) and was activated in 24 of
242 windows with four. Hangarback Walker's "{1}, {T}" was used 83 and 67
times and Burnished Hart's sacrifice 8 and 9 times, so neither is never
used on this deck. Mind Stone's draw was never taken in either run.

Then head-to-head: two seats with the price on against two without,
seeds 2000–2047, 3000–3047 and 4000–4047 (48 games each). The four-seat
null rate is 25%. `SpareTokenKeep` was varied in temporary builds.

| Keep | Seeds | Price on: wins / 96 | Price off: wins / 96 |
|---|---|---|---|
| 2 | 2000 | 16, 16.7% (10.5–25.4%) | 32, 33.3% (24.7–43.2%) |
| 2 | 3000 | 17, 17.7% (11.4–26.5%) | 31, 32.3% (23.8–42.2%) |
| 2 | 4000 | 25, 26.0% (18.3–35.6%) | 23, 24.0% (16.5–33.4%) |
| 2 | all | 58 / 288, 20.1% (15.9–25.1%) | 86 / 288, 29.9% (24.9–35.4%) |
| 3 | 2000 | 24, 25.0% (17.4–34.5%) | 24, 25.0% (17.4–34.5%) |
| 3 | 3000 | 17, 17.7% (11.4–26.5%) | 31, 32.3% (23.8–42.2%) |
| 3 | 4000 | 23, 24.0% (16.5–33.4%) | 25, 26.0% (18.3–35.6%) |
| 3 | all | 64 / 288, 22.2% (17.8–27.4%) | 80 / 288, 27.8% (22.9–33.2%) |
| 4 | 2000 | 17, 17.7% (11.4–26.5%) | 31, 32.3% (23.8–42.2%) |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative. At every keep the seats
that cashed in Thopters did no better, and at the default keep of two
they did worse. On this deck the draws are vanilla creatures and lands,
and the Thopters are its evasion, so the board price was right. The
curated deck draws better cards, so it was the run to make before
turning the switch on (below). The labelled position suite, the gated heuristic games
(`AISEAT_GAME_TESTS=1`, the four- and two-seat heuristic tests) and the
package tests passed. Reports and decision logs stayed on the authoring
machine.

### The curated deck: mono-blue-artifacts (#4991)

The 2026-11-05 UTC runs used develop `ee606a09b` (the switch off in
`DefaultConfig`), Scryfall's default-cards dump of that day, and the
curated `mono-blue-artifacts` deck (Thopter Swarm, #5000), with rotation
and lockstep. Sai is its commander, so it is on offer in every game.

First, curated-arena.sh's shape: the nightly's four decks
(`mono-blue-artifacts,izzet-spellslinger,orzhov-aristocrats,gruul-counters`),
16 games, seeds 1000–1015, all four seats on one policy, and decision
logs. Every game ended with a winner and none stalled.

| Policy | Sai activations (windows offered) | Seat-games used (of offered) | Thopter Swarm wins / 16 |
|---|---|---|---|
| price on (`heuristic-sparetokens`) | 20 (1,170) | 5 of 13 | 1, 6.2% (1.1–28.3%) |
| price off (today's `heuristic`) | 0 (1,090), `never` | 0 of 13 | 2, 12.5% (3.5–36.0%) |

With the price on, the decision logs show 18 activations after combat
on the bot's own turn, one before combat (paid with a Thopter and a Myr,
with five Thopters out) and one in declare blockers with two Thopters
that were dying anyway. Nineteen were paid with two Thopters. Sai was
never activated with exactly three Thopters (313 windows) and was
activated in 19 of 346 windows with four or more. With it off, Sai's
draw was the `never` card it was in the issue's run. The other three
decks' wins moved by one at most (gruul-counters 3 and 3,
izzet-spellslinger 5 and 5, orzhov-aristocrats 7 and 6, on and off).

Then head-to-head: `mono-blue-artifacts` at all four seats, two seats
with the price on against two without
(`heuristic-sparetokens,heuristic,heuristic-sparetokens,heuristic`),
seeds 2000–2047 (48 games). The four-seat null rate is 25%.

| Policy | Wins / 92 decided seat-games | Sai activations (windows offered) | Seat-games used (of offered) |
|---|---|---|---|
| price on | 22, 23.9% (16.4–33.6%) | 162 (12,819) | 50 of 90 |
| price off | 24, 26.1% (18.2–35.9%) | 14 (13,246) | 8 of 86 |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative. Two wins in 92 is well
inside the noise: on the curated deck the trade neither wins nor loses
measurably, and it did not win, so **the switch stays off**. The bot now
takes Sai's draw with spare Thopters when the switch is on, which is
the issue's behaviour; whether to ship a price that does not move the
win rate, or to try a different one, is the owner's call on #4991.

Two of the 48 head-to-head games stalled (seeds 2001 and 2007), both in
the end step of a two-player endgame. In each, the stalled seat was an
off seat (today's heuristic), the server logged "automatic passing is
suspended by the loop breaker (CR 732)" for it just before, and it held
priority with Sai's draw, its mana and other abilities on offer. Neither
stall involves the switch; they are reported here rather than fixed.
The 46 decided games are the ones counted above. Reports and decision
logs stayed on the authoring machine.

## Spare mana rocks for Mind Stone's draw (#5085, S75)

Mind Stone's "{1}, {T}, Sacrifice Mind Stone: Draw a card" was offered
about 6,000 times in #4991's 16 games and never taken. Its row already
declared `draws: 1`; the price was the cause. The card is
`Weights.Hand` (1.20) and the stone its board value as an untapped mana
source (`ManaSource`, 1.00), so the activation netted 0.20, under
`PassThreshold` (0.25) in every window. `PriceSpareManaSources` prices a
spare rock at `SpareManaSourceCost` (0.50; [bot.md](bot.md#sacrifices)),
and it **ships on**. `heuristic-nosparemana` seats today's heuristic
with it off. The position tests (`heuristic/spare_mana_test.go`) and the
real-engine regression (`aiseat/mind_stone_bot_test.go`) hold both
sides: with seven lands and an empty hand the stone is cashed in (0.70);
with three or four lands, or a hand card that still wants the stone's
mana, it is kept; a mana creature is never spare; with the price off the
bot passes.

The 2026-11-05 UTC runs used develop `f01023882` plus #5085 and the
synthetic `--decks thopter-battle` at all four seats, rotation and
lockstep. Every game ended with a winner and none stalled.

First, curated-arena.sh's shape (16 games, seeds 1000–1015) with all
four seats on one policy:

| Policy | Mind Stone activations | Offered windows | Seat-games used |
|---|---|---|---|
| price on (`heuristic`) | 44 | 1,168 | 32 of 41 |
| price off (`heuristic-nosparemana`) | 0 | 5,771 | 0 of 41 |

With the price on, the decision logs put every activation at +0.70 in
the bot's own main phase (31 before combat, 13 after), from game turn 5
to 18 (median 8), with six to eleven mana sources counting the stone and
at most three cards in hand. Hangarback Walker's activation (56 against
67) and Burnished Hart's (5 against 9) moved little; Sai's went from 5
to 8.

Then head-to-head: two seats with the price on against two without,
seeds 2000–2047 (48 games). The four-seat null rate is 25%.

| Policy | Wins / 96 | Mind Stone activations |
|---|---|---|
| price on | 23, 24.0% (16.5–33.4%) | 95 |
| price off | 25, 26.0% (18.3–35.6%) | 0 |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative. Two wins in 96 is well
inside the noise: the trade neither wins nor loses measurably on a deck
whose draws are vanilla creatures and lands, and it ships on because a
deck that draws better cards gets more for each stone. Back it out with
`PriceSpareManaSources` if a curated-deck run says otherwise. The
labelled position suite (42 positions, 100% agreement), the gated
heuristic games (`AISEAT_GAME_TESTS=1`, the four- and two-seat heuristic
tests) and the package tests passed. Reports and decision logs stayed on
the authoring machine.

## What #4312 left (#4324, S75)

**Declared removal in response windows (measured, unchanged).** #4312
took the mana-value proxy off declared removal, so Dismember is priced as
the removal less the card. The 2026-11-04 UTC run used integration base
`43de8af88`, `--decks tricks-battle` at all four seats (three Dismember
each), seeds 1000–1047, rotation, lockstep and decision logs: 48 games,
all to a winner, none stalled. Dismember was offered in 126 seat-games and
cast in 116; 49 casts were in response windows (median price +2.53) and
89 in the caster's own main phase. Of the 440 response windows where the
bot passed with Dismember priced above zero but at or below
`InstantThreshold`, the target was a 1/1 Mother of Runes (+0.32) or a
2/2 Bear for 4 life (+1.45; the deck has no black mana, so every cast
pays Phyrexian life) in all but two, a 3/3 in the bot's own draw step,
and none of those targets was attacking. Those
holds cost no combat answer, and the bot cast Dismember on Bears and
Mothers in its own main phase instead (19 of the 89 main-phase casts). So the response bar stays as it is;
`TestDeclaredRemovalClearsTheResponseBar` holds a 2/2 kill above it on
an opponent's turn and leaves a 1/1 for the end step's leftover bar.

**Haste for a {T} ability.** `PriceHasteTapRows` (on by default, off in
`BaselineConfig`) is the back-out; [bot.md](bot.md#purposes-what-a-spell-or-an-ability-does)
says what it prices. No curated or synthetic deck holds a haste grant,
so the evidence is `heuristic/haste_tap_test.go`, and the arena is the
check that nothing else moved. With the change, the same tricks-battle
run and the std pool (mono-red-aggro, simic-ramp, esper-control,
mono-black-aristocrats; seeds 1000–1047, rotation, lockstep, all four
seats `heuristic`) were identical to the base game for game (turns, each
seat's final life, decisions and card offers and uses in all 96 games),
with no stalls. Std wins per deck in both: esper-control 12/48, 25.0%
(14.9–38.8%); mono-black-aristocrats 10, 20.8% (11.7–34.3%);
mono-red-aggro 16, 33.3% (21.7–47.5%); simic-ramp 10, 20.8%
(11.7–34.3%). The labelled suite stayed at 42/42. Reports, decision logs
and the scanner stayed on the authoring machine.

## Haste for a {T} ability in the arena (#4981, S75)

`--decks haste-battle` is BattleDeck with six Expedite, four Hanweir
Battlements, four Frostwielders, four Goblin Sharpshooters and four
Fervent Paincasters (20 Mountains, 4 Bears, 4 Ogres, 4 Drakes, 6 Wurms
and 6 Lightning Bolts are left). Every creature it adds has a {T} ping
that a summoning-sick creature can't use until it has haste (CR 302.6,
702.10c). `heuristic-nohastetap` is today's heuristic with
`PriceHasteTapRows` off.

The 2026-11-05 UTC run used develop `f0102388` plus #4324's commit
(cherry-picked before #5000 merged it; the price code is the same) and
#4981, two seats with the price on against two with it off, rotation,
lockstep and decision logs (`--decision-log-mode all`):

```sh
boteval arena --seats heuristic,heuristic-nohastetap,heuristic,heuristic-nohastetap \
  --decks haste-battle,haste-battle,haste-battle,haste-battle \
  --games 48 --seed 2000 --rotate --lockstep --turn-budget 60 --wall 10m \
  --decision-log --decision-log-mode all --out DIR --md
```

All 48 games ended with a winner (median 14 turns) and none stalled. The
four-seat null rate is 25%.

| Policy | Wins / 96 seat-games |
|---|---|
| price on (`heuristic`) | 21, 21.9% (14.8–31.1%) |
| price off (`heuristic-nohastetap`) | 27, 28.1% (20.1–37.8%) |

The intervals overlap, so the run shows no effect either way. Two seats
of one policy share a game, so the trials are not independent and the
intervals are conservative.

The deck does produce the windows. A haste grant on the seat's own
sick, untapped pinger was legal in 370 decisions across 50 of the 96
on seat-games, and 522 across 52 off seat-games. The price fired in 294
of the on decisions. Each was priced at +0.20: a 1-damage ping less the
tapped blocker. The grant ranked first in 274 of those, but no move
cleared the bar ("nothing worth doing"), so the bot passed. It cast a
grant priced by the change 10 times. Over the run, the on seats cast
Expedite 147 times (44 on their own sick pinger) and the off seats 172
times (46). A pinger used its {T} the turn a grant hit it 42 and 41
times. So on this deck the price changes few decisions: a ping is worth
too little to clear the bar. The catalog's creatures whose {T} draws
(Talas Researcher's draw, Merfolk Looter's loot) declare an answer
purpose, which `PriceHasteTapRows` leaves out, so neither could go in the
deck. 35 of
102,149 decision records were dropped at the log's cap. Reports and
decision logs stayed on the authoring machine.

## Modal trigger bullets (#4674, S79)

`heuristic-nomodepicks` is today's heuristic with `PriceModePicks` off: every
`mode_pick` answer scores 0 again, so an "up to" prompt is answered with none.
The fixed policy prices each answer by its bullets' purposes and best legal
targets (`mode_bullets`, [bot.md](bot.md#enumerating-a-modal-announcement-764)).
The cards it changes (Ertai Resurrected, Hullbreaker Horror, Ravager Wurm, The
Ruinous Wrecking Crew) are in no curated deck, so the evidence is the
position tests (`heuristic/mode_pick_test.go`) and the real-engine
regression (`aiseat/mode_pick_bot_test.go`: Ertai destroys an opponent's
creature with the price on and chooses none with it off, spares its own,
and the Crew at X = 2 takes the rummage and the drain).

The arena is the check that nothing else moved. The 2026-11-03 UTC run used
develop `e1b6012f` plus #4674, the four pool2 decks, seeds 2000–2023,
rotation and lockstep, all four seats `heuristic` and then all four
`heuristic-nomodepicks` (24 games each). All 48 ended with a winner and none
stalled. The two runs were identical game for game (same winner and length
in all 24), and each recorded the same two `mode_pick` windows, Charming
Prince's "choose one", answered with its first bullet: its blink clause can
pick the bot's own creature and declares no direction, so it is not priced.
The labelled position suite and the gated heuristic games passed. Reports
are local under `data/arena-4674/` (gitignored).

## Entry-counter creature bodies (#4322, S75)

The heuristic prices a creature's prospective body using reliable fixed
and X own-entry counters projected as `purpose.entry_counters`. Shared
constructors supply the metadata; neither the view nor the policy executes
a replacement callback or parses names, oracle text or row labels. Casts
use the announced X. Fixed counts also inform off-board card/fuel value;
actual battlefield evaluation never adds entry counters again.

`PriceEntryCounters` is on by default and off in the frozen baseline.
`heuristic-noentrycounters` disables this price alone for future arena
comparisons. Only +1/+1 and -1/-1 counters adjust P/T; other counter kinds,
conditional or board/payment-dependent counts and external replacements
(including counter doublers) remain unpredicted. Krasis's separate half-X
cast payout is unchanged. Metadata remains hidden with a hidden card.

Focused tests compare Hydra with a vanilla 4/4 trampler, require Mikaeus
and Krasis prices to rise with X, and preserve the zero-X and disabled
prices. The real-engine regression gives the bot five Forests and Hydra
and Burnished Hart in hand: it chooses Hart with the price off, Hydra with
it on, and the Hydra enters with four counters and survives. Projection
tests ensure catalog callbacks are never executed while viewing a card.

The 2026-10-29 UTC comparison used develop `12ad35d5c` before and after
#4322, all four seats using the same policy, seeds 2000–2095, rotation and
lockstep. Each run played 96 pool2 games with the decks below. All 192
ended with a winner, without stalls or dropped decision records. The
labelled position suite retained its agreement.

| Card | Before games cast / offered | Fixed games cast / offered | Before offer windows | Fixed offer windows |
|---|---:|---:|---:|---:|
| Kalonian Hydra | 5/15 | 11/15 | 77 | 41 |
| Mikaeus, the Lunarch | 11/17 | 17/17 | 170 | 38 |
| Hydroid Krasis | 7/10 | 7/10 | 27 | 24 |

An offered game has at least one legal cast in a recorded window. Window
counts are repeated observations within games, not independent trials.
Kalonian Hydra is absent from the fixed run's `never` list; it was already
absent on this newer baseline, unlike the original report's older sample.
The controlled choice test establishes the scoring regression directly.

| Deck | Before wins / 96 (Wilson 95%) | Fixed wins / 96 (Wilson 95%) |
|---|---|---|
| boros-voltron | 42, 43.8% (34.3–53.7%) | 43, 44.8% (35.2–54.7%) |
| mono-white-weenie | 34, 35.4% (26.6–45.4%) | 34, 35.4% (26.6–45.4%) |
| mono-green-stompy | 12, 12.5% (7.3–20.6%) | 11, 11.5% (6.5–19.4%) |
| wubrg-dragons | 8, 8.3% (4.3–15.6%) | 8, 8.3% (4.3–15.6%) |

The four-seat null rate is 25%. Stompy lost one win and dragons held;
these intervals do not establish a strength gain or prove noninferiority.
The evidence supports the card-pricing behavior change. Reports, fixed
binaries and the streaming scanner remain local under `data/arena-4322/`
(gitignored). Full decision logs stay private.

## Own-target removal returns (#4319, S75)

A removal target's declared `returns` now prices an own permanent as a
loss plus the return, rather than a helpful pick. Such an own-target cast
also loses its generic mana-value proxy and still pays for the card spent.
An own commander pays its tax-and-tempo loss, capped at its board value.
Opposing-target prices are unchanged, and `NetRemoval=false` restores the
old behavior. Own-target pricing requires `PriceTargetPurposes`.

Token bodies receive credit when replacing an ordinary creature. They
receive no credit against a land, mana rock, planeswalker or commander:
the existing body weights alone would otherwise still prefer turning
Sol Ring into a 3/3. This conservative rule preserves those resources;
it does not model rescuing a doomed permanent or future death triggers.
A profitable ordinary creature conversion remains allowed, including a
1/1 mana creature. Position tests cover these choices and prefer removing
an opposing 6/6. An ungated whole-engine regression uses the real Generous
Gift, Sol Ring, enumerator and view, and reproduces the own-goal with
`NetRemoval` off.

The 2026-10-29 UTC evaluation used develop `fd4b401d3` plus #4319,
all four seats using the fixed heuristic, rotation and lockstep. Each pool
played 48 games: std seeds 1000–1047 and pool2 seeds 2000–2047, with the
decks listed below. All 96 ended with a winner, without stalls or dropped
decision records. The full bot package tests, labelled suite, real-engine
regression and `go vet` passed.

| Pool | Generous Gift casts | Beast Within casts | Own-target casts | Own targets |
|---|---:|---:|---:|---|
| std | 6 | 8 | 3 | 1/1 Human, Saproling and Soldier tokens |
| pool2 | 20 | 8 | 1 | 1/1 Human token |

No applied cast of either spell hit an own land, rock, planeswalker,
commander or larger creature. The four remaining own-target casts are
profitable token-body conversions, consistent with allowing the issue's
Elvish Mystic example. The issue's literal zero-own-target count was not
reached: four profitable conversions remain by design.

| Pool | Deck | Wins / 48 (Wilson 95%) |
|---|---|---|
| std | esper-control | 13, 27.1% (16.6–41.0%) |
| std | mono-black-aristocrats | 10, 20.8% (11.7–34.3%) |
| std | mono-red-aggro | 16, 33.3% (21.7–47.5%) |
| std | simic-ramp | 9, 18.8% (10.2–31.9%) |
| pool2 | boros-voltron | 22, 45.8% (32.6–59.7%) |
| pool2 | mono-green-stompy | 5, 10.4% (4.5–22.2%) |
| pool2 | mono-white-weenie | 18, 37.5% (25.2–51.6%) |
| pool2 | wubrg-dragons | 3, 6.2% (2.1–16.8%) |

The four-seat null rate is 25%. This is a behavior validation with wide
intervals and no paired back-out comparison; it does not establish a
strength gain. Reports and the streaming scanner are local under
`data/arena-4319/`; final runs are in `final/`. Full decision logs stay
private. Earlier provisional runs are excluded from these counts.

## Land-drop sequencing (#4317, S75)

`heuristic-nolandorder` is today's heuristic with `OrderLandDrops` off.
The fixed policy ranks a bounce land behind alternatives on an empty
board and favours a known untapped land over a known tapped one when
it unlocks an ordinary printed mana cost. Entry facts come from
structured catalog metadata, not names or oracle text. Unknown entries
and competing untapped lands alone do not justify a bonus. The real
engine regression plays Mountain before Path of Ancestry and casts
Firebrand Archer that turn.

The 2026-10-27 UTC comparison used develop `bb785912a` plus #4317,
the std pool (mono-red-aggro, simic-ramp, esper-control and
mono-black-aristocrats), seeds 1000–1047, rotation and lockstep.
All four seats used either `heuristic` or `heuristic-nolandorder`
(48 games each). All 96 games ended with a winner without stalls or
dropped decision records. The back-out control is reused from the
initial comparison: its disabled policy did not change when the
active rule was narrowed. The labelled suite remained 42/42.

The local scanner checks ordinary printed mana costs with coloured
repeatable sources. It excludes X and additional costs, and skips
windows with filter/restricted/conditional mana it cannot model. It is a
sequencing estimate, not proof of future legal casts under all targets,
taxes, discounts or entry replacements. Applied land drops and the
offered alternatives come from the seat's decision window.

| Measurement | Back-out | Fixed |
|---|---:|---:|
| Applied land drops | 1462 | 1437 |
| Empty-board bounce drops, all | 13 | 7 |
| Empty-board bounce with a non-bounce alternative | 6 | 0 |
| Tapped drops with a known untapped alternative | 87 | 68 |
| Ordinary mana windows audited | 80 | 57 |
| Tapped choice strands an ordinary mana cost | 30 | 2 |
| Complex mana windows skipped | 7 | 11 |

The seven remaining fixed empty-board bounces had no non-bounce land
alternative. Ordering keeps the only land playable; one-land bounce
hands remain a mulligan-policy issue. Mulligans were unchanged at 53.
Opening missed drops (own turns 2–4) fell overall from **59/576 to
58/576**, with no deck's count increasing. These changed games are not
independent per-decision trials.

| Deck | Back-out wins (Wilson 95%) | Fixed wins (Wilson 95%) | Back-out missed drops | Fixed missed drops |
|---|---|---|---:|---:|
| esper-control | 8/48, 16.7% (8.7–29.6%) | 10/48, 20.8% (11.7–34.3%) | 11/144 | 11/144 |
| mono-black-aristocrats | 8/48, 16.7% (8.7–29.6%) | 11/48, 22.9% (13.3–36.5%) | 23/144 | 22/144 |
| mono-red-aggro | 24/48, 50.0% (36.4–63.6%) | 17/48, 35.4% (23.4–49.6%) | 14/144 | 14/144 |
| simic-ramp | 8/48, 16.7% (8.7–29.6%) | 10/48, 20.8% (11.7–34.3%) | 11/144 | 11/144 |

The four-seat null is 25%. Aggro's point estimate fell when all seats
used the fix, prompting the mixed-policy comparison below. The wide
intervals do not establish a strength gain or rule out a deck-specific
regression.

### Mixed-table strength check

An additional 96 games used the same decks and seeds with two fixed
seats and two back-out seats. The first 48 used
`heuristic,heuristic-nolandorder,heuristic,heuristic-nolandorder`;
the second 48 swapped both policies across every deck. Rotation and
lockstep remained on, giving each policy 48 games on each deck.
All 96 ended with a winner without stalls.

| Deck | Back-out wins (Wilson 95%) | Fixed wins (Wilson 95%) |
|---|---|---|
| esper-control | 11/48, 22.9% (13.3–36.5%) | 9/48, 18.8% (10.2–31.9%) |
| mono-black-aristocrats | 9/48, 18.8% (10.2–31.9%) | 12/48, 25.0% (14.9–38.8%) |
| mono-red-aggro | 17/48, 35.4% (23.4–49.6%) | 19/48, 39.6% (27.0–53.7%) |
| simic-ramp | 11/48, 22.9% (13.3–36.5%) | 8/48, 16.7% (8.7–29.6%) |

Both policies won 48 tables, or 25.0% of seat-games (Wilson 95%
19.4–31.6%), against the 25% four-seat null. Aggro's mixed-table count
rose 17 → 19, while simic-ramp and esper-control fell. This supports
the targeted behavior fix without establishing a strength gain or
proving noninferiority for every deck.

The narrower scope is deliberate: a preliminary rule also reordered
unknown entries and competing untapped lands and lost 42–54 in mixed
tables. It is not shipped. Its reports remain under `data/arena-4317/`;
the final reports, scanner and compressed decision logs are under
`data/arena-4317/final/` (gitignored). Full decision logs remain private.

## Late attackers and optional blocks (#4316, S75)

`heuristic-nooutnumber` is today's heuristic with `PriceOutnumberLoss`
off. It restores the old free-damage price for a late attacker even when
a legal single blocker kills it without dying. The fixed policy retains
the usual best-block loss price in that case. Exact lethal pushes, race
and attrition plans still take their existing swings.

The 2026-10-26 comparison used develop `7f87ca32c` plus #4316, the
four pool2 decks, seeds 2000–2047, rotation and lockstep. All four seats
used either `heuristic` or `heuristic-nooutnumber` (48 games each).
All 96 games ended with a winner and none stalled. The labelled suite
retained 42/42 agreement without errors or timeouts.

Applied declarations of named, non-token attackers were joined to the
next matching public attack event. Deaths count battlefield-to-graveyard
moves in either combat damage step; a combat without a kill is one in
which no declared blocker died. Bounces, exile and removal before damage
are not counted as combat deaths. Public log sequences were deduplicated
across seat views. All declarations matched an attack event. Final
combats without a subsequent step in the decision logs are censored,
including lethal attacks: 181 back-out and 182 fixed declarations.
The table uses only the observed, completed combats; those censored
attacks are not silently counted as survivors.

| Attack reason | Back-out observed | Died | Without a kill | Fixed observed | Died | Without a kill |
|---|---:|---:|---:|---:|---:|---:|
| undefended | 295 | 0 | 0 | 318 | 0 | 0 |
| blockers can't profit | 188 | 14 | 6 | 205 | 16 | 7 |
| attrition | 240 | 22 | 1 | 222 | 21 | 0 |
| two-turn race | 280 | 50 | 9 | 281 | 53 | 9 |
| all-in for the kill | 285 | 31 | 31 | 300 | 30 | 26 |
| outnumbers their blockers | 101 | 48 | 34 | 50 | 10 | 0 |
| blocked at a loss | 44 | 18 | 2 | 45 | 20 | 3 |
| gang-blocked at a loss | 6 | 2 | 0 | 6 | 1 | 0 |
| lethal, unblockable | 1 | 0 | 0 | 1 | 0 | 0 |

For the targeted outnumber attacks, deaths fell from **48/101 (47.5%)
to 10/50 (20.0%)**, and deaths in a combat without a kill from **34 to
0**. Across all observed reasons, deaths without a kill fell from 83
to 45. These counts measure the behavior fix; changed attacks produce
different later positions, so they are not independent per-creature trials.

| Deck | Back-out wins / 48 (Wilson 95%) | Fixed wins / 48 (Wilson 95%) |
|---|---|---|
| boros-voltron | 9, 18.8% (10.2–31.9%) | 12, 25.0% (14.9–38.8%) |
| mono-white-weenie | 27, 56.2% (42.3–69.3%) | 26, 54.2% (40.3–67.4%) |
| mono-green-stompy | 6, 12.5% (5.9–24.7%) | 6, 12.5% (5.9–24.7%) |
| wubrg-dragons | 6, 12.5% (5.9–24.7%) | 4, 8.3% (3.3–19.6%) |

The four-seat null is 25%. The intervals overlap broadly; this does not
establish a strength gain or rule out a deck-specific regression. The
lower dragons win count prompted the additional mixed-table comparison
below. Full Cards reports, the scanner and compressed decision logs stay
local under `data/arena-4316/` (gitignored).

### Mixed-table strength check

An additional 96 games used the same pool2 decks and seeds, with two
fixed seats and two back-out seats at each table. The first 48 used
`heuristic,heuristic-nooutnumber,heuristic,heuristic-nooutnumber`;
the second 48 swapped both policies across the four decks. Rotation
and lockstep remained on, giving each policy 48 games on each deck.
All 96 games ended with a winner without stalls. No decision logs were
needed for this strength check; the behavioral audit above is separate.

| Deck | Back-out wins (Wilson 95%) | Fixed wins (Wilson 95%) |
|---|---|---|
| boros-voltron | 7/48, 14.6% (7.2–27.2%) | 13/48, 27.1% (16.6–41.0%) |
| mono-green-stompy | 7/48, 14.6% (7.2–27.2%) | 5/48, 10.4% (4.5–22.2%) |
| mono-white-weenie | 25/48, 52.1% (38.3–65.5%) | 29/48, 60.4% (46.3–73.0%) |
| wubrg-dragons | 5/48, 10.4% (4.5–22.2%) | 5/48, 10.4% (4.5–22.2%) |

The fixed seats won 52 tables and the back-out seats 44. Per seat,
that is 27.1% (Wilson 95% 21.3–33.8%) versus 22.9% (17.5–29.4%),
against the 25% four-seat null. Dragons' point estimate did not fall
in this mixed check, and voltron improved. These wide, overlapping
intervals still do not establish a strength gain or prove noninferiority.
The mixed results support shipping the behavior fix while retaining
the arena back-out for broader measurements.

## Defensive answers with nothing to answer (#4318, S75)

`heuristic-noidleanswers` is today's heuristic with `PriceAnswerOnlyRows`
off. It restores only the previous prices of answer-only defensive rows,
while retaining response saves and value-activation pricing. Compare it
with `heuristic` on the same seeds and rotated chairs; the pool2 decks
include Selfless Spirit and Ranger-Captain of Eos. Count their activations
with an empty stack from decision logs, and check the Cards table for
responses still taken. The whole-engine tests keep both creatures through
an idle postcombat main phase and sacrifice Selfless Spirit to save two
creatures from a real Wrath of God.

The 2026-10-26 comparison used develop `587c02cdf` plus #4318, the
four pool2 decks, seeds 2000–2047, rotation and lockstep. All four seats
used either `heuristic` or `heuristic-noidleanswers` (48 games each).
All 96 games ended with a winner and none stalled. Empty-stack
sacrifices fell from **14 to 0**: Selfless Spirit 8 → 0 and Ranger-Captain
6 → 0. Thirteen old sacrifices were in postcombat main and one was in
another empty-stack window. Activations with a nonempty stack fell from
4 to 0; those counts alone do not say whether an answer was useful.
The separate whole-engine Wrath regression confirms a useful response
still works. The labelled suite retained 42/42 agreement with no errors
or timeouts.

The Cards table's activation-use games, among games where offered:

| Deck / card | Back-out | Fixed |
|---|---:|---:|
| boros-voltron / Selfless Spirit | 6 / 7 | 0 / 7 |
| mono-white-weenie / Selfless Spirit | 5 / 6 | 0 / 6 |
| mono-white-weenie / Ranger-Captain of Eos | 7 / 9 | 0 / 9 |

| Deck | Back-out wins / 48 (Wilson 95%) | Fixed wins / 48 (Wilson 95%) |
|---|---|---|
| boros-voltron | 9, 18.8% (10.2–31.9%) | 10, 20.8% (11.7–34.3%) |
| mono-white-weenie | 27, 56.2% (42.3–69.3%) | 26, 54.2% (40.3–67.4%) |
| mono-green-stompy | 7, 14.6% (7.2–27.2%) | 6, 12.5% (5.9–24.7%) |
| wubrg-dragons | 5, 10.4% (4.5–22.2%) | 6, 12.5% (5.9–24.7%) |

The four-seat null is 25%. These wide intervals do not establish a
strength gain. Reports, the streaming counter and compressed decision
logs are local under `data/arena-4318/` (gitignored).

## Reconfigure comparison (#4321, S75)

`heuristic-noreconfigure` is today's heuristic with `PriceReconfigure`
turned off. Compare it with `heuristic` using the same seeds and rotated
chairs. The curated `boros-voltron` and `mono-white-weenie` decks include
Rabbit Battery and Lion Sash; synthetic battle decks do not exercise this
change. Decision logs expose the row's `reconfigure` flag and the source's
`attached_to` relation, so activations onto the current host can be counted
without guessing from labels. The position tests cover better and worse
hosts, first attachment and the back-out. The ungated whole-engine test
plays Rabbit Battery's turn through the real enumerator and policy.

The 2026-10-26 evaluation used base `01645dea7` plus #4321, the four
decks listed below, seeds 2000–2047, rotation and lockstep, with all four seats
using either `heuristic` or `heuristic-noreconfigure` (48 games each).
All 96 games ended with a winner and none stalled. Attachments onto the
current host fell from **27 to 0** (Rabbit Battery 21 → 0, Lion Sash
6 → 0); first attachments remained in use (8 → 10). Neither run chose
an unattach. The 42-position labelled suite retained 100% agreement,
with no errors, timeouts or rejected choices.

| Deck | Back-out wins / 48 (Wilson 95%) | Fixed wins / 48 (Wilson 95%) |
|---|---|---|
| boros-voltron | 9, 18.8% (10.2–31.9%) | 7, 14.6% (7.2–27.2%) |
| mono-white-weenie | 27, 56.2% (42.3–69.3%) | 28, 58.3% (44.3–71.2%) |
| mono-green-stompy | 7, 14.6% (7.2–27.2%) | 7, 14.6% (7.2–27.2%) |
| wubrg-dragons | 5, 10.4% (4.5–22.2%) | 6, 12.5% (5.9–24.7%) |

The four-seat null rate is 25%. These runs establish that the repeated
attachment stops; their wide intervals do not establish a strength gain.
Local reports, the streaming counter and decision logs are under
`data/arena-4321/` (gitignored). Full decision logs stay local.

## Lifegain payoffs on a lifelink grant (#4979, S75)

`PriceLifeGainPayoffs` adds Heliod's and Ajani's Pridemate's declared
`life_gain_payoff` to a lifelink grant on the bot's creature in combat
made with spare mana ([bot.md](bot.md#purposes-what-a-spell-or-an-ability-does)). There is no
arena variant: compare one tree built twice, with the switch on and off
in `DefaultConfig()`. The position tests
(`heuristic/lifegain_payoff_test.go`) hold the price (a counter over a
plain grant, two with a Pridemate out, nothing for an opponent's payoff
or before attacks) and one decision: Heliod's lifelink beats a +1/+0 on
the same attacker only with the payoff. The whole-engine tests in
`aiseat/heliod_grant_bot_test.go` still hold the grant for combat and for
the second main phase's cast, and make it once.

The 2026-11-05 runs used develop `f01023882` plus #4979, rotation and
lockstep, every seat `heuristic`: 48 four-seat games on
mono-white-weenie, boros-voltron, mono-green-stompy and simic-ramp, and
96 two-seat games of the mono-white-weenie mirror, both at `--seed 4979`.
Every game ended on the same turn with the same winner with the switch on
and off, and Heliod's activation was taken in the same windows (3 of 140,
and 17 of 582): on these decks the change reprices the grant and changes
no decision. The mirror's one stall is the same game in both builds.

## Triggered mana in the turn plan (#4770, S75)

The turn plan's mana model read each source's `produced`, which CR 106.7
keeps triggered mana out of, so a Swamp under Crypt Ghast counted as one
{B} and the bot under-planned turns with two spells. The view now names
that mana on each mana row as `trigger_adds` ([protocol.md](protocol.md)),
from the auto-tap planner's own judge, and `PlanTriggerMana` counts it
([bot.md](bot.md#the-mana-model)). It **ships off**: the arena below
found no gain. `heuristic-triggermana` seats today's heuristic with it
on. The view tests (`game/trigger_mana_view_test.go`,
`protocol/trigger_mana_view_test.go`) and the model tests
(`heuristic/plan_trigger_mana_internal_test.go`) hold both sides: with
the switch on, two Swamps under Crypt Ghast and a Forest pay
{B}{B}{B}{B}{G}, and with it off they make three mana.

The 2026-11-05 UTC runs used develop `ee606a09b` plus #4770 and the
synthetic `--decks ghast-battle` at all four seats (six Crypt Ghasts,
four Zendikar Resurgents, BattleDeck's vanilla creatures recoloured
black and green, twelve Swamps and twelve Forests), two seats with the
switch on against two without, rotation and lockstep:

```
boteval arena --seats heuristic-triggermana,heuristic-triggermana,heuristic,heuristic \
  --decks ghast-battle,ghast-battle,ghast-battle,ghast-battle \
  --games 48 --seed 2000 --rotate --lockstep --turn-budget 60 --wall 10m --out DIR --md
```

and the same with `--seed 3000`. Every game ended with a winner and none
stalled. The four-seat null rate is 25%.

| Seeds | Switch on: wins / 96 | Switch off: wins / 96 |
|---|---|---|
| 2000–2047 | 19, 19.8% (13.1–28.9%) | 29, 30.2% (21.9–40.0%) |
| 3000–3047 | 26, 27.1% (19.2–36.7%) | 22, 22.9% (15.6–32.3%) |
| all | 45 / 192, 23.4% (18.0–29.9%) | 51 / 192, 26.6% (20.8–33.2%) |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative. The two batches point
opposite ways and the intervals overlap.

The arena's Turn mana section shows what the switch changes:

| Policy | Own turns | Planned windows | Plan misses | Mean unspent | Decision p99 |
|---|---|---|---|---|---|
| switch on | 2,057 | 460 | 31 of 446 checked (7.0%) | 1.35 | 3.35 ms, 2.39 ms |
| switch off | 2,094 | 233 | 6 of 224 checked (2.7%) | 1.23 | 2.95 ms, 2.95 ms |

With the switch on, the bot plans two or more spells about twice as
often, and no turn in either policy ended with stranded mana and a cast
on offer. But its plan misses rose to 7.0%, above ADR 0136 §8's 5% bar
(P6). Decision logs of four games with the switch on at all four seats
suggest one likely cause: the bot paid Crypt Ghast's extort {W/B} 89 times,
and the plan does not budget for extort, so mana it planned for the
second spell can go to the first spell's extort. Pricing extort into
the plan, or a deck without it, is the run to make before turning the
switch on. The view field works as specified: lands under Crypt Ghast and
Zendikar Resurgent carried `{B}`, `{G}`, `{B}{B}` and `{B}{B}{B}`, which
the plans counted. The labelled position suite, the gated heuristic games
(`AISEAT_GAME_TESTS=1`, the four- and two-seat heuristic tests) and the
package tests passed. With the switch off, `DefaultConfig` plays exactly
as before. Reports and decision logs stayed on the authoring machine.

## Team pumps (#4320, S75)

`heuristic-noteampumps` is today's heuristic with `PriceTeamPumps` off:
a row that declares `team_pump` (Purphoros, God of the Forge's {2}{R}
row) keeps the flat `ActivateBase` in every window. The position tests
(`heuristic/team_pump_test.go`) hold the issue's cases: no pump in a main
phase with no creature able to attack, nor after combat damage, nor for a
chump block it does not change; a pump for two declared attackers with
spare mana, and none with the mana a second-main-phase cast needs; haste
for a fresh creature only; and Shadowspear's `restrict` row held with no
combat and with attackers. `TestTeamPumpRowsDeclareTheirPump`
(`cards/effects`) holds the 21 declared rows to their text.

The 2026-11-06 UTC runs used `develop` at `ee606a09b` with the change,
the standard pool, `--rotate --lockstep --games 48`, two seats of each
policy, each run twice with the policies swapped between the chairs.
Seeds 2000–2047 ran in chunks of eight with decision logs on (scanned,
then deleted); seeds 3000–3047 without. 192 games, no stalls.

| Purphoros's row, seeds 2000–2047 | heuristic | heuristic-noteampumps |
|---|---:|---:|
| activations | 89 | 180 |
| before combat, own turn, no attacker declared | 8 | 48 |
| after combat damage | 0 | 16 |
| in its own combat | 10 | 0 |
| on another seat's turn | 48 | 97 |

| mono-red-aggro wins | heuristic | heuristic-noteampumps |
|---|---:|---:|
| seeds 2000–2047 | 15/48 | 20/48 |
| seeds 3000–3047 | 19/48 | 20/48 |
| both | 34/96, 35.4% (26.6–45.4%) | 40/96, 41.7% (32.3–51.7%) |

The pumps changed as the issue asked; the aggro deck's win rate did not
move beyond noise in either direction (the intervals overlap almost
entirely, and the second seed's runs are a game apart).

## Smart auto-pass measurement (#4734 slice 8, S75)

`boteval arena --autopass` measures smart auto-pass (ADR 0009's amendment of
2026-10-30). Every priority window any seat is given, which is a window a
human in that chair would see, goes through the browser's rule at the default
settings twice: once with the server's `answers_now`, and once with it
stripped (the rule before the amendment). Both verdicts sit beside what the
bot did in that window. The report's **Smart auto-pass** section counts
windows, auto-passes and stops, before and after. It also gives:

- false stops: a stop where the bot took no response, leaving out the seat's
  own main phases;
- missed answers: a pass where the bot took one;
- removed stops the bot acted on. ADR 0009's acceptance bar is zero;
- threat-lens misses: a pass while an opponent's item targeted the seat or
  its permanent, or while the seat was in a declare step of a combat it was
  part of, with a response held.

Each of these is broken down by window kind. Lists give the cards that held
the false stops and the moves the bot took in the missed windows.
`summary.json` carries the same numbers under `autopass`.

```sh
cd server && go build -o /tmp/boteval ./cmd/boteval
/tmp/boteval arena --seats heuristic,heuristic,heuristic,heuristic \
  --decks answers-battle,tricks-battle,xpumps-battle,cantblock-battle \
  --games 32 --seed 4734000 --rotate --lockstep --block-grace 0 \
  --autopass --out ../data/arena-4734
```

A four-seat game on the synthetic decks takes about 11 s alone, or 20 s with
three runs in parallel on four cores. With a Scryfall dump, the curated decks
are the closer match to a real table (`--decks mono-white-weenie,...`). The
rule is `mcpseat.ReadSmartPass`, the seat's port of `autopassDecision.ts`; the
harness keeps no copy of it. `TestAutopassReadsTheSharedFixture` (botarena)
holds the harness to `internal/legal/testdata/smart_pass_agreement.json`, the
fixture the browser's `smartPassAgreement.test.ts` and mcpseat's
`smart_test.go` are held to. When the browser's rule changes, the fixture and
the seat change with it, and the measurement follows.

The 2026-12-11 run covered 96 games, three lineups of synthetic decks and
166,320 windows. Smart auto-pass stopped in 11.3% of windows, against 13.1%
before the amendment. Outside the seats' own main phases it stopped 3,366
times, against 6,292 before. Of the 2,926 stops the amendment removed, the bot
acted in one (Expedite's cantrip). The full numbers and what they say are in
[smart-autopass-arena-4734.md](smart-autopass-arena-4734.md).

## Removal on removal, idle pumps and even trades (#3615, S75)

A baseline-and-diagnose pass over the heuristic, on the synthetic decks
because the cloud machine had no Scryfall dump. All runs used develop at
`672db9b66`, four seats, `--rotate --lockstep`, turn budget 60, on
2026-12-11 UTC. No game stalled or hit the turn budget.

Baseline, all four seats `heuristic`:

| Run | Games | Mean turns | Stranded own turns | Missed land drops, turns 2–4 | Mulligans per keep | Plan misses |
|---|---:|---:|---:|---:|---:|---:|
| battle deck, seeds 1000–1063 | 64 | 15.8 | 25 of 3257 (0.8%) | 75 of 768 (9.8%) | 0.20 | 0 of 550 |
| tricks, thopter, haste and answers battle decks, seeds 1000–1063 | 64 | 12 (p50) | 130 of 2697 (4.8%) | 63 of 768 (8.2%) | 0.23 | 1 of 376 |

The deck win rates in the second run were 25.0%, 26.6%, 18.8% and
29.7% (answers, haste, thopter, tricks), each within the others'
intervals. Decision logs of 15 battle-deck games (seeds 1000–1002 and
1100–1111) and four mixed-deck games (1000–1003) were scanned for the
costliest repeated mistakes. Land drops, mana use and burn at a player
in reach of it were clean: no postcombat pass left a land drop on
offer, and the one lethal Lightning Bolt not cast at once was held for
the main phase. Three patterns were not:

1. **Removal on top of removal.** 16 of 110 targeted casts in the
   twelve logged games went at a creature that Bolts already on the
   stack killed (8 Bears, 5 Drakes, and 3 Bears with two Bolts already
   pending), 7 of them on top of the caster's own Bolt. A second seat
   is offered the same target, priced the same, while the first Bolt is
   still on the stack. `PriceStackDoom` (`stack_doom.go`) prices it at
   nothing, and counts damage on its way toward a damage pick's kill.
2. **A toughness pump with nothing to stop.** Basalt Gargoyle's {R}:
   +0/+1 was activated 33 times in the four mixed games, every time on
   an empty stack outside combat, 28 of them in the bot's own
   postcombat main phase, at the flat `ActivateBase`. `PriceIdlePumps`
   (`idle_pump.go`) holds it unless its source is in combat with damage
   to come or the stack threatens it.
3. **Attacks into an even trade.** An attack the bot itself labels
   "blocked at a loss" was blocked and died in 61 of 64 cases, and 62 of
   69 such attacks traded with the blocker: a Bear into a Bear, a Drake
   into a Drake. `attackValue` priced it as the damage less the
   defender's gain, +0.36 for a Bear, though a blocked attacker deals
   no damage, and the focus bonus came on top. Pricing the blocked
   attack by the block alone was measured and dropped (below).

Head to head, two seats of each policy, the change on against the same
build with it off:

| Change | Deck, seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `PriceStackDoom` (kept) | battle, 2000–2095 and 3000–3095 | 192 | 101 / 91 of 384: 26.3% (22.1–30.9) vs 23.7% (19.7–28.2) | removal at a creature the stack already kills: 0 of 162 vs 26 of 149 targeted casts (16 games each, seeds 1100–1115, all four seats on one policy) |
| `PriceIdlePumps` (kept) | answers ×4, 2000–2095 | 96 | 47 / 49 of 192: 24.5% (18.9–31.0) vs 25.5% (19.9–32.1) | Gargoyle pumps: 46 in 22 seat-games vs 790 in 128; stranded own turns 2.9% vs 3.0% |
| blocked attacks priced by the block (dropped) | battle, 2000–2095, 3000–3095, 4000–4025 and 5000–5034 | 253 | 124 / 129 of 506: 24.5% (21.0–28.4) vs 25.5% (21.9–29.5) | mean turns 16.1, against 15.7–15.9 in the other runs |

A fourth experiment, weighting an opponent's missing life three times
as heavily in the attack focus (`Weights.ThreatLifeRev` 0.30, to finish
the seat closest to elimination), went 94 / 98 over the battle deck's
seeds 2000–2095 and 3000–3095 and was dropped without a commit.

The same baselines rerun on the branch, and the branch against
develop's prices on the answers deck:

| Run | Games | Result |
|---|---:|---|
| battle deck ×4, seeds 1000–1063 | 64 | mean 15.8 turns (15.8 before); stranded own turns 32 of 3288, 1.0% (0.8%); missed land drops 9.8% (9.8%); Bolts cast 594 (591) |
| mixed decks, seeds 1000–1063 | 64 | mean 12.8 turns (12.8); stranded 4.7% (4.8%); missed land drops 8.3% (8.2%); Gargoyle pumps 8 (300) |
| answers ×4, branch vs both prices off, seeds 6000–6095 | 96 | 44 / 52 of 192 seat-games, 22.9% (17.5–29.4) vs 27.1% (21.3–33.8); Gargoyle pumps 68 vs 774; Bolts cast 463 vs 486 |

Two seats of one policy share a game, so the intervals are
conservative. Neither kept change moves the win rate beyond noise; each
removes the waste it targets without costing anything measurable, which
is the bar this pass kept them on. The even-trade change won the first
96 games (53 / 43) and lost the rest, so the code was removed rather
than shipped off. `heuristic-nostackdoom` and `heuristic-noidlepumps`
seat today's heuristic with one of the two off. Two leads were left
unmeasured: chump-blocking a 7/7 trampler with a 2/2 at 8 to 16 life,
which saves two damage for a card (about 1.7 a game in the logs), and
the answers deck's commander, never cast in 24 of its 63 games
because a Gargoyle or a Drake outbid it in every main phase. Reports and
decision logs stayed on the cloud machine.

## The curated decks: utility creatures and the commander's card (#3615, S75)

A second baseline-and-diagnose pass, on the twelve curated decks this
time, dealt from a Scryfall dump committed on a work branch (its 35
`reversible_card` printings, Anointed Procession among them, were
flattened to their front face first, or `mono-white-weenie` would not
resolve). The tables are the nightly's: A is mono-red-aggro,
simic-ramp, esper-control and mono-black-aristocrats; B is
mono-green-stompy, mono-white-weenie, boros-voltron and wubrg-dragons;
C is mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats and
gruul-counters. All runs: develop `c5c7d3917`, four seats, `--rotate
--lockstep --block-grace 0`, turn budget 60, 2026-12-12 UTC. No game
stalled, drew or hit the turn budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after | Stranded own turns before | after |
|---|---|---|---|---|
| mono-red-aggro | 24, 50.0% (36.4–63.6) | 23, 47.9% (34.5–61.7) | 13 of 484 (2.7%) | 13 of 484 (2.7%) |
| simic-ramp | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) | 6 of 441 (1.4%) | 6 of 441 (1.4%) |
| esper-control | 9, 18.8% (10.2–31.9) | 9, 18.8% (10.2–31.9) | 14 of 452 (3.1%) | 14 of 452 (3.1%) |
| mono-black-aristocrats | 8, 16.7% (8.7–29.6) | 9, 18.8% (10.2–31.9) | 19 of 439 (4.3%) | 13 of 439 (3.0%) |
| mono-green-stompy | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) | 0 of 402 | 0 of 401 |
| mono-white-weenie | 18, 37.5% (25.2–51.6) | 19, 39.6% (27.0–53.7) | 6 of 417 (1.4%) | 6 of 418 (1.4%) |
| boros-voltron | 17, 35.4% (23.4–49.6) | 16, 33.3% (21.7–47.5) | 4 of 388 (1.0%) | 4 of 388 (1.0%) |
| wubrg-dragons | 6, 12.5% (5.9–24.7) | 6, 12.5% (5.9–24.7) | 5 of 365 (1.4%) | 5 of 365 (1.4%) |
| mono-blue-artifacts | 8, 16.7% (8.7–29.6) | 4, 8.3% (3.3–19.6) | 28 of 453 (6.2%) | 8 of 440 (1.8%) |
| izzet-spellslinger | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) | 38 of 491 (7.7%) | 14 of 488 (2.9%) |
| orzhov-aristocrats | 16, 33.3% (21.7–47.5) | 21, 43.8% (30.7–57.7) | 45 of 518 (8.7%) | 22 of 520 (4.2%) |
| gruul-counters | 14, 29.2% (18.2–43.2) | 13, 27.1% (16.6–41.0) | 6 of 514 (1.2%) | 3 of 501 (0.6%) |
| all | 144 of 576 | 144 of 576 | 184 of 5364 (3.4%) | 108 of 5337 (2.0%) |

With every seat on one policy the deck win rates move only against each
other, so the table measures the decks and the waste, not the policy.
The other columns barely move: mean turns 11.01 and 10.99, idle own
turns 17.0% and 16.7%, missed land drops on turns 2–4 189 of 1728
(10.9%) both times, 0.28 mulligans per keep, plan misses 106 of 1581
and 101 of 1568.

Decision logs of 24 games (seeds 1000–1007 on each table) and the
baseline's Cards section were read for the costliest repeated mistakes:

1. **Engines priced as bodies.** A creature cast was priced by its body
   plus a little per ability row, less the card it spends, while a
   noncreature permanent was priced by its mana value. Blood Artist
   (0/1) came to −0.25 and Grave Pact to +1.40. Blood Artist,
   Thermo-Alchemist, Master of Etherium, Electrostatic Field and
   Phyrexian Metamorph were offered in 67 seat-games of the baseline and
   cast in none; in the logs they are the cards most often left in hand
   when the bot passed its own postcombat main phase with the mana.
   `PriceUtilityBodies` (`utility_body.go`, kept).
2. **The commander outbid by its own deck.** The commander was offered in
   238 of the bot's own main-phase turns and cast in 118; 65 of the
   misses were the second or later turn in a row. Adeline waited from
   turn 5 to turn 11 in one game, priced at 1.96 against two- and
   three-mana creatures. A command-zone cast was charged the card in
   hand it does not spend, which cancelled most of `CommanderBonus`.
   Not charging it was measured and dropped (below).
3. Checked and left alone: all 139 "chump to survive" blocks were made
   at 2 to 9 life, and the 16 wipes cast were aimed at opponents'
   boards (2 to 47 of their creatures, at most 7 of the bot's own).

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table (so each policy plays each deck in
every chair):

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `PriceUtilityBodies` (kept) | 2000–2023 | 144 | 72 / 72 of 288: 25.0% (20.4–30.3) each | the five cards cast in 19 of 31 seat-games offered vs 0 of 28; stranded own turns 34 of 2649 (1.3%) vs 70 of 2639 (2.7%) |
| no card charged for a command-zone cast (dropped) | 2000–2023, 3000–3023, 4000–4023 | 432 | 222 / 210 of 864: 25.7% (22.9–28.7) vs 24.3% (21.6–27.3) | commander casts 851 vs 795 over the first 288 games |

The command-zone change won its first two batches (77 / 67, 80 / 64)
and lost the third (65 / 79), so it was removed rather than shipped
off. `heuristic-noutilitybodies` seats today's heuristic with the floor
off. Leads not measured: Diabolic Tutor is priced at +0.10, below the
pass bar, and was cast in 6 of the 25 seat-games it was offered in; and
Dig Through Time and Fact or Fiction were cast in 8 of 27 and 16 of 30.
Reports and decision logs stayed on the cloud machine.

## Multiplayer combat: the all-in at one seat (#3615, S75)

A third baseline-and-diagnose pass, on the curated decks and aimed at
the four-player decisions the first two left alone: whom to attack, what
to keep home, the commander. The dump and the three tables are the
second pass's. All runs: develop `8274e3dec`, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-13 UTC. No game stalled, drew or
hit the turn budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 23, 47.9% (34.5–61.7) | 21, 43.8% (30.7–57.7) |
| simic-ramp | 7, 14.6% (7.2–27.2) | 10, 20.8% (11.7–34.3) |
| esper-control | 9, 18.8% (10.2–31.9) | 8, 16.7% (8.7–29.6) |
| mono-black-aristocrats | 9, 18.8% (10.2–31.9) | 9, 18.8% (10.2–31.9) |
| mono-green-stompy | 7, 14.6% (7.2–27.2) | 6, 12.5% (5.9–24.7) |
| mono-white-weenie | 19, 39.6% (27.0–53.7) | 17, 35.4% (23.4–49.6) |
| boros-voltron | 16, 33.3% (21.7–47.5) | 18, 37.5% (25.2–51.6) |
| wubrg-dragons | 6, 12.5% (5.9–24.7) | 7, 14.6% (7.2–27.2) |
| mono-blue-artifacts | 4, 8.3% (3.3–19.6) | 6, 12.5% (5.9–24.7) |
| izzet-spellslinger | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) |
| orzhov-aristocrats | 21, 43.8% (30.7–57.7) | 21, 43.8% (30.7–57.7) |
| gruul-counters | 13, 27.1% (16.6–41.0) | 11, 22.9% (13.3–36.5) |
| all | 144 of 576 | 144 of 576 |

With every seat on one policy the deck win rates move only against each
other, so the table measures the decks, not the policy. The other
numbers barely move: mean turns 10.99 and 10.96, stranded own turns 108
of 5337 (2.0%) and 108 of 5330 (2.0%), idle own turns 16.7% and 16.9%,
missed land drops on turns 2–4 189 of 1728 (10.9%) both times, 0.28
mulligans per keep, plan misses 101 of 1568 and 99 of 1568. The
baseline is the second pass's final run game for game, as a lockstep
run should be.

Decision logs of 24 baseline games (seeds 1000–1007 on each table) were
read for the costliest repeated four-player mistakes:

1. **The all-in sent everything.** `lethalPush` offered `LethalBonus`
   to every attacker at every seat the whole team could kill, and kept
   offering it after the attackers already declared made the kill sure.
   The logs had 50 all-in turns with 505 attackers in them, for 33
   kills, 12 of them by 10 or more life. Four creatures with 29 power
   went at a seat on 6 that the three fliers alone killed, and the bot,
   on 8, died the next turn to the crack-back the fourth, a ground
   creature, would have blocked; twelve attackers went at a seat on 4.
   When two seats could each be killed, both were offered the bonus and
   the attackers split. `TrimLethalPush` (`lethal_push.go`, kept).
2. **Too little kept home.** 17 of the 47 eliminations in the logs came
   in the round right after the seat made an ordinary attack: on 19
   life, it swung five small creatures at a tapped-out seat for
   "undefended" damage, kept one home under `ReserveLife`, and that seat
   swung six back at it. Holding home the creature whose absence lets
   every opponent's crack-back (the race's own estimate) reach the bot's
   life was measured and dropped (below).
3. **Not changed.** The commander was offered in 240 of the bot's own
   main-phase turns and cast in 120, which is the second pass's finding
   again; its change was measured and dropped there. One of the 47
   eliminations was by commander damage (6 of 105 in the first 35
   baseline games, all on table B), so attacks do not yet count commander
   damage toward a kill, but it is a rare route. Seventeen board wipes
   took 97 creatures, too few to measure over-extending into them.

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table:

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `TrimLethalPush` (kept) | 2000–2023, 3000–3023, 4000–4023 | 432 | 229 / 203 of 864: 26.5% (23.7–29.5) vs 23.5% (20.8–26.4) | in the 24 logged games (seeds 1000–1007, all four seats on one build): attackers in all-in turns 222 vs 505 for the same 50 all-in turns and the same 33 kills; kills by 10 or more life 3 vs 12 |
| crack-back reserve on an ordinary attack (dropped) | 2000–2023 | 144 | 71 / 73 of 288: 24.7% (20.0–29.9) vs 25.3% (20.7–30.7) | eliminations in the round after an ordinary attack, in the same 24 logged games: 16 vs 15 |

The trim's batches went 79 / 65, 76 / 68 and 74 / 70: on top every
time, about 1.4 standard errors over all three, so not beyond noise.
It is kept on the bar the first two passes used, removing waste you can
measure at no measurable cost. The crack-back reserve was removed rather
than shipped off. `heuristic-nolethaltrim` seats today's heuristic with
the trim off. Reports and decision logs stayed on the cloud machine.

## Counters and Aetherize in four-player games (#3615, S75)

A fourth baseline-and-diagnose pass on the curated decks, aimed at the
interaction the first three left alone: counters, wipes, removal
targets, blocks. The dump and the three tables are the second pass's.
All runs: develop `547c20f12`, four seats, `--rotate --lockstep`, turn
budget 60, 2026-12-13 UTC. No game stalled, drew or hit the turn
budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 21, 43.8% (30.7–57.7) | 19, 39.6% (27.0–53.7) |
| simic-ramp | 10, 20.8% (11.7–34.3) | 8, 16.7% (8.7–29.6) |
| esper-control | 8, 16.7% (8.7–29.6) | 11, 22.9% (13.3–36.5) |
| mono-black-aristocrats | 9, 18.8% (10.2–31.9) | 10, 20.8% (11.7–34.3) |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 6, 12.5% (5.9–24.7) |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 17, 35.4% (23.4–49.6) |
| boros-voltron | 18, 37.5% (25.2–51.6) | 18, 37.5% (25.2–51.6) |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) |
| mono-blue-artifacts | 6, 12.5% (5.9–24.7) | 3, 6.3% (2.1–16.8) |
| izzet-spellslinger | 10, 20.8% (11.7–34.3) | 15, 31.3% (19.9–45.3) |
| orzhov-aristocrats | 21, 43.8% (30.7–57.7) | 25, 52.1% (38.3–65.5) |
| gruul-counters | 11, 22.9% (13.3–36.5) | 5, 10.4% (4.5–22.2) |
| all | 144 of 576 | 144 of 576 |

With every seat on one policy the deck win rates move only against each
other, so the table measures the decks, not the policy. The baseline is
the third pass's final run game for game. The other numbers: mean turns
10.96 and 11.17, stranded own turns 108 of 5330 (2.0%) and 112 of 5391
(2.1%), idle own turns 16.9% and 17.2%, missed land drops on turns 2–4
189 of 1728 both times, 0.28 mulligans per keep, plan misses 99 of 1568
and 91 of 1542.

Decision logs of 12 baseline games (seeds 1000–1003 on each table) and
the baseline's Cards section were read for the costliest repeated
mistakes:

1. **Counters for a third seat.** Every opponent's spell on the stack
   was worth the flat `CounterValue`. Of the 10 counters cast at an
   opponent's spell in the logs, 4 countered a spell whose every target
   belonged to a third seat (Mana Drain on an Anguished Unmaking at
   another opponent's creature, Negate and An Offer You Can't Refuse on
   a Despark at one, Fierce Guardianship on a Naturalize at one), and 1
   was Counterspell on that same Unmaking while the bot's own Mana Drain
   was still on the stack. `PriceCounterRelevance`
   (`counter_relevance.go`, kept).
2. **Aetherize as a wipe.** Aetherize was declared as a partial bounce
   of every opposing creature, so it priced at +15 in the bot's own main
   phase, where nothing attacks and it returns nothing. The baseline
   cast it 30 times in 144 games; the one cast in the logs was in its
   caster's precombat main phase with no creature attacking. A new sweep
   class, `attacking_creatures`, and `PriceAttackerSweeps` (kept).
3. **Checked and left alone.** Of the 46 "chump to survive" blocks in
   the logs, 38 were made at 2 to 15 life and 8 at 17 to 35, where the
   attack in front of the bot was big enough to bring it under
   `BlockChumpLife`; the trades were mostly Humans and Goblins blocked
   by bigger creatures. The seven wipes hit 2 to 21 opposing creatures
   and at most one of the bot's own, though
   esper-control cast Damnation four times on turns 5 and 6 into one
   creature per opponent. Instant-speed removal is cast in the bot's own
   main phase ("wait for the main phase"), and Fact or Fiction was
   offered only in the bot's own turn, priced at +1.2 and cast in 2 of
   10 games: the bot spends its mana in its own turn and has none left
   in the opponents' turns. That is the "hold up interaction" lead, too
   big for this pass.

Head to head, the change against the same build with it off, two seats
each, in both seat orders (`on,off,on,off` and `off,on,off,on`), so each
policy plays every deck in every chair. One seat order alone binds each
policy to two of the four decks and measures the decks: the Aetherize
change's first order went 118 to 74 on mono-red-aggro and
orzhov-aristocrats, and 82 to 110 the other way round.

| Change | Tables, seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `PriceCounterRelevance` (kept) | A, B, C; 2000–2047, both orders | 288 | 144 / 144 of 576: 25.0% (21.6–28.7) each | counters cast 101 vs 109; in the 12 logged games (seeds 1000–1003, all four seats on one build): counters at a spell already countered or aimed only at a third seat 0 of 9 vs 5 of 10 |
| `PriceAttackerSweeps` (kept) | A, C; 2000–2047 and 3000–3047, both orders | 384 | 200 / 184 of 768: 26.0% (23.1–29.3) vs 24.0% (21.1–27.1) | Aetherize cast 22 times vs 72; the three Aetherize decks won 73 vs 66 |

Neither change moves the win rate beyond noise. Both are kept on the bar
the earlier passes used: each removes waste you can measure at no
measurable cost. `heuristic-nocounterrelevance` and
`heuristic-noattackersweeps` seat today's heuristic with one of them
off. Reports and decision logs stayed on the cloud machine.

## Strength against the pinned baseline (#3615, S75)

Several routines change the heuristic at once. `boteval strength` is the
measurement they share: it says whether today's heuristic plays better
than a FIXED earlier one, and in which area it misses. Results of the
first runs, and what they found, are in
[bot-strength-3615.md](bot-strength-3615.md).

**The pinned baseline.** `server/internal/aiseat/pinned/` is a frozen
copy of `aiseat/heuristic` (Layer B) and `aiseat/rules` (Layer A) at one
develop commit (`pinned.Commit`, today `7f9090ce8b6f`), written by
`scripts/pin-heuristic.sh <commit>`. It is the code, not a `Config`, so a
change to the heuristic's logic moves today's seats and not these. The
copies import only `aiseat`, `legal` and `protocol`, like the originals,
so ADR 0033 §3 holds (`TestPolicyPackagesDoNotImportGame` walks them).
Every copied file is marked generated: never edit one by hand. The arena
seats it as `heuristic-pinned`; `boteval suite run --policy
heuristic-pinned` asks it the suite.

Re-pin (one command, from the repository root, then commit the
directory) when:

- the strength report should measure against a newer bot, for example
  at the end of a sprint, so the next sprint's gains are counted from
  there; or
- a change to `aiseat`, `legal` or `protocol` stops the frozen copy
  compiling. Pin to the commit that made the change and say so in the PR.

**The games.** `boteval strength` seats two chairs of today's heuristic
and two of the pinned one, alternating, on each of the nightly's three
curated tables. Every deal is played twice, with the chairs swapped, so
each side plays every deck on every deal; chairs rotate one place per
deal; games are lockstep, so a seed replays move for move. A game is one
trial with one winner, so the report gives the current side's share of
decided games against a null of 50%, its Wilson 95% interval, and the
Elo difference 400·log10(p/(1−p)) with the interval mapped the same way.
It also breaks the result down by table and by deck, and counts the
deal-pairs one policy won in both seatings (the deal swung on the
policy) against the split ones (the deck or chair decided it). Two
identical policies give exactly 50%, every pair split
(`TestPinnedAgainstItselfIsAMirror`, a nightly game test).

```
cd server
go run ./cmd/boteval strength --dump "$CMDCTRL_SCRYFALL_DUMP" --seeds 24 --out /tmp/strength
go run ./cmd/boteval strength --tables synthetic --seeds 8        # no dump needed
go run ./cmd/boteval strength --baseline heuristic-baseline ...   # against the pre-S66 config
go run ./cmd/boteval strength --no-games                          # the suite only, in a second
```

`--seeds N` plays 3 × N × 2 games. A four-seat curated game is a few
seconds of CPU since #6564, and `--parallel` (default: every core) runs
games side by side without changing a result. `--seeds 8` (48 games)
took 3m09s on four idle cores on 2026-12-13 and detects only a large
change: its interval is about ±14 points. Use `--seeds 24` or more before
calling a difference real. The command exits 1 when the current
heuristic is significantly weaker (the interval lies wholly below 50%)
or passes fewer suite positions than the pin. `--fail-elo N` narrows the
first half: the games fail only when the interval lies below 50% AND the
Elo point estimate is N or more below the baseline.

**What a deal-for-deal comparison can claim (#7387).** On one binary and
one dump, a strength game is a function of its deal and nothing else:
not of `--parallel`, the machine's load, the order the games finish in,
or the UUIDs the game happens to draw. #7387 measured it on its table
(`azorius-counters, group-hug, mardu-vampires, dimir-ninjas`, `--seeds 8
--seed 990900`, 16 games, about 32,000 decisions): idle twice, with a
random sleep before every decision, with engine timestamps rounded to the
millisecond, and at GOMAXPROCS=1 with GOGC at 5 beside six busy goroutines
(windows up to 0.8 s), every move log was byte-identical. What did fork
games between two runs was the IDs: the cleanup release broke a tie
between two equally priced cards on their UUIDs, which are fresh in every
game. With that fixed, the same deals under three seeded UUID streams
gave identical games: the issue's table and the curated
`mono-red-aggro` and `mono-blue-artifacts` tables, 48 games and about
97,000 decisions per stream.
`TestLockstepStrengthDealIsTheSameGameUnderLoadAndOtherIDs` (botarena,
needs the dump) replays the deal that forked on another UUID stream under
contention, and the strength harness gives each window the game's wall
clock as its deadline, so a slow window finishes its search.

So, comparing two builds deal for deal:

- **A game that changed, changed because of the code.** A rerun of the
  same binary is the same game, so "N of M games the same winner on the
  same turn" is exact, not a noisy count, and there is no box noise to
  subtract.
- **It does not say the change is why the game was won or lost.** One
  different decision anywhere, even a tie broken the other way, plays the
  rest of the game differently, so a flip shows the change reached that
  game, not that it helped or hurt. Whether the bot is stronger is the
  share and its interval.
- **Only on the same dump and the same deck lists.** A different card
  file deals different libraries.
- **If one binary's rerun ever differs, that is a bug, not noise.** It
  means a decision read something besides the game: an ID's value
  ([bot.md, Lockstep runs](bot.md#lockstep-runs-1503)), a map's order,
  or the clock. File it with the seed, the seating and the first
  differing decision.

**The wide tables (#3615).** The curated tables hold the twelve decks
every change has been tuned on. `--tables wide` runs two more tables of
four decks each, in archetypes none of the twelve has: tokens
(`selesnya-tokens`), counterspells (`azorius-counters`), reanimation
(`golgari-reanimator`), Vampires (`mardu-vampires`), landfall
(`jund-landfall`), planeswalkers (`atraxa-superfriends`), group hug
(`group-hug`) and Ninjas (`dimir-ninjas`). They are evaluation decks,
not picker decks: they live in `server/internal/botarena/widedecks.go`,
one file per deck, and were dealt by a script from the `work/s82-cards`
dump (with its `reversible_card` printings flattened) out of cards the
catalog grades full, by theme quota, then ramp, removal, wipes and draw,
then EDHREC rank; the file's comment says what was left out.
`widedecks_test.go` checks size, singleton, identity and registration
offline, and `TestWideDecksLoadFromDump` deals each one from a dump.
`--tables all` runs the curated tables and then the wide ones. The
curated tables and seeds are unchanged, so a number from before compares;
report the wide tables as their own row, not merged into the curated
total. `--tables wide --seeds N` plays 2 × N × 2 games; the wide decks'
games are longer, about 20 seconds of CPU each.

```
go run ./cmd/boteval strength --tables wide --dump "$CMDCTRL_SCRYFALL_DUMP" --seeds 64 --out /tmp/strength-wide
```

**The precon tables (#3615).** `--tables precon` runs three more
tables, each one Commander set's four precons under their face
commanders: Bloomburrow Commander (`blc-animated-army` Bello,
`blc-family-matters` Zinnia, `blc-peace-offering` Ms. Bumbleflower,
`blc-squirreled-away` Hazel), The Lost Caverns of Ixalan Commander
(`lcc-blood-rites` Clavileño, `lcc-explorers-of-the-deep` Hakbal,
`lcc-ahoy-mateys` Admiral Brass, `lcc-veloci-ramp-tor` Pantlaza) and
Murders at Karlov Manor Commander (`mkc-blame-game` Nelly Borca,
`mkc-deep-clue-sea` Morska, `mkc-revenant-recon` Mirko,
`mkc-deadly-disguise` Kaust), and since round 11 three more:
Outlaws of Thunder Junction Commander (`otc-most-wanted` Olivia,
`otc-desert-bloom` Yuma, `otc-grand-larceny` Gonti, `otc-quick-draw`
Stella Lee), Duskmourn Commander (`dsc-endless-punishment` Valgavoth,
`dsc-miracle-worker` Aminatou, `dsc-death-toll` Winter,
`dsc-jump-scare` Zimone) and Modern Horizons 3 Commander
(`m3c-tricky-terrain` Omo, `m3c-graveyard-overdrive` Disa,
`m3c-eldrazi-incursion` Ulalek, `m3c-creative-energy` Satya). They measure the bot at the power level
most players bring, on lists nobody tuned it on. The dump holds one
printing per card, so a precon's reprints are not under its set code:
a script dealt each list from the set's own cards in the commander's
identity, then Sol Ring, Arcane Signet and two more rocks, ramp, draw,
removal and wipes to a quota, then theme filler, all from catalog cards
legal in Commander and not game changers, with 36 lands. They live in
`server/internal/botarena/precondecks.go`, one file per deck, under the
wide decks' offline and dump tests (`precondecks_test.go`). `--tables
all` does not include them, so its numbers still compare.
`--tables precon --seeds N` plays 6 × N × 2 games of about 25 seconds
each.

**Every night (#6571).** The `bot-strength` job in
`.github/workflows/e2e-nightly.yml` runs

```
boteval strength --seeds 24 --fail-elo 100 --out "$RUNNER_TEMP/strength"
```

on the curated tables against `heuristic-pinned` (144 games: 14m54s of
the hosted runner's four cores on the first run, 18 minutes for the whole
job, inside a 45-minute timeout), writes the headline
and the suite's pass rate by area to the job summary, and uploads
`strength.md` and `strength.json` as the `bot-strength` artifact, kept 90
days. The seeds are fixed and the games lockstep, so one commit gives
the same numbers every night: the nightly JSON files are a series in
which a move is a code change, never luck of the draw. A hand run takes
the deal count as the `strength_seeds` input.

The nightly's regression threshold, and the only things that turn it red:

- **games**: the current side's 95% interval lies wholly below 50% AND
  the Elo point estimate is at least 100 below the pin. At 144 games
  that is a share of about 36% or less. A neutral change crosses it by
  chance well under 1% of the time; a real loss of 100 Elo crosses it
  about half the time and one of 150 Elo (a 30% share) nearly always. A significant but shallower dip (the
  interval below 50%, the estimate between 0 and −100) is printed in the
  log and the report but does not fail: with the deals fixed it would
  stay red on every later night, and a routine that trades a little game
  strength for a fixed position should be argued in its PR, not blocked
  by the nightly.
- **suite**: today's heuristic passes fewer strength-suite positions than
  the pin. This is deterministic, and `TestStrengthSuite` already fails
  PR CI on it, so on the nightly it can only mean the pin moved.
- an error: the dump failed to load, a deck failed to resolve, a game
  could not be played.

A red night replays exactly with the same command on the tested commit.
Re-pinning (above) resets the series: say so in the PR that re-pins.

**The strength suite.** `server/internal/aiseat/suite/testdata/strength/`
holds 355 positions: 161 mined from the decision logs of 32 curated-deck
games (#3615), 67 from 84 more (#6572, below), 8 hand-labelled (#3615), 4 from the combat pass (#3615, below), 3 hand-built for the choices pass's second round (#3615, below), 1 for counted draws (#6593, below), 3 from the race pass (#6597), 3 team pumps before blocks (#6598, below), 4 finishers that make the kill (#6594, below), 3 multi-card discards to hand size (#6592, below), 96 judged positions (52 in the first set and 44 in the second, #3615, [below](#judged-positions-3615-s75)) 1 shield against lethal combat damage (#6596, [below](#mana-held-up-for-an-instant-6596-s75)) and 1 draw instant held for the end step before the bot's turn (#6593, [below](#draw-instants-in-the-end-step-6593-s75)). All but the judged ones are a window where one answer is right by a rule nobody at the
table would argue with: block or die; block a commander's 21st point of
damage; swing for a kill that no block can stop; don't chump-block at
high life; don't attack into a free kill; never remove your own
permanent or burn your own face; don't spend one-for-one removal on a
token while a commander is a legal target; mulligan a 0-, 1- or 7-land
seven, keep a three-land curve; make the land drop; take the land a
search offers; return the commander to the command zone; take free
cards, lands, tokens and counters; give an edict a token, not the
commander; and, since #6572, put a +1/+1-counter trigger on your own
creature, aim a harmful trigger (Oblivion Ring, Incinerate, Bojuka Bog)
at an opponent, never counter your own spell, pay an opponent's tax
(Rhystic Study, Smothering Tithe) with idle mana on their turn, and
discard the dead extra land at seven or more lands, not a spell. Eight
more, hand-labelled from the pending-choice pass's logs (#3615), pin
Fact or Fiction's split and pick, a free untap of the bot's own lands,
and an edict that keeps the commander; all eight are gated on
`heuristic`. The second round adds three constructed boards, gated too: a
gift goes to the opponent with no board, not the leader; a "choose an
opponent" for a harm goes to the leader, and one for a benefit to the
opponent with no board. Each position's first tag is its area (`combat`,
`targeting`, `mana`, `multiplayer`, `choice`, `judged`), and its note is the
one-line why. They are stored gzipped (`*.json.gz`, which `suite.Load`
reads) because each frozen board is mostly a face-down library.

The suite is a seeded random sample of each rule's windows plus every
distinct window the heuristic got wrong when it was mined, so its pass
rate over-represents the misses on purpose: they are the to-do list.
`boteval strength` prints the pass rate by area for both policies and
every miss with its why.

**Known misses (#6572).** `testdata/strength/known-misses.txt` lists every
position today's heuristic misses, one line each: the id, the area and
what the miss is. It is the to-do list the area routines pick off, and it
hides nothing: a known miss counts as a miss in every pass rate. The
report splits each area's misses into known and new, and marks each miss.
`TestStrengthSuite` holds the ledger to the truth both ways. A listed
position that passes fails the test (delete its line in the change that
fixed it), and so does a miss the ledger does not list (list it, with
why, in the change that caused it, or fix it). So a change that trades
one position for another says so in its diff.

**The #6572 positions.** The first 161 were mined with rules the heuristic
already follows, so the suite could guard against regressions but could
not show most improvements. The 67 added by #6572 come from windows where
the heuristic has no hand-written rule. They were mined from the decision
logs of 84 heuristic games: the three curated tables twice (seeds
8600–8611, 8700–8711, 8800–8811 and 8900–8911, 9000–9011, 9100–9111, the
second time with the decks in another chair order) and 12 games of the
synthetic tricks and answers decks (9200–9211). Every distinct window
each rule matched, with the heuristic's choice in play:

| rule | area | windows | misses | positions |
|---|---|---:|---:|---:|
| a +1/+1-counter trigger (Bristly Bill, Ivy Lane Denizen, Duskshell Crawler) goes on your own creature | targeting | 27 | 27 | 17 |
| a harmful trigger (Oblivion Ring, Incinerate) is aimed at an opponent's permanent or face | targeting | 12 | 0 | 7 |
| Bojuka Bog exiles an opponent's graveyard, not yours | targeting | 11 | 0 | 4 |
| never counter your own spell (Counterspell, Negate, Force of Negation, Fierce Guardianship) | targeting | 401 | 0 | 14 (gated) |
| pay an opponent's {1}/{2} tax on their turn with idle lands, no instant or flash in hand and no other ability to spend it on | multiplayer | 3 | 0 | 3 |
| at seven or more lands, a single discard throws a mana-only land, not a spell | choice | 28 | 2 | 22 |

Left out on purpose, because a player could argue them: Rapid
Hybridization and Pashalik Mons at your own creature (a 3/3 for a small
creature, a death-trigger chain); counters that pay their caster
(An Offer You Can't Refuse, Mana Drain, Swan Song); a tax with a mana rock
or a land ability waiting; a discard of a mana rock or utility land
against a land; and multi-card discards, whose options the enumerator
does not always list in full. Two other classes the issue proposed found
too few unambiguous windows to label: a counterspell choosing between two
opposing spells, and removal choosing the creature that kills the seat
next turn.

With them the suite passes 202 of 228 (89%) for both today's heuristic
and the pin: combat 49 of 50, targeting 53 of 74, mana 28 of 28,
multiplayer 19 of 19, choice 53 of 57. The 26 misses are the ledger.

**The CI gate.** `TestStrengthSuite` (`internal/aiseat/suite`, every CI
run, under a second) fails when today's heuristic misses one of the 44
gated positions, passes fewer positions than the pinned heuristic, or
disagrees with the known-miss ledger. A change may trade one position for
another, recording the trade in the ledger; the suite as a whole may not
go backwards against the pin. The games are minutes long under `-race`
and do not fit the CI budget; run `boteval strength` and put its report
in the PR of any change to the heuristic's behaviour.

**Adding positions.** The miner that produced the suite was a one-off
script over `boteval arena --decision-log --decision-log-mode all`
output; the rules it used are the notes above. #6572's miner was another
such script, with the rules in the table above. A new position is an
ordinary suite file (see [bot.md](bot.md#position-suite)) with an area as
its first tag, written gzipped into the directory. Label only what is
unambiguous. If a policy "misses" a position and the label turns out to
be what is wrong, fix or delete the position, never the gate. A new
position the heuristic misses gets a line in `known-misses.txt`.

## Spell and target choice: removal that removes nothing (#3615, S75)

A fifth baseline-and-diagnose pass, on the curated decks and aimed at
which spell the bot casts and at what: removal targets, counters, wipes,
tutors. The dump and the three tables are the second pass's. All runs:
develop `7f9090ce8`, four seats, `--rotate --lockstep --block-grace 0`,
turn budget 60, 2026-12-13 UTC. No game stalled, drew or hit the turn
budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1011 on
each table (36 games, 12 seat-games per deck): every deck within its
interval of where it was, 36 of 144 wins both times; mean turns 10.67
and 11.56, stranded own turns 16 of 1286 (1.2%) and 24 of 1383 (1.7%),
plan misses 20 of 350 and 23 of 384. The sample is small; the head to
heads below are the measurement.

Decision logs of 12 baseline games (seeds 1000–1003 on each table) were
read for every cast at an opposing permanent (68 of them), every
counter, wipe and tutor:

1. **Removal at an indestructible permanent.** Six casts, all at
   Purphoros, God of the Forge: Krosan Grip three times, Feed the Swarm
   twice, Withering Torment once, each a card for nothing. The wire says
   a spell removes, not how, so every opposing permanent was priced as
   removed. `PriceWastedTargets` (`wasted_targets.go`, kept).
2. **One permanent picked twice.** Mystic Confluence returned the same
   creature with two or three of its modes in four casts (a 2/2 three
   times at +14.44; a 17/17 Managorger Hydra three times at +82). Each
   later pick was priced as another removal, and the all-bounce cast
   kept the mana-value proxy a cast with a draw mode does not get. Same
   switch (kept).
3. **Removal on top of the bot's own removal.** Anguished Unmaking, then
   Doom Blade, then Beast Within at one Thunderfoot Baloth, each while
   the one before was on the stack: `PriceStackDoom` read only declared
   damage and exiles. `PriceStackRemoval` (`stack_doom.go`, kept).
4. **Tutors priced at the card they cost.** `TutorWeight` was 1.00, so
   Diabolic Tutor priced at +0.10 and Dig Through Time at nothing; the
   baseline cast Diabolic Tutor in none of the 6 seat-games it was
   offered in, and Dig Through Time in 2 of 6. `TutorWeight` 1.50
   (kept).
5. **Premium removal at small early targets** (measured, dropped). 19 of
   the 68 casts went at a creature of power and toughness 2 or less, 13
   of them on turns 1–4: Swords to Plowshares at a turn-1 Birds of
   Paradise, Path to Exile at a 2/2 Bird token. Charging plain removal
   2.0 for the later target it gives up moved when removal was cast,
   not whether (114 casts each side on table B), and lost 68 to 76.

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table named:

| Change | Tables, seeds | Games | Wins on / off (of seat-games) | Direct measure |
|---|---|---:|---|---|
| `PriceWastedTargets` (kept) | A, C; 2000–2023 and 3000–3023 | 192 | 100 / 92 of 384: 26.0% (21.9–30.7) vs 24.0% (20.0–28.5) | in 12 logged games (seeds 1000–1003, all seats one build): picks of an indestructible permanent 6 → 0, a permanent picked twice 4 → 0 |
| `PriceStackRemoval` (kept) | B; 2000–2023 | 48 | 23 / 25 of 96: 24.0% (16.5–33.4) vs 26.0% (18.3–35.6) | same logs: removal at a permanent pending removal already targets 2 → 0 |
| `TutorWeight` 1.50 (kept) | A, C; 2000–2023, and C 3000–3023 | 144 | 76 / 68 of 288: 26.4% (21.6–31.8) vs 23.6% (19.1–28.8) | tutor casts 32 vs 21; Dig Through Time cast in 7 of the 7 seat-games it was offered in vs 3 of 7 (C, 3000–3023) |
| removal hold 2.0 (dropped) | A, B, C; 2000–2023 | 144 | 68 / 76 of 288: 23.6% (19.1–28.8) vs 26.4% (21.6–31.8) | removal casts on table B 114 vs 114 |

The first `PriceWastedTargets` runs (seeds 2000–2023) left a repeated
pick a third of the proxy for each repeat; the logs then showed
Confluence still returning one creature twice over drawing a card, so
the final version drops the whole proxy. Its batches went 25 / 23 four
times. None of the kept changes beats noise on its own; each removes
waste you can count at no measurable cost, the bar passes 1–4 used. The
removal hold was removed rather than shipped off.
`heuristic-nowastedtargets`, `heuristic-nostackremoval` and
`heuristic-tutorweight1` seat today's heuristic with one change off.

Leads not fixed: Council's Judgment declares no purpose and was cast in
none of the 4 seat-games it was offered in; Fact or Fiction declares
only `value`, so it is priced by its mana value; Damnation was cast into
two creatures on turn 6 with the caster's board empty; and a commander's
removal price is capped at its tax and a turn of its power, so Swords to
Plowshares went at Courser of Kruphix over a 4/4 voltron Aurelia.
Reports and decision logs stayed on the cloud machine.

## Spell and target choice, round 2 (#6566, #6568, #6572, S75)

The second targeting pass took the strength suite's removal misses one
at a time. Each change is a `Config` switch with an arena name that
turns it off alone, and each was measured head to head: two seats with
the change against two without, `boteval arena --rotate --lockstep
--block-grace 0`, turn budget 60, on the nightly's three curated tables
(A, B and C as in the sections above), every deal played in both seat
orders. The Scryfall dump is from `work/s82-cards`, its 35
`reversible_card` printings flattened to their front face. Intervals
are Wilson 95% over decided games (one winner a game, null 50%).

| Change | Seeds per table | Games | Won with / without | Strength suite |
|---|---|---:|---|---|
| `PriceOwnRemoval` (#6566, kept) | 2000–2023 | 144 | 71 / 73: 49.3% (41.3–57.4) | own-removal misses 3 → 0; 214 → 217 of 236 |
| `TokenRemovalShare` 0.5 (#6568, kept) | 2000–2023 | 144 | 72 / 72: 50.0% (41.9–58.1) | wasted-removal misses 1 → 0 |
| `PriceBeneficialPicks` (#6572, kept) | 2000–2023 (B 2000–2014 in one seat order) | 135 | 68 / 67: 50.4% (42.0–58.7) | no change: the 17 help-opp views predate the flag |

**Removal at its own permanent (#6566).** With no opposing creature on
the table, Go for the Throat's only picks were the bot's own creatures,
each priced at the flat `OwnPermanentTarget`, so it destroyed its own
Consecrated Sphinx and its own 42/42 Miirym, and Despark exiled its own
Sorin. Such a pick is now priced at what losing the permanent costs
(`own_removal.go`). The game result does not move, as expected for 3 of
270 removal windows; the change removes a waste you can count at no
measurable cost, the bar the earlier passes used. `heuristic-noownremoval`
seats today's heuristic with it off.

**One-for-one removal at a token (#6568).** Mortify went at a 1/1
Thopter token, priced 3.79 by its flying body, while the opposing
commander Veyran was a legal target at 3.60. A token that is the one
pick of a spell declaring `remove` now keeps half its price
(`token_removal.go`); the commander comes first, and the token is still
the target when nothing else is worth more. Even, 72 to 72, on the bar
above. Directly: replaying 48,394 logged windows (seeds 1000–1015 on each
table, all four seats `heuristic`) with the share at 0.5 and at 1, 18
choices change, and in 16 of them a removal spell no longer goes at a
token: it is held, or aimed at a nontoken (Infernal Grasp at Avenger of
Zendikar over a Plant, Withering Torment at Syr Konrad over a Zombie).
`heuristic-notokenremoval` seats today's heuristic with it off.

**A +1/+1 counter on an opponent's creature (#6572).** A trigger's
`pick_target` said nothing of which way its pick cuts, so Bristly Bill's,
Duskshell Crawler's and Ivy Lane Denizen's counter was priced as removal
and went on an opponent's best creature (17 strength positions). The
three clauses now declare `Beneficial`, the wire carries it, and the bot
gives the counter to its own creature (`beneficial_pick.go`). The 17
positions stay misses: their frozen views predate the flag, and
`known-misses.txt` says so. Replaying 18,792 logged windows from table C
(seeds 1000–1015, all four seats `heuristic`) with the price on and off,
27 choices change, each a counter moved from an opponent's creature to
one of the bot's own. The first arena run found a loop: the Denizen's
counter on the bot's own Scurry Oak makes a Squirrel, which triggers the
Denizen again, and the game sat in it until the wall clock. The policy
now moves the pick off a target after two in a turn; 16 logged games
then ended with no stall. The head to head is even (one table-B order
stopped at 15 deals on the 30-minute wall; table B holds none of the
three cards). `heuristic-nobeneficialpicks` seats today's heuristic with
it off.

## Pending-choice answers in four-player games (#3615, S75)

A sixth baseline-and-diagnose pass on the curated decks, aimed at every
prompt the engine asks a seat besides casting and combat: modes, scry
and surveil, discards, sacrifices, searches, "you may", trigger order,
pay-or-else taxes, piles. The dump and the three tables are the second
pass's. All runs: develop `7f9090ce8`, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-13 UTC. No game stalled, drew or
hit the turn budget. The baseline is the fourth pass's final run game
for game.

**The audit.** Decision logs of 12 baseline games (seeds 1000–1003 on
each table) hold 376 choice windows with two or more answers. Each was
re-decided offline under today's heuristic and with each new switch
off, so a count below is the answers that switch changes in those
windows, not a guess:

| Kind | Windows | How the bot answered | Changed by this pass |
|---|---:|---|---|
| trigger_order, replacement_order | 77 | the declared order, by design | — |
| search_library | 70 | take the best (`searchValue`) | — |
| pay_unless | 34 | pay, or tax.go's plan weighing | 4 Smothering Tithes in the draw step |
| commander_return | 32 | send it home | — |
| pick_target | 22 | target pricing (another pass's area) | — |
| choose_cards: edict | 18 | least board value | 7 |
| choose_cards: loot, connive, discard | 14 | keep the best (`handKeepValue`) | — |
| choose_cards: untap | 2 | **flat, first offer: untap nothing** | 2 |
| scry | 11 | `cardValue` against `ScryKeep` | 3 |
| option_pick: Fact or Fiction's pile | 2 | **unrecognised, first offer: the empty pile** | 2 |
| option_pick: Fact or Fiction's "choose an opponent to split" | 2 | unrecognised, first offer (any seat will do) | — |
| reveal_pick: the split | 2 | **unrecognised, first offer: nothing in pile 1** | 2 |
| surveil | 2 | **unrecognised, first offer: keep all** | 1 |
| everything else (shocklands, "you may", cleanup discards, confirms, mana and colour picks, …) | 88 | a rule of its own | — |

**Mistakes found and fixed.** Each is a `Config` switch with its own
arena name ([bot.md](bot.md#pending-choice-answers-3615-s75)).

1. **Fact or Fiction drew nothing.** Both casts in the logs went the
   same way: the splitting opponent put none of the five cards in pile
   1 and the caster took pile 1. `PricePiles` (`piles.go`).
2. **Peregrine Drake and Frantic Search untapped nothing.** The untap
   pick had no rule. `PriceUntapPicks` (`untap_pick.go`), the `untap`
   destination, and the controller's own lands listed first: with 26
   tapped lands at the table the enumerator's budgeted answers had all
   begun with opponents' lands.
3. **A surveil kept every card on top**, the twelfth land as much as the
   card the hand needed. `PriceSurveil` (`surveil.go`).
4. **Edicts gave up the wrong creature.** Board value discounts a tapped
   or summoning-sick creature and prices a token like a card, so the bot
   sacrificed the Sai it had just cast to keep its Thopter token, and
   Veyran and Grumgully, its commanders, to keep a 3/3 and an Ivy Lane
   Denizen. `PriceSacrificeLoss` (`sacrifice_loss.go`).
5. **A scry after tapping out bottomed Infernal Grasp and Rhystic
   Study**, and kept two lands on top at eight sources. `cardValue`
   discounts by untapped mana. `ScryBySources` (`scry_value.go`).
6. **Smothering Tithe was paid in the bot's own draw step every time**,
   11 times in one game, out of the mana the main phase was about to
   spend. `PriceTaxBeforeMain` (`tax_before_main.go`).
7. **A cleanup discard kept a 25th land over Swan Song**, tapped out at
   the end of its turn: the land was wanted by untapped mana, as the
   scry's was. Found by the strength suite (#6575's two `discard-dead`
   known misses) after the rebase. `DiscardBySources` (`card_choices.go`).

**Head to head**, the change against the same build with it off, two
seats each, both seat orders (`on,off,on,off` and `off,on,off,on`) on
each table, seeds 2000–2023:

| Change | Games | Wins on / off (of seat-games) | Direct measure |
|---|---:|---|---|
| fixes 1–5 together (`heuristic-nochoicepicks`) | 144 | 72 / 72 of 288: 25.0% (20.4–30.3) each | in the 12 logged games: Fact or Fiction took 0 cards in both casts before, 2 and 3 after; untap picks named 0 lands before, and in replays of those two games on the final build Peregrine Drake untaps the bot's 4 tapped lands and Frantic Search its 3; 7 of 18 edicts, 3 of 11 scries and 1 of 2 surveils answered differently |
| `PriceTaxBeforeMain` | 144 | 73 / 71 of 288: 25.3% (20.7–30.7) vs 24.7% (20.0–29.9) | 4 of the 11 logged Tithe payments declined, each with a cast it would have cost |
| `DiscardBySources` | 144 | 73 / 71 of 288: 25.3% (20.7–30.7) vs 24.7% (20.0–29.9) | 2 of the 13 logged cleanup discards changed, each now giving up a land; the suite's two `discard-dead` positions pass |

None moves the win rate beyond noise. All seven are kept on the bar the
earlier passes used: each removes a clearly wrong answer at no
measurable cost. The bundle was measured on the build before the
lands-first ordering of fix 2, and the Tithe run's tables A and B too.

**Baseline and the branch**, all four seats `heuristic`, seeds 1000–1047
on each table (144 games, 48 seat-games per deck). With every seat on
one policy the deck win rates move only against each other, so the table
measures the decks, not the policy. The branch run is the build with all
six fixes and the lands-first untap order, before the commander's recast
was charged per cast made (a later change that fixes one strength-suite
edict).

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 19, 39.6% (27.0–53.7) | 16, 33.3% (21.7–47.5) |
| simic-ramp | 8, 16.7% (8.7–29.6) | 11, 22.9% (13.3–36.5) |
| esper-control | 11, 22.9% (13.3–36.5) | 12, 25.0% (14.9–38.8) |
| mono-black-aristocrats | 10, 20.8% (11.7–34.3) | 9, 18.8% (10.2–31.9) |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 5, 10.4% (4.5–22.2) |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 19, 39.6% (27.0–53.7) |
| boros-voltron | 18, 37.5% (25.2–51.6) | 17, 35.4% (23.4–49.6) |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) |
| mono-blue-artifacts | 3, 6.2% (2.1–16.8) | 3, 6.2% (2.1–16.8) |
| izzet-spellslinger | 15, 31.2% (19.9–45.3) | 16, 33.3% (21.7–47.5) |
| orzhov-aristocrats | 25, 52.1% (38.3–65.5) | 21, 43.8% (30.7–57.7) |
| gruul-counters | 5, 10.4% (4.5–22.2) | 8, 16.7% (8.7–29.6) |
| all | 144 of 576 | 144 of 576 |

Mean turns 11.17 and 11.06. The branch run predates `DiscardBySources`.

**Strength against the pinned heuristic** (`boteval strength --seeds
24`, 144 games, the branch rebased on develop `00eb6f075`, so it holds
#6564 and #6565 as well as this pass, before `DiscardBySources`): 77 of
144 decided games, 53.5% (45.3–61.4), Elo +24 (−32 to +81), no
difference detectable. The strength suite: 164 of 169 against the pin's
154, the choice area 43 of 43 against 33; after the rebase onto
#6575's 67 new positions and with `DiscardBySources`, 214 of 236 against
202, the choice area 65 of 65 against 53.

Leads not fixed: an opponent's "choose an opponent to separate the
piles" still takes the first seat offered (any seat is as good);
fabricate always takes the counters, though Angel of Invention's anthem
makes the Servos worth more; the bot's own Mentor of the Meek "pay {1}
to draw" is paid in its main phase even when the turn plan needs the
mana; and a dies trigger (Solemn Simulacrum's draw) is not on the wire
as one, so an edict still prices Solemn as a 2/2 card. Reports and
decision logs stayed on the cloud machine.
## Combat in four-player games (#3615, S75)

A baseline-and-diagnose pass on the curated decks, aimed at combat: whom to attack and with what, the crack-back, blocks, first
strike and deathtouch, commander damage, kills across several seats.
The dump and the three tables are the second pass's. All runs: develop
`7f9090ce8`, four seats, `--rotate --lockstep`, turn budget 60,
2026-12-13 UTC. No game stalled, drew or hit the turn budget.

The baseline, all four seats `heuristic`, seeds 1000–1047 on each table
(144 games), is the fourth pass's final run game for game, so its
table is not repeated here.

Decision logs of 24 baseline games (seeds 1000–1007 on each table) were
read for combat mistakes. They held 663 attacks and 74 blocks:

1. **Attacks priced as though both creatures strike at once.**
   `attackValue` asked `kills` both ways of each blocker. Jegantha (5/5)
   went into Baneslayer Angel (5/5, first strike), Adeline (8/5) into
   Aurelia (6/4, double strike) and Tiamat (7/7) into Aurelia (7/5,
   first strike), each priced as a trade at worst; each died and killed
   nothing. `AttackStrikeOrder` (`strike_order.go`, kept).
2. **A split kill.** Mono-red sent Purphoros, Fanatic of Mogis and three
   Goblins at a seat on 5 behind two blockers, and what was left could
   not get through the other killable seat's one blocker. Five Goblins
   and the three big creatures would have killed both. It happened once
   in the 24 games. A plan that splits the swing, smallest attackers
   first, was measured and dropped (below).
3. **The crack-back.** Of 150 ordinary attack turns (not an all-in, a
   race or an attrition plan), 6 took the round's crack-back (every
   opponent swinging everything into what is home, the race's estimate)
   from short of the seat's life to enough for it, and the seat died
   before its next turn in 4 of them, against 5 deaths in the other 144.
   A seat on 9 swung its Ape and Oracle of Mul Daya and died to six
   goblins those two would have held to 6. Keeping that creature home
   was measured and dropped (below), as the third pass's version was.
4. **Checked and left alone.** Every one of the 22 eliminations in
   combat where the seat had an untapped creature and did not block had
   no legal block (fliers, `cant_be_blocked`). Two attackers of 663 died
   unblocked, so tricks into an attack are not a cost in these decks.
   Commander damage could kill in 4 attack windows, all Aurelia, and the
   bot took each. The "missed lethal" turns were all a kill a turn later
   or the analyser's own approximation, apart from the split above.

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table, seeds 2000–2047:

| Change | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---:|---|---|
| `AttackStrikeOrder` (kept) | 288 | 142 / 146 of 576: 24.7% (21.3–28.3) vs 25.3% (22.0–29.1) | attackers that died to a first- or double-striking blocker without killing it: 8 vs 20, in 56 logged games (seeds 1000–1007 on each table and 1008–1039 on table B, all four seats on one build) |
| split kill plan (dropped) | 288 | 143 / 145 of 576: 24.8% vs 25.2% | kills in the 24 logged games: 30 vs 32 |
| crack-back hold (dropped) | 288 | 148 / 140 of 576: 25.7% (22.3–29.4) vs 24.3% (21.0–28.0) | deaths before the next turn after an ordinary attack, 24 logged games: 13 vs 14; the hold cut the flip turns from 8 to 2, and the deaths moved to other turns |

Four of the baseline's losing attacks joined the strength suite as
`strike-order-*` positions (tags `combat`, `attack`): Jegantha into
Baneslayer Angel, Adeline into Aurelia, and Tiamat and Neriv into
Aurelia. Each rejects that one attack and accepts every other move.
Today's heuristic passes all four and the pin none: on the develop
this was measured on, the suite went from 202 of 228 for both to 206 of
232 today and 202 of 232 for the pin. Two
Bristling Hydra attacks into first strikers were left out, because its
energy pump could have saved it.

None moves the win rate beyond noise: in most games the two builds make
the same decisions, so one seat order mirrors the other almost seat for
seat. The strike-order change is kept on the bar the earlier passes
used, since it removes waste you can measure (20 to 8, about 2.3
standard errors) at no measurable cost. The two dropped changes were
removed, not shipped off. `heuristic-nostrikeorder` seats today's
heuristic with the strike order off. Reports and decision logs stayed on
the cloud machine.

## Threat and politics in four-player games (#3615, S75)

A baseline-and-diagnose pass on the curated decks, aimed at
four-player politics: who leads the table, where the damage goes, and
the archenemy. The dump and the three tables are the second pass's. All
runs: four seats, `--rotate --lockstep`, turn budget 60, 2026-12-13 and
-14 UTC. Baseline is develop `7f9090ce8`; the threat model (#6565) and
#6564's speed-up change no decision, so they share it. The branch was
measured on `af74bc0e7` and rebased onto the spell-and-target pass
(#6576) and the choices pass (#6577) afterwards without a second run. No game drew or
hit the turn budget. One head-to-head game stalled on its wall clock
while the machine was out of memory; its rotation block was replayed.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 19, 39.6% (27.0–53.7) | 19, 39.6% (27.0–53.7) |
| simic-ramp | 8, 16.7% (8.7–29.6) | 10, 20.8% (11.7–34.3) |
| esper-control | 11, 22.9% (13.3–36.5) | 9, 18.8% (10.2–31.9) |
| mono-black-aristocrats | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 3, 6.2% (2.1–16.8) |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 21, 43.8% (30.7–57.7) |
| boros-voltron | 18, 37.5% (25.2–51.6) | 16, 33.3% (21.7–47.5) |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 8, 16.7% (8.7–29.6) |
| mono-blue-artifacts | 3, 6.2% (2.1–16.8) | 9, 18.8% (10.2–31.9) |
| izzet-spellslinger | 15, 31.2% (19.9–45.3) | 14, 29.2% (18.2–43.2) |
| orzhov-aristocrats | 25, 52.1% (38.3–65.5) | 20, 41.7% (28.8–55.7) |
| gruul-counters | 5, 10.4% (4.5–22.2) | 5, 10.4% (4.5–22.2) |
| all | 144 of 576 | 144 of 576 |

The baseline is the fourth pass's final run game for game. With every seat on one policy the deck win rates move only against each
other, so the table measures the decks, not the policy. The other
numbers: mean turns 11.17 and 11.22, stranded own turns 112 of 5391
(2.1%) and 117 of 5414 (2.2%), idle own turns 17.2% and 17.7%, missed
land drops on turns 2–4 189 of 1728 both times, 0.28 mulligans per keep,
plan misses 91 of 1542 and 89 of 1511.

The baseline's decision logs (12 games, seeds 1000–1003 on each table)
and 72 more with the logs in `escalated` mode (seeds 1000–1023) were
read for where the attacks went. Each declared attacker's power was
counted against the shared threat model's read of the attacker's
opponents at the start of its turn:

1. **Free damage went to the weakest seat.** An ordinary attack (not a
   race, an attrition plan or an all-in) was priced at the flat
   `DamageToOpponent` whoever it hit, so an unblocked swing at the seat
   with the emptiest board outbid an attack on the seat running away
   with the game. In the 72 logged games a third of ordinary attacking
   power (33%) went at the seat the model read as the weakest, and the
   eventual winner took 12% of the power the other seats attacked with.
   `ThreatWeightedAttacks` (`threatDamageScale`, kept) prices that
   damage by the defender's share of the opponents' threat.
2. **The leader read.** `Weights.Threat` adds a premium for life already
   lost and counts lands as board, so it disagreed with the threat
   model about the leader in 34 of 405 turn snapshots (8%). Ranking the
   opponents by the model (dropped, below) moved the focus and the order
   a race tries the seats in, but not toward the leader: in 24 logged
   table-A games of a build with it on, races put 32% of their power on
   the leader, against 45% on develop.
3. **The archenemy.** The seat that first led every opponent by the
   model's margin of 8 won 19 of the 71 logged games it happened in. A
   reserve kept home while the bot was that seat (dropped, below) did
   not change the win rate.
4. **Checked and left alone.** Eliminations fall on the weakest seat:
   19 of the 21 in the first 12 logs were of a seat not leading the
   model at the start of its last round. Of the player-choice prompts
   this pass's brief names ("choose an opponent", votes, gifts, goad),
   only votes came up: six ballots in the 144 logged games
   of both builds, each for the most valuable permanent an opponent
   controlled. Too few to measure, so nothing changed.

Head to head, the change against the same build with it off, two seats
each, both seat orders (`on,off,on,off` and `off,on,off,on`) on each of
the three tables:

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure |
|---|---|---:|---|---|
| `ThreatWeightedAttacks` (kept) | 2000–2047 | 288 | 145 / 143 of 576: 25.2% (21.8–28.9) vs 24.8% (21.5–28.5) | 72 logged games, all four seats on one build, against develop: ordinary attacking power at the weakest seat 24% vs 33% (change −9 points, bootstrap 95% CI −16.5 to −0.9 over games), at the leader 56% vs 52% (CI −3 to +12) |
| opponents ranked by the threat model (dropped) | 2000–2047 | 288 | 147 / 141 of 576: 25.5% (22.1–29.2) vs 24.5% (21.1–28.2) | leader disagrees with `Weights.Threat` in 8% of turns; races at the leader 32% vs 45% on table A |
| archenemy reserve (dropped) | 2000–2047, 3000–3047 | 576 | 291 / 285 of 1152: 25.3% vs 24.7% (batches 150 / 138, 141 / 147) | first archenemy won 25 of 71 logged games vs 19 of 71 (with the ranking on as well) |

`ThreatWeightedAttacks` does not move the win rate beyond noise. It is
kept because it moves its direct measure beyond noise at no measurable
cost: free damage no longer flows to the seat that threatens nobody.
`heuristic-nothreatdamage` seats today's heuristic with it off. The
ranking failed its own measure, and the reserve was level over two
batches; both were removed rather than shipped off. Ranking by the
model also broke `TestAggressionStaysOnATargetItIsActuallyKilling` while
the model still weighed life: the seat being damaged dropped down the
ranking and the focus moved every turn. That is why the model's life
weight is zero. Reports and decision logs stayed on the cloud machine.

## Mana, land drops, mulligans and the commander's first cast (#3615, S75)

Another pass on the curated decks, run beside the fifth and sixth and
aimed at mana: which land to play, mulligans, mana rocks, the commander's timing
and mana left unspent. The dump and the three tables are the second
pass's. All runs: develop `7f9090ce8` (before the fifth pass merged),
four seats, `--rotate --lockstep`, turn budget 60,
2026-12-13/14 UTC.

I read decision logs from 24 games (seeds 1000–1007 on each table, all
four seats `heuristic`; the logger's 256 MiB cap cut a few long games
short). What they showed:

- **Missed land drops are a draw problem, not a sequencing one.** 37 of
  288 own turns 2–4 played no land, and in none of them was a land in
  hand. By the land count kept: one-land keeps missed 11 of 24, two-land
  keeps 20 of 99, three-land keeps 6 of 105, four or more none.
- **An untapped land played on a turn its mana went unused.** In 65 land
  drops the bot played a known-untapped land over a known-tapped one; in
  27 of them the untapped land was still untapped at the end of the
  turn (Swamp over Bojuka Bog, Plains over Scoured Barrens, Mountain
  over Gruul Turf).
- **The commander waited.** It was never cast in 20 of 96 seat-games and
  waited a turn or more after it was first castable in 37, outbid by
  cards of the same cost with a bigger body. It was never passed over
  with the mana left unspent.
- **Checked and left alone.** Shock lands enter tapped when the mana is
  not spent that turn. Mana rocks lose only to a land drop, a better
  two-turn line or a two-drop. Fetches are cracked in the main phase.

Four changes were measured head to head, each against the same build
with it off, two seats each, in both seat orders on every table:

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `CommanderFirstCastBonus` 1.50 (kept) | 2000–2023, 3000–3023 | 288 | 149 / 139 of 576: 25.9% (22.5–29.6) vs 24.1% (20.8–27.8) | commander never cast in 7 of 524 seat-games it was offered in vs 28 of 521 (z ≈ 3.6); commander casts 838 vs 783; unspent mana per own turn 1.02 vs 1.14 |
| tapped land on a turn the untapped one idles (dropped) | 2000–2023, 3000–3023, 4000–4023 | 432 | 204 / 227 of 864: 23.6% vs 26.3% | in the 24 logged games, untapped lands left unused over a tapped one: 7 vs 27 |
| free mulligan of a two-land seven with no ramp its lands cast (dropped) | 2000–2023 | 144 | 68 / 74 of 288 | missed drops on turns 2–4: 65 vs 75 of 864; mulligans 131 vs 97 |
| a third mulligan, to five, rather than keep one land or none (dropped) | 2000–2023 | 144 | 73 / 69 of 288 | missed drops 75 vs 74 of 864; it fired about 6 times |

The commander bonus does not move the win rate beyond noise, but it
was ahead in both batches (75/69, 74/70) and the waste it removes is
well beyond noise. A flat `CommanderBonus` of 3.00 was tried first
(76 vs 68 in its first batch, commander casts 423 vs 390) and replaced
by the first-cast bonus, because it also priced a taxed recast over two
spells, which `TestPlanTakesTwoSpellsOverTheTaxedCommander` pins as
wrong.

The tapped-land change removed the waste it was aimed at, but every one
of its three batches leaned against it (67/76, 69/75, 68/76), so it was
dropped. A likely reason: its "idle" test reads only casts from hand and
the command zone, not activated abilities on the battlefield or an
instant drawn later. The two mulligan changes moved missed land drops
too little to measure. None of the three is in the code.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck). The baseline reproduces
the fourth pass's final run game for game. With one policy at every
seat the deck win rates move only against each other, so this table
measures the decks, not the policy.

| Deck | Wins before | Wins after | Commander cast, of seat-games offered, before | after |
|---|---|---|---|---|
| mono-red-aggro | 19, 39.6% (27.0–53.7) | 19, 39.6% (27.0–53.7) | 48 of 48 | 48 of 48 |
| simic-ramp | 8, 16.7% (8.7–29.6) | 5, 10.4% (4.5–22.2) | 43 of 46 | 46 of 46 |
| esper-control | 11, 22.9% (13.3–36.5) | 14, 29.2% (18.2–43.2) | 40 of 47 | 41 of 46 |
| mono-black-aristocrats | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) | 39 of 42 | 39 of 40 |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 9, 18.8% (10.2–31.9) | 45 of 48 | 47 of 48 |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 10, 20.8% (11.7–34.3) | 43 of 46 | 45 of 46 |
| boros-voltron | 18, 37.5% (25.2–51.6) | 23, 47.9% (34.5–61.7) | 34 of 35 | 38 of 39 |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 6, 12.5% (5.9–24.7) | 15 of 15 | 13 of 13 |
| mono-blue-artifacts | 3, 6.2% (2.1–16.8) | 4, 8.3% (3.3–19.6) | 45 of 46 | 47 of 47 |
| izzet-spellslinger | 15, 31.2% (19.9–45.3) | 17, 35.4% (23.4–49.6) | 47 of 47 | 47 of 47 |
| orzhov-aristocrats | 25, 52.1% (38.3–65.5) | 17, 35.4% (23.4–49.6) | 43 of 46 | 44 of 47 |
| gruul-counters | 5, 10.4% (4.5–22.2) | 10, 20.8% (11.7–34.3) | 48 of 48 | 48 of 48 |
| all | 144 of 576 | 144 of 576 | 490 of 514 | 503 of 515 |

The other metrics, before → after: mean turns 11.17 → 10.97; stranded
own turns 112/5391 (2.1%) → 133/5334 (2.5%); idle own turns 17.2% →
17.5%; unspent mana per own turn 0.97, unchanged; missed land drops on
turns 2–4 189/1728 → 190/1727; mulligans per keep 0.28, unchanged; plan
misses 91/1764 → 75/1698; commander casts 772 → 787. No game stalled,
drew or hit the turn budget. The stranded share is within noise
(z ≈ 1.4) over games that all differ, and in the head to head, where
the policies share each game, it was level: 128/5366 vs 131/5392.

**A stall, not fixed.** Table C, seed 2000 stalled in the tapped-land
and both mulligan head to heads (in five of their six runs of that
seed), always at turn 16's end step: seat 0 crews Thopter
Fabricator again and again ("activate, leftover mana (+0.50)", though
crew costs no mana), then a "Crew 2: stop here" prompt leaves no seat a
move the lockstep round commits. It is a crew and pending-prompt bug,
outside this pass. Develop's own four `heuristic` seats play that seed
to a winner.

After rebasing on the fifth pass, `boteval strength --seeds 24` (144
games against the heuristic pinned at `7f9090ce8`) gave this branch 68
of 144, 47.2% (39.2–55.3), and develop with the fifth pass alone 69 of
144, 47.9% (39.9–56.0): no difference either way at that size. The
288-game head to head above is the measurement of this change alone.

`heuristic-nocommanderfirst` seats today's heuristic with the first-cast
bonus off. Reports and decision logs stayed on the cloud machine.

## How a searched land enters (#6634, S75)

`Config.SearchUntappedLands` prices a searched land by how it enters, and
a search prompt's options now carry each card's `purpose`
([bot.md](bot.md#how-a-searched-land-enters-6634-s75)). It passes
`judged-7d148c25-702-s1` (Polluted Delta takes Underground Sea, which
casts the Infernal Grasp in hand, not Raffine's Tower), whose line left
`known-misses.txt`, and changes no other suite position. That position's
frozen view predates the purpose on search options, so the `land_entry`
a live view now sends is set on its eleven options (the seven the
catalog states; the four shock lands state none), as the `help-opp`
positions were re-captured for `pick_target.beneficial`. Develop
`3b2996c94`, the three curated tables, seeds 1000–1031, two seatings,
lockstep, 2026-12-16 UTC, decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-tappedfetch` | 192 | 98 / 94 | 51.0% (44.0–58.0) | +7 (−42 to +56) | 5 / 3 / 88 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 114 / 78 | 59.4% (52.3–66.1) | +66 (+16 to +116) | 25 / 7 / 64 |

Both differences are noise (+8 Elo against the pin, two more games of
192). The strength suite goes from 323 to 324 of 355.

## Pending choices and politics, round 2 (#3615, S75)

A second pass over the pending-choice answers and the political choices
(votes, gifts, goad, "choose an opponent", "target opponent"). The
dump, the tables and the arena settings are the first pass's.

**What was left.** #6577's audit was re-run on develop `d143c7423`:
12 baseline games, seeds 1000–1003 on each table, all four seats on the
heuristic, decision logs in `all` mode. It grouped every choice window
with two or more answers by kind and by the reason the bot gave. Only
two windows still fell through to "unrecognised choice": Tireless
Provisioner's Food or Treasure, and the opponent who separates Fact or
Fiction's piles. Neither has a wrong answer worth a rule. Arcane
Bombardment's six "don't cast" windows were each a free Counterspell
whose only target was the bot's own spell, so declining was right.
Every strength-suite position in the choice and multiplayer areas
already passed (65/65 and 19/19), and #6567's two Sai edicts were
fixed by #6577 (pinned in #6581).

Two political choices have no rule at all, and neither comes up in the
curated decks, so the audit could not see them:

- **Gifts** (CR 702.174). Nothing priced the promise or its recipient.
- **"Choose a player / an opponent"**. Every seat scored the same.

**Gifts** (`Config.PriceGifts`, `gift_price.go`). A cast that promises
a gift is charged what the gift gives its recipient, through
`giftsValue`, the price of a card or token an opponent's tax gives
them. Before, a gift was free: Wear Down promised its gift whenever the
second target scored anything, and gave the card to the first opponent
listed, here the leader with three Dragons.

Head to head, `heuristic` against `heuristic-nogiftprice`, two seats
each, both seat orders on all three tables, seeds 2000–2023 (144
games): 72 / 72 of 288 seat-games, 25.0% (20.4–30.3) each. All 72
deal pairs mirrored exactly, the same number of turns with the winner
swapping with the seating, because no curated deck holds a gift card.
So the change costs nothing where it does not apply. The
`gift-weakest-wear-down-s0` position (a constructed four-seat board
with the real Wear Down and the real enumerator) passes, and the pinned
heuristic misses it. Strength suite on this branch: 219 of 241 today against 202 for the pin (218 without the new position).

**Choosing a player** (`Config.PricePlayerChoices`,
`choose_player.go`). `effects.ChoosePlayer` takes a `Purpose`, harm or
benefit, carried on the prompt as `control_purpose` (ADR 0102's field).
Twenty-one cards whose clause clearly harms or helps the chosen seat
declare one. The heuristic then picks:

- for a harm, the opponent the threat model reads as closest to
  winning, never itself;
- for a benefit, itself when the card offers it, otherwise the
  opponent furthest from winning.

Before, it took the enumerator's first seat, the one with the most
life. Head to head, `heuristic` against `heuristic-noplayerchoices`,
the same 144 games: 72 / 72 of 288 seat-games, 25.0% (20.4–30.3) each.
All 72 deal pairs mirrored, because no curated deck holds one of the
twenty-one cards. The `choose-player-harm-s0` and
`choose-player-benefit-s0` positions (the real engine prompt, the
enumerator and the seat's view) pass; the pinned heuristic misses
both.

The round-2 decision logs and reports stayed on the cloud machine.

## Defence in four-player games (#6570, S75)

A pass on blocks and on what an attacking seat leaves home, run beside
the combat pass (#6579, attack pricing). The dump and the three tables
are the second pass's. All runs: develop `d143c7423` (before #6579 and
#6584 merged), four seats,
`--rotate --lockstep`, turn budget 60, 2026-12-14 UTC.

**How seats die.** I reconstructed every elimination in 36 logged
games (seeds 1000–1011 on each table, all four seats `heuristic`) from
the decision logs' game log and boards: 70 deaths, 11 of them
noncombat (drains, Kokusho, Syr Konrad). For each of the 59 combat
deaths I matched the swing that killed the seat against its blockers,
once with what it had untapped and once with the creatures it had
attacked with on its own turn before kept home as well:

| What the seat had against the killing swing | Deaths |
|---|---:|
| no creature at all (most had never had more than one; two lost their board to a wipe or removal between turns) | 10 |
| creatures, but no set of blocks survives, even with its attackers home | 28 |
| a set of blocks that survives only if its last attackers had stayed home | 16 |
| a set of blocks that survives with what it had | 5 |

Of the last five, one was a real misblock (below); the others died to
an unblockable grant (Rogue's Passage) or to life loss after combat
that the count does not see. The bot never declined a block that would
have saved it. The 16 are the crack-back: by deck, izzet-spellslinger
4, orzhov-aristocrats 2, simic-ramp 2, gruul-counters 2, boros-voltron
2, and one each for mono-red-aggro, mono-black-aristocrats,
wubrg-dragons and mono-blue-artifacts. In most of them the board that
killed the seat was bigger on the turn it died than on the turn it
attacked: a haste creature, an anthem or a token maker arrived in
between.

**Measurement.** Each change ran head to head against the same build
with it off (`boteval strength --baseline <variant>`): two chairs each,
every deal played in both seatings, chairs rotating, seeds 2000–2023 on
each table (144 games), and 3000–3023 as well where the first batch did
not settle it. Intervals are Wilson 95% over decided games. In about 70
of every 72 deal pairs each side wins one seating, so the deck or the
chair decides most games and only a large change shows; that is why
each row also carries a direct measure.

| Change | Games | Wins on / off | Direct measure |
|---|---:|---|---|
| `RaceRefusesFreeKills` (kept, #6569) | 144 | 71 / 73: 49.3% (41.3–57.4) | The strength position `bad-attack-392ede8a-2554-s3` now passes. Replayed over the 1,720 attack windows of the 36 logged games, it changes none. A first version that refused every free kill changed 18 (12 turns) and broke the #2310 and #2400 race tests: there the attacker the free block eats is what lets the rest connect, so the refusal now asks whether the swing without it connects for as much now. |
| `BlockLifeCurve` (kept) | 288 | 146 / 142: 50.7% (44.9–56.4); seeds 2000–2023 72 / 72, 3000–3023 74 / 70 | Replayed over the 557 block windows of the 36 logged games, it changes 37 (22 turns). In nearly all of them the bot now chumps the biggest attacker instead of killing a small one: Scurry Oak over a Squirrel, Kokusho over a Spirit, Purphoros over Pashalik Mons. 5 of the 37 change "done blocking" to a chump. The one real misblock in the death count is one of them. Not all of them are clearly better: Purphoros over Pashalik Mons chumps the indestructible Purphoros with Burnished Hart instead of killing Pashalik Mons with Wurmcoil Engine. It is kept because the wins and the pin are level and the misblock it removes cost a game. |
| `CrackBackHold`, margin 5 (dropped) | 288 | 142 / 146: 49.3% (43.6–55.1); seeds 2000–2023 72 / 72, 3000–3023 70 / 74 | In 72 logged games, all four seats on or all off (seeds 1000–1023 on each table, the same deals), deaths the last attackers kept home would have prevented: 16 of 123 combat deaths on, 30 of 120 off (z ≈ 2.1). They moved to swings nothing would have survived (61 vs 51), since a game always has three deaths, and the wins did not move. |

**The crack-back hold, measured and dropped.** It kept an ordinary
attacker home when, without it, one opponent swinging everything at the
seat into what it kept home would deal at least its life less a margin,
and less with it home. Every creature that opponent controls counted,
since tapped and new ones are ready by its turn. A creature that can't
block was neither held nor counted as the old reserve's blocker. Two
margins were tried first against the hold off over seeds 2000–2023:
margin 0 won 73 of 144 (50.7%, 42.6–58.7) and margin 5 won 74 (51.4%,
43.3–59.4). Replayed over the attack windows of the 16 crack-back deaths
in the first 36 logged games, margin 0 held a creature home in 4 of
them and margin 5 in 7. Margin 5 is the row above. Against the pin, on develop `2f84fbed9`,
it won 67 of 144, 46.5% (38.6–54.7). This is the third crack-back hold to cut the deaths it aims at
and leave the wins where they were (pass 3 #6555, #6579). The
hold only chooses which swing kills a seat. The code is not in the tree.

`boteval strength --seeds 24` against the pin (`7f9090ce8`) with the
refusal on: 69 of 144, 47.9% (39.9–56.0), as develop's last measured 69;
the suite 215 of 236, the pin 202.

`BlockLifeCurve` against the pin, rebased onto develop `b8c533d42`:
71 of 144, 49.3% (41.3–57.4), and develop alone on the same deals 71 of
144, the same 25 deal pairs won both ways (12 and 13). The suite is
unchanged: 225 of 243, the pin 202. `heuristic-noblockcurve` seats
today's heuristic with the flat price.

`heuristic-racefreekills` seats today's heuristic with the refusal off.
Reports and decision logs stayed on the cloud machine.

## The bot's own upkeep cost (#6635, S75)

`Config.PriceOwnUpkeep` weighs a mana "unless you pay" that the bot's own
permanent asks in its own upkeep against the turn's casts
([bot.md](bot.md#the-bots-own-upkeep-cost-6635-s75)). It passes
`judged-6a5b4daa-711-s1` (Mystic Remora on four age counters is let go
rather than tapping every land), whose line left `known-misses.txt`, and
changes no other suite position. `judged-ebe19919-1252-s0`, an opponent's
Remora tax in the bot's main phase, is a different prompt and stays a
known miss. Develop `3b2996c94`, the three curated tables, seeds
1000–1031, two seatings, lockstep, 2026-12-16 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-paysupkeep` | 192 | 95 / 97 | 49.5% (42.5–56.5) | −4 (−53 to +45) | 1 / 2 / 93 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |

Against the pin the 192 games are the same move for move; head to head
the upkeep came up (Mystic Remora is in izzet-spellslinger) and the
result is noise. The strength suite goes from 323 to 324 of 355.

## Tutors that declare what they find (#6664, S75)

Twenty-two catalog tutor spells now declare `Purpose.Tutors` (with
`Discards` or `SelfMillTutor` where printed). The change is catalog data
that every seat reads, so it has no switch to seat against: it was
measured on the same seeded deals before and after. 60 all-heuristic games
on the 20 round 7 sweep decks that hold one of them (5 tables, seeds
9000–9411, lockstep, rotation), develop `e8315367a` without and with the
change, 2026-12-16 UTC, no stalls.

| card | seat-games cast / offered, before | after |
|---|---|---|
| Demonic Counsel | 0 / 2 | 2 / 2 |
| Sylvan Scrying | 2 / 4 | 4 / 4 |
| Steelshaper's Gift | 4 / 7 | 5 / 6 |
| Merchant Scroll | 1 / 4 | 2 / 4 |
| Gamble | 2 / 4 | 3 / 4 |
| Solve the Equation | 7 / 10 | 8 / 11 |
| Diabolic Intent | 0 / 11 | 1 / 11 |
| the other seven | 21 / 31 | 21 / 31 |
| **all fourteen offered** | **37 / 73 (51%)** | **46 / 73 (63%)** |

Thirteen of the 20 decks won one or two games more or fewer, with no
direction (16 wins moved in all). No curated deck holds these cards, so
the curated tables, `boteval strength` against the pin and the strength
suite (335 of 355) are unchanged. Diabolic Intent is still rarely cast: its
sacrifice of a creature is charged at the creature's worth.

## Draw spells priced by their cards (#6593, S75)

Four draw spells declared no purpose, because their amount is not a
printed number, so the heuristic priced them by mana value: Pull from
Tomorrow for X=1 the same as for X=6, Shamanic Revelation with no
creatures as readily as with seven, Return of the Wildspeaker's draw
mode at 1.80 with a 6-power creature out. The catalog now declares what
each counts (`draws_is_x`: Pull from Tomorrow, Sphinx's Revelation;
`draws_counted`: Shamanic Revelation `creatures`, Return of the
Wildspeaker's draw mode `greatest_power_non_human`; `pile_split`: Fact or
Fiction 5), and `draw_value.go` turns that into cards on the bot's board
(Fact or Fiction's kept pile is (5−1)/2 = 2 cards). With
`Config.PriceDrawRoom`, a card past the hand the bot can keep through its
next cleanup (the cap, less the hand after the cast, plus one card played
first on its own turn or two on an opponent's) is a quarter of a card, so
Pull from Tomorrow for 17 into a hand of seven is no longer worth 10
cards. `heuristic-nodrawcount` seats today's heuristic with both off.

The strength suite's position `draw-count-b3df85e0-1306-s0` (gated) is
the window that showed it: postcombat, two cards in hand and three
creatures, develop cast Overrun (1.80, a pump for creatures that had
already attacked) over Shamanic Revelation (1.80, three cards); today it
draws three (2.40). The position's frozen view carries today's
`draws_counted`. No Fact or Fiction or Pull from Tomorrow position was
added: every window in the logs where the price decides it is a question
of when to cast an instant (#6596), not of what it draws.

Measured on develop `ad5fc7925`, dump from `work/s82-cards` with its
35 `reversible_card` printings flattened:

| run | seeds | games | result |
|---|---|---:|---|
| head to head: two `heuristic` chairs against two `heuristic-nodrawcount`, rotated, lockstep | 9100–9123, 9200–9223, 9300–9323 (one table each) | 72 | 34 of 72 decided, 47.2% (36.1–58.6) |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 73 of 144, 50.7% (42.6–58.7), Elo +5 |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 72 of 144, 50.0% (41.9–58.1), Elo +0 |

Intervals are Wilson 95% over decided games; no run stalled. Neither
difference is detectable, as expected of five cards in three decks. The
strength suite is 227 of 244 today (the pin 202): the new position is the
one gained.

In the head to head, games where each card was offered and cast:

| card | this change | `heuristic-nodrawcount` |
|---|---:|---:|
| Fact or Fiction | 4 of 12 | 2 of 3 |
| Pull from Tomorrow | 4 of 10 | 6 of 8 |
| Shamanic Revelation | 4 of 6 | 5 of 8 |
| Sphinx's Revelation | 3 of 7 | (not offered) |

The cast rates did not rise: what changed is which windows the spells
are cast in. Pull from Tomorrow for X=1 or 2 (priced 0.10 now, 0.60 to
1.20 before) and Shamanic Revelation with one creature no longer outbid
anything; Pull from Tomorrow for 6 with four cards in hand is 4.50 (3.60
before).

Fact or Fiction is still cast in few of the games it is offered in: at
two cards it is priced exactly as before, and in the logged windows it
lost to a land drop, a wipe, the commander or a bigger creature, plays
the count does not change. What would change it is casting it in an
opponent's end step with the mana held up, which is #6596.
## Race attackers that die for nothing (#6597, S75)

The two-turn race ranked the swings that qualify by the damage the
defender cannot avoid now (#2400), so it added every small creature
that made NOW a point bigger, and the defender's untapped creatures
ate the ones they kill and survive. `RaceSparesFreeKills` ranks those
swings by the free kills they offer first (see
[bot.md](bot.md#the-race-stops-once-it-qualifies-6597-s75)). All runs:
develop `ad5fc7925`, four seats, `--rotate --lockstep --block-grace 0`,
turn budget 60, 2026-12-14 UTC, the dump from `work/s82-cards` with its
35 `reversible_card` printings flattened to their front face.

**Direct measure.** 30 games, all four seats on one build, 10 on each
curated table (seeds 9100–9109, 9200–9209, 9300–9309), decision logs
in mode `all`. Each attack decision is classed by its reason; a blocked
attacker is a free kill when it is gone from the battlefield after
combat and every creature that blocked it is not.

| reason | build | attackers | blocked | free kills | trades | attacker won | neither died |
|---|---|---:|---:|---:|---:|---:|---:|
| two-turn race | develop | 301 | 78 | 8 | 6 | 20 | 41 |
| two-turn race | change | 244 | 52 | **0** | 6 | 17 | 26 |
| all-in for the kill | develop | 202 | 55 | 2 | 5 | 12 | 23 |
| all-in for the kill | change | 232 | 58 | 2 | 5 | 11 | 28 |

The issue counted 26 free kills of 78 blocked race attackers on the
same games. It defined a death differently. By the board after combat
there were 8. The all-in had 2 free kills in 55 blocks, both in swings
that killed. It was left alone.

**Games.** `boteval strength`, curated tables, 144 games each:

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-racespendsfree` | 2000–2023 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56); 68 of 72 deal pairs split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 70 / 74, 48.6% (40.6–56.7), Elo −10 (−66 to +47) |
| `heuristic` vs `heuristic-pinned`, develop | 1000–1023 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56) |

Three strength positions (`race-free-kill-*`, tags `combat`, `attack`)
are from the develop logs: the two Soldier windows and the Tireless
Provisioner window. Each rejects the attack that died for free and
accepts the pass and every other attack. Today's heuristic passes all
three and the pin none: the suite is 229 of 246, the pin 202. The
change is kept on the bar earlier passes used: it removes a waste you
can measure (8 to 0) and costs nothing measurable.

## Attackers kept home (#6608, S75)

`Config.AttackKeepsBlockers` (see
[bot.md](bot.md#an-attacker-is-charged-what-it-is-worth-at-home-6608-s75)).
All runs: develop `43f689f79` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened.

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-noblockersathome` | 2000–2023 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66); same policy won both seatings in 16 deals (9 current, 7 baseline), 56 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); both seatings in 24 deals (16 current, 8 pinned) |

**Suite.** Three of the issue's five judged windows pass:
`judged-703686f5-1213-s3` (2 life, every creature home),
`judged-0cb874c7-1685-s1` (5 life, the Thopters home) and
`judged-ebe19919-966-s0` (Zulaport Cutthroat home, priced at its board
value). The suite is 278 of 309, the pin 214, and every agreement still
passes. A first version that counted every opponent's swing as lethal
at once kept Cloud home at 35 life in `judged-df04bd5c-866-s0`, a
window the judge says to attack in; sharing the crack-back among the
opponents fixed it.

Two still miss. In `judged-df04bd5c-917-s1` (8 poison) the threat is
the Phyrexian Hydra with Goreclaw's attack trigger, +1/+1 and trample,
which the view does not show before the attack: unpumped, the two
Goblins at home chump it and Neriv is not needed. In
`judged-df04bd5c-692-s1` (31 life, no poison) the judge keeps two
Goblins home against the same Hydra; on the life curve at 31 that is
worth less than a Goblin's attack at the focus seat.

The games are noise. The change is kept because it removes judged
mistakes with no regression.

**Second slice: attack pumps and trample in the crack-back.**
`Config.CrackBackAttackPumps` and `Config.CrackBackTrample` (see
[bot.md](bot.md#an-attacker-is-charged-what-it-is-worth-at-home-6608-s75)),
with Goreclaw's attack trigger declared (`fires: self_attacks`,
`team_pump`, `team_pump_min_power` 4). The 34 strength positions whose
frozen views show Goreclaw now carry that declaration, as a live view
of the same window does (additive). All runs: develop `45c7c1bab` plus
the change, four seats, `--rotate --lockstep`, turn budget 60,
2026-12-15 UTC, the dump from `work/s82-cards` with its 35
`reversible_card` printings flattened.

| run | seeds | result |
|---|---|---|
| head to head, both switches on against both off | 2000–2023 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61); same policy won both seatings in 3 deals (2 current, 1 baseline), 69 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 77 / 67, 53.5% (45.3–61.4), Elo +24 (−32 to +81); both seatings in 29 deals (17 current, 12 pinned) |

`judged-df04bd5c-917-s1` now passes: with the pumped Hydra an 8/8
infect trampler, Neriv at home soaks 4 of its 8 poison, and the
Goblins one each. The suite is 297 of 310 (judged 38 of 52), the pin
214. `judged-df04bd5c-692-s1` still misses: at 31 life and no poison a
Goblin at home saves one poison of the pumped Hydra's 8, worth less
than the focus bonus on a Goblin's attack. The games are noise; the
change is kept for the judged mistake it removes, with no regression.

## A lookahead that compares like with like, and the keep-home price on table B (#6642, #6652, S75)

Both are measurements, with no change to the bot. All runs: develop
`fc6fbe719`, 2026-12-18 UTC, four seats, both seatings of every deal,
`--rotate --lockstep`, turn budget 60, Wilson 95%, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
to their front face.

### The lookahead (#6642)

The spike lost because its forecast sees one channel, board combat: a
creature or a removal pick changes it, a land, a rock, a draw spell or a
drain does not, so it was a bonus to any body over any other move.
A second version, rebased on develop, removes that bias:

- no adjustment while a land drop is on offer;
- only casts the forecast models (a creature, or removal its declared
  purpose aims at an opposing permanent) are re-ranked, only against
  today's best cast, and only when that cast is modelled itself, so a
  move it cannot see is never pushed down;
- a candidate's adjustment is its forecast less the best cast's, so the
  best cast keeps today's price;
- across every kind of cast, `CrackBackDeath` for each lethal
  crack-back a cast stops (the one channel nothing else prices).

Asked every logged decision of 12 all-heuristic games (4 per curated
table, seeds 11000–11003, 11100–11103 and 11200–11203), it changes **5 of 4,595
precombat main-phase decisions** and none elsewhere (the spike: 29 of
5,275, 12 of them a cast before the land drop). Without the survival
term it changes 3. The strength suite is identical with it on and off
(729 of 896, no new misses).

| run | seeds | games | result | deal pairs won both ways (lookahead / off) |
|---|---|---:|---|---|
| head to head, `heuristic-lookahead` against `heuristic`, curated A–C | 1000–1063 | 384 | 192 / 192, 50.0% (45.0–55.0), Elo +0 (−35 to +35) | 6 / 6, 180 split |

It no longer loses (the spike: −7 and −33), but it cannot win: once it
compares like with like it rarely disagrees with today's price, and a
change in one decision of a thousand is far below what 384 games
resolve. Within the heuristic's own board model there is no lookahead
left to buy. It is not shipped; the code is on branch
`feat/bot-r11-lookahead-ref-lookahead` for reference. What remains is
the spike's second recommendation: a local forward term priced inside
today's score for each known miss class.

### The keep-home price on table B (#6652)

Table B is mono-green-stompy, mono-white-weenie, boros-voltron and
wubrg-dragons. Seeds 1000–1191, 384 games a run.

| run | result | deal pairs won both ways (this / other) | weenie, then stompy: wins with this side holding it / with the other side holding it |
|---|---|---|---|
| `heuristic` against `heuristic-noblockersathome` | 189 / 195, 49.2% (44.3–54.2), Elo −5 (−40 to +29) | 16 / 19, 157 split | 67 / 66, 32 / 37 |
| `heuristic` against `heuristic-pinned` | 206 / 177, 1 draw, 53.8% (48.8–58.7), Elo +26 (−8 to +61) | 47 / 33, 111 split | 75 / 69, 28 / 30 |
| an aggressor's share, against today's price | 194 / 190, 50.5% (45.5–55.5), Elo +4 (−31 to +38) | 2 / 0, 190 split | 71 / 70, 35 / 35 |

The 192-game lean #6652 reported (weenie 34 / 41) is gone at 384 games
on today's develop: weenie wins 67 with today's price and 66 with it
off, and today's heuristic leads the pin on table B (+26). The share variant (`Config.KeepHomeRaceShare` 0.5: an attacker of
a bot with more creatures and more power than any one opponent pays
half the crack-back's life cost, a lethal crack-back in full) changed
the result of 2 deals of 192. It applies only when the bot outnumbers
every opponent, and then its blockers at home usually stop each
attacker of the crack-back already, so the keep-home price is near zero
and the share has little to discount. Stompy is a few games behind in
both runs (32 / 37 against the switch off, 28 / 30 against the pin),
inside the noise. The price is kept as it is; the variant is on branch
`feat/bot-r11-lookahead-ref-keephome` for reference.

## A lookahead that reads more than board combat (#6642, S75)

`Config.Lookahead` is now on develop, **off by default** (`lookahead.go`),
with the round-11 guards: no adjustment while a land drop is on offer, a
cast is compared only with today's best cast, and a cast no channel reads
is never moved. `Config.LookaheadChannels` lets its forecast read four
channels of the next turn cycle instead of one:

- **combat**: the crack-back at the bot and its next swing, as before;
- **mana**: the mana a turn a new repeatable source or a ramp spell's
  lands add, priced by how much of the hand's deficit it closes
  (`rampFor`);
- **cards**: the cards a draw or tutor puts in hand, less those it
  discards, at `Weights.Hand`;
- **drain**: each opponent's life lost, at `DamageToOpponent` and the
  seat's threat scale, and taken off that seat's life before the next
  swing, so a drain that sets up a kill is read as one.

`heuristic.LookaheadConfig()` turns on all of it and the survival term.
The arena seats it as `heuristic-lookahead`, and `boteval strength
--current heuristic-lookahead --baseline heuristic` plays it head to head
(the suite then asks the lookahead too).

Develop `89426c2cd`, 2026-12-18 UTC, four seats (two of each), both
seatings of every deal, rotation, lockstep, turn budget 60, Wilson 95%,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened. The mixed tables are the curated decks dealt across
tables: `mono-red-aggro, mono-green-stompy, mono-blue-artifacts,
esper-control`; `simic-ramp, mono-white-weenie, izzet-spellslinger,
mono-black-aristocrats`; `boros-voltron, orzhov-aristocrats,
wubrg-dragons, gruul-counters`.

| tables | seeds | games | lookahead / off | share (95% CI) | Elo (95% CI) | deal pairs won both ways (lookahead / off), split |
|---|---|---:|---|---|---|---|
| curated A–C | 1000–1063 | 384 | 180 / 204 | 46.9% (41.9–51.9) | −22 (−57 to +13) | 7 / 19, 166 |
| mixed | 2000–2063 | 384 | 189 / 195 | 49.2% (44.3–54.2) | −5 (−40 to +29) | 15 / 18, 159 |
| **both** | | 768 | 369 / 399 | 48.0% (44.5–51.6) | −14 (−38 to +11) | 22 / 37 (sign test p ≈ 0.07), 325 |

A first run counted a loot's draws without its discards (Faithless
Looting as two cards); it measured 181 / 203 and 188 / 196 on the same
deals.

**The suite** (1,007 positions): identical pass counts on and off,
826 / 1,007, no new misses. Three known judged misses change which wrong
move they pick (`judged-0cb874c7-1535-s2` Divination for Faithless
Looting, `judged-221bc386-580-s1` Bristly Bill for the Hydra,
`judged-6a4f9843-2707-s2` Atraxa for Ugin).

**Decisions changed and time.** Asked every logged decision of 12
all-heuristic games (seeds 11000–11003, 11100–11103, 11200–11203 on
curated A, B and C; 12,690 decisions), it changes 23 of 4,464 precombat
and 2 of 855 postcombat main-phase decisions (round 11's combat-only
version: 5 of 4,595), and nothing in any other window. Per decision,
off: p50 78 µs, p95 1.17 ms, p99 5.56 ms, max 93 ms; on: p50 49 µs, p95
1.20 ms, p99 5.73 ms, max 111 ms. That is far inside the heuristic's 2 s
deadline.

**Why it does not win.** The bias moved instead of going away. Today's
price already counts a draw's cards at `Weights.Hand` and a rock's ramp
by the same deficit, just as it counts a body's board value, so each
channel is a second copy of a price the move already has. Which kind of
move the sum favours depends on how the four channels' scales compare,
and here cards come out ahead: 8 of the 25 changes cast a draw spell
(Divination over Lotus Cobra and over Burnished Hart, Fact or Fiction in
the main phase instead of holding Archivist of Oghma, Shamanic
Revelation +5.15 over Acidic Slime), and simic-ramp won 11 games holding
it on curated table A against 19 for the switch off. It is not shipped
on.

What would make it win, recorded on #6642: a forecast that adds only
what today's price leaves out (each channel's next-turn value less the
part of it the one-step price already counts, so a draw's cards and a
body's board value are not counted twice); the channels' scales fitted
against each other on the judged positions instead of set by hand; and,
cheaper than either, the lookahead aimed only at the decisions where a
known miss class says the one-step price is wrong.

## Team pumps before blocks (#6598, S75)

The bot activated Purphoros, God of the Forge's team pump in its first
main phase, before any attacker or blocker was declared.
`HoldTeamPumps` keeps a pump that grants no haste or evasion for after
the blocks (see [bot.md](bot.md), "A team pump waits for the blocks").
All runs: develop `ad5fc7925`, four seats, `--rotate --lockstep
--block-grace 0`, turn budget 60, 2026-12-14 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened.

**Direct measure.** The bot's own team-pump activations in 30 games,
all four seats on one build, 10 on each curated table (seeds
9100–9109, 9200–9209, 9300–9309), counted by step from the decision
logs:

| build | first main phase | declare attackers | declare blockers |
|---|---:|---:|---:|
| develop | 13 | 7 | 0 |
| change | 2 | 4 | 6 |

The two left in the first main phase each made a kill the attack
decision then took (+24.70 and +25.00, `LethalBonus`). The four in the
declare attackers step had attackers no untapped creature of the
defender could block, so showing the pump there costs nothing.

**Games.** `boteval strength`, curated tables:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-pumpsearly` | 2000–2023 | 144 | 69 / 75, 47.9% (39.9–56.0), Elo −14 (−71 to +42); 69 of 72 deal pairs split |
| the same, second deal set | 3000–3023 | 144 (2 draws) | 72 / 70, 50.7% (42.6–58.8), Elo +5 (−52 to +62) |
| both | | 286 decided | 141 / 145, 49.3% (43.6–55.1), Elo −5 |
| vs `heuristic-pinned`, the change | 1000–1023 | 144 | 76 / 68, 52.8% (44.7–60.8), Elo +19 (−37 to +76) |
| vs `heuristic-pinned`, develop | 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56) |

Three strength positions (`pump-before-blocks-*`, tags `combat`,
`attack`) are first-main-phase Purphoros pumps from the develop logs
(+0.90 and two at +1.50), none of which made a kill. Each rejects the
pump and accepts every other move. Today's heuristic passes all three
and the pin none: the suite was 229 of 246 on `ad5fc7925` with them,
and is 233 of 250 after #6597's three; the pin passes 202. The issue's +26.50 window is not among them. That pump made an
all-in lethal by the model's count, and the attack decision cannot
plan around a pump it would make later. The change is kept on the bar
earlier passes used: it removes a misplay you can measure (13 to 2)
and costs nothing measurable.

## Mirror Entity's team X/X (#6693, S75)

`Config.PriceTeamBaseX` and the `TeamBaseX` purpose flag are described in
[bot.md](bot.md#mirror-entitys-team-xx-6693-s75). Found by #3615's round-9
pass on priority windows: 48 decision-logged four-seat games on develop
`800e46342` (curated tables A–C, seeds 12000, 12100, 12200, and wide tables
D and E, seeds 12300 and 12400; `--rotate --lockstep --block-grace 0`; decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened), 2026-12-17 UTC.

Mirror Entity is in mono-white-weenie and boros-voltron (table B). In table
B's 10 logged games it was activated 12 times, every one before blockers:
in the draw step (4), the first main phase (7) and the beginning of combat
(1), once for X=1 on a team an earlier activation had made 9/9. Re-deciding
those windows with the flag set on the row turns all 12 into passes. In 8
new logged games with the change (seeds 12100–12107), it was activated 3
times: twice after blocks with the bot's creatures blocking, once with an
attacker no defender could block.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nobasex`, table B | 1000–1047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 (−69 to +69) | 1 / 1, 46 split |

The games cannot tell it from noise. It removes a clearly wrong decision
(the X=1 shrink) and stops the pump being shown before blocks. The strength
suite gains three `team-base-x-*` positions (gated): today's heuristic
passes all three and the pin two, and no other position changes. The frozen views predate the row's flag, which is set in them as a
live view now carries it.

## Engine permanents, first slice (#6595, S75)

Two of #6595's eight never-cast engines were mispriced by what the card
in hand looks like rather than what it becomes (`engine_value.go`):

- A planeswalker in hand has no loyalty counters, and the board prices a
  planeswalker by them, so Elspeth, Sun's Champion was cast at 3.00 and
  lost to 2-point creatures for 32 windows. The card view now carries
  `starting_loyalty` (CR 306.5b) and the cast is priced with it as
  counters (`Config.PricePlaneswalkerLoyalty`): Elspeth is 4.60.
- Ashnod's Altar's only mana ability sacrifices a creature, and it was
  priced as a mana source less the card (−0.20 in 65 windows). A mana
  ability now says `sacrifices_other` in every zone, and such a permanent
  is a utility permanent plus Config.DeathPayoff for each death payoff the
  bot controls times each of up to three creature tokens it could
  sacrifice to them (`Config.PriceSacOutlets`).

`heuristic-noengines` seats today's heuristic with both off. The other
six engines (Branching Evolution, Sanguine Bond, Smothering Tithe, Rhythm
of the Wild, Thopter Spy Network, Tribute to the World Tree) need a
declaration of what each produces per turn, which the catalog does not
have yet; they stay on #6595.

Measured on develop `ad5fc7925`, dump from `work/s82-cards` with its
35 `reversible_card` printings flattened, lockstep, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head: two `heuristic` chairs against two `heuristic-noengines`, rotated | 9100–9123, 9200–9223, 9300–9323 (one table each) | 72 (71 decided, 1 stall) | 37 of 71, 52.1% (40.7–63.3) |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 74 of 144, 51.4% (43.3–59.4), Elo +10 |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 72 of 144, 50.0% (41.9–58.1), Elo +0 |

In the head to head, Ashnod's Altar was cast in 2 of the 4 games it was
offered to `heuristic` and 0 of 4 to `heuristic-noengines`; Elspeth was
cast whenever it was offered to either. The stall (seed 9319, table C)
replays exactly. It is the CR 732 loop breaker: a mono-blue-artifacts
seat crewed Thopter Fabricator again and again in an end step, so
automatic passing was suspended and the other live seat held its pass.
That is an existing crew loop that this deal happens to reach. Neither
price touches the crew, and the same deal with every chair on
`heuristic-noengines` plays a different game.

## Engine permanents, second slice: how often a trigger fires (#6595, S75)

The other six never-cast engines needed the catalog to say what they
produce per turn. A triggered row now declares how often it fires
(`fires`: `your_upkeep`, `opponent_draw`, `combat_damage_to_player`,
`creature_enters`, `life_gain`) beside what one firing does, and two
card statics declare +1/+1 counter doubling and riot's counter
([ADR 0241](decisions/0241-how-often-a-trigger-fires.md)).
`engine_yield.go` (`Config.PriceEngineYield`) adds to the cast what one
firing does times the firings expected over the bot's next two turns,
as `landfallCastValue` does for landfall. Declared on Smothering Tithe,
Thopter Spy Network, Tribute to the World Tree, Sanguine Bond (and every
row of `WheneverYouGainLifeTargetOpponentLosesThatMuch`), Branching
Evolution, Doubling Season and Rhythm of the Wild. `heuristic-noyield`
seats today's heuristic with it off. The unit tests in
`engine_yield_test.go` include the issue's window: Branching Evolution
was priced 0.30 against Ivy Lane Denizen's 1.82 with two counter
creatures in hand, and is 7.55 now.

Measured on develop `43f689f79`, dump from `work/s82-cards` with its 35
`reversible_card` printings flattened, lockstep, turn budget 60,
`--block-grace 0`, Wilson 95% intervals over decided games:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `boteval strength --baseline heuristic-noyield` | 2000–2023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61); same policy won both seatings in 5 deal pairs (3 current, 2 baseline), 67 split |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 79 / 65, 54.9% (46.7–62.8), Elo +34 (−23 to +91); pairs 16 current, 9 pinned, 47 split |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); pairs 15 current, 7 pinned, 50 split |

No stall in any run. The strength suite is 275 of 309 for both (the pin
214). Neither game difference is detectable, as expected of seven cards
in five decks. The change is kept on the bar earlier passes used: it
removes a misprice you can measure (Smothering Tithe cast in 19 of 20
games offered against 9 of 16) and costs nothing measurable.

Cards, from six arena runs (each curated table, seeds 9100, 9200 and
9300, 24 games, two `heuristic` and two `heuristic-noyield` chairs, then
the same with the chairs swapped so each policy holds every deck): games
cast of games offered.

| card | `heuristic` | `heuristic-noyield` |
|---|---:|---:|
| Smothering Tithe (esper, weenie, voltron, orzhov) | 19 of 20 | 9 of 16 |
| Thopter Spy Network | 7 of 8 | 5 of 7 |
| Branching Evolution | 3 of 6 | 2 of 6 |
| Rhythm of the Wild | 5 of 5 | 4 of 5 |
| Tribute to the World Tree | 2 of 2 | 2 of 2 |
| Doubling Season | 2 of 4 | 3 of 5 |
| Sanguine Bond | 1 of 9 | 1 of 9 |

Develop already casts several of these more often than the issue's
round-3 logs did. Sanguine Bond does not move: mono-black-aristocrats
gains its life from death payoffs (Blood Artist, Falkenrath Noble,
Bastion of Remembrance), whose rows declare `death_payoff` and not the
life they gain, so the yield counts no life-gain events in that deck.

## Finishers priced by the kill (#6594, S75)

Overrun (+3/+3 and trample to the team) declared nothing and was priced
at the mana-value proxy, 1.80; Craterhoof Behemoth was a 5/5 body; and
Exsanguinate at X=4 was 2.40. In develop's 30 logged games the bot cast
Kodama's Reach, Nature's Lore and Old Gnawbone in three windows where
one of them turned a short swing lethal. The cards now declare what
they do: `team_pump` on Overrun's card, `team_pump` with
`team_pump_per_creature` on Craterhoof's enters effect, and
`lose_life_each_opponent_x` on Exsanguinate. With `PriceFinishers`
(`heuristic/finisher.go`) a team-pump cast in the bot's own main phase
before combat is worth the attack it adds and `LethalBonus` once when
the whole team pumped (a hasty Craterhoof among it) makes an all-in
swing at some opponent lethal that was not, the defender blocking as
well as it can. An X drain is worth X at `DamageToOpponent` per opponent
and `LethalBonus` per seat it kills. The turn plan does not replace a
cast that makes the kill with a set of developing casts: in the first
rerun, a lethal Craterhoof (33.9) lost to Courser of Kruphix then Hour of
Promise (37.3). `heuristic-nofinishers` turns the price off.

30 all-heuristic games with decision logs (the issue's shape: seeds
9100–9109, 9200–9209, 9300–9309, rotation, lockstep, no stalls):

| build | Overrun cast / windows | Craterhoof | Exsanguinate | lethal finisher windows taken / missed |
|---|---|---|---|---|
| develop `ad5fc7925` | 5 / 48 | 1 / 12 | 1 / 16 | — (the issue counts 3 missed) |
| with the price | 7 / 41 | 2 / 2 | 2 / 13 | 3 / 0 |

Four positions join the strength suite (`finisher-lethal-*`): the
missed Craterhoof window, a taken one, an Overrun and an Exsanguinate
for X=5 into a seat at 5. Head to head, `boteval strength --seeds 16
--baseline heuristic-nofinishers`: 53 of 96, 55.2% (45.3–64.8), Elo +36
(−33 to +106); deal pairs won both ways 5 to 0, 43 split. Against the
pin, `--seeds 24`: 72 of 144, 50.0% (41.9–58.1), as develop's 72 on the
same deals; the suite 230 of 247, the pin 204. Sanguine Bond is still
priced as a bare enchantment.

## A drain by devotion (#6724, S75)

In A 5008 sw of [the lost games](#learning-from-lost-games-3615-round-9-s75)
the last opponent was on 3 and the bot held Gray Merchant of Asphodel
beside Vindictive Vampire: a drain of 4. It recast Syr Konrad and lost.
The drain was declared nowhere, so the kill search counted nothing.
Gray Merchant now declares `DevotionDrain` and
`Config.DevotionDrains` counts it (bot.md [A drain by devotion](bot.md#a-drain-by-devotion-6724-s75)).
The judged position's view was frozen without the declaration, so it was
dropped (owner decision 2026-12-22); `devotion-drain-93bbde3d-1553-s3` is
the same board with today's view of the card, and passes (the pin misses it).
`devotion_drain_test.go` pins the kill, and no kill with Gary's own two
pips at a seat on 3.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-nodevotiondrains` | 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56) | 0 / 0, 72 split |
| against the pin | 1000–1011 | 72 | 42 / 30, 58.3% (46.8–69.0), Elo +58 (−22 to +139) | 8 current, 2 pinned, 26 split |
| strength suite | | 845 positions | 680 (develop `5c2266282` 679 of 844; only the new position changes), the pin 416 | |

The head to head is a mirror: Gray Merchant is in two of table A's
decks, and no game turned on its drain. The change is kept for the
blind-confirmed decision it fixes, with no regression.

A second slice was tried and dropped: going to combat before any
further cast once the attack on board already kills a seat (A 5022 sw,
Craterhoof then three value spells). It missed six judged positions and
one gated one that today's heuristic passes, where the precombat cast
adds to the turn (Olivia's Wrath clearing blockers, Malakir Bloodwitch's
drain, a sacrifice outlet's kill), and the window itself was unclear
blind.

## A creature that changes hands each upkeep (#6924, S75)

From #3615's round 13 lost games: while the bot held Alexios, Deimos of
Kosmos it read it as its own creature, so it neither removed it nor kept
an answer for it, and the next turn Alexios came back at it as an
opponent's growing trampler (E 13001 sw, E 13026 ns, E 13028 sw).
Alexios now declares `control_passes_each_upkeep`, and
`Config.PricePassingControl` prices a removal pick of it as a pick of the
opponent's it becomes (bot.md [A creature that changes hands each
upkeep](bot.md#a-creature-that-changes-hands-each-upkeep-6924-s75)).
`passing_control_test.go` pins it: Beast Within goes at the bot's own 8/8
Alexios before it passes on, and with the price off it does not.
`passing-control-a2297c42-2182-s2` is the E 13001 sw window after Oko's
+1, replayed on develop `2c5df9b77` with decision logs and Alexios's view
carrying the new declaration. Beast Within on Alexios is now the pick
(14.39, where it was 4.42 and passed). It passes, and the pin misses it.
Discard (E 13026 ns, Kindred Dominance discarded) and the hold of an
answer (E 13028 sw) are not changed.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, wide
table E (jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas; the
group-hug deck holds Alexios), the same dump and settings as #6918 above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-nopassingcontrol` | 1000–1015 | 32 | 15 / 14, 51.7% (34.4–68.6), Elo +12 (−112 to +136), 3 stalls | none: 14 split, 2 with a draw |

Within noise. The change is kept for the decision it fixes, with no
regression in the games or the suite.

**The discard half.** `Config.SweepPassingControl` charges a sweep's
removal of a held Alexios to the next opponent, so a wipe that kills it is
no longer read as a dead card. `sweep_passing_test.go` pins it on the
E 13026 ns board (a 12/10 Alexios, Kindred Dominance and Withering Torment
at the cleanup discard): the wipe is kept, and with the switch off it is
discarded. `sweep-passing-alexios-s0` is that board as a hand-built
strength position; it passes, and develop misses it. E 13028 sw (Deadly
Rollick held until Alexios moved on) is the removal half above: with
`PricePassingControl` the instant's pick of a held Alexios is priced as
an opponent's threat.

**Adapt (#6665).** `Config.PriceAdapt` (bot.md, beside outlast).
`adapt_test.go`: Incubation Druid adapts after combat with the mana
spare (4.35), and passes once it has a +1/+1 counter.

Measured on develop `e668d7687` plus the change, 2026-12-18 UTC, the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nosweeppassing` | E (group-hug holds Alexios) | 63000–63011 | 24 | 9 / 7, 56.2% (33.2–76.9), Elo +44, 8 draws at the wall clock | 1 current, 0 other, 11 split |
| head to head, `--baseline heuristic-noadapt` | C and M2 (gruul-counters and otc-desert-bloom hold Incubation Druid) | 62000–62007 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | none: 16 split |
| against the pin | mixed M1–M8 | 64000–64003 | 64 | 44 / 20, 68.8% (56.6–78.8), Elo +137 (+46 to +228); every game the same winner and turn as develop `e668d7687` | 14 current, 2 pinned, 16 split |
| strength suite | | | 1,023 positions | 871 (+1, the new position; no new miss), the pin 451 | |

Table E's draws are both seatings of four deals that ran out the
10-minute per-game wall on a loaded machine, in both seatings alike: a
table E deal (61003) ran out the wall the same way with all four seats at
develop's settings, and seed 63001 played alone ends at turn 21 in four
minutes. Within noise; kept for the decisions it fixes
with no regression in the games or the suite.

## A damage amplifier (#6638, S75)

judged-57d52b68-1157-s2: Purphoros, two Goblins and five mana, Torbran,
Thane of Red Fell beside Fable of the Mirror-Breaker in hand, and the
bot cast Hellrider. Torbran now declares `DamageBonus` (and Fiery
Emancipation, City on Fire, Twinflame Tyrant, Angrath's Marauders and
Gisela, Blade of Goldnight their multipliers), and `Config.DamageAmplifiers`
counts it in combat, the kill search and the cast price (bot.md
[A damage amplifier](bot.md#a-damage-amplifier-6638-s75)). The judged
position's view is frozen without the declaration, so it stays a known
miss; `damage-amplifier-57d52b68-1157-s2` is the same board with
today's view of the card, and passes (the pin misses it).
`damage_bonus_test.go` pins Torbran before the swing as a kill, his
bonus on Purphoros's enter damage, ×3 then +2 with two amplifiers, and
the cast price by the sources he adds to.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, Wilson 95% intervals, no stalls:

| run | tables, seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-noamplifiers` | curated A (Torbran's), mkc and otc precons (Gisela, the Marauders), 1000–1015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 3 / 2, 43 split |
| against the pin, with the change | curated, 1000–1023 | 144 | 85 / 59, 59.0% (50.9–66.7), Elo +63 | 18 / 5 |
| against the pin, without it (`heuristic-noamplifiers`) | curated, 1000–1023 | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 | 18 / 4 |
| strength suite | | 897 positions | 730 (develop 729 of 896; only the new position changes), the pin 422 | |

Three of the 144 games against the pin differ between the two builds;
the one that flipped first diverges at the pinned seat's pick between
two equal rainbow lands, not at a decision of the change.

**Missed kills.** Each game's decision log was scanned at each seat's
first window of its own first main phase: a kill the kill search sees
there (the all-in swing against the best blocks, a ping finish or a
kill line, the change's amplifiers counted), and no opponent dead by
the end of the turn, is a missed kill. On the same 144 games against the
pin: today's heuristic missed 9 with the change and 9 without, 2 and 2
of them in games it lost; the pin missed 26 and 25. Both of the
heuristic's misses in lost games were a sweep cast before a swing that
killed, which #6724's next slice takes on.

## A spell that leaves no blockers (#6610, S75)

judged-c8901cf4-1735-s0: a 10/10 flying Anya facing a seat at 9 behind
three flying chump blockers, with Taunt from the Rampart in hand, and
the bot cast Havoc Eater. Taunt now declares `OpponentsCantBlock`, and
`Config.CantBlockSpells` makes it a piece of the kill search whose
line's attack meets no blockers (bot.md
[A spell that leaves no blockers](bot.md#a-spell-that-leaves-no-blockers-6610-s75)).
The judged position's view is frozen without the declaration, so it
stays a known miss. `cant-block-c8901cf4-1735-s0` is the same board
with today's view of the card. It passes; the pin misses it.
`judged-1689e581-1531-s3`, Taunt then Tectonic Giant's attack trigger,
still misses: an attack trigger's damage is not counted in a swing.

Measured on develop `fc6fbe719` plus #6638's slice and this change,
2026-12-18 UTC, on the precon table that holds Taunt (mkc), seeds
1000–1023, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-nocantblock` | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |
| against the pin | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 2 / 2, 20 split |
| strength suite | 898 positions | 731 (+1, the new position; no other change), the pin 422 | |

The head to head is a mirror: Taunt is in one deck of the table, and no
game turned on it. The change is kept for the judged decision it fixes,
with no regression.

## The swing that kills goes before a sweep (#6724, S75)

The missed-kill scan of [A damage amplifier](#a-damage-amplifier-6638-s75)
found two misses in games today's heuristic lost to the pin. Both were
a sweep cast in the first main phase while the all-in swing already
killed a seat: Wrath of God with three attackers facing a seat at 4 and
no blockers (curated A, seed 1018, first seating), and an overloaded
Vandalblast whose Hangarback Walker left four flying Thopters to block
a swing that had killed a seat at 23 (C 1020, second seating).
`Config.SweepAfterKill` (bot.md
[The swing that kills goes before a sweep](bot.md#the-swing-that-kills-goes-before-a-sweep-6724-s75))
takes the first. The second is a sweep that spares the bot's creatures.
The rule leaves it alone, because the Thopters a dying Hangarback makes
are not modelled. `sweep-after-kill-5b1f250e-1133-s0` is the logged
Wrath of God window. It passes with the change and fails without it.
A first version deferred any sweep. It missed two gated positions,
Olivia's Wrath sparing the Vampires and Austere Command's noncreature
modes, so a sweep is now deferred only when the swing after it kills
fewer seats.

Measured on develop `fc6fbe719` plus #6638's and #6610's slices and this
change, 2026-12-18 UTC, curated tables, seeds 1000–1023, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, Wilson 95% intervals, no stalls:

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-sweepfirst` | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0, 72 split |
| against the pin, with the three slices | 144 | 87 / 57, 60.4% (52.3–68.0), Elo +73 | 19 / 4 |
| against the pin, develop's behaviour (`heuristic-noamplifiers` before the slices) | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 | 18 / 4 |
| strength suite | 899 positions | 732 (+1, the new position; no other change), the pin 422 | |

The head to head is a mirror: no deal between the two builds turned on
the rule. Against the pin, 3 of 144 games differ from develop's
behaviour, and A 1018's first seating, the Wrath of God game, turns
from a loss into a win.

| missed kills, same scan, against the pin | heuristic: all games | heuristic: in games it lost | pin: all games |
|---|---:|---:|---:|
| develop's behaviour | 9 | 2 | 25 |
| with the three slices | 8 | 1 | 27 |

The one left in a lost game is the Vandalblast window.


## The swing that kills goes before development (#6724, S75)

Two turn-order rules around a kill (bot.md
[The swing that kills goes before development](bot.md#the-swing-that-kills-goes-before-development-6724-s75)).
`Config.DevelopAfterKill` keeps a cast that adds nothing to the kill for
the second main phase when the swing already kills a seat (A 5022 sw:
Dryad, Oracle and Circuitous Route after Craterhoof). `Config.LandBeforeKill`
plays the turn's untapped land drop before a kill line's cast. Strength
suite: `judged-1e740b5f-1581-s0`, `judged-3472ab9b-1034-s0` and
`judged-d76071dc-1665-s3` leave `known-misses.txt`, and no position is
lost. `finisher-lethal-090ce76b-1530-s2` now also accepts the Forest
before Craterhoof, which only adds mana. A first draft that deferred any
non-kill cast missed `judged-7e6d0215-1326-s1` (The Ur-Dragon from the
command zone, whose rows the view does not show),
`judged-f7c3a541-1604-s1` (Malakir Bloodwitch's undeclared drain) and the
gated `do-not-sacrifice-the-commander`; the rule now leaves those alone.
`TestKillTurnOrder` fails with either switch off.

Measured on develop `2908e671d`, 2026-12-21 UTC, the mixed tables M1–M8
of #6850, seeds 63000–63007, decks from the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened, lockstep, rotation, Wilson
95% intervals, no stalls:

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-nokillorder` | 128 | 65 / 63, 50.8% (42.2–59.3), Elo +5 | 1 / 0, 63 split |
| against the pin, this change | 128 | 86 / 42, 67.2% (58.7–74.7), Elo +124 | 26 / 4 |
| against the pin, develop | 128 | 86 / 42, 67.2% (58.7–74.7), Elo +124 | 26 / 4 |
| strength suite | 1036 positions | 904 (develop 901), the pin 455 | |

Against the pin every game has develop's winner; 5 end on another turn.

## The bot's own attack pumps in its swing (#6724, S75)

`judged-88b1c169-1161-s3` (round 11, blind): the bot passed its attack
with Goreclaw, Polukranos and a Bristling Hydra against a tapped-out
seat at 10 behind Thalia and a pro-creatures Aurelia. Goreclaw's attack
trigger makes the swing lethal; the bot's own swing never counted it.
`Config.OwnAttackPumps` (bot.md
[The bot's own attack pumps in its swing](bot.md#the-bots-own-attack-pumps-in-its-swing-6724-s75))
counts it, and the position passes.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, Wilson 95% intervals, no stalls. Goreclaw
is the one card declaring an attack pump, and it is on curated table B,
so the head to head runs there; on tables A and C the two builds play
the same games.

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-noownattackpumps`, table B, seeds 1000–1047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| against the pin, table B, seeds 1000–1023, with the change | 48 | 33 / 15, 68.8% (54.7–80.1) | 11 / 2 |
| against the pin, table B, seeds 1000–1023, develop | 48 | 33 / 15, 68.8% (54.7–80.1) | 11 / 2 |
| against the pin, curated, seeds 1000–1023, with the change | 144 | 97 / 47, 67.4% (59.3–74.5), Elo +126 | 31 / 6 |
| strength suite | 1005 positions | 814 (develop 813: the judged window; no other change), the pin 443 | |

Against the pin on table B, 6 of 48 games differ from develop's, all in
the seating where the bot holds Goreclaw, and none changes its winner.
In 3 of them the bot's kill comes a turn earlier.

## Hellrider's pings in the bot's own swing (#6724, S75)

Hellrider deals 1 damage to the player each attacker attacks, before
blocks; `Config.AttackPings` (bot.md
[Hellrider's pings in the bot's own swing](bot.md#hellriders-pings-in-the-bots-own-swing-6724-s75))
counts it in the bot's swing. `attack-pings-1a64776a-1546-s0` is the
logged window from the head to head below: Hellrider's five pings and
the 5 that two blockers cannot stop kill a seat at 7, where the bot
without the pings sent Purphoros at the other opponent. It passes with
the change and fails without it.

`attack-pings-c40a093d-1069-s3` is #6868's own window, re-captured on
develop `2414d1280` (table A, seed 11007, the seating of game 7 of the
round-11 run: `heuristic-pinned,heuristic,heuristic-pinned,heuristic`
with simic-ramp, esper-control, mono-black-aristocrats and
mono-red-aggro, lockstep, `--block-grace 0`). At turn 7, seq 1069,
Hellrider and five Goblins face one blocker at each seat; today's
heuristic sends the swing at Tatyova's seat (`a swing of 6 at a seat
with fewer blockers, 7 through`) and the pin passes.

Measured on develop `11a61a107` plus #6724's attack-pump slice and this
change, 2026-12-18 UTC, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls. Hellrider is in mono-red-aggro alone, on curated
table A, so the runs are there.

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-noattackpings`, table A, seeds 1000–1047 | 96 | 47 / 49, 49.0% (39.2–58.8), Elo −7 | 0 / 1, 47 split |
| against the pin, table A, seeds 1000–1023, with the change | 48 | 34 / 14, 70.8% (56.8–81.8) | 11 / 1 |
| against the pin, table A, seeds 1000–1023, without it | 48 | 34 / 14, the same 48 games | 11 / 1 |
| all four seats on one build, table A, seeds 1000–1015 | 16 | the same 16 games with and without | |
| strength suite | 1006 positions | 815: the new position (814 without it), no other change | |

The one pair the baseline won both ways is the logged window: in its
first seating the bot with the change killed the seat at 7, which was
the other chair of its own build, and the aristocrats seat won from
there. A first version also counted a Hellrider that another seat's
Withering Torment was about to destroy, and pumped with Purphoros for a
kill the pings could not make (table A, seed 1013, turn 8); a source the
stack already removes now pings nothing.

## The commander in the two-turn rock comparison (#6655, S75)

`Config.PlanCommanderEngine` ([bot.md](bot.md), the turn plan's table).
Round 7's judged turn 2–3 windows (#6655) had two misses with one cause:
the two-turn comparison (`rocknow.go`) priced the commander like any
other card, so the order that cast more cheap cards inside the horizon
won.

- `judged-f3bcd77c-332-s1`: Izzet Signet → Firebrand Archer now, then
  Veyran (+6.37), beat Veyran on curve now (+6.16).
- `judged-fb7a692f-166-s3`: Selfless Spirit now, then Arcane Signet →
  Zulaport Cutthroat (+4.56), beat Arcane Signet now, then Teysa on turn
  3 (+4.34).

The commander's price now counts again at half its value in whichever
turn a line casts it, so the turn-of-play discount takes a larger slice
off the order that lands it later. Now Veyran now wins (+8.12 to +7.84),
and so does the Signet then Teysa (+6.11 to +4.56). Both positions pass.
The credit is added after both turns' set searches and the bar, so no
turn's choice of cards changes, only which order wins.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, `boteval strength`, two seatings, rotated, lockstep,
turn budget 60, 2026-12-18 UTC, develop `c5fa6470f` plus the change:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nocommanderengine`, tables A–D | 1000–1015 | 107 | 52 / 55 | 48.6% (39.3–58.0) | −10 (−75 to +56) | 2 / 3 / 48 |
| this change against the pin, curated | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |
| develop against the pin, same deals | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |

The head-to-head run stopped at the session's 30-minute limit after
table D's eleventh game. Tables A–C are complete, and the four games
it was cutting short are left out. It is noise: five deals of 53
turned on the policy. Against the pin it scores exactly what develop
does on the same deals. The change is kept for the two decisions it
fixes, with no regression. The strength suite passes 848 of 1014,
against develop's 846, and no position is lost.

## A survive row that saves nothing (#6789, S75)

`Config.SurviveSavesByThreat` is described in [bot.md](bot.md), beside
`PriceSaveOthers`. Found by #3615's round 11 (lost games on the wide
tables): at wide table D seed 9062 (first seating), turn 6, seat 2 answered
Deadly Rollick on Mondrak, Glory Dominus with an indestructible counter
(Cat and Human sacrificed), then took a second counter for two Myr and 4
life with the keyword already on (+2.16), and Mondrak was exiled anyway.
`judged-02bbdce9-1019-s2` is the second activation, hand-labelled by CR
122.1b (pass). The pin takes the counter; develop passes it since #6810
(`ShieldsStand`: the first counter resolved after the Rollick arrived), and
so does this change, by the keyword already on. The two rules overlap here
only: `ShieldsStand` reads this turn's log, and this change also covers a
keyword the creature had before the threat (a counter from an earlier turn,
a printed indestructible) and an exile sweep, which the unit tests
reproduce.
The first activation, `judged-02bbdce9-1012-s2`, stays a known miss: the
wire does not say Deadly Rollick exiles.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-fullsurvive`, tables A–E | 1000–1015 | 160 | 79 / 79, 50.0% (42.3–57.7), Elo +0, 2 draws | none: 79 split, 1 with a draw |
| `boteval strength --tables wide` against the pin, this change | 1000–1015 | 64 | 34 / 28, 54.8% (42.5–66.6), Elo +34 (−52 to +120), 2 draws | 7 / 4 |
| the same, develop `98c3df32e` | 1000–1015 | 64 | 34 / 28, identical | 7 / 4 |

An exact mirror in both runs: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes. The suite gains the
new position and changes nothing else (develop `1c531734b`: 671 of 833,
this change 672 of 834, the pin 414 both).

## Own counters and shields where they add (#6895, S75)

`Config.PriceOwnPickGain` (`own_pick_gain.go`). Found by #3615's round-11
judged study: a trigger's pick among the bot's own creatures was priced
flat, so the first creature listed won. Summon: Ixion's last +1/+1
counters went on Ixion as chapter III resolved (`judged-3a8dc282-873-s3`),
Earthbender Ascension's counter on a 24/24 trampling Mountain over a 3/3 Ape
(`judged-84ffaaad-2469-s1`), Singer of Swift Rivers' shield counter on an
animated Forest over Hakbal (`judged-96678cbd-766-s3`). Each candidate is
now priced by what the effect adds to it, as a tiebreak under
`OwnPermanentTarget`: nothing on a Saga creature whose lore has reached its
last chapter (CR 704.5s), for a keyword grant it already has, or for growth
on a creature whose power already meets every opponent's life; a shield,
indestructible or hexproof by what losing the creature costs
(`sacrificeLoss`, the commander's recast included); otherwise its body. The
same gain is the tiebreak of a Beneficial pick. Wording that moves, kills or
fights with the pick is left alone. The three positions pass
(`TestOwnPickGoesWhereItAdds`).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls:

| measurement | base | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-flatownpicks`, tables A–E | develop `49a28e9e7` + #6904 | 1000–1015 | 160 | 79 / 81, 49.4% (41.7–57.0), Elo −4 | 0 / 1, 79 split |
| `boteval strength` against the pin, curated | develop `1b2cd33d4` + this change | 1000–1011 | 72 | 50 / 22, 69.4% (58.0–78.9), Elo +143 | 16 / 2, 18 split |
| strength suite | | | 1004 positions | 805 (+3, the three positions; no new miss), the pin 443 | |

The head to head is a mirror within noise: one deal of 80 turned on the
policy. It is kept for the clearly wrong decision it removes.

## Own-side untaps and pumps, divided damage and a lethal hit by life (#6715, #6763, #6771, S75)

Five more of the judged study's target misses (#3615 rounds 10–12),
each a decision the blind judge called wrong:

- **Untaps and pumps aimed at opponents (#6715).** Ms. Bumbleflower's
  "+1/+1 counter on target creature" went on an opponent's Evercoat
  Ursine and Combat Calligrapher, and Kiora, Behemoth Beckoner's −1,
  Tyvar's +1, both Tezzerets' untaps and Arbor Elf untapped opponents'
  permanents (61 of 62 Kiora picks in round 12's mixed-deck data), each
  priced as a removal target. Their creature or permanent clause is now
  declared `Beneficial`, so #6572's and #6784's prices give the pick to
  the bot's own side. The three frozen Bumbleflower positions carry the
  new wire field.
- **Summoner's Sending exiled its own graveyard creature (#6763).** Its
  trigger now declares `Exiles` for its pick, so #4559's
  `graveyardExileValue` charges the bot's own card as a loss instead of
  pricing it as recursion.
- **Polukranos' X of 1 at Sun Titan (#6763).** A divided damage prompt
  with one pick carries no distribution; its one target now takes the
  whole total, so #6626's `dividedDamageValue` prices the 1/1 it kills
  above the Titan it doesn't.
- **Ureni's 6 at 2 life went at a Lyra (#6771).** Adeline, a 9/4
  commander, was priced at #2679's commander cap because only commander
  damage counted as a lethal next hit. `Config.LethalHitByLife`
  (`removal_threat.go`) counts a commander whose combat power reaches the
  bot's life total too (CR 704.5a). Off in `BaselineConfig` and as the
  arena's `heuristic-nolifelethal`.

`TestKioraDoesNotUntapAnOpponentsCreature`,
`TestADividedPointGoesWhereItKills` and
`TestACommanderWhoseHitKillsByLifeIsNotCapped` pin them.

**Suite.** Four known misses pass: `judged-41b97135-1143-s3`,
`judged-d1e42e71-921-s3`, `judged-ad052ef7-1057-s2` and
`judged-28080870-963-s3`. `judged-d5b862da-1836-s1` no longer
pumps the opponent's flier (it takes the bot's own Kalonian Hydra; the
expert wanted flying's lethal poison), and `judged-031e12fe-1316-s2` no
longer exiles its own card (the token's counter for a mana value 4 card
is not priced). No position newly misses.

| run | tables | seeds | games | result | deals won both seatings (this / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nolifelethal` | curated (A–C) | 1000–1015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 | 1 / 0 / 47 |
| against the pin, this change | mixed M1–M8 | 1000–1007 | 128 | 70 / 58, 54.7% (46.1–63.0), Elo +33 | 13 / 7 / 44 |
| against the pin, develop `00859611a`, same deals | mixed M1–M8 | 1000–1007 | 128 | 70 / 58, 54.7% (46.1–63.0), Elo +33 | 13 / 7 / 44 |

The mixed tables are #3615 round 12's M1–M8 (each a precon, an aggro, a
combo or aristocrats and a control deck), passed to `boteval strength
--tables` as explicit lineups. Against the pin the change flipped two
games (one lost on M2, one won on M6) and left the total as develop's. The
windows are rare, so the games cannot tell; the change is kept for the
judged decisions it fixes, with no regression in games or the suite
(853 of 1014 on develop `f71009f5b` plus this change; develop passes
849).

## Instant-speed interaction (#6596, S75)

Round 3's instant-speed pass. All runs: develop `ad5fc7925`, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
2026-12-14 UTC.

**The finding.** 30 all-heuristic games with decision logs, `boteval
arena --seats heuristic ×4 --rotate --lockstep --block-grace 0`, 10 on
each curated table (seeds 9100–9109, 9200–9209, 9300–9309). Counted from
the Layer B windows: an applied cast of an instant from hand whose every
pick is an opposing creature and whose purpose declares `remove`, damage
or an exile.

| | develop | `HoldInstantRemoval` on |
|---|---:|---:|
| instant creature removal cast | 157 | 125 |
| in the bot's own first main phase, empty stack | 87 | 45 |
| on an opponent's turn | 18 (11.5%, 7.4–17.4) | 42 (33.6%, 25.9–42.3) |
| of those, in response to something on the stack | 4 | 36 |
| of those, in an end step with an empty stack | 4 | 6 |

Fact or Fiction was offered in 64 windows and Teferi's Protection in 31
on develop, every one of them on the bot's own turn; with the hold the
counts are 52 and 74, still all on its own turn. Fact or Fiction prices
1.20 (no declared draw), below every development cast, so the seat taps
out around it. The hold does not change that.

**`HoldInstantRemoval` (kept).** The rule is in
[bot.md](bot.md#instant-removal-waits-for-an-opponents-turn-6596-s75).
In each of the 45 own-main-phase casts that remain, removing the pick
gains `cant_block.go`'s swing more than `PassThreshold`: the hold lets
removal that opens the attack go. A first version released the hold whenever the pick
could block any creature of the bot's; that kept 62 of them, because
nearly every untapped creature can block something.

| Measure | Games | Result |
|---|---:|---|
| head to head against `heuristic-noholdremoval`, seeds 1000–1023 | 144 | 75 / 68, 52.4% (44.3–60.5), Elo +17; one stall |
| the same, seeds 2000–2023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 |
| both batches | 288 | 148 / 139, 51.6% (45.8–57.3) |
| against `heuristic-pinned` (`7f9090ce8`), seeds 1000–1023 | 144 | 83 / 61, 57.6% (49.5–65.4), Elo +53 |
| develop alone against the pin, the same deals | 144 | 72 / 72, 50.0% (41.9–58.1); deal pairs won both ways 11 and 11, against 18 and 7 with the hold |

The stall (seeds 1000–1023, table C, seed 1023, the current side in
chairs 0 and 2) replays in `boteval arena --seats
heuristic,heuristic-noholdremoval,heuristic,heuristic-noholdremoval
--seed 1020 --games 4 --rotate --lockstep`: at turn 12's end step a
seat's Layer A pass is not applied while the other live seat's "Crew 2:
stop here" choice is pending. No removal decision is involved. The
strength suite is unchanged: 226 of 243, the pin 202, no new miss.
`heuristic-noholdremoval` seats today's heuristic without the hold.
Reports and decision logs stayed on the cloud machine.

## Choice prompts: kills, Food and a death draw (#6901, S75)

Found by #3615's round-11 judged study: three choice prompts answered by
the first option.

- `Config.DamageByKills` (`damage_kills.go`): a combat damage division of
  the bot's attacker (CR 510.1c) is priced by the blockers it gives lethal
  damage, each at its removal price, an anthem lord ("Other Vampires you
  control get +1/+1") with the bonus it gives its controller's creatures of
  that type. Five damage now kills Legion Lieutenant, not a Vampire token
  (`judged-84351bed-1779-s1`).
- `Config.FoodByLife` (`food_treasure.go`): "a Food or a Treasure" weighs 3
  life at `MarginalLife` against one mana, a mana source's worth while the
  hand or command zone holds a card the bot's sources cannot cast yet, half
  that otherwise. At 8 life under Sheoldred with mana to spare the bot
  takes the Food (`judged-2b2f7add-2178-s0`).
- `Config.SacrificeDiesCredit` (`sacrifice_dies.go`): a sacrificed creature
  with a dies row costs its body less what the row pays (Solemn
  Simulacrum's draw at the Hand weight), and a land costs a mana source more
  while a card in hand or the command zone waits on mana. Korvold eats
  Solemn, not a Mountain, with Ureni (8) in hand and The Ur-Dragon (9) in the
  command zone on seven lands (`judged-ad052ef7-1306-s1`).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `1b2cd33d4` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatchoices`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 52 / 20, 72.2% (61.0–81.2), Elo +166 | 17 / 1, 18 split |
| strength suite | | 1004 positions | 805 (+3; no new miss), the pin 443 | |

An exact mirror head to head. It is kept for the clearly wrong decisions it
removes.

## An idle rock past a move that waits for the end step (#6754, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, seeds 13000 upward on the curated, wide and precon tables,
decks from the `work/s82-cards` dump): a mana rock left in hand at the end
of the bot's own turn with mana open came up 15.9 times per 100 games. In
13 of the first 20 such windows `idleRock` was vetoed by a move it never
makes in main phase 2, an instant or an instant-speed activation that waits
for the end step (Syr Konrad's mill, Trostani's populate, Consider, Raise
the Alarm), and neither happened. `Config.IdleRockPastWaits`
(`idle_rock_waits.go`) lets such a move keep only its mana. The strength
positions `idle-rock-3be38077-1794-s0` (A 13017 round 9) and
`idle-rock-5e0604bc-1527-s2` (D 13330 round 11) pin it.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-rockvetoed` | 1000–1015 | 160 | 80 / 78, 50.6% (42.9–58.3), Elo +4 (−50 to +58), 2 draws | 2 current, 1 other, 76 split, 1 with a draw |
| `boteval strength --seeds 16`, against the pin | 1000–1015 | 96 | 58 / 38, 60.4% (50.4–69.6), Elo +73 (+3 to +144) | 13 current, 3 pinned, 32 split |

The head to head is inside the noise. Against the pin it scores the same 86 / 58 as develop
on the same deals. The change is kept for the decision
it fixes, with no regression in the games or the suite: 667 of 831 on
develop `92e2f6c21` with the two new positions (665 without the change,
both misses), the pin 414.

## A card tax, life in a question and an Oblivion Ring on the stack (#6713, #6771, S75)

Three judged misses (#3615 rounds 11–12) and one lost-game window:

- **Mystic Remora's {4} (#6713).** The caster paid {4} in its own main
  phase so an opponent would not draw one card, twice
  (`judged-aca8c89e-1875-s1`, `judged-ebe19919-1252-s0`). With
  `Config.TaxManaPerCard` (2, `tax.go`), an opponent's tax whose source
  declares only draws (no token) is declined when it costs more than two
  mana a card. Rhystic Study's {1} is still paid, and a tax that would
  strand the turn plan is still weighed by ADR 0136's amendment first.
- **Ripples of Undeath at 4 life (#6713).** "Pay {1} and 3 life" carries
  only the {1} on the wire; the life rides the question. With
  `Config.ReadPromptLife` the question's "and N life" takes the
  Phyrexian life floor, so 3 life at 4 is declined
  (`judged-c9558cf3-1254-s3`) and at 30 paid.
- **Path to Exile at a permanent an Oblivion Ring trigger already takes
  (#6771, B 11026 R5).** `stack_doom.go` read spells and activations
  only. It now reads a triggered stack item's declared purpose from its
  source's triggered row (the row whose label the item's ends with, or
  the only one that declares targets or removal): a declared damage
  entry, or a plain pick of a row that declares `remove`. Oblivion
  Ring's trigger now declares `remove` by exile.

Both prices are off in `BaselineConfig` and as the arena's
`heuristic-nocardtax`. `TestARemoraTaxIsDeclinedAndAStudyTaxPaid`,
`TestRipplesOfUndeathsLifeIsRead` and
`TestNoPathAtAPermanentAnOblivionRingTriggerTakes` pin them;
`TestNoPongifyAtACreatureAshesToAshesTakes` pins #6771's other stack
window, which #6842's removal declaration on Ashes to Ashes already
fixed.

**Suite.** The three positions above pass; none newly misses.

| run | tables | seeds | games | result | deals won both seatings (this / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nocardtax` | curated (A–C) | 1000–1015 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0 / 48 |
| head to head, `--baseline heuristic-nocardtax` | wide (D, E) | 1000–1011 | 48 | 23 / 21, 4 draws, 52.3% (37.9–66.2), Elo +16 | 0 / 0 / 21, 3 with a draw |
| against the pin, this change | mixed M1–M8 | 1000–1007 | 128 | 73 / 55, 57.0% (48.4–65.3), Elo +49 | 15 / 6 / 43 |
| against the pin, develop `00859611a`, same deals | mixed M1–M8 | 1000–1007 | 128 | 70 / 58, 54.7% (46.1–63.0), Elo +33 | 13 / 7 / 44 |

The curated decks hold no Remora or Ripples, so the head to head there is
an exact mirror. Against the pin the change won three more games than
develop on the same deals, on M4 (izzet-spellslinger) and M5
(dimir-ninjas, azorius-counters), inside the interval; it is kept for the
judged decisions it fixes, with no regression in games or the suite (866
of 1021 on develop `bc05c8cfc` plus this change; develop passes 863).

## Mana held up for an instant (#6596, S75)

Round 4's pass on planning mana across the turn cycle: `Config.HoldUpMana`
and `Config.PriceShieldSaves`, described in
[bot.md](bot.md#mana-held-up-for-an-instant-6596-s75). All runs: develop
`43f689f79`, the dump from `work/s82-cards` with its 35 `reversible_card`
printings flattened, 2026-12-15 UTC. `heuristic-noholdup` is today's
heuristic with both off.

**Where the cards are cast.** The same 30 all-heuristic games with
decision logs, `boteval arena --rotate --lockstep --block-grace 0`, 10 on
each curated table (seeds 9100–9109, 9200–9209, 9300–9309), once with
four `heuristic` seats and once with four `heuristic-noholdup`. Windows
are those offering the cast; casts are applied ones.

| card | windows offered, own turn / opponents' | casts with `heuristic` | windows, `heuristic-noholdup` | casts with `heuristic-noholdup` |
|---|---|---|---|---|
| Teferi's Protection | 102 / 64 | 1, an opponent's declare-blockers step against lethal trample damage | 61 / 0 | 2, in its own first main phase with nothing to save |
| Flawless Maneuver | 174 / 68 | 2, each in response to removal on the stack | 24 / 0 | 3, in its own first main phase with nothing to save |
| Fact or Fiction | 62 / 0 | 1, own main phase | 101 / 3 | 2, own main phase |
| Pull from Tomorrow | 114 / 4 | 7 | 111 / 4 | 7 |
| Counterspell, Mana Drain | 124 / 13 | 11, all on an opponent's turn | 145 / 15 | 11, two on its own turn |

The main phase held mana up 14 times in the 30 games: 10 for Teferi's
Protection, at 3 to 7 life against an opponent who could attack for that
much, and 4 for An Offer You Can't Refuse's one mana beside the cast the
window made anyway. Each run had one stall, seed 9308 on table C, in both
builds: the known lockstep stall where a seat's Layer A pass is not
applied while another seat's "Crew 2: stop here" choice is pending (see
[Instant-speed interaction](#instant-speed-interaction-6596-s75)). One
such window is in the strength suite, gated:
`shield-lethal-d1668c55-1362-s0`, Teferi's Protection at seven life
against Goreclaw and Wolfbriar Elemental trampling past two chump
blockers (the pin passes). The judged position `judged-ea33c0b2-659-s3`
(the free Flawless Maneuver fired at sorcery speed) now passes.

Fact or Fiction is still cast in few of the games it is offered in (#6593):
its four mana are held only beside a counterspell, as the reserve for
both, and a draw alone is worth the same at the end step as now, so the
plan keeps choosing the development that outprices it.

| Measure | Games | Result |
|---|---:|---|
| head to head against `heuristic-noholdup`, seeds 1000–1023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5; deal pairs won both ways 2 and 3, 67 split |
| the same, seeds 2000–2023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5; pairs 3 and 2, 67 split |
| both batches | 288 | 144 / 144, 50.0% (44.3–55.7) |
| `HoldUpMana` alone (against today's heuristic with only it off), seeds 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0; pairs 2 and 2 |
| against `heuristic-pinned` (`7f9090ce8`), seeds 1000–1023 | 144 | 81 / 63, 56.2% (48.1–64.1), Elo +44; pairs 15 and 6 |
| develop alone against the pin, the same deals | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39; pairs 15 and 7 |

Intervals are Wilson 95% over decided games; no head-to-head run stalled.
The games cannot tell the change from noise, where #6596's flat
`KeepAnswerBar` measured Elo −14 on the first batch's deals: the reserve
is weighed against what it costs, so it rarely holds, and a shield decides
a game only when a wipe or a lethal attack comes while it is held. It is
kept for the decisions it fixes: a shield is no longer cast for nothing,
and it is cast against a lethal attack. The strength suite is 277 of 310,
the pin 214.

## A planeswalker near its ultimate, and no focus bonus for a tax (#6897, S75)

`Config.AttackUltimates` and `Config.UntaxedFocus` (`attack_ultimate.go`).
Found by #3615's round-11 judged study. Lord Windgrace two turns from its
−11 board wipe was left to the race and attrition plans, which price seats
only: vigilant Atraxa went at a player through Propaganda
(`judged-618ddef7-1033-s0`), and Evolution Sage at Windgrace's controller
(`judged-b21546e3-2424-s2`). An attack that puts the ultimate of a
planeswalker within two turns of it back by at least a turn (the ultimate
being a loyalty cost larger than the walker enters with, CR 306.5b) is now
taken before those plans when its walker price plus the walker's worth
again clears the pass bar, and an attack a plan sends at that walker's
controller goes at the walker instead: the same creatures can block either.
Tireless Provisioner paid {2}{2} into Ghostly Prison and Sphere of Safety
because the focus seat was behind them (`judged-b21546e3-1604-s1`); the
focus bonus no longer goes to a taxed attack when the same attacker has an
untaxed seat to hit.

Left on #6897: the three windows that pick a seat by life or threat
(`judged-cad8f2fb-2679-s0`, a seat at 104 over one at 11;
`judged-9e8d50de-1264-s1`, Nelly Borca's draw; `judged-88b1c169-895-s3`,
Ghalta into a 15/10 Adeline that trades).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `1b2cd33d4` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatdefenders`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 51 / 21, 70.8% (59.5–80.1), Elo +154 | 17 / 2, 17 split |
| strength suite | | 1004 positions | 805 (+3; no new miss), the pin 443 | |

An exact mirror head to head. It is kept for the clearly wrong decisions it
removes.

## Elspeth's −3 and power 4 (#6788, S75)

`Config.PricePowerSweeps` and the `creatures_power_4_or_greater` sweep
class are described in [bot.md](bot.md) ("Elspeth's −3 destroys only power
4 or more"). Found by #3615's round 11 (lost games on the wide tables): at
wide table D seed 9021 (first seating), turn 6, seat 1 took Elspeth, Sun's
Champion's −3 with nothing of power 4 on the board, and the blind judge
called the +1. `judged-fe738e35-926-s1` is that window, with the −3's
purpose as the catalog now declares it (develop and the pin pass it too: an
unknown class matches nothing). `TestPowerSweepWithNothingToHitIsNotUsed`
reproduces the old declaration's pick.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nopowersweeps`, tables A–E | 1000–1015 | 160 | 77 / 81, 48.7% (41.1–56.5), Elo −9 (−63 to +45), 2 draws | 0 / 2, 77 split |
| `boteval strength --tables wide` against the pin, this change | 1000–1015 | 64 | 35 / 27, 56.5% (44.1–68.1), Elo +45 (−41 to +131), 2 draws | 7 / 4 |
| the same, develop `98c3df32e` | 1000–1015 | 64 | 34 / 28, 54.8% (42.5–66.6), Elo +34 (−52 to +120), 2 draws | 7 / 4 |

The games cannot tell it from noise: Elspeth is in five decks
(esper-control, mono-white-weenie, orzhov-aristocrats, selesnya-tokens and
atraxa-superfriends), and the −3 is a few windows a game. Against
the pin one deal on table E moved, toward the change. It is kept for the
decision it fixes. The suite is 625 of 743 with the new position, the pin
399 (develop 624 of 742, 398).

## A one-shot permanent's cast (#6666, S75)

`Config.PriceOneShotCasts` is described in [bot.md](bot.md) (under mana
sources). Found by #3615's round 7 never-cast sweep: Lotus Petal cast in
2 of 17 seat-games, Lion's Eye Diamond 0 of 12. `TestOneShotCastIsNotChargedItsCard`
fails with the switch off. No strength table holds Lotus Petal or Lion's
Eye Diamond, so the games measure only that nothing else moves: head to
head against `heuristic-nooneshotcasts` on the dsc table (three decks
with Wayfarer's Bauble, already cast in almost every seat-game), seeds
32000–32015, 32 games, 16 / 16, every deal pair split. The suite is
unchanged, 748 of 914 (develop `633c0de8c` the same).
## A loot after the cast, and Teferi's phase-out (#6788, S75)

`Config.CastBeforeLoot`, `TargetPurpose.PhasesOut` and
`Config.PricePhaseOut` are described in [bot.md](bot.md) ("A loot after
the cast, and a phase-out is not removal"). Found by #3615's round 11 (lost
games on the wide tables): at wide table E seed 9025 (first seating),
turn 7, Lord Windgrace's +2 discarded the castable Mossborn Hydra
(`judged-25159b46-1192-s1`), and at seed 9014 (second seating), turn 6,
Teferi, Master of Time on 3 loyalty died to its −3 to phase a creature out
for a turn (`judged-dc5224ba-1038-s3`). Both positions pass and leave
known-misses; the suite's frozen views carry the −3's declaration
(additive). `TestLootWaitsForTheCastItWouldDiscard`,
`TestLootWithOtherFodderIsUnchanged` and
`TestPhaseOutThatKillsTheWalkerIsNotUsed` reproduce the old picks.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-walkermisuse`, wide table E | 1000–1031 | 64 | 28 / 32, 46.7% (34.6–59.1), Elo −23 (−110 to +64), 4 draws | 3 / 5, 24 split |
| `boteval strength` against the pin, table E, this change | 1000–1015 | 32 | 18 / 14, 56.2% (39.3–71.8), Elo +44 (−75 to +163) | 4 / 2 |
| the same deals, develop `fc6fbe719` | 1000–1015 | 32 | 20 / 12, 62.5% (45.3–77.1), Elo +89 (−33 to +211) | 5 / 1 |

Table D holds neither walker, and an earlier run there was an exact mirror
(32 of 32 deal pairs split). Table E's games cannot tell the change from
noise: Windgrace is jund-landfall's commander and Teferi one of
atraxa-superfriends' walkers, and the two decisions are a few windows a
game. It is kept for the decisions it fixes. The suite is 733 of 897 on
develop `6558dff72` with the change, the pin 422 (develop 731).

## Copies of the bot's own spells and abilities (#6758, #6667, S75)

`TargetPurpose.Copies` and `Config.PriceCopies` are described in
[bot.md](bot.md) ("A copy of a spell or an ability"). Found by #3615's
round 7 never-cast sweep (Strionic Resonator, 0 of 18 seat-games) and
round 11's precon tables (Stella Lee, 0 of 26). `copy-own-79031328-1037-s3`
is a window from `otc-quick-draw` (seed 30000, seat 3, turn 6): Stella's
copy of the seat's own Epic Experiment, priced −6.4 on develop.
`TestCopyOfItsOwnSpellIsNotACounter` and
`TestCopyOfItsOwnTriggerIsPricedByItsPurpose` (Strionic Resonator copying
Mulldrifter's enters draw) fail with the switch off.

Use counts, all-heuristic arena on the otc table (16 games, seeds
30000–30015, lockstep, rotation), develop `fc6fbe719` against the change:

| card, action | develop: seat-games offered / used (windows, taken) | this change |
|---|---|---|
| Stella Lee, activate (copy) | 6 / 0 (49, 0) | 6 / 6 (10, 10) |
| Reverberate, cast | 3 / 3 | 3 / 3 |

On the lcc table Strionic Resonator's copy stays unused (0 of 3
seat-games): its deck's triggers are Pantlaza's "discover X", which
declares no purpose.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nocopies`, otc table | 30000–30015 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22 (−97 to +140) | 1 / 0, 15 split |
| `boteval strength` against the pin, otc table, this change | 30000–30015 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66 | 7 / 4 |
| the same deals, develop `fc6fbe719` | 30000–30015 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66 | 6 / 3 |

Noise in games; kept for the decision it fixes. The suite is 732 of 898 on
develop `6558dff72` with the change, the pin 422 (develop 731 of 897).

## A ward it cannot pay, and a goad by the body (#6896, S75)

`Config.PriceUnpaidWard` (`ward_targets.go`). Found by #3615's round-11
judged study (`judged-9e8d50de-1102-s3`): Nelly Borca's suspect went at
Watcher of Hours (ward {3}) with every land tapped. Ward counters the
ability unless its cost is paid (CR 702.21a), so a pick of an opponent's
permanent whose ward the bot cannot pay now (mana against its untapped
sources and pool, "Pay N life" against its life, a discard against its
hand) is priced as no pick. A cost the reader does not know is taken as
payable. With the Watcher out the bot then took a summoning-sick 1/3, since
a suspect or goad was priced as removal (a tapped creature discounted, a
commander "coming back"); a suspect or goad is now priced by the whole
untapped body it turns away, so it goes at Morska, heuristic0's commander.
The switch also passes `judged-43361acf-1072-s0` (Rhino Warrior, filed
under #6724).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `1b2cd33d4` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-ignoreward`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 51 / 21, 70.8% (59.5–80.1), Elo +154 | 17 / 2, 17 split |
| strength suite | | 1004 positions | 804 (+2; no new miss), the pin 443 | |

An exact mirror head to head: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes.

## Held removal and the stack (#6691, S75)

`Config.HoldRemovalThroughStack` is described in
[bot.md](bot.md#held-removal-and-the-stack-6691-s75). Found by #3615's round-9
pass on when the heuristic passes priority and when it acts: 48 all-heuristic
four-seat games with decision logs on develop `800e46342` (curated tables A,
B and C, 10 games each, seeds 12000, 12100, 12200; wide tables D and E,
seeds 12300 (10 games) and 12400 (8); `--rotate --lockstep --block-grace 0`;
decks from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened), 2026-12-17 UTC.

Re-deciding every logged window with the release limited to an opponent's
item that targets the removal's pick changes 80 decisions: 69 casts become
holds, 11 pick something else (Counterspell at Syr Konrad over Path to Exile
at Wurmcoil Engine, Chaos Warp at Sylvan Library over Emeria Angel). No
stack item in the 80 targeted the pick. Examples of the casts held: Go for
the Throat in response to a Myriad Landscape search, Swords to Plowshares
and Incinerate at Mulldrifter in response to its own draw trigger, Mortify
at Tireless Tracker in response to Falkenrath Noble's cast.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-removalonstack`, curated | 1000–1031 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 (−53 to +45) | 6 / 7, 83 split |
| `boteval strength` against the pin, curated, with this change and #6692 | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106) | 17 / 7 |

Both runs used develop `800e46342` with this change and #6692 (a mana sink
waits for the stack); the head to head differs only in this switch. By table
it is −22 (A), −11 (B), +22 (C). The games cannot tell it from noise; it is
kept for the casts it stops, with no regression. The strength suite gains four
`stack-hold-*` positions (gated): today's heuristic passes all four and the
pin none, and no other position changes (546 of 660 on develop
`cf40c656b`, from 542 of 656). The opening-roll pin's seed 107 keeps its 519
moves; one Lightning Bolt moves from a response to the end step.

## A stacked activation (#6750, S75)

From the round-11 self-play scan: 320 all-heuristic four-seat games on
develop `98c3df32e`, seeds 13000 upward on the curated, wide and precon
tables (40 games each), `--rotate --lockstep --block-grace 0`, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Priority comes back after each activation with the same pick at
the same price, so the bot stacked one activation on another: Scavenging
Ooze's exile at one Cathar Commando 27 times in one upkeep (B 13101 round
7), at one Emeria Angel 21 times the next round, and four Walking Ballista
pings at one 2/1 (C 13200 round 7). `Config.AbilitiesOnStack`
(`own_stack.go`) prices a graveyard exile at a card the bot's own stack
item already targets at nothing, and lets the stack-doom read count a
pending activation's declared damage or exile. A later commit prices an
activation identical to one of the bot's own still on the stack below a
pass when a second resolution adds nothing (Zacama's destroy at one
Thassa four times, G 13611 round 7; Phyrexian Reclamation at one card
five times, H 13729 round 13). The strength positions
`restack-2a08d77e-1076-s1` and `restack-d208a937-1250-s3` pin both;
`own_stack_test.go` has the unit tests.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, the same
dump, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-restack` | 1000–1015 | 160 | 79 / 79, 50.0% (42.3–57.7), Elo +0, 2 draws | none: 79 split, 1 with a draw |
| `boteval strength --seeds 16`, against the pin | 1000–1015 | 96 | 57 / 39, 59.4% (49.4–68.7), Elo +66 (−4 to +136) | 12 current, 3 pinned, 33 split |
| head to head with the identical-activation commit, `boteval strength --tables precon --baseline heuristic-restack` (six precon tables) | 1000–1007 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | none: 48 split |

The head to head is an exact mirror: neither card stacked an activation on
these deals. The change is kept for the decision it fixes, with no
regression in the games or the suite: 667 of 831 on develop `92e2f6c21`
with the two new positions (665 without the change, both misses), the
pin 414.

## Held removal and the attack it opens (#6719, S75)

Two of #6719's blind-confirmed windows from [the lost
games](#learning-from-lost-games-3615-round-9-s75) are fixed (bot.md
[Held removal and the attack it opens](bot.md#held-removal-and-the-attack-it-opens-6719-s75)):
B 5015 sw and C 5000 sw, Cyclonic Rift at sorcery speed, released by an
attack worth two damage. `judged-3ddf5815-1531-s3` (Beast Within held)
passes with them. The third, A 5016 sw (Reclamation Sage's destroy at
Purphoros), was fixed by #6774. `removal_threat_test.go` pins the rule,
with the logged pick under the switch off. The arena pin
(`opening_roll_pin_test.go`) is re-pinned by hand: in seeds 31 and 107 a
Lightning Bolt at a 2/2 Commander Bear that only opened a two-damage
swing is now held. Since #6767 one more #6719 window passes:
`judged-b172030a-1356-s1` (Path to Exile kept for the Avenger), and since
round 11's wide-table positions (#6807) `judged-2f33cc4d-785-s2` (Path
held at instant speed rather than fired at Beast Whisperer).

Measured on develop `92e2f6c21` plus the change, 2026-12-17 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-chipopenings` | 1000–1047 | 288 | 142 / 146, 49.3% (43.6–55.1), Elo −5 (−45 to +35) | 19 current, 21 baseline, 104 split |
| against the pin | 1000–1011 | 72 | 45 / 27, 62.5% (51.0–72.8), Elo +89 (+7 to +171) | 11 current, 2 pinned, 23 split |
| develop against the pin, the same deals | 1000–1011 | 72 | 41 / 31, 56.9% (45.4–67.7), Elo +49 (−32 to +129) | 7 current, 2 pinned, 27 split |
| strength suite | | 844 positions | 683 (develop `5c2266282` 679), the pin 416 | |

The head to head is noise. The change is kept for the windows it fixes,
with no new miss in the suite.

## A mana sink and the stack (#6692, S75)

`Config.SinkWaitsForStack` is described in [bot.md](bot.md) ("A mana sink
waits for the stack"). Found by #3615's round-9 pass on priority windows,
the 48 decision-logged games of [Held removal and the
stack](#held-removal-and-the-stack-6691-s75) (develop `800e46342`, seeds
12000–12409), 2026-12-17 UTC.

Re-deciding every logged window with an untargeted sink held while the stack
is not empty changes 14 decisions, each a sink turned into a pass: Mirror
Entity's {X} with the bot's own Wild Slash, Sword of Hearth and Home, Danitha
or Akroma's Will on the stack in the middle of a turn plan (4), Mirror Entity
and Polukranos's monstrosity in the bot's draw step in response to an
opponent's Smothering Tithe trigger (4), Bristly Bill's doubling with Bill's
own landfall counter still on the stack (4), Purphoros's pump after blocks
with a trigger on the stack (1), and one more Mirror Entity in the draw step.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-sinkonstack`, curated | 1000–1031 | 192 | 97 / 95, 50.5% (43.5–57.5), Elo +4 (−45 to +53) | 1 / 0, 95 split |
| `boteval strength` against the pin, curated, with this change and #6691 | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106) | 17 / 7 |

Both runs used develop `800e46342` with this change and #6691; the head to
head differs only in this switch. The games cannot tell it from noise: only
table B and C decks hold the sinks it touches. It is kept for the decisions it
fixes. The strength suite gains four `sink-on-stack-*` positions (gated):
today's heuristic passes all four and the pin one, and no other position
changes.

## Priority windows, judged (#3615 round 9, S75)

Round 9's judged set asks when the heuristic passes priority and when it
acts. 48 all-heuristic four-seat games with decision logs on develop
`800e46342` (curated tables A–C, seeds 12000, 12100, 12200, 10 games each;
wide tables D and E, seeds 12300 (10) and 12400 (8); `--rotate --lockstep
--block-grace 0`; decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened). 80 windows were sampled, at most one
per game, seat and turn, from windows that offered a cast or an activation
priced above 0.5 besides passing: the bot's own main phase with an instant
answer in hand (16), a response to an opponent's stack item (20), the end
step before the bot's turn (10) and another opponent's end step (5), combat
steps (10), its upkeep and draw step (5), its own item on the stack (8), and
an opponent's other windows (6). Two blind passes judged them on the sheet of
[Judged positions](#judged-positions-3615-s75) with the oracle text of every
visible card, never the bot's pick: 61 judged, 14 arguable, 5 trivial.

| kind | judged | heuristic (with #6691, #6692) | heuristic-pinned |
|---|---:|---:|---:|
| main phase with an answer in hand | 9 | 7 | 5 |
| response to an opponent's item | 15 | 12 | 6 |
| end step before the bot's turn | 6 | 5 | 4 |
| another opponent's end step | 4 | 3 | 1 |
| combat steps | 9 | 9 | 2 |
| upkeep and draw step | 4 | 4 | 4 |
| its own item on the stack | 7 | 5 | 1 |
| an opponent's other windows | 6 | 6 | 1 |
| **all** | **60** | **51 (85%, 74–92)** | **24 (40%, 29–53)** |

Develop `800e46342`'s logged picks agreed on 50 of the 61 judged. One window,
Incinerate at Mulldrifter in response to its own draw trigger, is the
strength position `stack-hold-12d7324b-782-s2` and is not repeated here.
#6691 (held removal fires only at an item that targets its pick), #6692 (a
mana sink waits for the stack) and #6693 (Mirror Entity's X/X after blocks)
came out of the same logs. The nine disagreements are #6696: two casts made
before the bot's own trigger resolves (Dig Through Time before Mana Drain's
mana, Beast Within before Hydroid Krasis's draw), three instant-speed values
missed (Archivist of Oghma held through an opponent's Harrow, Harrow held in
an end step with mana to spare, a free Force of Negation not cast at Grave
Pact), three answers spent for nothing (Lightning Bolt at a lone Carrion
Feeder, Yawgmoth's sacrifice of Teysa at 4 life, a land played from the
graveyard with two cards left in the library) and one sequencing miss
(Mulldrifter before Vedalken Archmage beside Jhoira's Familiar).

**In the suite.** The 60 windows are `judged` positions with the tag
`instant` and the sampled kind: the nine disagreements with the bot's move as
a reject and a line in `known-misses.txt` naming #6696, and 51 agreements.
On develop after #6733 the suite goes from 566 of 675 to 617 of 735, the pin
from 371 to 395.

## A cast and the bot's own stack items (#6696, S75)

`Config.CastWaitsForOwnStack` is described in
[bot.md](bot.md) beside #6692's sink wait. Found by #3615's round-9 judged
priority windows: Dig Through Time cast before the bot's own Mana Drain
trigger added six mana (`judged-9685ef5d-1759-s3`), and Beast Within at Vile
Entomber before its own Hydroid Krasis draw trigger
(`judged-033c5c40-2011-s0`). Both pass; on develop `92e2f6c21` the suite
goes from 665 to 667 of 829 (with the stale #6699 known-miss line for
`judged-640ed4c9-1720-s0`, which develop already passes, deleted), the pin
stays at 414. A first draft held every cast over any own item
and lost `counted-sweep-5b90cd0c-1019-s1`: Havoc Eater's own counters
trigger would have made the held Showstopping Surprise kill the bot's
commander. The kept rule holds only for an own ability that adds mana or
draws.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-castonownstack`, curated | 1000–1023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61) | 1 / 0, 71 split |

The build also carried #6717's and #6700's changes, on for both sides. The
games cannot tell it from noise; it is kept for the two windows it fixes,
with no regression.

## A counter priced by what it saves (#6717, S75)

`Config.PriceCounterSaves` is described in
[bot.md](bot.md#a-counter-priced-by-what-it-saves-6717-s75). Found by
#3615's round 9 lost games: three counterspell windows judged blind.

| window | before | after |
|---|---|---|
| `judged-2ed30552-1404-s1` | Counterspell on Withering Torment (4.95), Swords and Path also at Tatyova | pass; each of the three counters 0.00 |
| `judged-b2729770-692-s0` | pass (Spell Pierce kept, 1.90 below the reserve) | Spell Pierce at Doubling Season, caster on one open mana |
| `judged-0a986a21-1426-s2` | Force of Negation on Thought Vessel (2.10), empty hands | pass; the rock 1.05, kept |

The Spell Pierce window's frozen view gains `counter_unless_pays: 2` on the
Spell Pierce card, the purpose a live view carries now (additive, like the
help-opp re-capture). On develop `92e2f6c21` the suite goes from 665 to 668
of 829 (with the stale #6699 known-miss line for `judged-640ed4c9-1720-s0`,
which develop already passes, deleted); no other position changes. The pin
stays at 414.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatcounters`, curated and wide | 1000–1023 | 240 | 120 / 118 (2 draws), 50.4% (44.1–56.7), Elo +3 (−41 to +47) | 1 / 0, 118 split |

Both seats of the head to head ran a build that also carried #6700's and
#6696's changes (on for both sides), and #6696's broader first draft. The
games cannot tell it from noise: counters are rare outside
`azorius-counters` and `esper-control`, and 118 of 120 deals split. It is
kept for the three windows it fixes, with no regression.

## Activations in the bot's own upkeep (#6700, S75)

`Config.ActivationsWaitForMain` extends the owner's `WaitForMain` gate (see
[bot.md](bot.md)) to an instant-speed activated ability with a mana cost.
Found by #3615's round-9 judged windows: Treasure Vault for X=3
(`judged-2915d823-1525-s3`) and Academy Ruins on an Ornithopter
(`judged-858fa79b-587-s2`), both in the bot's own upkeep. Both pass, and so
do four #6714 windows where Folio of Fancies drew for the whole table in the
bot's upkeep (`judged-51c50c95-1335-s1`, `judged-51c50c95-1630-s1`,
`judged-51f47ea7-2429-s1`, `judged-ffca1b8d-1726-s2`; the judges' reason was
the main phase's mana). On develop `92e2f6c21` the suite goes from 665 to
671 of 829 (with the stale #6699 known-miss line for
`judged-640ed4c9-1720-s0`, which develop already passes, deleted); the pin
stays at 414.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-upkeepactivations`, curated | 1000–1023 | 144 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66) | 3 / 1, 68 split |

By table +0 (A), +29 (B), +0 (C). The build also carried #6717's and
#6696's changes, on for both sides. The games cannot tell it from noise; it
is kept for the six windows it fixes, with no regression.

## The cleanup discard offered cheapest first (#6592, S75)

A discard to hand size of more than one card was capped at twelve
subsets, spent in hand order, so every subset offered could hold the
same two spells: at ten lands, izzet-spellslinger discarded Aetherize,
Counterspell and a Mountain and kept an Island, because no subset of
three lands was on offer. The heuristic's score of each subset was
right; it chose among the wrong ones. `aiseat.DiscardPricer`
(`legal.Options.OrderDiscard`) now orders the hand cheapest to keep
first, by the price the score already used (`heuristic/discard_order.go`),
so the first subset offered is the one the score likes best.
`Config.OrderDiscards`; the arena's `heuristic-nodiscardorder` turns it
off.

30 all-heuristic games with decision logs, `boteval arena --rotate
--lockstep --block-grace 0`, 10 on each curated table (seeds 9100–9109,
9200–9209, 9300–9309), 2026-12-14 UTC, no stalls. A miss is a cleanup
discard at 7+ lands in play that pitches a spell while a land stays in
hand:

| build | cleanup discards | misses | spells pitched in misses |
|---|---:|---:|---:|
| develop `ad5fc7925` | 35 | 8 | 24 |
| with the order | 38 | 1 | 2 |

The one left is esper-control at exactly seven lands holding Dig Through
Time (eight mana): the Command Tower is its eighth mana, priced 3.1
against Force of Negation's 3.0, so the bot keeps it. Three multi-card
windows from the second run are in the strength suite
(`discard-dead-multi-*`). Head to head, `boteval strength --seeds 16
--baseline heuristic-nodiscardorder` (96 games, every deal in both
seatings): 47 of 96, 49.0% (39.2–58.8), Elo −7 (−76 to +62), 47 of 48
deal pairs split. A late discard rarely decides a game; the change
removes a wrong pick rather than winning more. Against the pin,
`boteval strength --seeds 24`: 71 of 144, 49.3% (41.3–57.4), Elo −5,
against develop's 72 of 144, 50.0% (41.9–58.1), on the same deals; the
suite 229 of 246 for both, the pin 204.

## A wipe that would hit the bot's own board (#6636, S75)

`Config.DeadWipeKeepShare` keeps a wipe in hand at a quarter of its keep
value while it would cost the bot more than its opponents
([bot.md](bot.md#a-wipe-that-would-hit-the-bots-own-board-6636-s75)). It
passes `judged-9dcccd09-1411-s1` (Teferi's loot discards Day of Judgment,
not Withering Torment), whose line left `known-misses.txt`, and changes
no other suite position. Develop `3b2996c94`, the three curated tables,
seeds 1000–1031, two seatings, lockstep, 2026-12-16 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-keepwipes` | 192 | 95 / 97 | 49.5% (42.5–56.5) | −4 (−53 to +45) | 0 / 1 / 95 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |

Against the pin the 192 games are the same move for move: the discard
it changes did not come up there. Head to head it came up and moved one
deal. The strength suite goes from 323 to 324 of 355.

## Attacks at an open seat (#6609, S75)

`Config.AttackOpenSeats` (see
[bot.md](bot.md#an-attacker-goes-at-a-seat-it-connects-with-6609-s75)).
All runs: develop `43f689f79` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened to
their front face.

**Direct measure.** The issue's count on the issue's games: 42 games,
all four seats on one build, 14 on each curated table (seeds
9500–9513, 9600–9613, 9700–9713). Each attack the heuristic declared is
counted when its seat had an untapped creature while another legal
seat for that attacker had none (crude: it ignores evasion, and some of
those attacks were the race's or the kill's).

| build | attacks declared | at a seat with an untapped creature | … while another seat had none |
|---|---:|---:|---:|
| switch off (`heuristic-attackblocked`) | 1,642 | 1,234 | 335 (20.4%) |
| switch on | 1,718 | 1,200 | **187 (10.9%)** |

The issue counted 338 of 1,650 on develop `d5faa85a8`. What is left is
mostly the race and the all-in, which choose their own defender, and
evasive attackers the crude count does not see.

**Games.** `boteval strength`, curated tables, 144 games each:

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-attackblocked` | 2000–2023 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66); same policy won both seatings in 22 deals (12 current, 10 baseline), 50 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 75 / 68 (1 draw), 52.4% (44.3–60.5), Elo +17 (−40 to +74); both seatings in 22 deals (13 current, 9 pinned) |

**Suite.** Six of the issue's seven judged windows now pass
(`judged-149f14e6-665-s2`, `-4da4b9e3-1469-s2`, `-9f13d674-400-s2`,
`-c592e9ab-1038-s1`, `-e972059b-1141-s3`, `-e972059b-940-s0`), and
their known-miss lines are gone: the suite is 281 of 309, the pin 214.
`judged-8a6f4471-1143-s0` still misses. Both seats there are open, and
the judge sends the Goblins at the one on 7 to set up a Purphoros kill
next turn, a lookahead the attack price does not make.

The games are noise, as every single pass has been. The change is kept
on the bar earlier passes used: it removes a mistake you can measure
(335 to 187) and costs nothing measurable.

**Second slice: next turn's kill and the race's seat.**
`Config.AttackTowardKill` and `Config.RaceBestSeat` (see
[bot.md](bot.md#an-attacker-goes-at-a-seat-it-connects-with-6609-s75)).
All runs: develop `45c7c1bab` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the same flattened dump.

| run | seeds | result |
|---|---|---|
| head to head, both switches on against both off | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); same policy won both seatings in 3 deals (1 current, 2 baseline), 69 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 79 / 65, 54.9% (46.7–62.8), Elo +34 (−23 to +91); both seatings in 27 deals (17 current, 10 pinned) |

`judged-8a6f4471-1143-s0` now passes: the Goblins go at the seat on 7,
which one Purphoros pump and the Goblins and Patron of the Arts finish
next turn (reach 4). All seven of the issue's windows pass, and the
suite is 297 of 310 (judged 39 of 52; develop with #6629 296), the pin 214. The games are
noise; the change is kept for the judged mistake it removes, with no
regression.

## A player under Teferi's Protection (#6762, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, seeds 13000 upward on the curated, wide and precon tables,
decks from the `work/s82-cards` dump). After an opponent's Teferi's
Protection resolved, the bot kept attacking that player until their next
turn, seven declarations in 160 games of tables A–D, four of them "all-in
for the kill" (B 13106 round 8: Dragonlord Atarka and Jegantha at a
protected seat on 12, while an open seat on 18 took nothing). The view
said so (`life_total_locked`, `protection from everything` in the
player's `keywords`). `Config.ReadLockedLife` (`locked_life.go`) reads
both; the strength positions `locked-life-bf57e007-1318-s1` and
`-1405-s2` pin it, and the round-9 judged position
`judged-4e55b92c-1691-s1` (#6723), an Adeline swing at a protected seat,
now passes.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables curated --baseline heuristic-attacklocked` | 1000–1011 | 72 | 36 / 36, 50.0% (38.7–61.3), Elo +0 | none: 36 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29 (−68 to +126) | 3 current, 1 pinned, 20 split |

The head to head is an exact mirror: no Teferi's Protection resolved
before an attack on these deals. The change is kept for the decision it
fixes, with no regression in the games or the suite: 668 of 831 on
develop `92e2f6c21` with the two new positions, the pin 414.

## Combat, judged blind, and Adeline's Humans in the kill (#6723, S75)

**Games.** 288 four-seat games on develop `98c3df32e`, today's heuristic
(two chairs) against `heuristic-pinned` (two), rotation, lockstep,
`--block-grace 0`, decision-logged: curated tables A–C (seeds
17000–17051, 17100–17175, 17200–17251) and wide D–E (17300–17351,
17400–17451), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. The heuristic won 159 and the
pin 125. Table E (jund-landfall, atraxa-superfriends, group-hug,
dimir-ninjas) went to the pin 36 to 16. Every attack and block
declaration was logged: 7,763 attack and 2,564 block windows for the
heuristic, 7,333 and 1,489 for the pin.

**Judged.** 300 of the heuristic's first combat declarations (160 attack,
140 block, at most two per game per kind) were judged blind by six
passes. Each saw the `suite render` board with seats renamed, commander
damage, the declared attacks, the oracle text and the moves, and never
saw the pick. The result: 211 judged, 82 arguable and 7 trivial. Eighteen
sheets showed only the scorer's top moves; on those the judges picked
from what was shown.

| area | judged | develop | with #6701 and this change |
|---|---:|---|---|
| attack | 111 | 92 (83%, 75–89) | 92 (83%, 75–89) |
| block | 100 | 83 (83%, 74–89) | 82 (82%, 73–88) |
| **all** | **211** | **175 (83%, 77–87)** | **174 (82%, 77–87)** |

"With the change" re-decides the same logged windows offline. The 36
disagreements are filed by cause: attacks passed when a seat has nothing
that can block (#6795, 9 windows), blocks that leave out commander
damage and the blocker's own death value (#6796, 6), and near-zero
trades into a draw, a trick or a free block (#6797, 6). The rest belong
to issues already open: attack targets (#6723, #6609), kills by sacrifice
drains (#6724, #6610), and double blocks (#6701).

**The change.** `Config.AttackTokensInKill` (`attack_tokens.go`):
`lethalPush` adds the creature tokens that a `you_attack`, `per_opponent`
row (Adeline's) makes attacking each opponent to the swing at the seat
it checks. Each token counts as a 1/1, and only when the swing has a
creature in it. `judged-4e55b92c-1691-s1` passes: Adeline and seven
creatures against a seat on 7 with four blockers is 6 through without
the Human and 7 with it. `heuristic-noattacktokens` turns it off.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-noattacktokens` | 1000–1011 | 120 | 59 / 59, 50.0% (41.1–58.9), Elo +0, 2 draws | none: 59 split |
| `boteval strength --seeds 24`, against the pin | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 18 current, 6 pinned, 48 split |

The head to head is an exact mirror, because the board did not come up on
these deals. Two of #6723's confirmed windows remain known misses:
Mother of Runes' protection grant as evasion (`judged-8807cd3a-1321-s2`)
and Syr Konrad at a seat on 2 (`judged-6161ab79-1495-s1`). On a recount,
`judged-f54d9806-2788-s3` is not lethal: seven 2-power attackers against
three blockers leave 8 through against 11 life.

## Free damage at an open seat (#6795, S75)

`Config.AttackOpenFree` (see
[bot.md](bot.md#free-damage-at-an-open-seat-is-not-passed-6795-s75)).
All runs: develop `fc6fbe719` plus the change, four seats, lockstep,
rotation, turn budget 60, 2026-12-18 UTC, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened. Wilson 95%
intervals.

**The windows.** #6795's nine windows were replayed on develop with the
round-11 seating (the same seed, chairs and policies, decision-logged).
Five reached the same board. Four are the issue's mistake and are now
strength positions (`judged`, second tag `attack`, third `open-seat`),
with the pass as the reject: Danitha (w018, `judged-53b1b4e2-576-s1`),
Charming Scoundrel (w032, `judged-70b2916e-642-s1`; the seat whose only
creature is tapped is accepted too), Memnite (w071,
`judged-96b6fd65-383-s0`) and Rabbit Battery (w113,
`judged-75be546e-266-s1`). Each attack priced between +0.02 and +0.23,
under the 0.25 bar. The fifth, Goreclaw (w140), has two untapped
blockers at the seat the judge named, so it is not an open seat on this
board and is left out. The other four games went another way before
their window.

| | develop | with the change | the pin |
|---|---|---|---|
| the four positions | 0 / 4 | 4 / 4 | 3 / 4 |
| judged attack positions (`judged`, second tag `attack`) | 35 / 48 | 39 / 48 | — |
| the whole suite | 729 / 900 | 733 / 900 | 425 / 900 |

No other suite position changes.

**Games.**

| run | seeds | games | result | deals won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-noopenfree`, curated | 1000–1023 | 144 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66) | current 3, baseline 1, 68 split |
| head to head, the same, wide tables | 1000–1015 | 64 | 29 / 31, 4 draws, 48.3% (36.2–60.7), Elo −12 (−99 to +75) | current 1, baseline 2, 27 split, 2 with a draw |
| `boteval strength --seeds 24`, the change against the pin | 1000–1023 | 144 | 88 / 56, 61.1% (53.0–68.7), Elo +79 (+21 to +136) | current 18, pinned 2 |
| `boteval strength --seeds 24`, develop against the pin, the same deals | 1000–1023 | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 (+11 to +126) | current 18, pinned 4 |

The head to heads are noise, as a change to a handful of early-turn
windows is. The aggressive decks against the pin: mono-red-aggro 5 / 4
on both builds, mono-white-weenie 10 / 7 (develop 10 / 8),
mono-green-stompy 3 / 4 (develop 4 / 4). The change is kept for the
judged mistake it removes, with no regression in the games or the
suite.

## Attacks at a planeswalker (#6633, S75)

`Config.AttackPlaneswalkers` prices an attack at an opponent's
planeswalker by the loyalty it removes ([bot.md](bot.md#an-attack-at-a-planeswalker-6633-s75)).
It passes `judged-9dcccd09-726-s3` (a 2/2 kills Teferi on 1 loyalty
rather than hitting a player on 41), whose line left
`known-misses.txt`, and changes no other suite position. Planeswalkers
are rare in the curated decks, so the games barely move. Develop
`3b2996c94`, the three curated tables, seeds 1000–1031, two seatings,
lockstep, 2026-12-16 UTC, decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-nowalkerattacks` | 192 | 94 / 98 | 49.0% (42.0–56.0) | −7 (−56 to +42) | 0 / 2 / 94 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 23 / 9 / 64 |

Both differences are noise. The strength suite goes from 323 to 324 of
355 (the pin passes 222).

## The all-in push sends the least power that kills (#6773, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, decks from the `work/s82-cards` dump): in D 13338 round 9
Yahenni (15/13) went alone at a seat on 2, where one 2/2 Vampire killed
it and the other 25 power killed the open seat on 24. The scan's check
for two open seats a split of the attackers kills found it 0.6 times per
100 games. `Config.PushLeastPower` (`push_least.go`) credits an attacker
in the push only with the damage the seat still needs; the strength
position `push-least-4bc42c9a-1852-s1` and `push_least_test.go` pin it.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-pushbiggest` | 1000–1007 | 80 | 38 / 40, 48.7% (37.9–59.6), Elo −9 (−85 to +68), 2 draws | 0 current, 1 other, 38 split, 1 with a draw |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 (−54 to +141) | 4 current, 1 pinned, 19 split |

The head to head is inside the noise, one deal apart. The change is kept
for the decision it fixes, with no regression in the games or the suite:
666 of 830 on develop `92e2f6c21` with the new position (665 without the
change), the pin 414.

## A kill this turn across several cards (#6610, S75)

Six judged windows (#3615) showed the heuristic missing kills no single
card makes. `Config.SearchLethal` (`heuristic/lethal_search.go`, the rule
in [bot.md](bot.md#a-kill-this-turn-across-several-cards-6610-s75))
searches the bot's own main phase for a set of casts whose burn, drains,
cast triggers and team pumps kill an opponent with an all-in attack,
within its mana, and sends spare attackers when the declared swing
already kills every opponent left. Cards declare what the search reads:
`cast_payoff` on ten "whenever you cast" rows (Kessig Flamebreather,
Firebrand Archer, Coruscation Mage, Vivi Ornitier, Firespitter Whelp,
Guttersnipe, Electrostatic Field, Erebor Flamesmith, Fiery Inscription,
Y'shtola, Night's Blessed), `instant_sorcery_extra_triggers` on Veyran,
and `team_pump` on each mode of Akroma's Will. The strength suite's
frozen views now carry these and Exsanguinate's
`lose_life_each_opponent_x`, as a live view of the same window does (146
position files, additive, as the help-opp re-capture was).

All runs: develop `43f689f79`, the dump from `work/s82-cards` with its 35
`reversible_card` printings flattened, 2026-12-15 UTC, no stalls.

| window | before | now |
|---|---|---|
| `judged-b0392f5b-1613-s0` | Mystic Confluence bouncing its own Sun Titan | Exsanguinate X=8: 8 + Y'shtola's 2 + 12 unblocked (0 to spare) |
| `judged-74184ca2-1332-s0` | All That Glitters on Ziatora | Akroma's Will, both modes (21 to spare) |
| `judged-703686f5-1872-s0` | Talrand | Kessig Flamebreather, then Firebrand Archer, then Lightning Strike (1 to spare) |
| `judged-df04bd5c-1180-s3` | pass | the spare 1/1s at heuristic2 |
| `judged-ebe19919-1539-s0` | Sorin | still Sorin: death drains and a free sacrifice outlet are not in the search |
| `judged-90f1fdbc-931-s0` | Adeline at heuristic1 | unchanged: by count the wide swing connects for 15 of heuristic3's 17 through Goreclaw and the Druid, so the label needs a second look |

The suite is 295 of 310 (judged 37 of 52; develop 291, the pin 214); the four
fixed positions leave `known-misses.txt`.

**The line in games.** 48 all-heuristic games with decision logs, 16 on
each curated table (seeds 9800–9815, `--rotate --lockstep`): 25 lines
were cast. In 13 the target was dead by the next turn, and in 10 the game
ended that turn. Of the 2 that failed, one was answered by an opponent's
Path to Exile. In the other, with the bot's own Withering Torment on the
stack, the ordinary scorer cast Mystic Confluence to bounce its own
Sphinx and Damn on its own Y'shtola: the window
`judged-b0392f5b-1613-s0` caught that mispricing, and it is outside the
search. A first version counted the attack after Damnation, a Mystic
Confluence aimed at the bot's own creatures, the mana creatures that paid
for a Craterhoof, and a Phyrexian Hydra's infect as life; each has a
test. 156 attack windows sent a spare attacker into a swing that already
won the game.

| Measure | Games | Result |
|---|---:|---|
| head to head against `heuristic-nolethalsearch`, seeds 1000–1031 | 192 | 100 / 92, 52.1% (45.0–59.0), Elo +14 (−35 to +64); deal pairs won both ways 5 to 1 |
| against `heuristic-pinned` (`7f9090ce8`), seeds 1000–1031 | 192 | 106 / 86, 55.2% (48.1–62.1), Elo +36 (−13 to +86); pairs 21 to 11 |
| develop alone against the pin, the same deals | 192 | 107 / 85, 55.7% (48.7–62.6), Elo +40; pairs 22 to 11 |

The games cannot tell the change apart: a kill line comes up about once
every two games. It is kept for the decisions it fixes, with no
regression in the suite or the games.

**Cost.** The search runs only when every piece together, mana aside,
could kill some seat, over at most 8 cards, 4 moves each and sets of 4.
`TestPerMoveCost` (`AISEAT_PERF=1`, seeds 7354, 1001 and 2002, the same
moves on both builds) averaged 2.73 ms a move on develop and 2.72 with
the search over six runs each, with about 10 more allocations a move.
Deciding each of the 309 strength positions 20 times took 278–298 µs a
main-phase decision with the search on and off alike. Decision logs
stayed on the cloud machine.

## A swing wider than the defender's blockers (#6640, S75)

Round 5's strength run had the aggressive decks no better than the pin
(mono-red-aggro 21 / 23 and mono-white-weenie 21 / 23 of 64; table A −11
Elo). #6640 looked for why in 48 four-seat games on develop `3b2996c94`
with decision logs (tables A and B, seeds 11000–11011 and 11100–11111,
each lineup played twice so each policy held each deck once): burn and
mana use were the same under both policies, and today's heuristic
attacked less with the aggressive decks (weenie declared 55% of the
bodies it was offered against the pin's 66%; stompy 65% against 69%).
One clear mistake inside that is fixed here: a swing of several
attackers into fewer blockers was never started
([bot.md](bot.md#a-swing-wider-than-the-defenders-blockers-6640-s75)). Of
167 windows in those logs where the aggressive deck passed with an attack
on offer, the swing price sends one in 22.

The curated tables, seeds 1000–1031, two seatings, lockstep, 2026-12-16
UTC, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, measured on develop `3b2996c94`:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-nowide` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 5 / 5 / 86 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 109 / 83 | 56.8% (49.7–63.6) | +47 (−2 to +97) | 24 / 11 / 61 |

Against the pin the aggressive decks moved within noise (mono-red-aggro
10 / 10 to 11 / 9, mono-green-stompy 2 / 6 to 3 / 4, mono-white-weenie
12 / 13 both). The change does not beat noise and does not make the
aggressive decks measurably better; it is kept because it removes the
held-back swing with no regression. No strength-suite position changes
(323 of 355 on `3b2996c94`).

## Pings toward a kill (#6610, S75)

Walking Ballista's ping was offered in 99 windows of 24 logged games on
table C and used in none, and the kill search counted casts only. With
`Config.PingKills` the bot pings out an opponent its free pings reach
(after blocks, with its unblocked attack), the kill search counts the
pings for the seat closest to dead, and a drain line counts a pinging
sacrifice outlet's damage per sacrifice
(see [bot.md](bot.md#pings-toward-a-kill-6610-s75)). Mystic Confluence's
bounce mode declares that it answers a creature, so returning the bot's
own creature is priced as a loss: it was 3.00 against drawing three's
2.40 (`TestConfluenceDoesNotBounceTheBotsOwnCreature`). The strength
suite's frozen views carry the mode's purpose (6 position files,
additive). `heuristic-nopings` seats the pings off; the Confluence fix is
catalog data, so both sides of the head to head have it.

Measured on develop `3b2996c94` plus this change, 2026-12-16 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `boteval strength --baseline heuristic-nopings` | 1000–1031 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0 (−49 to +49); no deal pair won both ways, 96 split |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); pairs 14 current, 6 pinned, 52 split |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106); pairs 16 current, 6 pinned, 50 split |

No stall in any run. Against the pin the change is two games below
develop on the same deals, inside the noise the head to head measures
directly. The suite is 323 of 355 (judged 64 of 96) for both, with no
new miss, the pin 222. In the head to head every deal pair split and
each deck won as often in either policy's hands: pings that reach a
seat's life are a rare finishing move, so the gate is the unit tests
(`pinger_test.go`: a Ballista at a seat within reach, a blocked Ballista
with the unblocked attack, a Bolt plus pings in the kill search, a
Goblin Bombardment drain) and no regression in games or the suite.

## A crew priced by the Vehicle's attack (#6663, S75)

`Config.PriceCrewAttacks` ([bot.md](bot.md)). The round 7 sweep dealt 48
Commander decks from the `work/s82-cards` dump (35 `reversible_card`
printings flattened): a commander from the top 400 EDHREC-ranked catalog
legends, 63 catalog spells and 5–10 catalog lands in its identity, weighted
to EDHREC rank. 144 all-heuristic games on 12 tables of four (seeds
7000–7511 and 8000–8511, lockstep, rotation) cast ten different Vehicles and
crewed none, in 0 of 34 seat-games with a crew on offer.

All runs below: develop `e8315367a` plus the change, two chairs of each
policy, every deal in both seatings, lockstep, rotation, 2026-12-16 UTC,
no stalls. The Vehicle tables are the 12 dealt decks that hold a Vehicle.

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---|---:|---|---|---|---|
| against `heuristic-nocrewattacks`, Vehicle tables | 11000–11023 | 144 | 70 / 72 | 49.3% (41.2–57.4) | −5 (−62 to +52) | 7: 3 current, 4 other |
| against `heuristic-nocrewattacks`, curated tables | 1000–1031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 (all 96 split) |
| against `heuristic-pinned`, curated tables | 1000–1031 | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 40: 27 current, 13 pinned |

The curated tables hold no Vehicle, and every deal there split the same
way with the switch on and off, so develop against the pin is the same
110 / 82 on these seeds. With the switch on, 24 all-heuristic games on the
Vehicle tables crewed in 11 of 27 seat-games with a crew on offer (34
crews; it was 0 of 34). In three decision-logged games, both crews were
followed by an attack with the Vehicle, and Brotherhood Vertibird was not
crewed (−1.80) by a creature that attacked for more. The strength suite is
335 of 355 with the switch on and off. The games are noise, and the change
is kept for the decision it fixes.

**The crew payment (round 9).** The enumerator's one crew payment took the
creatures with the most power first, so Smuggler's Copter's crew 1 tapped
the 5/5 that would have attacked. A crew one creature can pay is now paid
with the cheapest one to tap, summoning-sick first (`legal.crewPayment`).
On 12 decks dealt from the dump with two to seven Vehicles each (three
tables, 8 games each, seeds 11000, 11100 and 11200 onward, the same
deals for both builds, lockstep, rotation), crews were taken in 39 of 62
seat-games with one on offer (63%), against 32 of 64 (50%) on develop
`800e46342`, and 108 crews against 62. `boteval strength --seeds 16`
against the pin: 59 / 37, Elo +81 (+10 to +152), the same winner in all
96 games as develop on the same deals. The suite is unchanged (518 of
566).

## Judged positions (#3615, S75)

By the end of round 3 the strength suite was saturated: today's heuristic
passed 226 of 243, and the 17 misses were frozen views older than a fix.
Win rates stay noisy even on fixed deals, because two policies' games
branch at their first different move. Judged positions measure the bot
the other way, one decision at a time: would a strong Commander player
make this move?

**How they are made.** Play all-heuristic games with decision logs, sample
non-trivial windows across seven areas, and have an expert judge each one
**blind**. The judge sees the board, the seat's own hand, the stack, the
attack targets and commander damage, and every legal move except the
mana taps. The judge never sees the heuristic's pick or its scores. The
judge writes down the best move, or every move that is equally good, with
a one-line reason. A window is dropped as **trivial** when only one move
is sensible, and as **ambiguous** when strong players would reasonably
disagree. Only after that are both policies asked the judged windows,
which are ordinary labelled positions, with `boteval suite run --policy
heuristic|heuristic-pinned`.

The first set, 2026-12-14 UTC: 42 four-seat games on develop `d5faa85a8`,
14 on each curated table (seeds 9500–9513, 9600–9613, 9700–9713,
`--rotate --lockstep`, no stalls). 335 windows were sampled and judged by
five blind judging passes, then every disagreement with the heuristic was
reviewed again against its window. 46 were trivial and 116 arguable (12
of them dropped at that review, mostly move-order questions such as land
before spell), which left **173 judged windows**. Wilson 95% intervals:

| area | judged | heuristic | heuristic-pinned |
|---|---:|---|---|
| attack | 31 | 25 (81%, 64–91) | 25 (81%, 64–91) |
| block | 26 | 22 (85%, 66–94) | 22 (85%, 66–94) |
| cast / sequencing | 30 | 24 (80%, 63–90) | 23 (77%, 59–88) |
| targeting | 24 | 18 (75%, 55–88) | 13 (54%, 35–72) |
| instant speed / response | 20 | 19 (95%, 76–99) | 15 (75%, 53–89) |
| choices | 20 | 18 (90%, 70–97) | 18 (90%, 70–97) |
| multiplayer politics | 22 | 13 (59%, 39–77) | 13 (59%, 39–77) |
| **all** | **173** | **139 (80%, 74–86)** | **129 (75%, 68–80)** |

The S75 passes since the pin show up in targeting and instant-speed play
(+5 and +4 windows) and nowhere else. The weakest area is the choice of
whom to attack. The 34 clear disagreements fall into five clusters, each
filed with its windows:

- #6608: attacks with the creatures it needs as blockers next turn (5).
- #6609: attacks into a seat that blocks for free while another seat is
  open (7; across the 42 games, 338 of 1,650 attack declarations went at a
  seat with an untapped creature while another legal seat had none).
- #6610: misses kills that take two or more cards: burn with cast
  triggers, drains, double strike, an extra attacker (6).
- #6611: declines blocks where a token or Doomed Traveler trades up (3).
- #6612: All That Glitters declares no `AuraBenefit`, so every one of
  its 4 casts went on an opponent's creature (2 judged).

**In the suite.** The 34 disagreements, the 11 windows the pin misses
and today's heuristic gets right, and one window both get right from each
area (7) are strength-suite positions in the area `judged`:
`judged-<game>-<seq>-s<seat>.json.gz`. Their second tag is the sampled
area and their third the mistake class the judge named. The note is the
judge's reason. Each disagreement also rejects the move the heuristic
made, and is listed in `known-misses.txt`. None is gated: a judged
position is an expert's call, and a strong player can argue the
reasoning. If a fix makes one pass, delete its known-miss line. If a
label turns out wrong, fix or delete the position.

**The help-opp re-capture.** The 17 `help-opp-*` positions (#6572) froze
a `pick_target` prompt from before #6590 added `pick_target.beneficial`.
All three sources, Bristly Bill, Ivy Lane Denizen and Duskshell Crawler,
declare `effects.Beneficial` on that target, so a live view of the same
prompt carries `beneficial: true`. The flag is now set in those 17 frozen
views. The suite's position files are not snapshot fixtures (#522), and
the change is additive. All 17 pass, and their known-miss lines are gone.

With both changes the suite is 309 positions: today's heuristic passes
275 (all 34 misses are the judged ones), and the pin passes 214.

**Strength on the same commit.** `boteval strength --seeds 64` against
the pin (384 games, seeds 1000–1063, `--parallel 3`, 38m31s, no stalls)
on develop `d5faa85a8`, which includes round 3's PRs #6599–#6605:

| run | games | current / pinned wins | current share (95% CI) | Elo (95% CI) |
|---|---:|---|---|---|
| round 3, develop `ad5fc7925` (#3615) | 384 | 198 / 185 | 51.7% (46.7–56.7) | +12 (−23 to +47) |
| **develop `d5faa85a8`** | **384** | **212 / 172** | **55.2% (50.2–60.1)** | **+36 (+1 to +71)** |

By table, Elo +5 (A), +44 (B), +60 (C). The two seatings of one deal make
a paired sign test that ignores the deals the deck or the chair decided.
The same policy won both seatings in 74 deals, 47 for today's heuristic
and 27 for the pin. A two-sided binomial test against 50% gives p = 0.027.
This is the first run whose interval clears 50%. Round 3's interval did
not, on the same deals with round 3's PRs not yet merged.

**Doing it again.** The sampler and the judging sheets were one-off
scripts over `boteval arena --decision-log --decision-log-mode all`
output. A sheet is the board text of `boteval suite render`, without the
rule-based-fallback marker, the mana taps or the decklist block, plus the
attack targets and commander damage that the board text leaves out.
Render with `--deck` set to the seat's own deck. Without it the plan line
names a default deck, which the first set's judges noticed and ignored.
Sample at least twice the windows you want to keep. About half were
trivial or arguable.

### The second set (round 5, 2026-12-15 UTC)

The same method, on develop `45c7c1bab` (after round 4's #6616–#6623),
with new deals: 42 four-seat games, 14 on each curated table (seeds
9800–9813, 9900–9913, 10000–10013, `--rotate --lockstep`, no stalls).
305 windows were sampled, at most two per game and area. Ten blind
judging passes saw the sheet described below, with the oracle text of
every visible card added. A window was dropped when two of its moves
shared a label, because a label matcher cannot tell them apart. A window
whose accepted moves covered the whole list was counted as trivial. A
second reviewer then re-derived each of the 34 disagreements with the
bot's move shown, and dropped 14 as arguable. That left **167 judged
windows** (40 trivial, 98 arguable). Wilson 95% intervals, next to the
first set:

| area | judged | heuristic | heuristic-pinned | first set: heuristic | first set: pinned |
|---|---:|---|---|---|---|
| attack | 33 | 31 (94%, 80–98) | 27 (82%, 66–91) | 25/31 (81%, 64–91) | 25/31 (81%) |
| block | 19 | 17 (89%, 69–97) | 16 (84%, 62–94) | 22/26 (85%, 66–94) | 22/26 (85%) |
| cast / sequencing | 36 | 31 (86%, 71–94) | 29 (81%, 65–90) | 24/30 (80%, 63–90) | 23/30 (77%) |
| targeting | 32 | 28 (88%, 72–95) | 25 (78%, 61–89) | 18/24 (75%, 55–88) | 13/24 (54%) |
| instant speed / response | 14 | 13 (93%, 69–99) | 12 (86%, 60–96) | 19/20 (95%, 76–99) | 15/20 (75%) |
| choices | 12 | 10 (83%, 55–95) | 8 (67%, 39–86) | 18/20 (90%, 70–97) | 18/20 (90%) |
| multiplayer politics | 21 | 17 (81%, 60–92) | 14 (67%, 45–83) | 13/22 (59%, 39–77) | 13/22 (59%) |
| **all** | **167** | **147 (88%, 82–92)** | **131 (78%, 72–84)** | **139/173 (80%, 74–86)** | **129/173 (75%)** |

The sets are different windows, so the columns are two samples, not a
before and after. Politics, the first set's weakest area, moved most
(59% to 81%), after #6609's open-seat preference. The 20 disagreements
cluster as land-drop order (4, #6625), removal spent where it removes
little (4, #6626), kills that need a death drain or a cast trigger (3,
commented on #6610), and an attack at a seat with blockers while
another is open (2, commented on #6609). Seven are single windows.

**In the suite.** 44 more `judged` positions: the 20 disagreements, with
the bot's move as a reject and a line in `known-misses.txt` naming the
issue, the 17 windows only the pin misses, and one agreement per area.
The suite is 354 positions: today's heuristic passes 319 (all 35 misses
are judged and known), and the pin passes 222.

**Strength on the same commit.** `boteval strength --seeds 64`, 384
games, seeds 1000–1063, `--parallel 4`, 42m41s, no stalls:

| run | games | current / pinned wins | current share (95% CI) | Elo (95% CI) |
|---|---:|---|---|---|
| develop `d5faa85a8` (first set) | 384 | 212 / 172 | 55.2% (50.2–60.1) | +36 (+1 to +71) |
| **develop `45c7c1bab`** | **384** | **204 / 180** | **53.1% (48.1–58.1)** | **+22 (−13 to +57)** |

By table: A 62 / 66 (−11), B 65 / 63 (+5), C 77 / 51 (+72). The same
policy won both seatings of a deal in 70 deals, 41 for today's
heuristic and 29 for the pin: two-sided binomial p = 0.19. The judged
agreement rose, but the games cannot tell this commit from the first
set's.

## A crew with no combat left (#6615, S75)

`boteval arena --seats heuristic,heuristic-noholdremoval,heuristic,heuristic-noholdremoval
--decks mono-blue-artifacts,izzet-spellslinger,orzhov-aristocrats,gruul-counters
--seed 1020 --games 4 --rotate --lockstep` stalled in game 4 (seed 1023) on
develop `43f689f79`. In an opponent's end step, the mono-blue-artifacts seat
crewed Thopter Fabricator 26 times, a fresh Thopter each time, until the CR 732
breaker named the Crew ability, and the table came to rest. `Config.PriceIdleCrew`
prices that crew below passing (see [docs/bot.md](bot.md)). The same command on
the branch played 4 of 4 games with no stall.

Both runs were on the nightly's three curated tables, 32 deals each (seeds
1000–1031), two seatings, lockstep, 2026-12-15 UTC. Decks came from the
`work/s82-cards` dump with its `reversible_card` printings flattened.

| run | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---:|---|---|---|---|
| against `heuristic-noidlecrew` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 (all 96 split) |
| against `heuristic-pinned` | 192 | 107 / 85 | 55.7% (48.7–62.6) | +40 (−9 to +89) | 33: 22 current, 11 pinned |

Against `heuristic-noidlecrew`, every deal was split. A crew offered where
no combat is left never changed who won, so the fix is kept for the wrong
decision and the stall it removes. Against the pin the Elo is +40, the same
as develop's +36 on 384 games. There were no stalls. The suite is unchanged:
275 of 309, with no new misses.

## Buff Auras on the bot's own creatures (#6612, S75)

All That Glitters declared no `Purpose.Aura`, so all 4 of its casts in
the judged games went on an opponent's creature. A sweep of the catalog's
enchant-creature Auras found 100 that only help their host and declared
nothing; each now declares `AuraBenefit`. With the declaration, a buff
on the bot's own creature was priced at the host's whole worth.
`Config.ShareAuraBenefit` prices it at a quarter, so
`judged-90f1fdbc-372-s1` passes (Inspiring Overseer over All That
Glitters on Thalia).

Same 14 games as the judging (table B, seeds 9600–9613, lockstep, rotation,
all four seats `heuristic`, decision logs), 2026-12-15 UTC, decks from the
`work/s82-cards` dump:

| build | All That Glitters casts | on its own creature |
|---|---:|---:|
| develop `43f689f79` | 4 | 0 |
| this change | 3 | 3 |

On the three curated tables, 32 deals each (seeds 1000–1031), two seatings:

| run | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---:|---|---|---|---|
| against `heuristic-fullaurahost` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 (all 96 split) |
| against `heuristic-pinned` | 192 | 107 / 85 | 55.7% (48.7–62.6) | +40 (−9 to +89) | 33: 22 current, 11 pinned |

The curated decks hold one of the 100 Auras, All That Glitters in
boros-voltron, so neither change moves a win on these deals. Each is kept
because it removes a clearly wrong decision. The suite passes 276 of 309,
one more than develop (the judged area goes from 18 to 19), with no new
misses.

## Blocks priced by their cards (#6611, S75)

`Config.BlockTradesByCard` (see
[bot.md](bot.md#a-block-priced-by-what-its-cards-are-worth-6611-s75)).
All runs: develop `43f689f79` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened.

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-blockbodies` | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); same policy won both seatings in 9 deals (4 current, 5 baseline), 63 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 78 / 66, 54.2% (46.0–62.1), Elo +29 (−28 to +86); both seatings in 24 deals (15 current, 9 pinned) |

**Suite.** The issue's three judged windows pass
(`judged-8b0e9057-535-s1`, `-8b0e9057-955-s1`, `-a4c9ed68-1364-s2`),
and so does `judged-4da4b9e3-888-s3` (don't trade Oracle of Mul Daya
at 37 life). Every combat position, the `needless-chump` ones among
them, still passes: the suite is 279 of 309, the pin 214. The frozen
view of `judged-a4c9ed68-1364-s2` predates `ability_rows[i].dies`, so
Doomed Traveler's row there carries the flag a live view of the same
board now sends (additive, as the `help-opp` re-capture was).

The games are noise. The change is kept because it removes the
judged mistakes with no regression.

## Double blocks and the attacker's Grave Pact (#6701, S75)

Two block prices from round 9's judged blocks, both in `decideBlock`:

- `Config.BlockPairKills` (`block_pair.go`): a one-creature block that does
  not kill an unblocked attacker is also priced as the first half of the
  best pair that does (damage saved, the kill, the creatures the
  attacker's damage kills among the two), less the partner's best single
  block of another attacker. The next window's gang block finishes it.
  `heuristic-nopairblocks` turns it off.
- `Config.BlockDeathPunish` (`block_punish.go`): a block that turns the
  attacker's death on pays for the attacking player's `death_payoff`
  rows: an edict (Grave Pact, Dictate of Erebos) costs the bot its
  cheapest creature, a drain its each-opponent loss, each times one plus
  that player's `death_extra_triggers` (Teysa). The mirror of
  `AttackDeathTriggers`. `heuristic-noblockpunish` turns it off.

`judged-0ee25883-1043-s0`, `judged-9a6111c8-1255-s2` and
`judged-1869fead-2467-s2` pass; `judged-8b0e9057-535-s1` becomes a known
miss (the pair kills Teysa for Master of Etherium where the judge took a
token trade); `do-not-chump-at-forty` accepts the Ogre that starts the
two-Ogre kill. The Ophiomancer window (`judged-4fcf9a01-1707-s1`) is left.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, decks
from the `work/s82-cards` dump (35 `reversible_card` printings
flattened), lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-nopairblocks` | 1000–1007 | 80 | 35 / 39, 47.3% (36.3–58.5), Elo −19 (−97 to +60), 6 draws (4 at a 4-minute wall on a loaded machine) | 0 current, 2 baseline, 35 split |
| head to head, `--tables all --baseline heuristic-noblockpunish` | 1000–1007 | 80 | 39 / 39, 50.0% (39.2–60.8), Elo +0, 2 draws | none: 39 split |
| `boteval strength --seeds 24`, against the pin (before the partner's price) | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 20 current, 8 pinned, 44 split |

Both head to heads are noise; the punish run is an exact mirror (no
Grave Pact block came up on these deals). On round 11's 300 blind-judged
combat windows (#6723) the two prices change 9 of 100 judged
blocks: 2 become the judge's move, 3 stop being it (two kill a commander
with a pair the judge spent elsewhere), so blocks go from 83 to 82 of
100. The changes are kept for the decisions they fix, with no
regression in the suite.

## Trades at a comfortable total, commander damage and the blocker's death (#6797, #6796, S75)

Round 11's combat pass (#6723, above) filed twelve judged block windows
under two issues. They are now `judged` positions with the second tag
`block`: the games were replayed on develop `98c3df32e` (same tables,
seeds and rotation, decision logs in `all` mode with the size cap raised
for the table-D game that ran past it) and each window was cut from its
log with the judge's move as `accept` and the bot's as `reject`. Three
frozen views also gained the `dies` flag a live view now carries (below).

- `Config.BlockTradeCosts` (`block_trade.go`, #6797): a token attacker
  is killed at `TokenLossShare` of its value, as the bot's own token
  blocker is lost; an attacker's own dies row (Solemn Simulacrum) pays
  its controller a card back per firing; a nontoken creature card traded
  above 20 life (`BlockCardTradeLife`) at a table with two or more live
  opponents costs `BlockCardTradeCost` (a card) more, unless its own
  death pays; and a blocker that lives by one point of toughness or less
  risks `BlockTrickShare` of itself when the attacking player has mana
  open and a card in hand. A desperate block pays none of the last two.
  `heuristic-noblockcosts` turns it off.
- `Config.BlockDeathCredits` and `Config.BlockCommanderDamage`
  (`block_credits.go`, #6796): a lost blocker costs less what the bot's
  own `death_payoff` rows pay for it (the attack side's
  `attackerDeathValue`), its own dies row pays once per firing with
  Teysa's extra triggers, and damage saved from an attacking commander
  is also priced on that commander's track, desperately when the hit
  leaves `BlockChumpLife` or less of 21. `heuristic-noblockcredits`
  turns both off.
- Stitcher's Supplier's "enters or dies" trigger and Elenda's death
  trigger now set `Dies` on their rows (`effects.WhenThisDies` sets it,
  and these two were written by hand).

**Judged blocks** (every `judged` position tagged `block`, Wilson 95%):

| set | develop | with the change | `heuristic-pinned` |
|---|---|---|---|
| the twelve new windows | 3/12 (25%, 9–53) | 9/12 (75%, 47–91) | |
| the twenty already in the suite | 11/20 (55%, 34–74) | 13/20 (65%, 43–82) | |
| **all 32** | **14/32 (44%, 28–61)** | **22/32 (69%, 51–82)** | 8/32 (25%, 13–42) |

Develop's three on the new set are the Stitcher's Supplier and Elenda
windows, which pass on the `dies` flag alone (on the views as logged,
develop passes 11 of 32). The two older positions that now pass are
`judged-4fcf9a01-1707-s1` (the Ophiomancer Snake, a token, is not worth
a Plant; #6701's last window) and `judged-eb7ccfc0-2407-s2` (two chumps
whose deaths drain the last opponent through Bastion and Teysa). No
position anywhere in the suite changed from pass to miss. Three of the
new windows are known misses: Bloodghast's landfall return has no
purpose on its row, so killing it is priced as a card for good
(`judged-21452f36-1882-s1`); Goreclaw kills a Human token for free where
the judge read the attackers as indestructible (`judged-82ddaa66-528-s3`);
and Gray Merchant's spent drain still prices its body at 20 life
(`judged-f7b54caf-1659-s1`).

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, decks from
the `work/s82-cards` dump (35 `reversible_card` printings flattened),
lockstep, turn budget 60, Wilson 95%:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-noblockcosts` | 1000–1007 | 80 | 42 / 36, 53.8% (42.9–64.5), Elo +27 (−50 to +103), 2 draws | 3 current, 0 baseline, 36 split |
| head to head, `--tables all --baseline heuristic-noblockcredits` | 1000–1007 | 80 | 40 / 38, 51.3% (40.4–62.1), Elo +9 (−68 to +85), 2 draws | 1 current, 0 baseline, 38 split |
| `boteval strength --seeds 24`, against the pin | 1000–1023 | 144 | 93 / 51, 64.6% (56.5–71.9), Elo +104 (+45 to +163) | 25 current, 4 pinned, 43 split |
| develop `fc6fbe719` against the pin, same deals | 1000–1023 | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 (+11 to +126) | 18 current, 4 pinned, 50 split |

Both head to heads are noise: the windows are a few per game. Against the
pin the change is seven games and seven deal pairs better than develop
on the same deals, also inside noise. It is kept for the eight
judged blocks it turns to the judge's move (six new windows and two
older ones) with no position in the suite lost: the suite goes from 731 of 897 on develop `6558dff72`
to 742 of 909 (the pin 422 and 425).

## Spare tokens chump inside the next attack (#6791, S75)

`Config.BlockNextAttack` (`block_next_attack.go`): when the life a combat
leaves (life less what connects) is no more than the combat power now
attacking the bot, a block whose new blockers are all creature tokens
(no commander) prices the damage it saves as a desperate block does
(`desperateSaved`, on the life curve). In Dn-9027
(`judged-422b22be-2040-s3`) the bot stopped after three Warrior chumps
at 53 life against ten attackers: 44 through left 9, and the block price
read that as survivable. It now keeps chumping with its twenty spare
Warriors. A creature card still chumps only under `BlockChumpLife`.
`heuristic-nonextattack` turns it off.

The window's label named only "Block Elenda with a Warrior". Elenda,
Edgar and Marauding Blight-Priest already had a chump each, so a further
Warrior on Bartolomé del Presidio or Pawn of Ulamog (the largest
unblocked attackers) now also passes, as the judge's own reasoning reads
("then Edgar and the other large ones"). `judged-13d84be7-1437-s0` (a
Fractal token chumps a 7/7 Karn at 16 life) passes too. The judged
blocks go from 22 to 24 of 32 (75%, 58–87), and the suite from 748 to
750 of 914 on develop `9531ed853`.

Not done here (the rest of #6791): the attackers' death and lifegain
triggers (Cordial Vampire growing on the bot's own chump, Marauding
Blight-Priest's drain) are still not read before a combat is called
survivable; a tap-for-value activation (Captivating Vampire) does not
price the blockers it taps; and `AttackKeepsBlockers` does not see a
crack-back that takes the bot to low life.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-nonextattack` (develop `fc6fbe719` plus #6797/#6796 and this) | 1000–1007 | 80 | 39 / 39, 50.0% (39.2–60.8), 2 draws | none: 39 split |
| `boteval strength --seeds 24` against the pin, with this and #6637's change on top | 1000–1023 | 144 | 92 / 52, 63.9% (55.8–71.3), Elo +99 (+40 to +158); with #6797/#6796 alone 93 / 51, develop 86 / 58 | 24 current, 4 pinned, 44 split |

The head to head is an exact mirror: no such combat came up on these
deals. The change is kept for the judged window it fixes, with no
regression.

## A protection grant in combat (#6637, S75)

`Config.GrantCombatSaves` (`combat_grant.go`). `grantSave` (#4312)
priced Mother of Runes and every other targeted protection,
indestructible or toughness grant only against removal on the stack.
After blockers are declared nothing is on the stack, so the grant was
never priced as a save there. The block price did not count a grant the
bot holds either. In `judged-1ac349a3-605-s2` Thalia, Heretic Cathar 3/2
first strike did not block Danitha, Sword of Hope 2/2 first strike (a
trade, CR 510.4), though an untapped Mother of Runes makes Thalia take
no damage from white (CR 702.16e). With the switch on:

- With nothing on the stack, in the declare blockers or first-strike
  damage step, a grant on the bot's creature that would die to the
  combat damage there saves it when it is protection from a colour every
  creature dealing that damage shares, indestructible (CR 702.12b), or
  toughness enough with no deathtouch among them. The save is priced at
  the creature. Protection's colour is the colour of what deals that
  damage (`combatGrantThreat` in the choice price).
- A lone new blocker that the block would lose counts as living when the
  bot controls an untapped grant it can pay for now that saves it, and
  no blocker already declared needs that grant.

`heuristic-nocombatgrants` turns it off. The judged window passes. The
judged blocks go from 24 to 25 of 32 (78%, 61–89), and the suite from
752 to 753 of 915 on develop `6a5763715`.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-nocombatgrants` (develop `fc6fbe719` plus #6797/#6796, #6791 and this) | 1000–1007 | 80 | 39 / 39, 50.0% (39.2–60.8), 2 draws | none: 39 split |
| `boteval strength --seeds 24` against the pin, the same stack | 1000–1023 | 144 | 92 / 52, 63.9% (55.8–71.3), Elo +99 (+40 to +158); with #6797/#6796 alone 93 / 51, develop 86 / 58 | 24 current, 4 pinned, 44 split |

The head to head is an exact mirror: Mother of Runes is in one deck and
the window is rare. The change is kept for the judged window it fixes
and the save it now makes, with no regression.

## Death drains (#6610, #6595, S75)

`judged-ebe19919-1539-s0` (cast Zulaport Cutthroat, Blood Artist and
Carrion Feeder with Teysa out; the bot cast Sorin) is the last
drain-shaped window of #6610. Its flyers already kill the seat at 5, so
the search left it to the attack; the drain line ends that seat and
the one at 11. `Config.DeathDrains` (see [bot.md](bot.md#death-drains-6610-6595-s75))
counts it, and the position passes. The strength suite's frozen views
carry the new fields (`lose_life_each_opponent`, a drain's target entry,
`death_extra_triggers`, `sacrifice_outlet`) as a live view of the same
window does (120 position files, additive).

On the three curated tables, 32 deals each (seeds 1000–1031), two
seatings, lockstep, develop `45c7c1bab` plus this change, 2026-12-15 UTC,
decks from the `work/s82-cards` dump with its `reversible_card` printings
flattened (and their "A // A" names cut to "A"):

| run | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---:|---|---|---|---|
| against `heuristic-nodeathdrains` | 192 | 103 / 89 | 53.6% (46.6–60.6) | +25 (−24 to +74) | 13: 10 current, 3 other |
| against `heuristic-pinned` | 192 | 105 / 87 | 54.7% (47.6–61.6) | +33 (−17 to +82) | 29: 19 current, 10 pinned |

Head to head the two aristocrats decks gain most (mono-black 9 / 6,
orzhov 13 / 11 wins holding the deck) and no deck loses. Against the pin,
develop measured 106 / 86 on the same deals (#6623), so this is level
with it. The suite is 296 of 310 (judged 38 of 52), one more than
develop, with no new misses.

Sanguine Bond (#6595) is not moved: 16 all-heuristic games on table A
(seeds 9100–9115, rotation, lockstep), cast in 2 of the 6 games it was
offered, the same 2 of 6 with `heuristic-nodeathdrains`. The life its
drains gain adds about 1 to its price, short of the creatures it loses
to.

## Living Death, by whose creatures come back (#6923, S75)

From #3615's round 13 lost games: Living Death was cast at a flat 1.80
right after Day of Judgment had filled an opponent's graveyard. Its six
creatures came back into Purphoros and Witty Roastmaster and killed two
seats in one resolution (A 13012 sw). The card now declares a sacrifice
sweep and `returns_graveyard_creatures`, and `Config.PriceMassReturns`
prices the returns (bot.md [Living Death, by whose creatures come
back](bot.md#living-death-by-whose-creatures-come-back-6923-s75)).
`mass_return_test.go` pins it both ways: refused at 7 life into 17 entry
damage (the undeclared card was cast there), and cast when the bot's own
graveyard holds four 6/6s. `mass-return-6cbdd795-1300-s3` is the A 13012
sw window, replayed on develop `2c5df9b77` with decision logs and Living
Death's view carrying the new declaration. It passes, and the pin misses
it. A graveyard card's view carries no ability rows, so a returning
payoff (Witty Roastmaster) was not counted; Purphoros alone takes the
bot's life there. `Config.RememberEnterPayoffs` (below) now reads it from
the rows the policy saw earlier in the game.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, table A
(mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats, the
deck with Living Death), the same dump and settings as #6918 above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-nomassreturns` | 1000–1015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | none: 16 split |

An exact mirror: no deal reached a Living Death decision that changed.
The change is kept for the decision it fixes, with no regression in the
games or the suite.

### A returning payoff the policy saw earlier (#6923, S75)

`Config.RememberEnterPayoffs` (bot.md [Living Death, by whose creatures
come back](bot.md#living-death-by-whose-creatures-come-back-6923-s75)).
`TestLivingDeathRemembersAReturningRoastmaster` pins it: at 6 life, with
Witty Roastmaster and five other creatures in an opponent's graveyard and
four 6/6s in the bot's, a policy that saw Roastmaster's rows on the
battlefield earlier in the game refuses Living Death (5 damage at 6
life); a fresh policy, or one with the switch off, casts it.

Measured on develop `2414d1280` plus the change, 2026-12-19 UTC, the same
dump and settings as above:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-noenterseen` | curated A, and mixed M1 (both hold mono-black-aristocrats, the Living Death deck, and mono-red-aggro, the Roastmaster deck) | 73000–73011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0, no stalls | none: 24 split |
| against the pin, this change | mixed M1–M8 | 72000–72003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 (−9 to +164) | 9 current, 2 pinned, 21 split |
| against the pin, develop `2414d1280`, same deals | mixed M1–M8 | 72000–72003 | 64 | 39 / 25, the same | 9 current, 2 pinned, 21 split |
| strength suite | | | 1,032 positions | 891, as develop (no new miss); the pin 454 | |

An exact mirror in the head to head: no deal reached a Living Death cast
the memory changed. Against the pin one game of 64 ended on another turn
with the same winner, on M8, which holds no Living Death. Kept for the
decision it fixes, with no regression in games or the suite.

## Every creature's death and a counter doubling (#6595, S75)

Gruul-counters' `never` list carried Bristly Bill, Spine Sower's
doubling ("{3}{G}{G}: Double the number of +1/+1 counters on each
creature you control"): 45 windows in 24 logged games, taken in none,
priced at the flat activation price whatever the board held. It now
declares `doubles_team_counters` and is priced by the counters it puts
(`Config.PriceTeamCounters`). Blood Artist, Falkenrath Noble and Syr
Konrad declare `death_payoff_any_creature`, and their drain yields and
Sanguine Bond's count the opponents' creatures expected to die
(`Config.DeathsAnyCreature`). `heuristic-noengines6` seats both off.
See [bot.md](bot.md#every-creatures-death-and-a-counter-doubling-6595-s75).

Measured on develop `3b2996c94` plus this change, 2026-12-16 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `boteval strength --baseline heuristic-noengines6` | 1000–1031 | 192 | 97 / 95, 50.5% (43.5–57.5), Elo +4 (−45 to +53); same policy won both seatings in 1 deal pair (current), 95 split |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); pairs 15 current, 7 pinned, 50 split |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106); pairs 16 current, 6 pinned, 50 split |

No stall in any run. Against the pin the change is two games below
develop on the same deals, inside the noise the head to head measures
directly. The suite is 323 of 355 (judged 64 of 96) for both, with no
new miss, the pin 222.

Cards, from two 24-game arena runs on table C (seed 9300, rotation,
lockstep), one with each policy holding gruul-counters, and two on
table A (seed 9100) with each holding mono-black-aristocrats: games used
of games offered.

| card | `heuristic` | `heuristic-noengines6` |
|---|---:|---:|
| Bristly Bill's doubling (activate) | 2 of 3 | 0 of 3 |
| Branching Evolution | 3 of 4 | 2 of 3 |
| Sanguine Bond | 3 of 10 | 3 of 10 |

Bristly Bill leaves gruul-counters' `never` list. Its other entries are
right as they stand: Evolution Witness's and Incubation Druid's adapt
does nothing on a creature that already has a +1/+1 counter, which
Grumgully gives every creature as it enters; Benevolent Hydra's row
moves a counter it already has. Sanguine Bond does not move: in most of
its windows no drain is on the battlefield, and the opponents' deaths
add little to the few it sees.

## Draw instants in the end step (#6593, S75)

`Config.HoldDrawsForEndStep` ([bot.md](bot.md#draw-instants-in-the-end-step-before-the-bots-turn-6593-s75))
casts a draw instant in the end step before the bot's turn. All runs are
on develop `45c7c1bab`, 2026-12-15 UTC, with curated decks dealt from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Intervals are Wilson 95% over decided games.

**Where the cards are cast.** The issue's 30 games (`boteval arena
--rotate --lockstep --block-grace 0`, four `heuristic` seats, seeds
9100–9109, 9200–9209, 9300–9309, decision logs), once on develop and once
with the change. No stalls in either.

| card | develop: windows own / opponents', games cast in | with the change: windows own / opponents', games cast in, where |
|---|---|---|
| Fact or Fiction | 161 / 0, 3 of 6, all own main phase | 221 / 16, 5 of 7, all own main phase |
| Pull from Tomorrow | 109 / 13, 4 of 6, all own main phase | 96 / 52, 1 of 4, the end step before its turn |
| Sphinx's Revelation | not offered | 26 / 13, 1 of 1, the end step before its turn |
| Counterspell, Mana Drain | 105 / 9, 9 casts, all on opponents' turns | 115 / 15, 13 casts, all on opponents' turns |

The change made 88 holds in those games (48 Pull from Tomorrow, 36
Sphinx's Revelation, 4 Fact or Fiction). In one game the held Pull from
Tomorrow (X=9) kept seven mana open: on the opponent's turn the bot cast
Path to Exile at Legion Warboss and Mana Drain at Strike It Rich, then
Pull from Tomorrow for X=5 in the end step before its turn. Fact or
Fiction's held mana went to Mana Drain the same way. Fact or Fiction is
still cast mostly in the main phase, as one member of a plan with mana
left after it (ADR 0136 §5) or with two mana or more to spare. The games
where Pull from Tomorrow was not cast are ones where a wipe, Elspeth or
Avenger of Zendikar took the mana at sorcery speed.

Flash creatures (Archivist of Oghma, Cathar Commando) are cast in the
bot's own main phase in both builds. Holding one for the end step gives
up blocking on the opponents' turns, so they are left alone.
Counterspells already wait for an opponent's spell.

**Games** (`boteval strength`: two chairs of each policy, every deal in
both seatings, rotated, lockstep, the same seeded deals for both sides;
no stalls):

| measure | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-noeotdraws` | 1000–1023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5 | 0 / 1, 71 split |
| the same | 2000–2023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5 | 0 / 1, 71 split |
| both batches | | 288 | 142 / 146, 49.3% (43.6–55.1) | 0 / 2 |
| **against `heuristic-pinned`** | 1000–1023 | 144 | **80 / 64, 55.6% (47.4–63.4), Elo +39** | 16 / 8 |
| develop against the pin, same deals | 1000–1023 | 144 | 77 / 67, 53.5% (45.3–61.4), Elo +24 | 16 / 11 |

Replayed with decision logs, the first batch's one-sided deal (table A,
seed 1021) shows no end-step hold at all, so the change did not decide
it. The games cannot separate the change from noise.

**Strength suite:** 323 of 355 with the round-5 judged positions (develop `964a988ba` 322, the pin 222). One new gated position,
`eot-draw-18394f08-1200-s1`: seven untapped lands, the land drop made,
Absorb, An Offer You Can't Refuse and Force of Negation in hand, and
develop casts Pull from Tomorrow for X=5 in its main phase. The change
passes; develop and the pin miss it. No other position moved.

The cast itself is pinned by `eot-fof-4f3d07ed-1434-s2`, a gated position
from a logged game (2026-12-22): the end step before the bot's own turn,
four untapped lands, an empty stack and Fact or Fiction the only instant in
hand. Casting it is right, and passing wastes the mana.

The change also stops the spell floor lifting a draw counted on the
board: Pull from Tomorrow for X=0 (draws nothing, discards one) was
priced +0.10 and cast with two lands in the end step before the bot's
turn.

## The land drop against the turn's mana (#6625, S75)

`Config.LandDropByTurnMana` ([bot.md](bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
All runs: develop `3b2996c94` plus the change, curated tables, decks dealt
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (two chairs of each policy, every deal in
both seatings, rotated, lockstep), 2026-12-16 UTC, no stalls.

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---|---:|---|---|---|---|
| against `heuristic-nolandtempo` | 1000–1031 | 192 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 17: 7 current, 10 other |
| the same | 2000–2031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 16: 8 current, 8 other |
| both batches | | 384 | 189 / 195 | 49.2% (44.3–54.2) | −5 (−40 to +29) | 33: 15 current, 18 other |
| **against `heuristic-pinned`** | 1000–1023 | 144 | **79 / 65** | **54.9% (46.7–62.8)** | **+34 (−23 to +91)** | 23: 15 current, 8 pinned |

The games cannot tell the change from noise. It is kept because it
removes the judged mistakes with no regression: the suite's judged area
goes from 64 to 67 of 96 (`judged-241a8321-122-s3`, `-9dcccd09-133-s3`
and `-eb7ccfc0-304-s2` pass), with no new misses. `judged-ad718dd3-369-s2`
no longer plays Gruul Turf first, but Goldvein Hydra for X=1 (2.99)
outbids Arcane Signet and Nature's Lore (0.80 each), so it stays a known
miss. The 22 frozen views with a shockland in the bot's hand carry
`land_entry: pay_life`, as a live view of the same window now does
(additive, like the `help-opp` re-capture).
## Free blocks, death triggers and the focus by damage (#6608, #6609, S75)

Round 6 of the attack area: `Config.AttackFreeBlocks`,
`Config.AttackDeathTriggers`, `Config.AttackTokenTrades`,
`Config.AttritionOpenSeats` (see
[bot.md](bot.md#an-attacker-goes-at-a-seat-it-connects-with-6609-s75))
and `Config.FocusByDamage` (see
[bot.md](bot.md#an-attacker-is-charged-what-it-is-worth-at-home-6608-s75)).
All runs: develop `3b2996c94` plus the change, `boteval strength`,
curated tables, four seats, `--rotate --lockstep`, turn budget 60, 144
games each, 2026-12-16 UTC, the dump from `work/s82-cards` with its 35
`reversible_card` printings flattened to their front face. Wilson 95%
intervals over decided games; no stalls, no draws.

| run | seeds | result |
|---|---|---|
| head to head, all five on against all five off (`heuristic-noround6attacks`) | 2000–2023 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66); same policy won both seatings in 16 deals (9 current, 7 baseline), 56 split |
| against `heuristic-flatfocus` | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); both seatings in 1 deal (0 / 1) |
| against `heuristic-nofreeblocks` | 2000–2023 | 69 / 75, 47.9% (39.9–56.0), Elo −14 (−71 to +42); both seatings in 13 deals (5 / 8) |
| against `heuristic-nodeathattacks` | 2000–2023 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56); both seatings in 2 deals (1 / 1) |
| against `heuristic-notokentrades` | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); both seatings in 1 deal (0 / 1) |
| against `heuristic-attritionfocus` | 2000–2023 | 78 / 66, 54.2% (46.0–62.1), Elo +29 (−28 to +86); both seatings in 10 deals (8 / 2) |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 77 / 67, 53.5% (45.3–61.4), Elo +24 (−32 to +81); both seatings in 23 deals (14 current, 9 pinned) |

**Suite.** 325 of 355 (develop 323), the pin 222; no position that
passed on develop misses. `judged-7e6d0215-503-s2` (Goreclaw at the open
seat, `AttritionOpenSeats`) and `judged-7326cb51-1337-s0` (Midnight
Reaper, not Teysa into four bodies: `AttackFreeBlocks` and
`AttackDeathTriggers` together) now pass, and their known-miss lines are
gone. `AttackTokenTrades` keeps `judged-ebe19919-966-s0` passing: with
the death triggers alone, Zulaport Cutthroat's death drained enough
through Blood Artist and Teysa that a Soldier token's trade looked
unprofitable to the defender, and the engine attacked. `FocusByDamage`
changes no suite position. `judged-df04bd5c-692-s1` still misses: with
the focus bonus sized, a Goblin's poke at the focus seat is worth +0.58
(0.45 damage at the seat's threat, 0.25 focus, less 0.12 at home)
against a 0.25 bar, so the Goblin would attack even with no focus bonus
at all. What keeps it home is the crack-back's price of the pumped
Hydra's 8 poison at 31 life, not the focus bonus.

The games are noise, as every single pass has been. The changes are kept
for the judged mistakes they remove, with no regression in games or
suite.

## Removal kept for a real threat (#6626, S75)

`Config.KeepAnswers` ([bot.md](bot.md#removal-kept-for-a-real-threat-6626-s75)).
All runs: develop `3b2996c94` plus the change, the curated tables, decks dealt
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (two chairs of each policy, every deal in
both seatings, rotated, lockstep), 2026-12-16 UTC, no stalls.

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---|---:|---|---|---|---|
| against `heuristic-nokeepanswers` | 1000–1031 | 192 | 92 / 100 | 47.9% (41.0–55.0) | −14 (−64 to +35) | 10: 3 current, 7 other |
| the same | 2000–2031 | 192 | 95 / 97 | 49.5% (42.5–56.5) | −4 (−53 to +45) | 11: 5 current, 6 other |
| both batches | | 384 | 187 / 197 | 48.7% (43.7–53.7) | −9 (−44 to +26) | 21: 8 current, 13 other |
| **against `heuristic-pinned`** | 1000–1023 | 144 | **82 / 62** | **56.9% (48.8–64.7)** | **+49 (−8 to +106)** | 24: 17 current, 7 pinned |

The games cannot tell the change from noise. It is kept because it
removes the judged mistakes with no regression: the suite's judged area
goes from 71 to 74 of 96 on develop `378c2e49a` (`judged-152bdc18-352-s2`, `-1b2d34d2-1130-s2`
and `-e3028884-1446-s3` pass), with no new misses. In
`judged-7e6d0215-649-s1` no share of Ureni's damage goes to Old Gnawbone
any more, but the enumerator's even split gives Lion Sash 2 and Ajani's
Pridemate 1, so the bot takes Lion Sash and a Human token, and the
position stays a known miss. The six frozen views showing Sheoldred,
the Apocalypse carry its row's `fires` and `drawer_loses_life`, as a
live view now does (additive).

A first version kept every instant removal, burn included; it held Gut
Shot at a 1/1 (`TestBotPaysGutShotWithManaWhenItHasIt`). A damage pick
is now never kept: it is priced by whether it kills.

**The lethal-first split (round 9).** The enumerator now reshapes a
divided clause aimed wholly at the opponents lethal-first whenever that
kills more of the targets than the even split (`legal/divide_lethal.go`),
so Ureni's X = 3 over Lion Sash and Ajani's Pridemate is offered as 1
and 2, and `judged-7e6d0215-649-s1` passes (its frozen move carries the
split a live enumerator now offers). The enumerator is shared by every
seat, so there is no switch to seat against. `boteval strength --seeds
32` against the pin on develop `800e46342` plus the change (seeds
1000–1031, 192 games, both seatings, no stalls): 113 / 79, 58.9%
(51.8–65.6), Elo +62 (+12 to +112), deals won both ways 26 / 9, the same
winner in all 192 games as develop on the same deals. The suite is 519
of 566, up one, with no new miss.

## The commander's own cast (#6659, S75)

Round 7 judged the bot's play of its own commander: when to cast and
recast it, equipping it, and commander damage. Measured on develop
`22ed7d590`, the three curated tables, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, `--rotate
--lockstep --block-grace 0`, 2026-12-16 UTC.

**What the logs showed.** There were 32 all-heuristic games with decision logs
(B seeds 11000–11015, A 11100–11107, C 11200–11207, no stalls). The
commander was castable at tax 0 and not cast in 41 main-phase windows.
Adeline, Resplendent Cathar waited one to three turns after she was
castable in 9 of 16 seat-games. The zone-change choice was right every
time (104 of 104 sent home; no curated deck recurs its commander from
the graveyard). Every window where a commander's hit was lethal by
commander damage ended in that attack.

**Judged blind.** 50 windows (35 casts and recasts, 6 equips, 8
commander-damage attacks and one more) were judged without the bot's
pick: 34 clear, 16 arguable. Today's heuristic agreed on 19 of the 34. Eleven of
the 15 disagreements are commander casts: Adeline 6, Tatyova before the
land drop or fetch 2, Goreclaw before a big creature 2, Grumgully 1.

**The cause.** The command zone carried no `ability_rows` and no
`purpose`, so a commander's cast was priced as a bare body plus
`CommanderBonus`, whatever it declares. And Adeline's attack trigger
declared nothing, with her `*` power reading 0 off the battlefield.
ADR 0241's third amendment fixes both. The command zone carries the
rows. A new frequency, `you_attack`, and `per_opponent` declare Adeline's
Human for each opponent. `firingRowYield` prices them.
`Config.PriceCommandZoneRows` reads the rows (arena
`heuristic-nocommanderrows` turns it off).

| measurement | result |
|---|---|
| judged windows (34 clear, frozen views given the rows the wire now sends) | 19 → 24 |
| head to head, two seats on against two off, seeds 1000–1031 on each table, both seatings (192 games) | 98 / 94, 51.0% (44.0–58.0), Elo +7 (−42 to +56); won both seatings 11 / 9 |
| commander cast offers passed over, same games | 739 of 1,249 off → 497 of 1,045 on (taken 41% → 52%) |
| Adeline cast offers passed over | 99 of 147 → 59 of 105 |
| strength suite | 34 positions added, passed 24 (the pin 20); all areas 359 of 389, the pin 242 |
| `boteval strength --seeds 32` against the pin (183 of 192 games played before a 30-minute limit, 180 decided) | 109 / 71, 60.6% (53.3–67.4), Elo +74 (+23 to +126); won both seatings 25 / 6; develop in round 6: +58 |

The win rate is noise, but the wrong cast it removes is well beyond
noise. The 34 clear windows are `judged` positions (tags `judged`, the
area, and `commander-cast`, `commander-equip`, `commander-damage` or
`answer-commander`). The 10 still missed are in `known-misses.txt`. Their
issues: #6659 for Tatyova's order, Goreclaw's discount (a cost
modifier, not a firing row), Grumgully and one Adeline window; #6660 for
Council's Judgment, which declares no purpose, and the NetRemoval cap on
a 19/4 Adeline; #3615 for a free Memnite and a Mother of Runes
protection that makes the commander unblockable.

**A God below its devotion (round 9).** Heliod, Sun-Crowned outbid
Adeline on curve in `judged-9cd574ee-398-s3` (8.66 against 5.95)
because a God's cast was priced as its printed 5/5 indestructible body.
`Config.PriceGodDevotion` prices a God cast below its devotion as the
enchantment it enters as (arena `heuristic-nogoddevotion`), and the
window passes. On develop `800e46342` plus the change, curated tables,
seeds 1000–1015, both seatings, lockstep, rotation, 2026-12-17 UTC, no
stalls: against `heuristic-nogoddevotion`, 96 games, 49 / 47, 51.0%
(41.2–60.8), Elo +7 (−62 to +76), deals won both ways 1 / 0; against the
pin, 58 / 38, 60.4% (50.4–69.6), Elo +73 (+3 to +144), with one game of
96 won by the other side than on develop (develop 59 / 37 on the same
deals).

## Mulligans and the first three turns (#3615, S75)

Round 7 of #3615, on the keep or mulligan and the bot's own turns 1–3.
Develop `22ed7d590`, 144 all-heuristic four-seat games on the curated
tables (48 per table, seeds 13000–13047, 14000–14047 and 15000–15047,
`--rotate --lockstep --block-grace 0`, turn budget 4 so each game ends
after every seat's third turn, decision logs in `all` mode), decks
dealt from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened. The free first mulligan is CR 103.5c's (ADR 0168).

**Keeps, all 757 keep windows.** Every 0–1 land seven with a free
mulligan on offer was mulliganed (159 of 159), and every six-land one
(6 of 6). A two-land seven with nothing castable by two mana was
mulliganed when the mulligan was free (14 of 15) and kept when it cost
a card (13 of 13), as `KeepNeedsCast` (#2693) intends. Six hands could
cast none of their spells for colour; four were kept.

**Turns 1–3.** In the precombat-main windows where a ramp card (a rock,
a dork or a land-fetching spell) was castable, the bot cast a ramp card
in 337, another spell in 76 and passed in 6. The six passes were rocks
cast later in the postcombat main (`IdleLateRocks`), or a hand holding
up Cyclonic Rift. No turn played no land while one was in hand.

**Judged blind.** Two judging passes saw a sampled window's board, hand,
command zone and legal moves, never the bot's pick: 32 keep windows,
sampled by hand shape (more of the borderline ones), and 36 turn 1–3
windows (land choice, ramp against another spell, several casts).

| sample | windows | clear | bot agrees on clear | arguable | bot agrees on arguable |
|---|---:|---:|---:|---:|---:|
| keep or mulligan | 32 | 19 | 17 | 13 | 7 |
| turns 1–3 | 36 | 25 | 11 | 11 | 7 |

The clear disagreements:

- #6653: two keeps of a hand whose lands cast none of its spells, or
  only a one-mana burn spell (2).
- #6654: which land to play (7): an untapped land tied on price with a
  better one, so the move order chose (5), and a fastland not played
  while it still enters untapped (2).
- #6655: turn 2–3 casts with no single cause (7): the commander on
  curve, dorks over a rock with no land in hand, a rock over a two-drop,
  removal at a small creature over Mind Stone.

**In the suite.** The 44 clear windows are strength-suite positions in
the area `judged` (`judged-<game>-<seq>-s<seat>`, second tag `mulligan`
or `opening`, third the hand shape or window kind): the 19 keep windows
with #6653's change, the 25 turn 1–3 windows with #6654's. Disagreements
reject the bot's move and sit in `known-misses.txt` until fixed.

### A hand that casts nothing (#6653)

`Config.KeepNeedsColour` ([bot.md](bot.md#the-mulligan-checks-for-something-to-cast-2693)).
Develop `22ed7d590` plus the change, `boteval strength --baseline
heuristic-keepscrewed --seeds 32` (curated tables, seeds 1000–1031, two
seatings, rotated, lockstep), 2026-12-16 UTC, no stalls:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| against `heuristic-keepscrewed` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 0 / 96 |
| this change against the pin | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |

No deal in the 192 games dealt a seat such a hand, so the games are the
same game for game, and against the pin (seeds 1000–1031) the change
plays develop's games: develop `22ed7d590` gives the same 110 / 82. The change is kept for the clear mistake it
removes: `judged-82bca27a-5-s3` (two Plains and five black spells,
kept with a card's mulligan on offer) passes, and no other position
changes: with the 19 keep windows the suite is 374 positions, of which
develop passes 352, this change 353 and the pin 239.
`judged-479e2886-1-s3` (two Mountains, Wild Slash and white spells)
stays a known miss.

### Which land to play (#6654)

`Config.LandDropColours` ([bot.md](bot.md#which-land-to-play-by-the-colours-the-hand-asks-for-6654-s75)).
Develop `22ed7d590` plus the change, curated tables, two seatings,
rotated, lockstep, 2026-12-16 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nolandcolours` | 1000–1031 | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 17 / 14 / 65 |
| the same | 2000–2031 | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 14 / 11 / 71 |
| both batches | | 384 | 198 / 186 | 51.6% (46.6–56.5) | +11 (−24 to +46) | 31 / 25 / 136 |
| develop against the pin | 1000–1031 | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |
| this change and #6653's against the pin | 1000–1031 | 192 | 106 / 86 | 55.2% (48.1–62.1) | +36 (−13 to +86) | 22 / 12 / 62 |

The head to head leans the change's way in both batches and cannot
tell it from noise. Against the pin it is four games behind develop on
the same deals, well inside either interval; the pin's games and
develop's part at their first different move, so that comparison is
the noisier one. It is kept because it removes the judged mistakes:
`judged-cd4ba2ab-316-s3` (Forest, not Mountain, into a green hand),
`-e96c9333-430-s3` (Forest over Rogue's Passage), `-ba2fb40c-403-s2`
(Island over Treasure Vault), `-791dca7d-354-s3` (Volcanic Island over
a basic Island) and `-2485a7fe-445-s1` (Scrubland over Silent Clearing)
now pass, and no other position changes. With the 25 turn 1–3 windows
the suite is 399 positions: develop passes 363, this change and
#6653's 369, the pin 249. The nine misses left are #6655's casts, one
#6625 tapland and the two fastland windows. The opening-roll pin's
three seeds play the same moves; only the logged land-drop prices
change, so their digests are re-pinned.


**The fastland (round 9).** A fastland's "enters tapped unless you
control two or fewer other lands" now crosses as
`land_entry_other_lands_at_most`, and the land order reads it by the
bot's own land count and plays a fastland while it still enters
untapped. `judged-287e7f5a-334-s0` and `judged-2485a7fe-231-s0` pass, so
all seven of the issue's windows do; the frozen views showing a fastland
carry the new field, as a live view does (additive). On develop
`800e46342` plus the change, curated tables, both seatings, lockstep,
rotation, 2026-12-17 UTC, no stalls: against `heuristic-nolandcolours`
(the whole `LandDropColours` switch), seeds 1000–1015, 96 games, 50 / 46,
52.1% (42.2–61.8), Elo +14 (−55 to +84), deals won both ways 7 / 5;
against the pin, the same seeds, 59 / 37, Elo +81 (+10 to +152), the same
winner in all 96 games as develop on the same deals.

## Openings and mulligans, round 11 (#6702)

Round 11 of #3615, on the keep or mulligan and each seat's own turns
1–4. Develop `98c3df32e`, 252 four-seat games: two `heuristic` seats
against two `heuristic-pinned`, `--rotate --lockstep --block-grace 0`,
turn budget 60, on the three curated tables (84 games each, seeds
15000–15083), decks dealt from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, decision logs in `all` mode,
2026-12-17 UTC. No game stalled. The heuristic won 159 of 504
seat-games, 31.5% (27.6–35.7), the pin 93, 18.5% (15.3–22.1).

**Kept hands.** By the lands in the kept seven that make mana by
themselves, and whether it held a rock or a dork ("+r"):

| kept | heuristic: seat-games, wins (95% CI) | pin: seat-games, wins (95% CI) |
|---|---|---|
| no land | 3, 0 | — |
| 1 land | — | 3, 2 |
| 2 lands | 108, 25.9% (18.6–34.9) | 109, 16.5% (10.7–24.6) |
| 2 lands +r | 74, 28.4% (19.4–39.5) | 76, 9.2% (4.5–17.8) |
| 3 lands | 125, 30.4% (23.0–38.9) | 116, 19.8% (13.6–28.0) |
| 3 lands +r | 69, 37.7% (27.2–49.5) | 71, 22.5% (14.4–33.5) |
| 4 lands | 89 (21 +r), 34.8% | 90 (27 +r), 22.2% |
| 5–6 lands | 36 (7 +r), 41.7% | 39 (7 +r), 17.9% |

The heuristic mulliganed 164 times (0.33 a seat-game), the pin 176.
Its two-land sevens kept on the free mulligan won about as often with
no ramp (22 of 76, 28.9%) as with it (16 of 54, 29.6%). The three
no-land keeps were all at seed 15082 (esper-control, boros-voltron,
orzhov-aristocrats), kept "out of mulligans", and all lost.

**Turns 1–4.** Of the heuristic's 2016 own turns 1–4, none played no
land while one was in hand (the pin: none); 141 had no land to play
(the pin 133). At the last main-phase pass of 146 of them (the pin 47)
an untapped mana source was left with a cast on offer, 88 with two or
more. Most are held instants (`hold for an opponent's turn`, 46; hold-up
for a counter or protection), and "nothing worth doing" with only a
reactive spell, an X spell or a card that needs a target in hand (37).
The heuristic cast its commander by its own turn 2 in 18 seat-games, by
turn 3 in 164 and by turn 4 in 184; 138 had not cast it by turn 4 (the
pin: 15, 150, 87 and 252). Fetch lands were cracked the turn they were
played in 81 of 82 drops. Two land-order causes were filed:
checklands and slowlands read as untapped (#6775: Deserted Beach over
Island with Sol Ring on turn 1, seed 15040) and a shockland played
tapped before a tapland on an idle turn (#6776: Hallowed Fountain then
Bojuka Bog, seeds 15002 and 15004).

### The fix (#6702)

`Config.KeepCountsManaLands` and `Config.MulliganNoLandTo`
([bot.md](bot.md#the-mulligan-checks-for-something-to-cast-2693)). Two
of round 9's three judged keeps pass (`judged-a8d07aa9-7-s3`, a no-land
seven after two mulligans; `judged-d76071dc-6-s0`, Cabal Coffers and
Myriad Landscape) and no other position changes: the suite is 667 of
829 against develop's 665 (`92e2f6c21`). Develop `98c3df32e` plus the change,
`boteval strength --baseline heuristic-oldkeeps`, 2026-12-17 UTC, no
stalls:

| run | seeds | games | current / other | share (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|
| against `heuristic-oldkeeps` | 1000–1031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | 0 / 0 / 96 |
| against `heuristic-oldkeeps` | 15080–15083 | 24 | 11 / 13 | 45.8% (27.9–64.9) | 0 / 1 / 11 |

No deal in seeds 1000–1031 dealt a seat a hand the change reads
differently, so those games are the same game for game. Seed 15082
deals the no-land hands; the one deal won both ways went to the old
keep, which is a single deal. The change is kept for the clear mistake
it removes.

`judged-eac0a6d6-4-s1` (two lands, no ramp, a seven-drop and Lightning
Greaves on the free mulligan) stays a known miss. `KeepTwoLandsNeedRamp`
ships it (and every two-land seven with no rock, dork or land search its
lands cast) and stays off: against today's heuristic on seeds
1000–1031 (192 games) it won 96 of 192, 50.0% (43.0–57.0), Elo +0,
8 deals both ways each and 80 split, the same null result as the
measurement in "Mana, land drops, mulligans and the commander's first
cast" above. The done-when's narrower hand, two lands and nothing
castable below four, is already shipped on the free mulligan by
`KeepNeedsCast`; that position's hand casts Lightning Greaves and
Ripples of Undeath on turn 2.

## A one-land six mulliganed to five (#6702, S75)

`Config.MulliganOneLandTo` ([bot.md](bot.md#the-mulligan-checks-for-something-to-cast-2693)). Round 11's
wide-table losses kept two one-land sixes after the free mulligan and a
second one: `judged-d9da91c1-6-s2` (Forest, Llanowar Elves and five
spells) and `judged-db20d5e1-6-s2` (a lone Swamp), both judged a
mulligan. The keep stopped at `MaxMulligans`, which counts the free
mulligan, and at the stop at six. The rule ships a hand with exactly one
land that makes mana only where those stops would keep it, while the
next hand holds five; at seven or eight cards the land floor already
ships it with its own reason, so the seeded arena pins
(`opening_roll_pin_test.go`) are unchanged.

Develop `fc6fbe719` plus the change, `boteval strength`, two seatings,
rotated, lockstep, turn budget 60, 2026-12-18 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-keeponeland`, tables A–E | 1000–1015 | 160 | 79 / 77, 4 draws | 50.6% (42.9–58.4) | +4 (−50 to +59) | 3 / 2 / 73, 2 with a draw |
| against `heuristic-keeponeland`, precon tables | 1000–1007 | 96 | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 2 / 1 / 45 |
| this change against the pin, curated | 1000–1023 | 144 | 90 / 54 | 62.5% (54.4–70.0) | +89 (+30 to +147) | 21 / 3 / 48 |
| develop against the pin, same deals | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 18 / 4 / 50 |

The head to head is noise: one-land sixes at the stop are rare. Against
the pin the change wins four games more than develop on the same deals,
also inside the noise. It is kept for the decision it fixes, with no
regression: the suite is 734 of 897 against develop `8044301db`'s 732,
the two windows pass, and no other position changes.

## Opening audit: mulligans, the bottom and turns 1–3 (#3615, S75)

`feat/bot-r11-ramp1-1` (develop plus the owner's ramp-first rule), 224
four-seat games, all four seats `heuristic`: 56 mixed tables of four
decks drawn from the curated, wide and precon pools, four rotated games
each, seeds 123000–123223, `--lockstep --block-grace 0`, turn budget 60,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, 2026-12-21 UTC. Every game had a winner and none
stalled.

**Judged blind.** Three judges saw each position without the bot's
move; each disagreement was then reviewed a second time with it.

| area | windows | agree | judge calls the bot's move a clear mistake |
|---|---:|---:|---:|
| keep or mulligan (all 44 non-trivial mulligans, 150 hard keeps, 25 random keeps) | 219 | 178 (81%) | 9 |
| the London bottom | 54 | 36 (21 the judge's pick, 15 one it accepts) | 6 |
| own turns 1–3, the whole main phase (120 decision-rich turns) | 120 | 56 same plan | see below |

The nine clear mulligan disagreements are all two-land sevens kept
because one cheap card is castable (Soul Snare, Amulet of Vigor, Nested
Shambler): the free-mulligan family of #6702, whose ship rule measured as
noise twice, so it is not retried. In the bottom pick the bot put its
ramp under the deck: five of its six clear mistakes are a Simic Signet
(twice), Commander's Sphere, Mind Stone and Three Visits. Of the turns,
the second review cleared most differences (the judge miscounted
Admiral Brass and Disa at four mana; Aminatou and Hakbal were not legal
casts); one land choice stands (seed 123099: Prairie Stream tapped over
an untapped Breeding Pool that casts Kynaios and Tiro on curve), and the
rest are ramp-first windows the owner's rule already covers.

**Win rate by the hand kept** (896 seat-games; "expected" sums each
deck's leave-one-out win rate, so a deck's strength is taken out):

| kept | seat-games | wins | expected | win % (95% CI) |
|---|---:|---:|---:|---|
| 2 lands that make mana, no ramp | 161 | 33 | 39.9 | 20.5 (15.0–27.4) |
| 2 lands, ramp | 141 | 38 | 35.8 | 27.0 (20.3–34.8) |
| 3 lands | 334 | 83 | 86.0 | 24.9 (20.5–29.8) |
| 4 lands | 194 | 53 | 45.3 | 27.3 (21.5–34.0) |
| 5 lands | 63 | 17 | 16.4 | 27.0 (17.6–39.0) |
| no castable spell of mana value 2 or less | 141 | 27 | 31.7 | 19.1 (13.5–26.4) |
| every spell's colours made by the kept lands | 504 | 143 | 136.9 | 28.4 (24.6–32.5) |
| some spell's colours not made | 390 | 81 | 86.6 | 20.8 (17.0–25.1) |
| no mulligan | 652 | 176 | 165.0 | 27.0 (23.7–30.5) |
| one mulligan (the free one) | 190 | 35 | 45.9 | 18.4 (13.6–24.5) |
| two or more | 54 | 13 | 13.1 | 24.1 (14.6–36.9) |

Once the deck is taken out the colour split mostly goes (81 wins against
86.6 expected): three-colour precons strand more spells and lose more.
Two lands with no ramp and the free mulligan both run about seven and
eleven wins under expectation, inside the noise of one run.

### The bottom by the hand it keeps

`Config.OpeningBottom` ([bot.md](bot.md#which-cards-a-keep-puts-on-the-bottom-3615)).
Replayed on the 40 bottom windows logged in full: the bot's pick is the
judge's or one the judge accepts in 31 (27 off) and a clear mistake in 1
(5 off). Five of them are strength-suite positions (`london-bottom`):
the suite is 933 of 1045 (judged 578 of 690), 928 off, and no other
position changes. Seed 31's arena pin is re-pinned by hand: the same
moves, a new logged reason.

| run | seeds | games | current / other | share (95% CI) | Elo | deal pairs won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| on against `heuristic-oldbottoms`, curated | 123000–123035 | 216 | 108 / 108 | 50.0% (43.4–56.6) | +0 (−46 to +46) | 0 / 0 / 108 |
| on against the pin, curated | 123000–123023 | 144 | 85 / 59 | 59.0% (50.9–66.7) | +63 (+6 to +121) | 20 / 7 / 45 |
| off against the pin, same deals | 123000–123023 | 144 | 85 / 59 | 59.0% (50.9–66.7) | +63 (+6 to +121) | 20 / 7 / 45 |

The curated decks rarely take a second mulligan, so the two policies
played the same games; the change is kept for the clear mistake it
removes, with no regression.

## Wipes and the stack, judged (#3615 round 7, S75)

The round-7 judged set looks at two areas only: casting a mass wipe, and
whether to counter an opponent's spell. 40 all-heuristic four-seat games
with decision logs on develop `22ed7d590`, tables A and C (seeds
11000–11019 and 11100–11119, `--rotate --lockstep --block-grace 0`, no
stalls), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. 146 windows were sampled: every
window offering a counterspell against an opponent's spell (63), every
own-main-phase window offering a wipe priced above −1 or where one was
cast (77), and six creature casts made the turn before the bot's own
wipe. Five blind passes judged them, never seeing the bot's pick.

| area | windows | judged | heuristic agrees |
|---|---:|---:|---|
| counter an opponent's spell | 63 | 45 | 30 (67%, 52–79) |
| cast a wipe | 77 | 41 | 29 (71%, 55–82) |
| creature before the bot's own wipe | 6 | 3 | 2 |

The 81 judged windows that turn on a wipe or a counter are strength-suite
positions (`judged-<game>-<seq>-s<seat>`, second tag `response`, `cast`
or `politics`); the 21 disagreements are in `known-misses.txt` against
#6657 (counters) and #6658 (wipes). Casting a creature before the bot's
own wipe was agreed with, so nothing is asked of it. One removal window
(Damn on the bot's own Consecrated Sphinx) is #6662, outside this area.

### A wipe kept for a board worth wiping (#6658)

`Config.KeepWipeReserve`, described in
[bot.md](bot.md#a-wipe-kept-for-a-board-worth-wiping-6658-s75). It passes
4 of the 6 wipe disagreements it targets: `judged-95e4b010-476-s1`,
`judged-d33b07ff-591-s1`, `judged-0dcc07de-1350-s3` and
`judged-2d9fb3ec-906-s0`, and none of the 30 agreed wipe windows turns.
`judged-b1ff2c1d-1616-s3` (1v1, the opponent holding one card, so the
reserve is small) and `judged-d3615cc7-559-s3` (Avenger of Zendikar's
Plants are not yet big enough on the board to price) stay misses, with
`judged-41e22c68-1382-s2` (Day of Judgment with Syr Konrad out). Develop
`22ed7d590`, the three curated tables, seeds 1000–1031, two seatings,
lockstep, 2026-12-16 UTC:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-nowipereserve` | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 5 / 2 / 89 |
| develop against the pin | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |
| this change against the pin | 192 | 108 / 84 | 56.2% (49.2–63.1) | +44 (−6 to +93) | 26 / 14 / 56 |

The games cannot tell it from noise (a cheap wipe held back rarely
decides a game); it is kept for the decisions it fixes. The strength
suite goes from 429 to 433 of 480 on develop `6b39c6f00`, the pin 305.

### A counter priced by what the spell would do (#6657)

`Config.PriceCounterThreat`, described in
[bot.md](bot.md#a-counter-priced-by-what-the-spell-would-do-6657-s75).
It passes 11 of the 12 counter disagreements it targets (the counters on
Preordain, Faithless Looting, Arcane Signet, Night's Whisper, Raise the
Alarm, Big Score, Eureka Moment, Generous Plunderer, Pull from Tomorrow,
Utter End at a Ledger Shredder and Bite Down between two other seats) and
none of the 30 agreed counter windows turns. `judged-b1ff2c1d-1510-s3`
stays a miss: ScoreEval prices that Damnation near even, the opponents
losing a 3/1, a 4/2 and a token, and a commander lost to a wipe is not
charged its tax. The two Mana Drain-over-Counterspell windows stay too.
The frozen view of `judged-8cd2a400-2237-s3` gained the overloaded
Damn's `alternative_costs`, which the protocol now sends on the stack (an
additive change; positions are not snapshot fixtures).

Develop `22ed7d590`, the three curated tables, two seatings, lockstep,
192 games a run, 2026-12-16 UTC. The first version kept a counter at the
whole reserve whatever the opponents held; the kept one scales the
reserve by their mean hand over four:

| run | seeds | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---|---|---|---|
| first version vs `heuristic-nocounterthreat` | 1000–1031 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 5 / 8 / 83 |
| first version vs `heuristic-nocounterthreat` | 2000–2031 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 3 / 6 / 87 |
| **kept version** vs `heuristic-nocounterthreat` | 1000–1031 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 7 / 7 / 82 |
| **kept version** vs `heuristic-nocounterthreat` | 2000–2031 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 4 / 7 / 85 |
| develop vs the pin | 1000–1031 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |
| **kept version** vs the pin | 1000–1031 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 26 / 12 / 58 |

Over both head-to-head batches the kept version wins 189 of 384 (49.2%,
44.3–54.2), deals won both ways 11 and 14: no difference the games can
see, and against the pin it matches develop exactly. It is kept for the
eleven clearly wrong counters it removes. The strength suite goes from
433 to 444 of 480 on develop `c988e7176`, the pin 305.


**Mana Drain's refund and the commander (round 9).** Mana Drain declares
`counter_refunds_mana`, and the refund is priced at half of
`SpellPerMana` a mana of the countered spell, so `judged-c5f40132-1204-s3`
and `-1482-s3` pass. A sweep that takes the bot's commander charges its
tax and is never a kept counter's target; `judged-b1ff2c1d-1510-s3` still
misses, because Force of Negation pitching Counterspell prices 1.35,
under the 1.50 instant bar. On develop `800e46342` plus the change,
curated tables, both seatings, lockstep, rotation, 2026-12-17 UTC, no
stalls: against `heuristic-nocounterthreat` (the whole switch, #6675 and
this), seeds 1000–1031, 192 games, 97 / 95, 50.5% (43.5–57.5), Elo +4
(−45 to +53), deals won both ways 8 / 7; against the pin, seeds
1000–1015, 96 games, 60 / 36, 62.5% (52.5–71.5), Elo +89 (+17 to +160),
develop 59 / 37 on the same deals (one game of 96 went the other way).
## A wipe in the plan (#6710, S75)

Two of the 100 games the heuristic lost to the pin in #3615's lost-games
pass (see [Learning from lost games](#learning-from-lost-games-3615-round-9-s75))
turned on a turn plan that lost its wipe. In A 5015, Mulldrifter was cast
before its own Damnation. In A 5020, the two-turn rock comparison put
Damnation off a turn for Solemn Simulacrum, against six Goblins and
Purphoros. `Config.PlanKeepsSweeps` (bot.md [A wipe in the
plan](bot.md#a-wipe-in-the-plan-6710-s75)) fixes both. The two windows are
judged positions `judged-0e2bbafc-2463-s1` and `judged-9a2bf9a0-1374-s3`:
develop misses both, and the change passes both. The suite goes from 518 of
566 to 520 of 568, with no new miss.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nosweepplan`, curated | 1000–1031 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0 (−49 to +49) | 0 / 0, 96 split |
| `boteval strength` against the pin, curated, develop `800e46342` | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 19 / 7 |
| the same with this change | 1000–1023 | 144 | 84 / 60, identical: no game's winner moved | 19 / 7 |

A wipe with a drawing body, or a rock against a wipe, is a rare window, so
the games cannot see the change. It is kept for the decision it fixes.

## The wipe that saves it (#6722, S75)

Nine of the 100 games the heuristic lost to the pin in
[Learning from lost games](#learning-from-lost-games-3615-round-9-s75)
turned on a wipe held in hand. Three causes, each with a position:

| window | what happened | cause | now |
|---|---|---|---|
| D 5007 sw seq 2417 (`judged-42119cdf-2417-s2`), D 5014 sw seq 2746 (`judged-f3a8da02-2746-s1`) | Olivia's Wrath held against 31 Plants, and against a board a Vampire swing then kills | the Wrath's X read as the move's X, 0 (#6703, fixed by #6738). The two frozen views still carried the old declaration, so they stayed misses after #6738; they now carry the sweep the wire sends today | pass |
| `judged-f855b256-1803-s3` | Kynaios and Tiro cast, then Blasphemous Act would kill it | the turn plan kept a body that adds mana (Kynaios's end-step land) before its own sweep | pass, `Config.PlanSweepsPaidFirst` |
| E 5022 un seq 2018 (`plan-sweep-f1022c92-2018-s0`, replayed on `800e46342`) | Austere Command ranked first at 22.09, Kynaios cast instead | the two-turn rock comparison put the sweep off a turn (#6710, fixed by #6744 since) | pass on develop; a new position |
| E 5009 un seq 739 (replayed) | Moraug cast over a one-mana Blasphemous Act | not a displaced top pick: the Act prices about 0, because it kills the bot's own 6/6 Alexios at 21 life in round 5. Blind, unclear | left alone |

`Config.PlanSweepsPaidFirst` (on, `plan_sweep.go`) moves a body the
plan's sweep would remove after the sweep even when the body adds mana,
when the mana on hand pays every sweep in the window without it.
`heuristic-rampbeforesweep` seats today's heuristic without it. The suite
goes from 669 of 831 on develop `cc1808b6e` to 673 of 832 (the pin 414),
with no new miss. Wide tables (the decks with wipes), both seatings,
lockstep, rotation, 2026-12-17 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both seatings (current / other) |
|---|---|---:|---|---|---|---|
| head to head against `heuristic-rampbeforesweep` | 1000–1031 | 128 (2 draws) | 63 / 63 | 50.0% (41.4–58.6) | +0 (−60 to +60) | 1 / 1 |
| develop `98c3df32e` against the pin | 1000–1015 | 64 (2 draws) | 34 / 28 | 54.8% (42.5–66.6) | +34 (−52 to +120) | 7 / 4 |
| this change against the pin | 1000–1015 | 64 (2 draws) | 34 / 28 | identical: no game's winner moved | | 7 / 4 |

A ramp body before a wipe that kills it is a rare window, so the games
cannot see it. It is kept for the decision it fixes.

## An "up to N targets" clause's fullest set (#6716, S75)

Lord Windgrace's −11 ("Destroy up to six target nonland permanents") was
fired at one permanent in four of the games the heuristic lost to the pin
in [Learning from lost games](#learning-from-lost-games-3615-round-9-s75)
(E 5014 un, E 5015 un, E 5017 un, E 5008 un). The enumerator's cap was
spent on single picks, so no larger set was offered. With
`Config.FullestTargetSets` (bot.md [An "up to N targets" clause's fullest
set](bot.md#an-up-to-n-targets-clauses-fullest-set-6716-s75)) the clause is
also offered its fullest set on each side of the table, and
`TestWindgraceMinusElevenDestroysSixOpposingPermanents` (botarena, on the
real engine and enumerator) has the heuristic fire the −11 at six of twelve
opposing creatures and none of its own. The suite cannot hold the lost
games' windows, since a position freezes the move list it was offered, so
the suite does not change.

Wide tables (jund-landfall holds Windgrace), both seatings, lockstep,
rotation, develop `98c3df32e`, 2026-12-17 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both seatings (current / other) |
|---|---|---:|---|---|---|---|
| head to head against `heuristic-singletargets` | 1000–1031 | 128 (3 draws) | 62 / 63 | 49.6% (41.0–58.2) | −3 (−63 to +58) | 1 / 2 |
| develop against the pin | 1000–1015 | 64 (2 draws) | 34 / 28 | 54.8% (42.5–66.6) | +34 (−52 to +120) | 7 / 4 |
| this change against the pin | 1000–1015 | 64 | 39 / 25 | 60.9% (48.7–71.9) | +77 (−9 to +164) | 10 / 3 |

Eight of the 64 games against the pin changed winner. Neither run can tell
the change from noise. It is kept for the decision it fixes, and because
it removes a move the engine allowed but never offered.

## Trigger ordering and trigger choices (#3615 round 8, S75)

Round 8 looked at how the heuristic answers its own triggers: the order
of a simultaneous batch (CR 603.3b), "you may" prompts, and the target
of its own trigger. 56 all-heuristic four-seat games with decision logs
on develop `c988e7176`, the five strength tables (seeds 20000–20411,
`--rotate --lockstep --block-grace 0`, no stalls), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
1,201 windows were kept: every `trigger_order` prompt, every
`trigger_prompt`, and every `pick_target` the seat owed.

- **Trigger order (#6676).** Every ordering scored 0.5, so the declared
  order won. Most batches on these tables do not care (Purphoros and
  another pinger, Syr Konrad and Dictate of Erebos), but the bot drew
  before it scried and took City of Brass's damage before Y'shtola's
  life. `Config.OrderTriggers` changes 7 of the logged windows, each the
  right way round.
- **"You may" (no issue).** Consecrated Sphinx, Rhystic Study, Solemn
  Simulacrum, Sun Titan, Avenger of Zendikar, Bloodghast, Undead Butler,
  Reclamation Sage, Loran of the Third Path and World Shaper: every
  answer was yes, and every yes helped.
- **Trigger targets (#6679).** A trigger's pick ignored what its row
  declares.

### The order of the bot's own triggers (#6676)

`Config.OrderTriggers`, described in
[bot.md](bot.md#the-order-of-its-own-triggers-6676-s75). Three
strength-suite positions from the logged windows, gated on the heuristic
(`trigger-order-*`, area `choice`): Temple of Mystery's scry against
Tatyova's landfall draw, alone, with two token makers, and twice over.
The pin fails all three. Develop `2cb92846c`, the curated tables, seeds
1000–1031, two seatings, lockstep, rotation, 2026-12-16 UTC:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-notriggerorder`, curated | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 0 / 96 |
| head to head, wide tables, seeds 1000–1015 | 64 | 32 / 32 | 50.0% (38.1–61.9) | +0 (−84 to +84) | 0 / 0 / 32 |
| this change against the pin | 192 | 108 / 84 | 56.2% (49.2–63.1) | +44 (−6 to +93) | 27 / 15 / 54 |

Both head-to-head runs are exact mirrors: no deal's result moved, so no
ordering the change makes came up in a way that decided a game (the
head-to-head runs were on `c988e7176`, before #6674 and #6675). It is
kept for the decisions it fixes. The strength suite goes from 444 of 480
on develop to 447 of 483, the pin 305.

## Trigger prompts a player sees (#6720, S75)

How often a seat is asked a trigger question, and whether any of those
answers is forced. Decision logs of 20 all-heuristic four-seat games,
4 each on curated tables A, B and C and wide tables D and E (seeds
11000–11003, 11100–11103, 11200–11203, 11300–11303, 11400–11403,
`--rotate --lockstep --decision-log`), decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, 2026-12-17 UTC.
Each prompt a seat owed was counted once (by game and choice id), as a
human in that seat would see it.

| prompt | count | per game | forced? |
|---|---:|---:|---|
| `trigger_order` (CR 603.3b) | 131 (449 triggers) | 6.6 | none. No batch of identical copies was asked (#1968 skips them); 107 named a row the engine cannot describe, 17 a permanent that reacts, 7 another conflict |
| `pick_target` for a trigger (CR 603.3d) | 124 | 6.2 | none. No prompt had one legal candidate and a minimum of 1; the smallest had 2 |
| `trigger_prompt` ("you may") | 71 | 3.6 | 54 offer a standing answer (ADR 0127); the 17 that do not each carry a real choice (Sun Titan's and Ob Nixilis' targets, Reclamation Sage or Noxious Gearhulk destroying one of yours, Hammer of Nazahn's attach) |

No forced trigger prompt was left to remove. On the first 12 games
(tables A–C), the 79 order prompts held 296 triggers: placed by hand
that is 375 clicks, and one click each since #6689 pre-sorts the prompt
(`trigger_order_suggested`). The game ordered 59 more batches itself
(151 triggers), which #6697 now logs. A seat in "never" mode still gets
the triggered order rather than the suggested one (#6721).

**The 320-game rerun.** The audit was rerun at scale on develop
`98c3df32e`: 320 all-heuristic four-seat games, 40 on each of curated
tables A–C, wide tables D–E and the precon tables blc, lcc and mkc
(seeds 12000 + 100 × table + game, rotation, lockstep, no stall), decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, the views carrying printed ability text as the live server's
do (#6752), 2026-12-17 UTC. `TestPromptAudit`
(`botarena/prompt_audit_test.go`) reruns it: set
`CMDCTRL_PROMPT_AUDIT_OUT` to a JSONL path and `CMDCTRL_SCRYFALL_DUMP`
(`CMDCTRL_PROMPT_AUDIT_GAMES` sets the games per table). It writes each
prompt a seat owed once, by game and choice id, with what a human in that
seat would be offered: a pick's legal targets and count, the moves that
answer it, a trigger order's batch with its printed text and the view's
suggested order. Counts are for the whole table; a seat sees about a
quarter.

| prompt | count | per game (median, 90th percentile) | one legal answer | what a player sees |
|---|---:|---|---:|---|
| `pick_target` (CR 603.3d) | 3,823 | 11.9 (7, 29) | 578 (15%) | the client picks the lone target without a click (#3264's `lonePick`) |
| `trigger_order` (CR 603.3b) | 2,668 (8,650 triggers) | 8.3 (7, 16) | 0 | one click: pre-sorted (#6689); identical batches never ask (#1968) |
| `trigger_prompt` ("you may", CR 603.5) | 2,073 | 6.5 (3, 16) | 0 | 1,752 (85%) offer a standing answer (ADR 0127); the 321 that do not each carry a real choice |
| `mode_pick` (CR 603.3c) | 156 | 0.5 (0, 1) | 5 | asked; #6805 |
| `pay_unless` (an "unless" a trigger asks) | 1,271 | 4.0 (1, 12) | 473 (37%) decline only | asked; #6804 asks the owner |

The 20-game count above found no lone target; at scale 15% of trigger
target picks have one legal answer ("target opponent" with one opponent
left, 175; Clavileño's "target attacking Vampire that isn't a Demon",
71; a graveyard with one creature card, 53). Those were already answered
for the player by the client. Answering them in the engine instead was
tried and left out: it broke 11 engine tests, one of them a real
change (an eliminated controller's targeted trigger was built instead of
dropped), for a prompt the player already does not click. A mode pick
with one choosable mode (5) has no such answer yet (#6805), and a
pay-unless the asked player cannot pay (473, mostly Mystic Remora,
Rhystic Study, Esper Sentinel, Smothering Tithe and ward) is a policy
question, since CR 605.3a lets a player make mana while paying (#6804).
Nothing a player could answer differently was removed.

**The pre-sort against an expert.** 100 of the 2,668 order prompts,
sampled at random (Python `random.seed(6720)`), were ordered by hand
from the batch, its printed text and the seat's life, and compared with
the suggested order on develop:

| | develop | with #6751, #6799, #6766 |
|---|---:|---:|
| the expert's order, or no order changes the game | 97 | 99 |
| wrong order | 1 | 0 |
| right order for a wrong reason | 1 | 0 |
| left to the player (Mimic Vat: which creature to keep imprinted) | 1 | 1 |

The wrong one (seed 12726, turn 11) kept Tesak, Judith's Hellhound's
"add {R} for each attacking creature" ahead of Ainok Strike Leader's
attacking Goblins; the other (seed 12518, turn 15) put Deep Forest
Hermit's Squirrels ahead of Whiptongue Hydra because "for each creature
destroyed this way" read as a board count, which with flying tokens puts
them into the Hydra's sweep (#6799). Over all 2,668 prompts the pre-sort
reorders 13 batches on develop and 12 with the fixes; 7 changed, each to
the expert's order. #6751 (abilities a clause quotes, such as a Clue's
"Draw a card") changed no order in these games but stops a Food maker
being put ahead of a lethal City of Brass ping as life gain. #6766 fixes
three round-10 judged strength-suite positions with the same rules.

## A sweep whose X is paid in life (#6711, S75)

Toxic Deluge's X was free, and the enumerator offers only the largest X.
In #3615's lost-games pass (see [Learning from lost
games](#learning-from-lost-games-3615-round-9-s75)) that was the decisive
decision of five games, and the blind judge confirmed all five. The bot
paid 20 life (of 34, 39 and 29) where X = 5 to 8 killed the same board,
18 of 19 where a 3-power attack was lethal, and 7 of 8 into an opponent's
Cauldron of Essence. `Config.PriceXLifeSweeps` (bot.md [A sweep whose X is
paid in life](bot.md#a-sweep-whose-x-is-paid-in-life-6711-s75)) charges
the life and refuses a cast below `LifeFloor`. The Cauldron window
(`judged-f7c3a541-1604-s1`) now passes. The X = 20 window at 34 life
(`judged-cb617918-1012-s2`) stays a known miss: 20 life at 34 costs 2.4,
and Deluge plus Solemn Simulacrum still outscores Austere Command alone.
That case needs the smaller X, which #6711 leaves open. The suite goes
from 518 of 566 to 519 of 568.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-freexlife`, tables A–E | 1000–1015 | 160 | 79 / 80 (1 draw), 49.7% (42.0–57.4), Elo −2 (−56 to +52) | 1 / 1, 77 split |
| `boteval strength` against the pin, wide tables D–E (the decks with Toxic Deluge), develop `800e46342` | 1000–1015 | 64 | 30 / 32 (2 draws), 48.4% (36.4–60.6), Elo −11 | 6 / 7 |
| the same with this change | 1000–1015 | 64 | 31 / 31 (2 draws), 50.0% (37.9–62.1), Elo +0 | 6 / 6 |

The curated decks hold no Toxic Deluge, so their games do not change. In
games it is noise. It is kept for the suicidal Deluge it refuses.

## The land drop before a hold (#6787, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, decks from the `work/s82-cards` dump): the bot passed main
phase 2 with a land drop on offer 2.5 times per 100 games, every time
because a hold for the end step turned the decision into a pass (Ancient
Stone Idol held six times on the mkc precon table, H 13700 round 12 with a
Mountain at +8.01 left in hand; a plan holding High Fae Trickster with an
Island in hand, D 13331 round 8). `Config.LandBeforeHold`
(`land_hold.go`) plays the land first; the strength positions
`land-hold-b30613e3-2211-s0` and `land-hold-4b293934-1285-s0` pin it.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables precon --baseline heuristic-holdland` | 1000–1011 | 72 | 35 / 35, 50.0% (38.6–61.4), Elo +0, 2 draws | none: 35 split, 1 with a draw |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29 (−68 to +126) | 3 current, 1 pinned, 20 split |

The head to head is an exact mirror: no flash hold met an unplayed land on
these deals. The change is kept for the decision it fixes, with no
regression in the games or the suite: 667 of 831 on develop `92e2f6c21`
with the two new positions (665 without the change), the pin 414.

## An idle rock in the first main phase (#6835, S75)

Round 11's judged study (#3615) had mono-blue-artifacts pass its first
main phase with Fellwar Stone in hand, seven mana open, Aetherize and Swan
Song in hand and Sai, Master Thopterist out (seed 24205, round 7,
`judged-9aa47bd8-1220-s1`). `IdleLateRocks` casts such a rock only in the
turn's last main phase; the same board moved to the second main phase
casts it (`cast idle mana source`). `Config.IdleRockFirstMain`
(`idle_rock_first_main.go`) makes the first main phase an idle-rock window
too, when the rock leaves the mana every instant and flash card in hand
costs together, plus the dearest activation on offer that needs no
sorcery timing and costs only mana and taps. It amends ADR 0126's
2026-10-09 amendment. The judged window passes, and so does
`judged-6ceada08-1053-s1` (Chromatic Lantern rather than holding its mana,
round 11's wide tables), whose known-miss line goes with it.

Measured on develop `49a28e9e7` plus the change (and the round's two
sibling rules on both sides), 2026-12-18 UTC, lockstep, turn budget 60,
Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-lateidlerock` | 1000–1023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61) | 1 current, 0 baseline, 71 split |
| `boteval strength --seeds 8`, develop `11a61a107` plus the change, against the pin | 1000–1007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 (+48 to +261) | 10 current, 0 pinned, 14 split |
| head to head on the wide tables, `--tables wide --baseline heuristic-lateidlerock`, develop `11a61a107` plus the change | 1000–1011 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 (−54 to +141) | 3 current, 0 baseline, 21 split |

No run detects a difference, and every deal pair one policy won both ways
went to the change. The strength suite goes from 813 to 815 of 1005 on
develop `11a61a107` (the pin 443): the two judged positions above.

## Flash creatures held for the opponents' turns (#6680, S75)

Round 8 of #3615 looked at when the heuristic uses instants, flash and
activated abilities. 48 all-heuristic four-seat games with decision logs
on develop `c988e7176` (curated tables A, B and C and wide table D, 12
games each, seeds 11000, 11100, 11200 and 11300, `--rotate --lockstep`,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened). 34 of the 37 flash permanents cast were cast in
the bot's own turn, 30 in an empty main phase, and none was flashed in to
block. `Config.HoldFlashCreatures` holds them (bot.md, [Flash creatures
wait for the opponents' turns](bot.md#flash-creatures-wait-for-the-opponents-turns-6680-s75)).
Re-deciding the 174 logged windows that offered a flash creature changed
34 decisions, every one a main-phase cast turned into a hold (or a plan
holding the creature for the end step).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noflashhold`, tables A–E (`--tables all`) | 1000–1023 | 240 | 123 / 116, 51.5% (45.2–57.7), Elo +10 (−34 to +54) | 7 / 3, 109 split |
| `boteval strength` against the pin, curated | 1000–1023 | 144 | 78 / 66, 54.2% (46.0–62.1), Elo +29 (−28 to +86) | 15 / 9 |
| develop `c988e7176` against the pin, same deals | 1000–1023 | 144 | 77 / 66, 53.5% (45.3–61.4), Elo +24 (−32 to +81) | 14 / 9 |

By table head to head: A −14, B 0, C 0, D (tokens, counterspells,
reanimator, Vampires) +44, E (landfall, superfriends, group hug, Ninjas)
+22. The games cannot tell the switch from noise; it removes a clearly
wrong timing with no regression.

**Judged positions, round 8.** From the same logs, 56 instant-speed
windows were sampled (flash creatures in the main phase, instants and
abilities cast in the main phase, the end step before the bot's turn,
opponents' attacks at the bot, and responses to an opponent's spell) and
judged blind by two passes that saw the sheet of [Judged
positions](#judged-positions-3615-s75) with the oracle text of every
visible card, never the bot's pick. 38 were judged, 10 trivial and 8
arguable. The heuristic agreed on 28 of 38, 29 once one call was re-read
(Teferi's Protection cast after blocks is as good as before them). Five disagreements were dropped as move order or outside this
area (Despark before the land drop, Fact or Fiction first in a plan that
spends what it finds, two voltron sequences, Chaos Warp over a creature).
33 positions join the `judged` area with the tag `instant`: the four
disagreements kept, as known misses until fixed (Archivist of Oghma,
fixed here; Teferi, Master of Time's +1 in an end step, #6681; Resculpt
on Swiftfoot Boots, #6626; Raging Ravine animated with nothing to do,
#3615), and 29 agreements.

## A fetch before the casts, and The Great Henge's yield (#6903, S75)

Round 11's judged study (#3615) found two windows where a bigger cast was
one step away. In `judged-62464427-713-s2` (wubrg-dragons, seed 24107,
round 5) the bot cast Jegantha with five mana and Flooded Strand
uncracked; the Strand's land is the sixth mana for Tiamat under The
Ur-Dragon's discount. The turn plan counts the mana untapped sources make
now and the casts on offer now, and a fetch makes no mana itself.
`Config.FetchBeforeCasts` (`fetch_first.go`) cracks a fetch whose land
enters untapped before a cast in the bot's own main phase, so the next
window has the land's mana and the engine offers what it unlocks. The
window now passes. In `judged-9172e694-1436-s0` (gruul-counters, seed
24201, round 8) the Henge's discount was already in its move's cost
(`{3}{G}{G}` under a 4-power Hydra); the miss was its price, 0.80, since
its trigger declared no yield. It now declares #6595's `creature_enters`
row (a +1/+1 counter and a card). With that row on the wire the same
board plans The Great Henge, then Grumgully (+10.77, against
Grumgully → Ouroboroid at +6.12); the frozen position predates the
declaration, so it stays a known miss with that note.

**The Henge re-capture (lands5).** The frozen views of the 22 suite
positions that hold The Great Henge now carry its row's
`{"fires": "creature_enters", "draws": 1, "entering_counters": 1}`, as a
live view of the same board sends since #6939 (additive, as the
`help-opp` re-capture was). `judged-9172e694-1436-s0` now plans The Great
Henge, then Grumgully (+10.77), and its known-miss line is gone. No other
position changes its answer: the suite goes from 891 to 892 of 1032, the
pin stays at 454. No policy changed, so the games are the same.

A first version cracked any such fetch before any cast. Head to head
against `heuristic-castbeforefetch` on the curated tables (seeds
1000–1023, 144 games, develop `49a28e9e7`) it won 69 of 144, 47.9%
(39.9–56.0), Elo −14, with 2 deal pairs won both ways against 5 for
casting first, most on table A, whose simic-ramp casts Lotus Cobra and
Tatyova: cracking first spent the landfall the payoff would have taken.
The rule now keeps the cast first when a landfall payoff is on offer, and
when every nonland card in hand and in the command zone is already on
offer (the land's mana unlocks nothing). `judged-10dea004-1326-s0`'s
note already allowed cracking Prismatic Vista before recasting Syr
Konrad; its accept list now says so too.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC,
lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-castbeforefetch` | 1000–1023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52) | 4 current, 5 baseline, 63 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137 (+33 to +241) | 9 current, 0 pinned, 15 split |

The head to head is noise. The rule is kept for the decision it fixes,
with no regression in the games or the suite: 814 of 1005 (develop 813),
the pin 443.

## A wipe that sets off the opponents' death drains (#6712, S75)

In #3615's lost-games pass (see [Learning from lost
games](#learning-from-lost-games-3615-round-9-s75)) the bot cast Wrath of
God at 8 life into an opponent's Syr Konrad, the Grim and seven more
creatures, and fell to 1 (A 5018, confirmed blind). The older judged miss
`judged-41e22c68-1382-s2` (Day of Judgment into Konrad at 14) is the same
cause. `Config.PriceSweepDrains` (bot.md [A wipe that sets off the
opponents' death drains](bot.md#a-wipe-that-sets-off-the-opponents-death-drains-6712-s75))
charges the declared drains. Both Konrad windows now pass
(`judged-94e1dc0d-1987-s0` is new). `judged-3ac0ec11-1221-s1` (Supreme
Verdict into Cruel Celebrant and Vengeful Bloodwitch at 18) stays a known
miss: Bloodwitch declares no drain, so the price counts 7 of the 14 life.
Blind, the judge also called that Verdict necessary. The suite goes from
518 of 566 to 520 of 568, one of them the older miss.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nosweepdrains`, tables A–E | 1000–1015 | 160 | 79 / 79 (2 draws), 50.0% (42.3–57.7), Elo +0 (−54 to +54) | 0 / 0, 79 split |
| `boteval strength` against the pin, curated, develop `800e46342` | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 19 / 7 |
| the same with this change | 1000–1023 | 144 | 84 / 60, identical: no game's winner moved | 19 / 7 |

No deal moved, so the change is noise in games. It is kept for the wipe it
no longer casts into a lethal drain.

## Which sources pay for a cast (#6677, #6678, S75)

`Config.KeepManaSources` and `legal.Options.KeepManaSources` are described in
[bot.md](bot.md#which-sources-pay-for-a-cast-6677-6678-s75). The arena's
`heuristic-nokeepmana` turns them off, which is develop's payment. All runs
are on develop `c39d70fa7` with the branch on top, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation and no stalls, on 2026-12-16/17 UTC.

**What the auto-tapper spends.** 18 four-seat games, all seats one
policy, on tables A, B and C (seeds 11000–11005, 11100–11105 and
11200–11205), `--block-grace 0`, with decision logs. A script compared
the bot's untapped sources before and after each auto-tapped cast or
activation. A tap is avoidable when the same cost was payable without
that kind of source.

| build | casts | utility land or rock tapped, avoidably | mana creature tapped, avoidably | held instant left unpayable when a different payment kept it | sorcery-speed card left unpayable the same way |
|---|---:|---:|---:|---:|---:|
| `heuristic-nokeepmana` | 910 | 59 (6.5%) | 19 (2.1%) | 2 | 0 |
| `heuristic` | 831 | 9 (1.1%) | 6 (0.7%) | 1 (Force of Negation, cast free) | 9 |

The utility sources were Strip Mine 16, Kessig Wolf Run 12, Mind Stone 11,
Rogue's Passage 5 and 15 others. The creatures were Elvish Mystic 9 and 10
others. The nine sorcery-speed cards are trade-offs: the held answer's
mana was kept, and both did not fit (Pongify's Island over Delighted
Halfling's Forest; Lightning Bolt's Mountain over Knight of the White
Orchid). No locked cast was refused.

Two guards came from these logs. A lock is kept only when the engine's
plan spends no more Treasures, energy, cards out of hand or once-a-turn
abilities than without it. Life is allowed: refusing it left Pongify's
Island tapped for Uro with Yavimaya Coast beside it. A held card with a
manaless alternative cost (Flawless Maneuver with a commander out)
reserves nothing.

| measure | games | result |
|---|---:|---|
| head to head, `boteval strength --baseline heuristic-nokeepmana --seeds 64` | 384 | 192 / 192, 50.0% (45.0–55.0), Elo +0 (−35 to +35); deals won both ways 11 / 11, 170 split |
| against the pin `7f9090ce8`, `boteval strength --seeds 32` | 192 | 109 / 83, 56.8% (49.7–63.6), Elo +47 (−2 to +97); deals won both ways 28 / 15 |
| develop `c39d70fa7` against the pin, the same deals | 192 | 108 / 84, 56.2% (49.2–63.1), Elo +44 (−6 to +93); deals won both ways 27 / 15 |

By table, the head to head is +0 on A, −27 on B (59 / 69) and +27 on C (69 /
59). All three intervals include 50%. The change removes clearly wrong
taps and does not move the win rate. A Strip Mine or a blocker kept
untapped decides a game only when its turn comes.

**Strength suite.** A position can now label a cast's payment
(`expected.keep`, [bot.md](bot.md#position-suite)). Eleven `mana` positions
were added from the first logs: `tap-reserve-*` (4), `tap-creature-*` (3)
and `tap-utility-*` (4). Four of them are gated. Rebased on develop
`8dba8d3d2`, today's heuristic passes 512 of 561 and the pin 352, up from
501 of 550 and 352 on develop. Today passes all 11 new positions and the
pin none, since it has no hook.

## A tapland before a shockland on an idle turn (#6776)

`Config.IdleTaplandBeforeShock` ([bot.md](bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
Found in round 11's opening pass: seeds 15002 and 15004 (esper-control,
turn 1, nothing castable) played Hallowed Fountain tapped and kept
Bojuka Bog, which then entered tapped on turn 2. Develop `98c3df32e`
plus the change, curated tables, two seatings, rotated, lockstep,
2026-12-17 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-shockfirst` | 1000–1031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 1 / 1 / 94 |
| this change against the pin | 1000–1023 | 144 | 88 / 56 | 61.1% (53.0–68.7) | +79 (+21 to +136) | 20 / 4 / 48 |
| develop against the pin | 1000–1023 | 144 | 84 / 60 | 58.3% (50.2–66.1) | +58 (+1 to +116) | 18 / 6 / 48 |

Both turn-1 windows are strength-suite positions in the `mana` area
(`tapland-first-338622e1-123-s0`, `tapland-first-c934e2e3-49-s2`,
second tag `tapland-first`), captured by replaying the deals with the
change off. Develop and the pin miss both; with the change the suite
is 693 of 883 against develop `f79df457b`'s 691 of 881, and no other
position changes.

## A plus loyalty ability in the end step (#6681, S75)

From round 8's 48 decision-logged games (see the flash-creature section
of #6680): Teferi, Master of Time, who may activate on any player's turn,
was used in an opponent's end step 0 times in 18 windows. Re-deciding
the 274 logged windows that offered one of his abilities changed 18
decisions, every one an end-step pass turned into the +1
(`Config.LoyaltyInEndStep`, bot.md [A plus loyalty ability in the end
step](bot.md#a-plus-loyalty-ability-in-the-end-step-6681-s75)). The judged
position `judged-6c81a6ee-1281-s3` now passes.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noloyaltyeot`, table A and wide table E (the two with Teferi) | 1000–1023 | 96 | 46 / 50, 47.9% (38.2–57.8), Elo −14 (−84 to +55) | 0 / 2, 46 split |
| `boteval strength` against the pin, curated, on develop `73bfa7575` plus this change | 1000–1023 | 144 | 81 / 63, 56.2% (48.1–64.1), Elo +44 (−13 to +101) | 20 / 11 |

The games cannot tell it from noise; it takes an activation the bot
otherwise threw away every turn.

## Checklands and slowlands (#6775)

`Config.CheckLandEntry` ([bot.md](bot.md#which-land-to-play-by-the-colours-the-hand-asks-for-6654-s75)).
Found in round 11's opening pass (above, "Openings and mulligans"):
the heuristic played a checkland, slowland or Castle on 57 of its 2016
own turns 1–4. Two of them cost a cast: seed 15040 (Deserted Beach over
Island with Sol Ring in hand on turn 1) and seed 15013 (Drowned Catacomb
over the Island that cast Y'shtola on turn 4). Develop `98c3df32e` plus
the change, curated tables, two seatings, rotated, lockstep, 2026-12-17
UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nocheckland` | 1000–1031 | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 4 / 1 / 91 |
| this change against the pin | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 21 / 7 / 44 |
| develop against the pin | 1000–1023 | 144 | 84 / 60 | 58.3% (50.2–66.1) | +58 (+1 to +116) | 18 / 6 / 48 |

Both windows are strength-suite positions in the `mana` area
(`land-entry-5d9b9d89-115-s2`, the slowland, and
`land-entry-7ed28c3e-576-s3`, the checkland, second tag `land-entry`),
captured by replaying the deals with `heuristic-nocheckland` seats, so
the view carries the new fields and the capture is develop's choice
(Deserted Beach, Drowned Catacomb). With the change the suite is 673 of
835 against develop `1c531734b`'s 671 of 833, and no other position
changes. The
round-10 land positions were captured before the fields existed, so
`judged-640ed4c9-235-s3` (#6765: Hinterland Harbor over Breeding Pool
with only Field of the Dead in play, where a live view now says the
Harbor enters tapped) stays a known miss on its frozen view.

## A trigger's own target (#6679, S75)

`Config.PriceTriggerTargets`, described in
[bot.md](bot.md#its-own-triggers-target-6679-s75). Found by #3615's
round-8 pass over the bot's own triggers: 56 all-heuristic four-seat
games with decision logs on develop `c988e7176`, the five strength
tables (seeds 20000–20411, `--rotate --lockstep --block-grace 0`, no
stalls), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. Of the 1,201 windows kept, the
switch changes 19 `pick_target` answers, each from a creature the
damage does not kill to one it kills or to a player: Niv-Mizzet's 1
damage at Sun Titan, Padeem and Myr Battlesphere, and Sword of Fire and
Ice's 2 at Ghalta and Lyra. Five of them are strength-suite positions,
gated on the heuristic (`trigger-target-*`, area `targeting`); the pin
fails all five. The "you may" answers in the same games were all right.
Develop `2cb92846c`, the curated tables, seeds 1000–1031, two seatings,
lockstep, rotation, 2026-12-16 UTC:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-notriggertargets` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 0 / 96 |
| this change against the pin | 192 | 109 / 83 | 56.8% (49.7–63.6) | +47 (−2 to +97) | 27 / 14 / 55 |

The head-to-head run (on `c988e7176`, before #6674 and #6675) is an
exact mirror: no deal's result moved. It is kept for the decisions it
fixes. The strength suite goes from 513 of 561 on develop `b035be9a7`
to 518 of 566 (targeting 79 of 79), the pin 352.

## Judged positions, round 9: where the bot stands after rounds 6–8 (#3615, S75)

The judged-positions method (above) repeated on develop `800e46342`, after
rounds 6–8, over **all** decision kinds rather than one area. 48
all-heuristic four-seat games, 12 on each curated table and 12 on wide
table D (seeds 12000–12011, 12100–12111, 12200–12211, 12300–12311,
`--rotate --lockstep --block-grace 0`, turn budget 60, no stalls), with
decks dealt from the `work/s82-cards` dump (its 35 `reversible_card`
printings flattened). A script classified every window with two or more
distinct non-mana moves into eleven kinds, skipped Layer A's forced
windows, and sampled 32 of each, at most one per game per kind where it
could: mulligan, land (two or more different land drops), cast (own main
phase, empty stack), tapping (a `{T}` or crew activation, a shock land's
life payment), trigger order, attack (the first declaration of a step),
block, target (a target prompt), pass/hold (an instant, flash or
activation offered off the bot's own main phase or over a stack item),
politics (a choose-a-player prompt, or an attack with two or more seats
offered) and choice (searches, scry, discards, may-prompts). One trigger
window with 140 orders was dropped as unjudgeable.

Twelve blind passes judged the 351 sheets. A sheet is the `suite render`
board text for the seat's own deck, the plan line, commander damage by
commander, the oracle text of every card it names, and the moves without
mana taps or any marker. Every window either policy got wrong (65) was then
re-derived by a second reviewer with the chosen move shown: 45 kept, 13
dropped as arguable or move order, 7 with the chosen move added to the
accepted set. That left **248 judged** (48 trivial, 55 arguable). Both
policies were then asked the labelled windows with `boteval suite run`.

| area | judged | heuristic | heuristic-pinned |
|---|---:|---|---|
| mulligan | 28 | 25 (89%, 73–96) | 25 (89%, 73–96) |
| land | 27 | 24 (89%, 72–96) | 23 (85%, 68–94) |
| cast | 28 | 25 (89%, 73–96) | 24 (86%, 69–94) |
| tapping | 22 | 20 (91%, 72–97) | 19 (86%, 67–95) |
| trigger order | 0 (30 of 31 trivial) | — | — |
| attack | 21 | 21 (100%, 85–100) | 20 (95%, 77–99) |
| block | 19 | 15 (79%, 57–91) | 16 (84%, 62–94) |
| target | 26 | 17 (65%, 46–81) | 15 (58%, 39–74) |
| pass / hold | 24 | 18 (75%, 55–88) | 16 (67%, 47–82) |
| politics | 25 | 23 (92%, 75–98) | 21 (84%, 65–94) |
| choice | 28 | 26 (93%, 77–98) | 25 (89%, 73–96) |
| **all** | **248** | **214 (86%, 81–90)** | **204 (82%, 77–87)** |

Every trigger-order window but one was trivial: the bot's simultaneous
triggers rarely interact on these decks, so the area has no measurement.
Three areas are under 80% or below the pin, each filed with its windows:
targeting (#6699: a destroy aimed at indestructible Purphoros four times,
graveyard returns that pick the weaker card), pass/hold (#6700: removal on
a 1/1, damage into protection, upkeep mana sinks that lose mana) and
blocking (#6701: no double block that kills a commander, a kill that sets
off the attacker's Grave Pact; the pin is one window ahead). Mulligans
are at 89%, but one of their three misses keeps a 0-land seven after a
mulligan (#6702). Most misses are shared with the pin: of today's 34, only
three are new since the pin, and the pin misses 13 that today's gets.

**In the suite.** 57 more `judged` positions, their second tag the kind
above and the third the judge's mistake class: the 34 disagreements, with
the bot's move as a reject and a line in `known-misses.txt` naming the
issue, the 13 windows only the pin misses, and one agreement per kind. The
suite is 623 positions; today's heuristic passes 541 and the pin 365.

## Learning from lost games (#3615 round 9, S75)

Which decisions lose games against the pin? On develop `800e46342`, today's
heuristic played `heuristic-pinned` in 240 games: two chairs each, the
curated tables A–C and the wide tables D–E, seeds 5000–5023, both seatings
of every deal, lockstep and rotation. It won 139, the pin won 100, and one
was a draw. No game stalled. Every game was decision-logged (a throwaway
driver over `botarena.Play`; it replays `boteval strength`'s games move for
move). The 100 games the pin won were condensed to a turn-by-turn record:
boards, every move, and the heuristic's own ranking where it was contested.
Reviewers then named, for each game, the turn it turned and the heuristic
decision that caused it. 129 flagged windows (each one a reviewer marked
clear) were then judged **blind**: `boteval suite render`'s board text, the
seats renamed, the bot's pick and scores hidden.

The blind check matters. The reviewers knew which seats were the pin, and
they read the game as two against two. They called the choice of whom to
attack the largest class, but the blind judge called the bot's attack right
in 13 of the 19 such windows it saw. Of the 129, the blind judge confirmed
54 as the bot's mistake, called 46 right, and was unclear on 29 (it named
neither the bot's move nor the reviewer's).

| cause (issue) | lost games where it was decisive | blind on those windows |
|---|---:|---|
| attack target: a weak seat attacked while another runs away, or a kill missed (#6723) | 23 (11 marked clear) | 3 confirmed, 6 bot right, 2 unclear, 12 not judged |
| removal at a non-threat while the winner's engine stays (#6719) | 13 (9) | 3 bot right, 6 unclear, 4 not judged; 8 secondary windows confirmed |
| the answer held while the board that kills it grows (#6722) | 9 (8) | 1 confirmed, 5 bot right, 2 unclear |
| a kill on board not taken (#6724) | 7 (7) | 1 confirmed, 2 bot right, 3 unclear |
| Toxic Deluge's X paid in life, free and at the largest X (#6711) | 5 (5) | 5 confirmed |
| other life paid for little: Beledros, Sylvan Library, Feed the Swarm, Descent into Avernus (#6713) | 5 (5) | 5 confirmed |
| Lord Windgrace's −11 offered one target at a time (#6716) | 4 (4) | the six-target move is never offered |
| blocks against a big swing | 4 (4) | 4 bot right |
| an over-extended attack | 4 (2) | 1 bot right |
| tapped out or a Fog wasted (mana) | 4 (4) | 2 confirmed, 2 bot right |
| wipe into the opponents' death drains (#6712) | 3 (3) | 2 confirmed, 1 bot right |
| symmetric draws near death: Folio of Fancies (#6714) | 3 (3) | 3 confirmed |
| counterspells (#6717) | 3 (2) | 2 confirmed |
| a beneficial effect at an opponent: Fertilid, Qarsi Revenant (#6715) | 2 (2) | 2 confirmed |
| the turn plan loses a wipe (#6710) | 2 (2) | 1 confirmed, 1 unclear (Damnation the judge's only pick) |
| no decision mattered: mana screw, deck, draws | 3 | — |
| other single causes: a discard choice, Promise of Loyalty's keep, Ugin −X on its own board, a commander cast before its own wipe, a library run out | 6 | 4 confirmed |

Three causes follow an existing pattern and are fixed in their own PRs:
#6710 (the plan orders a body after its sweep and never defers a sweep),
#6711 (the X life is charged; choosing a smaller X needs a seam), and #6712
(a wipe pays the declared death drains it sets off). The rest need a seam,
a catalog declaration, or a design decision, and their issues say which.

**In the suite.** The 33 blind-confirmed windows marked clear or trivial,
apart from those the fix PRs carry, are strength-suite positions in the
`judged` area (`judged-<game>-<seq>-s<seat>`). Their third tag is the
reviewer's cause, and the note is the blind judge's reason, with the
renamed seats (Opponent-A to C). Each one accepts the judge's best moves
and rejects the bot's. All 33 are known misses: today's heuristic passes
0 and the pin 4. They were sampled from today's mistakes, so the pin's
number is not a comparison.

## Lifelink blockers in a kill (#6727, S75)

From 220 all-heuristic four-seat games with decision logs, mined for
the endgame (44 on each of tables A–E, seeds 7000–7043, 7100–7143,
7200–7243, 7300–7343 and 7400–7443, develop `800e46342`, lockstep,
rotation, turn budget 60; no stall, no game reached the budget). The
bot called 7 swings in 6 games a kill that a lifelink block undid:
Wurmcoil Engine under an Overrun "lethal line" (A 7003 R9), Teval twice
(B 7104 R7 and R8), three lifelink tokens (C 7226 R9) and Atraxa three
turns running (E 7409 R8–R10). In B 7104 R8 the trim stopped after
three 2/2s at a seat on 2, with fourteen more at home; that window is
the strength position `lifelink-block-0de28516-1272-s1`.
`lifelink_blocks_test.go` pins the trim and the push.

Measured on develop `800e46342` plus the change, 2026-12-17 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-nolifelinkblocks` | 1000–1015 | 160 | 78 / 80, 49.4% (41.7–57.1), Elo −4 (−58 to +50), 2 draws | 1 current, 2 baseline, 76 split |
| `boteval strength --seeds 16`, against the pin | 1000–1015 | 96 | 59 / 37, 61.5% (51.5–70.6), Elo +81 (+10 to +152) | 14 current, 3 pinned, 31 split |

No stall. The head to head is noise: a lifelink blocker in front of a
near-kill comes up a few times in a hundred games. The change is kept
for the decisions it fixes, with no regression in games or the suite
(544 of 657 on develop `d070af96b` with the new position, the pin 369). The change also passes `judged-f2248f18-1103-s0` (#6723), whose line leaves `known-misses.txt`: the two-turn race at current2 (24 now, 16 next turn against 40) no longer counts once current2's Teval, tapped now, blocks next turn for 6. The race goes at baseline1 instead, the seat the judge picked.

## The all-in push: priced by the kill, and kills by commander damage or poison (#6726, #6728, S75)

From the same 220 endgame games as [the lifelink blockers](#lifelink-blockers-in-a-kill-6727-s75)
(develop `800e46342`, seeds 7000–7443 on tables A–E):

| window | before | now |
|---|---|---|
| `push-low-life-1f3129d4-1540-s2` (B 7120 R11) | pass: eleven 6/6s, a seat on 2 with two blockers, each attack priced −52 + 50 | all-in at the seat |
| `push-tax-be854185-2370-s3` (E 7429 R13) | pays the {4}{2}{2}{2} tax for a Rabbit and the 3/3 Avenger | Rootbound Crag (49/47 trample) first |
| `commander-kill-286a6d3f-1290-s3` (B 7131 R7) | Aurelia at another seat, "toward next turn's kill: commander damage 21" | Aurelia at the seat with 11 commander damage taken: 25 |

`push_value_test.go` pins each, and a poison kill: 7 counters and a 3/3
with infect.

## First strikers in the trample bound (#6729, S75)

From the same 220 endgame games as
[the lifelink blockers](#lifelink-blockers-in-a-kill-6727-s75). In B
seed 7134, round 6, seven tramplers with 30 power faced a seat on 12
with Aurelia, Sram and two 2-power first strikers. At least 19 got
through however it blocked. The bound read 9, so the bot sent one
creature on a two-turn race. The pass that followed is the strength
position `first-strike-trample-9e7806c6-949-s1`.
`first_strike_team_test.go` pins it, and also first strikers that do kill a
trampler together. In `trample_decide_test.go` the first striker that
stops a 7/7 Wurm now has the power to kill it.

Measured on develop `800e46342` plus the change, 2026-12-17 UTC, decks
from the `work/s82-cards` dump (35 `reversible_card` printings
flattened), lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-nopushfixes` | 1000–1011 | 120 | 59 / 59, 50.0% (41.1–58.9), Elo +0, 2 draws | none: 59 split, 1 with a draw |
| `boteval strength --seeds 12`, against the pin | 1000–1011 | 72 | 44 / 28, 61.1% (49.6–71.5), Elo +79 (−3 to +160) | 9 current, 1 pinned, 26 split |

The head to head is an exact mirror. None of the three situations came
up on these deals. They came up three times in 220 mined games. The
change is kept for the decisions it fixes, with no regression in the
games or the suite: 545 of 659 on develop `738d6a5e0` with the three
new positions, the pin 369.

| head to head, `boteval strength --tables all --baseline heuristic-nofirststriketeam` | 1000–1011 | 120 | 59 / 59, 50.0% (41.1–58.9), Elo +0, 2 draws | none: 59 split, 1 with a draw |
| `boteval strength --seeds 12`, against the pin | 1000–1011 | 72 | 45 / 27, 62.5% (51.0–72.8), Elo +89 (+7 to +171) | 10 current, 1 pinned, 25 split |

The head to head is an exact mirror, because the board did not come up
on these deals. The change is kept for the decision it fixes, with no
regression in the games or the suite. The suite is 547 of 661 on develop
`390be4825` with the new position, the pin 370.

## Judged positions, round 10 (#3615, S75)

The round-9 method (above) repeated on develop `98c3df32e` over every
decision kind, now with the wide and precon tables as well as the curated
ones: 64 all-heuristic four-seat games, 8 on each of curated tables A–C,
wide tables D–E and the precon tables blc, lcc and mkc (seeds
21000–21007, 21100–21107, … 21700–21707, `--rotate --lockstep
--block-grace 0`, turn budget 60, no stalls), with decks dealt from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened). The
same eleven kinds were sampled, 44 each, at most one per game per kind
where it could, spread evenly over the eight tables, with attacks and
blocks taken at the first declaration of a step: 484 windows. Six were
Layer A `value-only` windows, whose render carries no board, and were
dropped. Ten blind passes judged the other 478 (the sheet adds the
recent game log and the attackers' targets to round 9's), then every
window either policy got wrong (86) was re-derived by a second reviewer
with the chosen moves shown: 74 kept, 4 extended, 2 corrected, 6
dropped. That left **298 judged** windows (85 trivial, 95 arguable).

| area | judged | heuristic | heuristic-pinned | round 9 heuristic |
|---|---:|---|---|---|
| mulligan | 34 | 30 (88%, 73–95) | 30 (88%, 73–95) | 25/28 (89%) |
| land | 32 | **25 (78%, 61–89)** | 21 (66%, 48–80) | 24/27 (89%) |
| cast | 31 | 25 (81%, 64–91) | 23 (74%, 57–86) | 25/28 (89%) |
| tapping | 30 | 27 (90%, 74–97) | 25 (83%, 66–93) | 20/22 (91%) |
| trigger order | 4 (40 of 44 trivial) | **1** | 1 | — |
| attack | 33 | 30 (91%, 76–97) | 22 (67%, 50–80) | 21/21 (100%) |
| block | 35 | 33 (94%, 81–98) | 33 (94%, 81–98) | 15/19 (79%) |
| target | 29 | **18 (62%, 44–77)** | 17 (59%, 41–74) | 17/26 (65%) |
| pass / hold | 29 | 26 (90%, 74–96) | 25 (86%, 69–95) | 18/24 (75%) |
| politics | 23 | 21 (91%, 73–98) | 19 (83%, 63–93) | 23/25 (92%) |
| choice | 18 | **11 (61%, 39–80)** | 11 (61%, 39–80) | 26/28 (93%) |
| **all** | **298** | **247 (83%, 78–87)** | **227 (76%, 71–81)** | 214/248 (86%) |

Each column is a new sample, not a before-and-after. Blocks and
pass/hold, round 9's weak areas after targeting, are now 94% and 90%;
targeting is still the weakest. Four kinds are under 80%, each filed with
its windows: targeting (#6763: fights and 1-damage pings that kill
nothing, Terastodon on an opponent's land; four more are #6699 and
#6715), choices (#6764: "may" prompts that decline free value, explore
and Brainstorm orders, fetch picks with landfall out), land drops (#6765:
a tapped land on a turn whose spells needed the untapped one, the other
side of #6625) and trigger order (#6766: a token or a filter resolved
after the trigger that uses it; 3 of 4, a small sample). Of the 51
misses, 46 are shared with the pin; the pin misses 25 that today's
heuristic gets right, 8 of them attacks and 6 land drops.

**In the suite.** 87 more `judged` positions, their second tag the kind
(`pass-hold`, `trigger-order` for those two) and the third the judge's
mistake class: the 51 disagreements, with the bot's move as a reject and
a line in `known-misses.txt` naming the issue, the 25 windows only the pin
misses, and one agreement per kind. The judged area is 531 positions;
today's heuristic passes 362 and the pin 204.
## Judged positions, round 11 (#3615, S75)

The round-10 method repeated on develop `2c5df9b77`: 64 all-heuristic
four-seat games, 8 on each of curated tables A–C, wide tables D–E and the
precon tables blc, lcc and mkc (seeds 24000–24007, 24100–24107, …
24700–24707, `--rotate --lockstep --block-grace 0`, turn budget 60, no
stalls), decks dealt from the `work/s82-cards` dump (its 35
`reversible_card` printings flattened). Layer A's windows were skipped;
the same eleven kinds were sampled, 40 each, five per table, at most one
per game per kind where it could, with attacks and blocks taken at the
first declaration of a step: 440 windows. Ten blind passes judged them on
round 10's sheet (board, commander damage, attackers' targets, stack,
recent log, oracle text, the moves without mana taps). The 67 windows the
heuristic got wrong were re-derived by a second reviewer with the chosen
move shown: 51 kept, 4 extended, 12 dropped. Two more were dropped
because every move was accepted. That left **207 judged** windows (60
trivial, 171 arguable). The in-game picks matched `suite run` on every
window.

| area | judged | heuristic | heuristic-pinned | round 10 heuristic |
|---|---:|---|---|---|
| mulligan | 15 | 14 (93%, 70–99) | 14 (93%, 70–99) | 30/34 (88%) |
| land | 24 | 19 (79%, 60–91) | 12 (50%, 31–69) | 25/32 (78%) |
| cast | 16 | 13 (81%, 57–93) | 14 (88%, 64–97) | 25/31 (81%) |
| tapping | 21 | 17 (81%, 60–92) | 15 (71%, 50–86) | 27/30 (90%) |
| trigger order | 1 (39 of 40 arguable) | **0** | 0 | 1/4 |
| attack | 33 | **26 (79%, 62–89)** | 23 (70%, 53–83) | 30/33 (91%) |
| block | 23 | **18 (78%, 58–90)** | 17 (74%, 54–87) | 33/35 (94%) |
| target | 21 | **7 (33%, 17–55)** | 5 (24%, 11–45) | 18/29 (62%) |
| pass / hold | 15 | 14 (93%, 70–99) | 9 (60%, 36–80) | 26/29 (90%) |
| politics | 26 | 21 (81%, 62–91) | 20 (77%, 58–89) | 21/23 (91%) |
| choice | 12 | **7 (58%, 32–81)** | 7 (58%, 32–81) | 11/18 (61%) |
| **all** | **207** | **156 (75%, 69–81)** | **136 (66%, 59–72)** | 247/298 (83%) |

Each column is a new sample, not a before-and-after, and this round's
judges marked far more windows arguable (171 of 440, against 95 of 484),
which leaves the harder windows in the judged set. Overall agreement is
below round 10's (75% against 83%, intervals just overlapping); today's
heuristic still leads the pin by 20 windows. Targeting is the weakest kind
again and lower than before. Of the 51 misses, 46 are shared with the pin;
the pin misses 25 that today's heuristic gets right, 8 of them land drops
and 5 pass/hold. New kinds of miss are filed: own buffs where they add
nothing (#6895), a ward target it can't pay for (#6896), the attack's
defender (#6897: a planeswalker near its ultimate, an attack tax paid,
the healthiest seat), the blocker picked (#6899), a land's own text
(#6900: Exotic Orchard, Bojuka Bog, City of Brass), choice prompts
(#6901), an X spell cast before the land that raises X (#6902) and casts a
cost reduction or a fetch unlocks (#6903). The rest are windows on #6763,
#6715, #6699, #6767, #6765, #6702, #6724, #6791, #6835, #6764 and #6713,
and six single windows on #3615.

**In the suite.** 86 more `judged` positions, their second tag the kind
and the third the reviewer's cause (`pin-miss` for a window only the pin
misses, `agree` for an agreement): the 51 disagreements, with the bot's
move as a reject and a line in `known-misses.txt` naming the issue, the 25
windows only the pin misses, and one agreement per kind (none for trigger
order). The judged area is 680 positions; today's heuristic passes 471
and the pin 233.

## Self-play anomaly scan (#3615 round 11, S75)

320 all-heuristic four-seat games on develop `98c3df32e`, 40 on each of
the eight tables (curated A–C, wide D–E, precon blc, lcc and mkc; seeds
13000–13039, 13100–13139, … 13700–13739), `--rotate --lockstep
--block-grace 0`, turn budget 60, decision logs in `all` mode, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. A script read every window for what a human would call wrong;
each flagged kind was then read by hand. Rates are per 100 games:

| kind | per 100 games | games | what it was | issue |
|---|---:|---:|---|---|
| main phase 2 ends with a castable non-instant and mana open | 42.8 (+25.0 plan holds, +76.2 deliberate holds) | 71 | mostly wipes kept for a board worth wiping, burn kept for a creature, Dread Return's sacrifice; read as fine | — |
| … of which a mana rock left in hand | 15.9 | 35 | an instant-speed move that waits for the end step vetoed `idleRock` (13 of the first 20) | #6754 |
| the same seat repeats one activation four or more times in a turn | 16.6 | 44 | 5.9 restacked on its own pending item (Scavenging Ooze ×27, Ballista ×4, Zacama ×4); the rest mana sinks and sacrifice outlets doing real work | #6750 |
| lethal on board, the seat survived | 11.6 | 32 | mostly the defender's answer (Teferi's Protection in response, fogs, flash blockers); one attack into a protected seat; one missed double kill | #6762, #6773 |
| an attack where every attacker at a seat died for nothing | 4.1 | 13 | flash blockers (Hullbreaker Horror, Valley Floodcaller, Shimmer Myr); read as fine | — |
| main phase 2 passed with a land drop on offer | 2.5 | 6 | a flash creature or a plan held for the end step took the land drop with it | #6787 |
| an attack at a seat under Teferi's Protection | 2.2 | 4 | `life_total_locked` and `protection from everything` unread | #6762 |
| two open seats a split of the attackers kills, fewer than two died | 0.6 | 2 | the push sent its biggest attacker at the seat that needed least | #6773 |
| a game stalled or at the turn budget | 0 | 0 | none; the longest game ended in round 25 | — |

From the arena's per-card counts, rows offered in many games and never
taken: every ninjutsu (222 offers on `dimir-ninjas`, #6808); Bristling
Hydra's energy, Aftermath Analyst, Hedge Shredder's crew, Strionic
Resonator, Ghostly Pilferer and others (#6809). Two Strionic Resonator
windows are judged positions, `judged-0b77ff66-863-s1` and
`judged-5316555a-1023-s1` (known misses).

## Lost games on the standard tables (#3615 round 11, S75)

The middle game, rounds 4–10: development, card advantage, when to commit
to the board. On develop `98c3df32e`, today's heuristic played
`heuristic-pinned` in **252 games**: two chairs each, the curated tables
A–C, seeds 11000–11041, both seatings of every deal, lockstep, rotation,
turn budget 60, with decision logs (a throwaway driver over
`botarena.Play`, replaying `boteval strength`'s games). Decks came from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Current 140, pinned 111, one draw (a stall): 55.8% (49.6–61.8), Elo +40
(−3 to +83); the same policy won both seatings of 30 deals for today's
heuristic and 16 for the pin. By table: A 45/39, B 41/43, C 54/29.

Each of the 111 lost games was condensed to a turn-by-turn record (boards,
the current seats' hands, every event, and each contested decision with
the heuristic's top candidates) and reviewed for its turning point and the
current-side decision that caused it. Scripts then counted two patterns
across all 111 losses. 19 windows were judged **blind** (the seats
renamed, the bot's pick hidden): 11 judged, 7 arguable, 1 trivial.

| decisive cause | issue | lost games |
|---|---|---:|
| removal at a non-threat while the winner's engine stays | #6719 | 14 |
| a removal card cast at a weak pick while its best pick is held | **#6767** | 13 (49 windows in all) |
| attack target: the other current seat attacked while a baseline runs away | #6723 | 20 |
| a held answer never fires; tapped out over an answer | **#6770** | 9 |
| life paid for little (Sylvan Library, Feed the Swarm, Ashes to Ashes) | #6713 | 7 |
| attacks with the blockers it needs | #6608 | 5 |
| a kill on board not taken (Ziatora's trigger, Raging Ravine) | #6724 | 5 |
| removal discarded to hand size | **#6768** | 4 (15 discards in all) |
| a wipe held while the board grows | #6722 | 4 |
| damage and removal ignore what is already happening | **#6771** | 4 |
| counterspells; destroy at indestructible Purphoros; small removal | #6717, #6699, #6700 | 3, 3, 2 |
| one-offs (companion over removal, wipe into drains, mulligan, draws) | — | 9 |
| none: screw, the winner's deck | — | 7 |

### A removal card at its best pick (#6767)

The hold rules decide pick by pick, so a card held at its best pick was
cast now at a weaker one that no hold covered. `Config.KeepBestPick` casts
it at the best pick when the decision spends it now. A first version held
the card instead; it lost games, because a held answer often never fires
(#6770), so it was replaced. Re-deciding every logged window of the 111
losses changes 45 decisions, every one the same card moved to a better
pick: Path to Exile from Gray Merchant to Hydroid Krasis, Utter End from
Sol Ring to Woe Strider, from a Thopter to Voracious Hydra (15.63), Murder
from Syr Konrad to Uro.

Head to head, two seats with the change against two without
(`heuristic-nobestpick`), all four with #6768's discard floor, the curated tables, seeds 1000–1023, both
seatings, lockstep, rotation, turn budget 60, Wilson 95% intervals:

| version | games | current / other | share | Elo | deals won both ways |
|---|---:|---|---|---|---|
| hold the card for its best pick (dropped) | 144 | 66 / 78 | 45.8% (37.9–54.0) | −29 (−86 to +28) | 2 current, 8 other |
| hold, seeds 1000–1031 | 192 | 89 / 103 | 46.4% (39.4–53.4) | −25 (−74 to +24) | 3 current, 10 other |
| **cast it at its best pick (kept)** | **144** | **71 / 73** | **49.3% (41.3–57.4)** | **−5 (−61 to +52)** | **3 current, 4 other** |

The kept version is noise in games and is kept for the decisions it fixes.
In the suite, `judged-b8821bec-1134-s2` (Utter End at Kalonian Hydra, not
Ancient Greenwarden) passes; nine positions joined the `judged` area, two
passing and seven known misses under #6719, #6724, #6771 and #6699.

## A surplus land in the discard (#6768, S75)

From round 11's lost games on the standard tables (#3615, seeds
11000–11041, develop `98c3df32e`): in the 111 games the pin won, the
current seats discarded removal to hand size 15 times. Two kinds of window
are mixed there. In some, a one-mana removal spell went beside Jegantha or
Lightning Greaves, a judgement call the blind judge split on. In others,
the bot kept every land in hand at the land floor: Doom Blade discarded at
five lands with Flooded Strand, Misty Rainforest, Reflecting Pool and a
Plains in hand (B 11038, R4), An Offer You Can't Refuse beside Shattered
Sanctum and Underground Sea (A 11022, R5).

A first fix kept removal at a floor of 3.00 in any discard. It changed 10
of the 15 windows but leaned negative head to head, so it was dropped. The
kept fix, `Config.LandFloorCountsHand`, only takes the floor from a
surplus land. It changes exactly the two land windows. Two seats with the
change against two without, the curated tables, seeds 1000–1023, both
seatings, lockstep, rotation, turn budget 60, Wilson 95% intervals:

| version | develop | games | current / other | share | Elo | deals won both seatings |
|---|---|---:|---|---|---|---|
| removal floor 3.00 (dropped), against `heuristic-noanswerfloor` | `98c3df32e` | 144 | 66 / 78 | 45.8% (37.9–54.0) | −29 (−86 to +28) | 0 current, 6 other |
| **surplus land (kept), against `heuristic-landfloorall`** | `e3d433d03` | **144** | **73 / 71** | **50.7% (42.6–58.7)** | **+5 (−52 to +61)** | **1 current, 0 other** |

The kept fix is a mirror in games and is kept for the decision it fixes.
The suite gains the Doom Blade window (`judged-7a9007b9-585-s1`, passes)
and three blind-judged discards that are known misses (the removal still
goes before Jegantha or Lightning Greaves).

## Removal priced by the threat to the bot (#6719, #6660, S75)

`Config.RemovalByThreat` (bot.md [Removal priced by the threat to the
bot](bot.md#removal-priced-by-the-threat-to-the-bot-6719-6660-s75)) gives a
removal pick's `LeaderBoost` to the table threat model's leader and lifts
#2679's commander cap for a commander one hit from lethal commander
damage. `removal_threat_lethal_test.go` pins both: an opposing 5/5
commander at 19 commander damage is removed over a 5/5 cast (and still
capped at 10), and removal goes at the 40-life seat's Serra Angel rather
than the 12-life seat's Ogre.

## The commander that makes its seat's swing lethal (#6660, S75)

`Config.CommanderSwingLethal` (see
[Removal priced by the threat to the bot](bot.md#removal-priced-by-the-threat-to-the-bot-6719-6660-s75)).
#6660's last known miss, `judged-c3ad5edc-1189-s2`: two seats left, the bot
on 32 with three blockers cast Verdurous Gearhulk while the opponent's
19/4 Adeline stood beside fifteen Humans. Her seat's swing puts 29 through
without her and 32 with her and her Human, so she now loses #2679's cap and
Bite Down kills her. The frozen view's Adeline row carries #6659's
`you_attack` declaration, as a live view does (additive). The window is
narrow: the margin is the one token. `TestBiteDownTakesTheAdelineThatMakesTheSwingLethal`
fails with the switch off, and `TestRemovalGoesAtTheCommanderThatMakesTheSwingLethal`
checks that the cap still stands when neither swing kills.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `2414d1280` plus this change, 2026-12-19 UTC. The mixed tables
are #3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| `boteval strength` against the pin, mixed M1–M8 | 62000–62007 | 128 | 67 / 61, 52.3% (43.7–60.8), Elo +16 | 15 current, 12 pinned, 37 split |
| the same, develop alone | 62000–62007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 14 current, 12 pinned, 38 split |
| head to head against `heuristic-noswinglethal`, curated | 63000–63007 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| strength suite (develop `f0f0d56f6`) | | 1033 positions | 894 against develop's 893: this position, no new miss | |

Against the pin, 4 of 128 games played differently and one changed winner,
to the bot (M3, seed 62000, second seating). The head to head is a mirror.
The change is kept for the clearly wrong decision it removes.

## Held removal keeps its mana (#6770, S75)

`Config.HoldRemovalMana` (bot.md [Held removal keeps its
mana](bot.md#held-removal-keeps-its-mana-6770-s75)) makes held instant
removal a hold card for `HoldUpMana`. `removal_mana_test.go` pins round
11's A 11034 sw window: on four Swamps with Infernal Grasp held for
Torbran, the bot passes rather than tapping out for Falkenrath Noble (with
the switch off it casts the Noble), and still casts a two-drop that leaves
the Grasp's mana.

A first version held the removal at its whole price and let a held burn
spell count. It missed three suite positions it had passed: Utter End
left in hand at a lethal Kalonian Hydra (the hold weighed the decision's
line before `held_pick.go` moved it to the best pick), ramp skipped for a
held Bolt, and Y'shtola not deployed. The kept version holds at half the
price, leaves damage out, and moves the line first.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, the
curated tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-noremovalthreat` | 1000–1023 | 144 | 77 / 67, 53.5% (45.3–61.4), Elo +24 (−32 to +81) | 5 current, 0 baseline, 67 split |
| strength suite | | 896 positions | 729, as develop (no new miss) | |

The head to head leans toward the change without leaving noise. Neither
#6660 known miss passes: Council's Judgment declares no purpose, and the
Adeline window had dealt the bot no commander damage (#6660's diagnosis).

## A kill that needs this turn's marked damage (#6771, S75)

`Config.ReleaseMarkedKills` (bot.md [A kill that needs this turn's marked
damage](bot.md#a-kill-that-needs-this-turns-marked-damage-6771-s75)) casts
instant damage now when it kills its pick only with the damage marked this
turn. `marked_damage_test.go` pins round 11's C 11031 sw window: Bolt at a
6/6 Sun Titan with 3 damage marked is cast now (held with the switch off),
and an undamaged Titan changes nothing.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, the
curated tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-holdmarked` | 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), an exact mirror | 0 / 0, 72 split |
| strength suite | | 896 positions | 729, as develop (no new miss) | |

The window is rare, so the games cannot see it. The change is kept for the
decision it fixes.

| head to head against `heuristic-noremovalmana` | 1000–1023 | 144 | 75 / 69, 52.1% (44.0–60.1), Elo +14 (−42 to +71) | 10 current, 7 baseline, 55 split |
| strength suite | | 896 positions | 729, as develop (no new miss); two known misses change their pick | |

## Lost games on the wide tables (#3615 round 11, S75)

Round 11 learned from games lost to the pin on the wide tables D and E
(#6672), where the curated decks' tuning does not reach. **The games:**
256 four-seat games on develop `98c3df32e`, today's heuristic (two chairs)
against `heuristic-pinned` (two chairs), seeds 9000–9063 on each table,
both seatings of every deal, lockstep, rotation, `--block-grace 0`, decision
logs in `all` mode with no size cap (the 256 MiB default cut the end off
long games). Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. **Current 141, pinned 114, 1 draw:**
55.3% (49.2–61.3); table D 73 / 55, 57.0% (48.4–65.3); table E 68 / 59,
53.5% (44.9–62.0).

**The review.** Each of the 114 lost games was condensed to a turn-by-turn
record (snapshots, the game log, every non-trivial decision of the
heuristic seats with its alternatives) and read for the turn it turned and
the heuristic decision that caused it. 97 flagged windows were then judged
**blind**, as in [Judged positions](#judged-positions-3615-s75): seats
renamed, every legal move and the oracle text shown, the bot's pick and
scores hidden. 29 were confirmed as the bot's mistake, 18 bot right, 50
arguable.

| cause | issue | lost games where decisive | blind: confirmed / bot right / arguable |
|---|---|---:|---|
| removal at a non-threat while the winner's engine stays | #6719 | 14 | 5 / 0 / 9 |
| **dead to the next attack** (no chumps at 53 life against 71 power, five blockers tapped for a 2/3, alpha strikes into the crack-back) | **#6791** (new) | 13 | 3 / 6 / 4 |
| life paid for little (Feed the Swarm at 2–10 life, Ripples of Undeath at 4, Phyrexian Arena under Descent) | #6713 | 11 | 5 / 1 / 5 |
| **the bot decks itself** (draws, dredges and landfall exiles under the table's draw engines) | **#6790** (new) | 7 | 1 / 1 / 5 |
| **planeswalker abilities** (Elspeth's −3 with nothing of power 4, Teferi's −3 killing Teferi, Windgrace's +2 discarding a castable Hydra) | **#6788** (new) | 6 | 3 / 0 / 3 |
| mulligans | #6702 | 5 | 2 / 1 / 2 |
| Toxic Deluge's X | #6711 | 5 | 1 / 1 / 3 |
| Lord Windgrace's −11 | #6716 | 4 | 0 / 3 / 1 (the six-target move is never offered) |
| attack target | #6723 | 4 | 1 / 2 / 1 |
| instant-speed timing | #6696 | 4 | 1 / 0 / 2 |
| **Descent into Avernus**, a symmetric upkeep damage engine | **#6793** (new) | 3 | 1 / 0 / 2 |
| **protection that protects nothing** (Mondrak's indestructible counters against an exile, Dawn's Truce without its gift) | **#6789** (new) | 2 | 2 / 0 / 0 |
| held wipe, symmetric draws, beneficial picks, missed kill, counterspells, wipe into indestructible, wipe into drains | #6722, #6714, #6715, #6724, #6717, #6699, #6712 | 11 | 4 / 1 / 6 |
| other single causes (tutor pick, discard picks, bounce target, wipe into a sacrifice outlet) | — | 9 | 0 / 2 / 7 |
| none (variance, the pin drew better) | — | 19 | — |

A game can show two causes (118 rows for 114 games). **Suite.** 30 positions join the `judged` area: 25 of the 26
blind-confirmed windows the heuristic gets wrong (known misses; the pin
misses all of them too), and 5 clear windows it gets right (both pass).
The 26th, Elspeth's −3 (#6788), comes with its fix, and so does a
hand-labelled position for Mondrak's second counter (#6789). Three
confirmed windows were left out, because the judge's only point was "play
the land first".

## Counters fired off a doomed permanent (#6682, S75)

`DoomedCounters` (`doomed_counters.go`, [bot.md](bot.md#sacrifices)):
counters a cost removes from a permanent the bot is about to lose cost
their price times the chance of keeping it, and a row that fires them off
its own doomed source at nothing of the bot's own clears
`DoomedCounterBar` (−1.00). Develop `fc6fbe719` plus the change, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
2026-12-18 UTC, Wilson 95% intervals:

| run | seeds | games | current / other | share | pairs won both ways |
|---|---|---:|---|---|---|
| head to head, `--baseline heuristic-keepdoomedcounters` | 1000–1007 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 (exact mirror) |
| against the pin | 1000–1007 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 6 / 0 |
| develop against the pin, same deals | 1000–1007 | 48 | 30 / 18 | 6 / 0 |

The window (removal on the stack at a Ballista or a Hydra with counters)
did not come up in these deals. `doomed_counters_test.go` holds it: a 1/1
and a 3/3 Walking Ballista under an opponent's Murder ping (−0.34 against
`DoomedCounterBar`; −2.52 before), and with nothing at them they keep their
counters. The suite is 731 of 897, as on develop `6558dff72` after the rebase. Round 8's first try
(#6682's comment) charged the counters only the kept share but left the
dying-anyway bar at `LeftoverThreshold`, which the ping's own price
(−0.05 at an opponent on 40 life) did not clear; the lower bar is what
that comment's "a doomed source's own activation needs a floor" asked
for.

## Vito's team lifelink (#6919, S75)

#3615 round 13's lost games found Vito, Thorn of the Dusk Rose's team
lifelink priced at −0.30 in all 15 windows it was offered on table D: a
keyword-only team pump held for the blocks and then priced by the power
it adds. With `LifelinkTeamDrain` it is the damage the attack deals, as
life, plus Vito's drain of that life, counted toward the kill
(`lifelink_drain.go`). `judged-2f9f25f3-2068-s2` is D-13011-sw R11
replayed: six attackers, 33 power, unblocked into a seat at 60; the bot
now activates Vito (+39.36) where it passed.

The three issue deals, replayed on develop `a50bef6da` with the issue's
lineup (table D, the current heuristic in the odd chairs against the
pin, rotation as `boteval strength`), without and with the change:

| deal | without | with |
|---|---|---|
| D-13001-sw | baseline1 wins, turn 23 | **current0 wins, turn 12** (Vito activated R10–R12) |
| D-13011-sw | baseline3 wins, turn 13 | **current2 wins, turn 11** (activated R11, +39.36) |
| D-13012-sw | baseline2 wins, turn 18 | **current3 wins, turn 14** at 101 life |

Head to head on table D, `heuristic` against `heuristic-nolifelinkdrain`,
seeds 13000–13039, both seatings: 40 / 40 (50.0%, 39.3–60.7), every
pair split. Mardu Vampires won 24 of its 40 games for either policy; the
mirror cannot show a swing the deck already decides.

## Draws under an opponent's Sheoldred (#6920, S75)

With `PriceDrawPunishers` each card a draw move or a payoff row draws for
the bot costs the life an opponent's `opponent_draw` row with
`drawer_loses_life` makes it lose (`draw_punisher.go`).
`judged-104cc90b-2027-s2` is A-13005-sw R10 replayed: at 5 life under
Sheoldred, the bot no longer casts Pull from Tomorrow for X=5 (+4.20 on
develop) or Divination. Replayed against the pin the deal now goes to the
current side (current3 at turn 11; baseline1 won at turn 12 before).

Head to head on table A, `heuristic` against `heuristic-nodrawpunishers`,
seeds 13000–13047, both seatings: 49 / 47 (51.0%, 41.2–60.8), Elo +7
(−62 to +76); same policy won both seatings in 2 deals for the change
and 1 against.

**"You may draw" prompts (#6920, #6790).** A confirm or trigger prompt
whose yes draws now says so (`accept_draws`), and `may_draw.go` charges it
the same punisher life and library clock. `may_draw_test.go` pins Rhystic
Study's offer and Solemn Simulacrum's death draw at 2 life under Sheoldred
(declined; `heuristic-nodrawpunishers` draws), at 30 life (taken), with no
punisher (taken), at an empty library (declined) and at 1 life under
Nekusar (declined). Head to head on table A against
`heuristic-nodrawpunishers`, seeds 13000–13023, both seatings: 24 / 24
(50.0%, 36.4–63.6), every deal split. Strength suite: 831 of 1010, no new
misses.

## Council's Judgment at its pick (#6921, S75)

Council's Judgment names no target, so the removal price never reached it:
0.60, the cast floor, in all 21 windows of #3615 round 13. The card now
declares `picked_removal`, and with `PricePickedRemoval` the cast is worth
the removal price of the permanent the bot would vote for, and its ballot
goes there. `RemovalSeesAttackGrowth` prices Kalonian Hydra, whose attack
trigger now declares `doubles_team_counters`, at its next attack's size.
`judged-928ec494-1080-s1` is B-13020-sw R8 replayed: the bot casts
Council's Judgment at the Hydra (+15.40) over Loyal Warhound (2.98).
`judged-2511ce8f-1811-s3` (Aurelia at 19 commander damage), its frozen
view given the card's new declaration, passes too.

Head to head on table B, `heuristic` against `heuristic-nopickedremoval`,
seeds 13000–13047, both seatings: 46 / 50 (47.9%, 38.2–57.8), Elo −14
(−84 to +55); same policy won both seatings in 2 deals for the change and
4 against. The four were replayed: the change's decisions in them were
Council's Judgment cast at Adeline on turn 3, at Usher of the Fallen and
at Terastodon, and its ballots following the cast; no wrong pick was
found, so they are read as noise.


## Attacks into Aurelia's trigger (#6922, S75)

Aurelia, the Law Above's rows now declare `fires: player_attacks` with
`attackers_at_least` 3 and 5 (ADR 0241's amendment of 2026-12-18), and
with `AttackPunishers` the attacker that reaches an opponent's threshold
is priced by the firing (`attack_punisher.go`).
`judged-1db57769-1231-s3` is B-13026-sw R7 replayed: at 2 life with four
attackers declared, the bot now passes instead of sending a fifth into
Aurelia's 3 damage.

Head to head on table B, `heuristic` against `heuristic-noattackpunishers`,
seeds 13000–13047, both seatings: 51 / 45 (53.1%, 43.2–62.8), Elo +22
(−47 to +91); same policy won both seatings in 3 deals, all for the
change.

**The kill under the threshold** (`PunisherKill`, done-when item 2).
`TestKillUnderAureliasThreshold` (`attack_punisher_kill_test.go`) plays
the declarations one at a time: a seat on 9 with a 2/2 blocker and a
tapped Aurelia, the bot with a 1/1 and four 3/3s. The four 3/3s go and
the 1/1 stays home; with the switch off the 1/1 went first, the fifth
attacker set off Aurelia, and her 3 life left the seat alive on 2.
Head to head on table B, `heuristic` against
`heuristic-nopunisherkill`, seeds 13000–13023, both seatings: 24 / 24
(50.0%, 36.4–63.6), every deal split, so the rule did not fire in those
games; it ships for the decision it corrects.

## Test knobs

- **The whole-game tests are gated off by default** and the package owns the longest tests in the tree (CI runs `go test` with a 30m timeout because of them; `server-test` is sharded across six runners by `scripts/ci-test-shard.sh`, the same flags on each, `aiseat` is in the `rest` shard and `aiseat/suite` has its own, for its memory, shared with `cmd/boteval`, which runs the same suite, #2766, #7426):
  - `AISEAT_GAME_TESTS=1` — the master gate. Without it every whole-game test in `internal/aiseat` skips. The nightly `bot-games` job runs `go test ./internal/aiseat/... -race -timeout 30m -skip 'TestFourRandomBotsPlayToAWinner|TestFourHeuristicBotsPlayToAWinner|TestTwoHeuristicBotsPlayToAWinner'`. The catalog soak is its own job, `catalog-soak` (#1456; it needs `CMDCTRL_SCRYFALL_DUMP`, fetched through the day-keyed Scryfall cache; like every test job it runs on a GitHub-hosted runner, because the self-hosted ones hold the deploy credentials, #3335). The skipped tests run without `-race` in their own jobs, side by side (#2661): the random-table run is `bot-random`, four shards of five games, and the heuristic gates are `bot-soak-4p` and `bot-soak-2p` (`.github/workflows/e2e-nightly.yml`).
  - `AISEAT_HEURISTIC_GAMES=N` / `AISEAT_H2H_GAMES=N` — widen the four-heuristic and heuristic-vs-random samples (defaults 3 and small, for CI). The nightly `bot-soak-4p` and `bot-soak-2p` jobs set `AISEAT_HEURISTIC_GAMES=20`, which is S31 exit criterion 2 (#685); the seeds are fixed at 101..120, so each plays the same twenty tables every night. Neither sets `AISEAT_H2H_GAMES`. Both tests play **lockstep** since #1409 (`playLockstepGame` in `heuristic_game_test.go`: the seats' ordinary act-loop called in seat order on one goroutine, through `aiseat.NewStepped` / `Runner.Step` since #1503), so a seed replays move for move — and `boteval arena --lockstep` plays the same schedule; the soak keeps the production one-goroutine-per-seat schedule, because concurrent liveness is what it tests (discussion #1390).
  - `AISEAT_HEURISTIC_SCHEDULE=concurrent` — plays the heuristic gate the old way, one runner goroutine per seat. For comparing the two schedules; the nightly does not set it.
  - `AISEAT_RANDOM_GAMES=N` / `AISEAT_RANDOM_SEED=<uint64>` — `TestFourRandomBotsPlayToAWinner`, S31's four-`random`-bots test: N consecutive games to a winner, default 3, from base seed 31000. The nightly runs it without `-race` as the `bot-random` job: four shards at `AISEAT_RANDOM_GAMES=5` with `AISEAT_RANDOM_SEED` 31000, 31005, 31010 and 31015, which are the twenty seeds 31000..31019 a single run of twenty plays (#2661).
  - `AISEAT_REPLAY_DIR=<path>` — where that test writes each game's replay JSONL. It sets the location only, not whether replays are kept. Unset uses a temp dir. Either way a passing game's replay is deleted and a failing one kept, since one game is hundreds of MiB. The nightly points it at the workspace and uploads it on failure.
  - `AISEAT_FUNNEL_GAMES=N` — widen the Layer A absorption / model-funnel whole-game run.
  - `AISEAT_SOAK_GAMES=N` — independent of the master gate; runs `TestRandomBotSoak` for N games. `AISEAT_SOAK_POLICY=random|heuristic|mixed` picks what fills the seats (default `random`), and `AISEAT_SOAK_SEED=<uint64>` pins the base seed (default: the clock). Game *i* uses `base+i`, and the run logs the base seed and the replay command before the first game, so a green artifact still says which hundred tables were played. A stall prints its own seed too. The nightly `bot-soak-4p` job sets `AISEAT_SOAK_GAMES=100` — S31 exit criterion 4 (#685) — with `AISEAT_SOAK_SEED` derived from the UTC date times 1000, so consecutive nights fuzz disjoint tables rather than overlapping in 99 of 100 games; `bot-soak-2p` plays 100 two-seat games from that seed plus 500. Both take their seeds and the commit they test from the `bot-soak-seed` job.
  - `CMDCTRL_PRINTED_CACHE_CHECKS=0` — set it when **profiling or benchmarking** a test binary (the 3-game soak at `AISEAT_SOAK_SEED=20260923000`, `GOMAXPROCS=2` is the usual recipe). In every test binary each hit of `game`'s printed-characteristic cache is rebuilt and compared ([#1498](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1498), `game/printed_cache.go`), which is the whole suite doubling as the cache's invalidation test — and exactly the cost the cache saves, so a profile taken with the check on shows it (`checkPrintedEntry`). It cannot turn the check on in production.
  - `AISEAT_PERF=1` — `TestPerMoveCost` (`aiseat/permove_cost_test.go`, #3615): seed 7354, `TestAFreeTableSpendsNothing`'s, played lockstep to turn 20, logging ns, allocs and bytes per applied move. It is the number to read when the whole-game tests creep toward their timeouts: one fixed game, so two builds are measured on the same moves. `AISEAT_PERF_SEEDS=a,b,…` plays other seeds, `AISEAT_PERF_MOVES=<path>` writes each seed's move log to `<path>.<seed>`, and `AISEAT_PERF_FIXED_IDS=1` draws every UUID from a seeded stream, so with `AISEAT_DECISION_LOG_MODE=all` two builds' decision logs carry the same views and compare byte for byte (timestamps aside). That comparison is how a performance change shows it changed no decision. Add `-cpuprofile` / `-memprofile` for profiles. On 2026-12-13 develop measured 4.4 ms, 11.2k allocs and 4.3 MB per move on an idle 4-core box; the profile was half projections of the game (`protocol.ViewOfGame`), which `ws.Room` now builds once per game write and shares between the commit's broadcast and the next seat's `ViewFor`.
  - `BOTARENA_PERF=1` with `CMDCTRL_SCRYFALL_DUMP` — `TestPerfBigBoardTable` (`botarena/perf_table_internal_test.go`, #3615 perf3): the big-board table a human or MCP seat sits at. Four heuristic seats play the token, aristocrats, wide and blc precon tables lockstep (seeds 47000–47002 by default, 30 turns); the fourth chair stands in for the human. It reports, per table and in total, the wall time of a bot decision window, the policy's `Decide` alone, a full room view and a legal-move enumeration (both timed at every eighth commit on boards of 40 or more permanents), and the human seat's wait: the bots' wall time between two of its decisions. `BOTARENA_PERF_SEEDS`, `BOTARENA_PERF_TURNS`, `BOTARENA_PERF_TABLES` and `BOTARENA_PERF_MOVES=<path>` tune it. With `BOTARENA_PERF_FIXED_IDS=1` each sample also logs a digest of the full view and of the enumerated moves, so two builds' logs match only if every move and every sampled view did. `BenchmarkPerf3BigBoardCommit` is one commit on a 150-permanent board: the view and the four seats' asks. Since the bots got stronger its games no longer reach 150 permanents; `BenchmarkPerf4BigBoardView` (`botarena/perf4_internal_test.go`, #7065) is one view rebuild on the first board of `BOTARENA_PERF_BOARD` (80) permanents at `BOTARENA_PERF_SEED` (47004), and `TestPerf4AnswersAsBefore` holds perf4's view cuts to the answers they replaced. The perf binaries are test binaries, so the printed-characteristic cache's hit-and-verify (`CMDCTRL_PRINTED_CACHE_CHECKS`) is in their profiles and not in production's.
  - `AISEAT_DEBUG=1` — per-move log in the runner tests.
  - `AISEAT_LIVE_MODEL_TESTS=1` — **the only test in the tree that talks to a model over a network** (`aiseat/model/improvise_live_test.go`, #686): it sends one real improvisation call and checks the bundle against the rail the runner would put it through. Needs a transport too (`CMDCTRL_ANTHROPIC_API_KEY`, or `CMDCTRL_OPENAI_ENDPOINT` plus `CMDCTRL_BOT_MODEL`) and skips without one. **No workflow sets it and none should**: CI has no key, and a test whose result depends on a model's judgement is not a gate. Everything else in that package runs against `model.FakeClient`.
  - `AISEAT_DECISION_LOG=<dir>` — writes a per-game decision log for every game played through `playGame`/`playGameIn` (the same writer the server uses, `aiseat/decisionlog`). Unset (the default, and CI) costs nothing: the runner builds no event without an observer. `AISEAT_DECISION_LOG_MODE` takes the same three values as the server variable. This is how the position corpus gets harvested, and what `TestDecisionLogReplaysOffline` uses to prove a recorded window re-decides identically offline. **Mind the disk**: a four-seat game writes a few thousand windows and a four-player board view is ~50 KiB, so one game is 100–250 MiB. `escalated` only saves anything for policies that run Layer A (the `heuristic` TIER, `rules.NewFilter(heuristic.New(), …)`); the bare `heuristic.New()` the whole-game tests seat reports every window as Layer B and keeps them all in full.
  - `AISEAT_CATALOG_GAMES=N` / `AISEAT_CATALOG_SEED=<uint64>` — the catalog soak (`TestCatalogSoak`, #601): N four-bot games on decks dealt from the catalog itself rather than from the hand-written vanilla decks the other whole-game tests use. The seed defaults to one derived from the UTC date, so each night deals new decks and coverage accumulates; the log prints the base seed, and every failure prints the seed to replay. Needs `CMDCTRL_SCRYFALL_DUMP` as well (a `Spec` carries an oracle ID and a name, not a type line or a mana cost) and skips without it. It **fails on any `EventEffectError`** — a card whose primitive threw mid-resolution, which the engine logs and survives, so nothing else in the tree goes red over it.
  - `AISEAT_CATALOG_POLICY=random|heuristic|mixed` (#1456) — what fills the catalog soak's seats, modelled on `AISEAT_SOAK_POLICY` (the random soak, below): `random` (default, unchanged from before this variable existed) is the widest exploration of the catalog; `heuristic` seats `heuristic.New()` at every seat, which builds board states — blockers up, equipment attached, auras out — that `random` rarely sets up and most catalog cards actually need to be reached at all; `mixed` alternates by seat index. An unrecognised value fails the test outright rather than falling back silently, because a catalog soak run is expensive enough that a misspelled flag deserves a loud failure. The nightly's `catalog-soak` job sets `heuristic`.
  - `AISEAT_CATALOG_REPORT=<path>` — where the catalog soak writes its report JSON: `{"cards": [...], "census": {...}}`. `cards` is the per-card table (cast / resolved / entered / triggered / errored, per oracle ID) it always wrote. `census` is ADR 0041 P7's measurement (#1497, #1558 item 4) — the catalog soak captures a restore point (`game.Game.CaptureSnapshot`, the same call `ws.Room.writeRestorePointLocked` makes) after every observed action of every game in the run, and tallies what it found: `actions` and `captured` (how many of those captures were restorable), `by_kind` (blocked captures per census kind, summed over the whole run — `game.ContinuationCensus.Kinds`'s keys), and `longest_run_by_kind` (the longest run of CONSECUTIVE actions any one kind stayed the blocker — the number the shutdown census can't give, since it only ever reads one instant). It is not a gate: the shutdown census (#524) reads one instant per deploy and every deploy so far has caught an idle table, so this is the stand-in evidence P7 asks for to order phase 3's remaining tiers. Capture is sampled at the poll rate the stall detector already uses, so a burst of actions inside one poll tick coalesces into one capture — an undercount that can only make a stale run look shorter than it was, never longer. The nightly uploads the whole file as an artifact on every run, green included: the useful half of `cards` is the list of cards no bot game reached, and the useful half of `census` is whether tier 4 (stack effects and target specs, by a wide margin in every run so far) is worth hurrying.
  - `AISEAT_STALL` / `AISEAT_WALLCLOCK` — Go durations. Since [#685](https://github.com/krakenhavoc/cmd_and_ctrl/issues/685) **every bot-table budget in the package reads them**, so there is one pair of knobs for a loaded runner and no literal left to edit:
    - `TestFourRandomBotsPlay` — stall detector and wall clock, defaults `15s` / `300s`.
    - `TestCatalogSoak` — the same, same defaults.
    - `TestRandomBotSoak` — per-game stall detector and wall clock, defaults `3s` / `60s`.
    - `playGame` / `playGameIn`, which is every other whole-game test (four-heuristic, random-to-a-winner, head-to-head, latency, funnel, model, life-cost, decision-log replay) — stall detector, default `5s`.
    - `TestManagerPlaysALobbySeatedTable` — `AISEAT_WALLCLOCK` as its wait for the table to finish, default `300s`. Its wait for the runners to EXIT is no longer a budget at all: that is `waitForRunner` now (#1048).

    **`AISEAT_WALLCLOCK` is a floor on the `playGame` / `playGameIn` wall clock, not a replacement.** Each caller passes its own — 120s for a 50-turn heuristic table, 25 turns for the decision-log replay — and those numbers say something about the game being played, so the variable may raise them and never cuts them. Everywhere else it is the value. A `-race` build gives every `playGame` / `playGameIn` caller **three times** its number before the floor applies (`gameWall`, `raceWallFactor`): the detector makes each move ~10x dearer, which is the build's cost, not the game's. The 2026-12-13 nightly's `bot-games` job ran `TestAFreeTableSpendsNothing` (seed 7354, a 20-turn game of 2689 moves) out of a flat 120s at turn 18; the per-move price had risen ~40% over two weeks of engine work, in no single commit. `TestGameWallScalesUnderRace` pins the rule. The stall detector is unchanged, so a deadlock still fails in seconds. Unset (the default, and PR CI) changes nothing anywhere.

    Raise them on a loaded runner rather than editing a test. The nightly `bot-soak-4p` and `bot-soak-2p` jobs set `AISEAT_STALL=30s` and `AISEAT_WALLCLOCK=300s`, and both are `workflow_dispatch` inputs.
  - `CMDCTRL_SCRYFALL_DUMP=<path>` — gates the manual bot-deck test that validates the four curated decks against the real Scryfall dump. Also used by other packages.

## A counter on its source from a row that does not tap (#6809, S75)

`PriceUntappedSourceCounters` (`source_counter.go`, [bot.md](bot.md)):
Bristling Hydra's energy row declares its counter and is priced by it.
Develop `fc6fbe719` plus the change, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation,
`--block-grace 0`, turn budget 60, 2026-12-18 UTC.

**Activations.** All four seats on one policy, 16 games on curated table
B (mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons),
seeds 13100–13115: Bristling Hydra's row was used in 3 of the 3
seat-games it was offered in (7 windows) with the change, and in 0 of 3
(258 windows) without (`heuristic-nofreecounters`).

**Games.** Wilson 95% intervals:

| run | seeds | games | current / other | share | pairs won both ways |
|---|---|---:|---|---|---|
| head to head, curated, `--baseline heuristic-nofreecounters` | 1000–1007 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 (exact mirror) |
| against the pin, curated | 1000–1007 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 6 / 0 |
| develop against the pin, same deals | 1000–1007 | 48 | 30 / 18, identical | 6 / 0 |

Noise: the Hydra is one card in one deck. The suite is 731 of 897, as on
develop `6558dff72` after the rebase (the pin 422). It is kept because it removes a
clearly wrong decision (598 offers, never taken, in #6809's 320 games).

## Outlast, team counters and lands from the graveyard (#6665, #6809, S75)

`PriceSorcerySourceCounters`, `PriceGraveyardLands` and Leyline of
Abundance's `team_counters` under `PriceTeamCounters`
([bot.md](bot.md)). Develop `89426c2cd` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `--block-grace 0`, turn budget 60, 2026-12-18 UTC.

**Head to head.** `boteval arena` on blc-peace-offering (Abzan Falconer),
golgari-reanimator, jund-landfall and dsc-death-toll (Aftermath Analyst),
seeds 2000–2023, run twice with the policies' chairs swapped
(`heuristic,heuristic-noengines7,…` then `heuristic-noengines7,heuristic,…`),
so each policy plays every deck on every deal. Wilson 95% interval:

| run | games | current / other | share | pairs won both ways |
|---|---:|---|---|---|
| head to head, `heuristic-noengines7` | 48 | 23 / 25 | 47.9% (34.5–61.7) | 0 / 1, 23 split |
| against the pin, curated, seeds 1000–1023 | 144 | 99 / 45, 68.8% (60.8–75.8), Elo +137 | | 32 / 5 |
| develop against the pin, same deals | 144 | 99 / 45, identical | | 32 / 5 |

The curated tables hold none of the cards, so the pin run is an exact
mirror. The suite is 826 of 1007 with and without (judged 500 of 681),
no new misses.

**Activations.** Aftermath Analyst with the change was used in 5 of 20
seat-games offered, against 5 of 19 without. The flat price took it at
+0.20 with or without lands in the graveyard; the declared price takes it
when the lands are worth the 1/3 it sacrifices (a mana deficit, a
landfall payoff), is −0.25 with no land there, and −1.7 to −3.1 late
with two or three lands and nothing to spend them on, where a land is
worth only `Weights.ManaSource`. Abzan Falconer's outlast was offered in
only 5 windows in 24 games, all before combat, where the attack it gives
up outprices the counter; `TestOutlastPutsItsCounterAfterCombat` is the
window it now takes. Noise in games; kept because it removes the flat
price that returned no lands and never grew a sorcery-speed creature,
with no regression.

## Sweeps counted in the graveyard (#6755, S75)

Deluge of Doom (−X/−X, X the card types among the cards in its caster's
graveyard) declared `AmountIsX` and announces no X, so the heuristic read
X = 0 and never cast it: 0 of 17 seat-games of `dsc-death-toll`, 210
offers, on the Duskmourn precon table. Two new `amount_counted` values,
`card_types_in_your_graveyard` (Deluge of Doom) and
`permanent_cards_in_your_graveyard` (Terror Tide), are counted on the
bot's own graveyard under `CountSweeps` (#6703's switch;
`heuristic-nosweepcounts` turns both off). Two strength positions
(`counted-sweep-b2753bb9-861-s2`, `counted-sweep-c8c46d3b-1585-s0`,
area `targeting`) pass; develop and the pin cast nothing there.

Measured on develop `98c3df32e`, the dsc precon table, both seatings,

## A regeneration shield that already stands (#6757, S75)

On the m3c precon table (#6782), seed 32022, turn 19, Mortivore's
"{B}: Regenerate this creature." was activated 25 times in one
declare-attackers step, Treasures sacrificed to pay for it, until the
engine's loop notice stopped it. `answerSave` stopped a repeat only
while the bot's answer was still on the stack, and a regeneration shield
resolves and leaves it. `Config.ShieldsStand` reads the log instead: the
entry that put each threat on the stack, and the source's resolutions
after the earliest of them; at least one per threat means the shields
stand and no new answer is made. A log that does not show where a threat
came from answers as before. `heuristic-reshield` seats the old rule.
Strength position `reshield-ab02fe75-2294-s3` (area `combat`) passes;
develop and the pin regenerate again. With the change the 32022 replay
ends with a winner at turn 19 instead of stalling (#6761).

Not done here: the "threat" in that game was Omo, Queen of Vesuva's
everything-counter trigger, which harms nothing. Any opponent's item that
targets the creature and declares no damage is still read as removal.

Measured on develop `98c3df32e`, the m3c precon table, both seatings,
lockstep, rotation, Wilson 95%:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-nosweepcounts` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6) | 1 / 1 |
| against the pin | 1000–1011 | 24 | 10 / 14, 41.7% (24.5–61.2) | 1 / 3 |
| develop against the pin, same deals | 1000–1011 | 24 | 10 / 14, 41.7% (24.5–61.2) | — |

The games cannot separate it from noise: the card is one of 99 in one
deck. It is kept because it removes a clearly wrong price with no
regression in the suite (626 of 744, the pin 398) or the games.

## A benefit aimed at the bot's creature (#6757, S75)

The second half of #6757: Omo, Queen of Vesuva's everything-counter
trigger at Mortivore was read as removal (`threatsTo` presumes any
opponent's targeted item with no declared damage is), so the first
regeneration shield in seed 32022's window was still made after #6810.
Omo now declares a lasting benefit on both slots (`lasting`, ADR 0126's
amendment of 2026-12-18), and with `BenefitsNoThreat` such an item is no
threat (bot.md [Declared answers](bot.md#declared-answers-adr-0142)).
Seed 32022 no longer reaches the window on develop (it ends on turn 10),
so the strength position `benefit-ab02fe75-2294-s3` (area `combat`) is
derived from #6810's `reshield-ab02fe75-2294-s3`: the same board, with
the shield cut from the log and Mortivore's card, and Omo's row declared
as the catalog now declares it. Today's heuristic passes; with the
switch off it regenerates (+10.14), and the pin misses it.
`benefit_threat_test.go` pins the rule, along with a declared pump spell
(no threat) and a Bolt (still a threat).

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-benefitthreats`, the m3c precon table (Tricky Terrain runs Omo) | 1000–1023 | 48 | 23 / 25, 47.9% (34.5–61.7), Elo −14 (−112 to +83) | 0 / 1, 23 split |
| against the pin, curated tables | 1000–1023 | 144 | 85 / 59, 59.0% (50.9–66.7), Elo +63 (+6 to +121) | 18 / 5, 49 split |
| strength suite, rebased on develop `f0c8af5b5` | | 898 positions | 732 (develop 731 of 897), the pin 422 | |
| judged instant-speed positions | | 169 | 148 (unchanged) | |

The head to head is noise: Omo is one card of 99 in one deck. The change
is kept because it removes a clearly wrong decision with no regression in
the suite or the games.

## A bite priced by the biter's damage (#6700, S75)

Round 9's judged window `judged-a8d07aa9-807-s2`: Bite Down cast with
Elvish Mystic at Aurelia, the Law Above, who has protection from
creatures through Spirit Mantle, so the damage is prevented and the card
is wasted. Bite Down declared only `remove`, so both picks were priced as
removal: the biter as an own creature lost (#6566), which also made a
1-power biter look better than Goreclaw, and the recipient as removed
whatever bit it. Bite Down and the other `effects.BitingSpell` cards now
declare their biter (`bites`, ADR 0126's amendment of 2026-12-18 for
#6700), and with `PriceBites` the other pick is priced as the biter's
damage from the biter: removal if it kills, a chip if not, nothing
through protection (bot.md
[Declared answers](bot.md#declared-answers-adr-0142)). The judged
position's view is frozen without the declaration, so it stays a known
miss; `bite-a8d07aa9-807-s2` (area `targeting`) is the same board with
today's view of Bite Down. Today's heuristic passes it; with the switch
off it bites Aurelia (+2.75), and the pin misses it. `bites_test.go` pins
the rule: protection is worth nothing, the bigger biter kills, and an
undeclared bite or the switch off keeps the old pick.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (lockstep, rotation, every deal in both
seatings), Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-nobites`, curated tables B and C (mono-green-stompy runs Bite Down, gruul-counters a bite) | 1000–1023 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 1 / 0, 47 split |
| against the pin, curated tables | 1000–1023 | 144 | 96 / 48, 66.7% (58.6–73.8), Elo +120 (+61 to +180) | 30 / 6, 36 split |
| strength suite | | 1006 positions | 814, the pin 443; no new misses | |

Table A runs no bite, so both policies play it alike and it was left out
of the head to head. The head to head is noise; the change is kept
because it removes a clearly wrong decision with no regression.

## A discard cost in the leftover windows (#6756, S75)

Thrill of Possibility ("as an additional cost, discard a card; draw two")
was cast in 8 of 61 seat-games that held it on the new precon tables
(#6782). Its price already charges the discarded card
(`DiscardCostByCard`), and the best discard was priced above passing in
51 end-step windows, but ADR 0126 §5's leftover bar refused any move
with a non-mana cost, so it needed the instant bar (1.50).
`Config.LeftoverDiscardCasts` lets a cast whose only cost besides mana is
that discard take `LeftoverThreshold`; `heuristic-noleftoverdiscards`
seats the old rule. Anything else beside the discard (a sacrifice) keeps
the normal bar. Two strength positions (`leftover-discard-*`, area
`mana`) pass; develop and the pin pass instead.

Measured on develop `98c3df32e`, the m3c precon table (Graveyard
Overdrive and Creative Energy run it), both seatings, lockstep,
rotation, Wilson 95%:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-noleftoverdiscards` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 |
| against the pin | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | 3 / 0 |
| develop against the pin, same deals | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | — |
| all-heuristic, seeds 32000–32011: seat-games that held it and cast it | | 12 | 3 of 7 (develop 1 of 7) | |

The games cannot separate it from noise; it is kept because it removes a
clearly wrong decision with no regression in the suite (626 of 744, the
pin 398) or the games.

| head to head against `heuristic-reshield` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 |
| against the pin | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | 3 / 0 |
| develop against the pin, same deals | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | — |

The window did not come up in these deals. It is kept because it removes
a clearly wrong decision and a stall with no regression in the suite
(625 of 743 before the rebase, the pin 398) or the games.

## Leftover mana and a removal card (#6696, S75)

`judged-5b100a3a-218-s3` (#3615 round 9) passes: Lightning Bolt is kept
rather than fired at a lone 1/1 Carrion Feeder in the end step before the
bot's turn as leftover mana (bot.md
[Leftover mana does not spend a removal card](bot.md#leftover-mana-does-not-spend-a-removal-card-6696-s75)).
`leftover_answers_test.go` pins the rule, with the Bolt cast under the
switch off and a Bolt at a 3/3 flying lifelinker still cast. No other
suite position changes.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-leftoveranswers` | 1000–1023 | 144 | 75 / 69, 52.1% (44.0–60.1), Elo +14 (−42 to +71) | 3 / 0, 69 split |
| against the pin | 1000–1023 | 144 | 87 / 57, 60.4% (52.3–68.0), Elo +73 (+16 to +131) | 19 / 4, 49 split |
| strength suite | | 896 positions | 730 (develop 729), the pin 422 | |
| judged instant-speed positions (second tag `instant`, `response`, `pass_hold` or `pass-hold`) | | 169 | 148 (develop 147) | |

The head to head is noise. The change is kept for the window it fixes,
with no new miss in the suite.

## "Another creature" death payoffs (#6918, S75)

From #3615's round 13 lost games: Syr Konrad, the Grim ("whenever
**another** creature dies") was counted on his own death in the drain kill
search, so the bot sacrificed him to its own outlet for a drain he no
longer made (A 13016 sw round 8, twice; A 13020 sw; A 13029 sw). Eighteen
"another creature" payoffs now declare `death_payoff_others_only`, and
`Config.DrainOthersOnly` (bot.md [Death drains](bot.md#death-drains-6610-6595-s75))
stops counting their own death. `death_drain_test.go` pins it: two Goats
and Konrad drain 2, not 3, so a seat at 3 is out of reach and a seat at 2
dies to the Goats; with Konrad alone the bot never feeds him to the
outlet. `others-only-d638d5c8-1379-s3` is the A 13016 sw window, replayed
on develop `2c5df9b77` with decision logs and Konrad's view carrying the
new declaration: Altar's Reap on Woe Strider (Konrad pings the last
opponent dead) or Butcher of Malakir, never Konrad to the outlet. It
passes; develop sacrificed Konrad there.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-noothersonly` | 1000–1015 | 96 | 47 / 47, 50.0% (40.1–59.9), Elo +0, 2 draws | none: 47 split, 1 with a draw |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137 (+33 to +241) | 9 current, 0 pinned, 15 split |

The head to head is an exact mirror: no curated deal reached a Konrad
sacrifice. The change is kept for the decision it fixes, with no
regression in the games or the suite (813 of 1005 before the new position,
the pin 443).

## A land drop that decks the bot (#6696, S75)

Round 9's judged window `judged-9685ef5d-1999-s2`: with two cards left
in its library, Tatyova, Benthic Druid (landfall: draw) and Icetill
Explorer (landfall: mill) on its board, the bot played Reflecting Pool
from its graveyard at the flat `LandValue` (+8.00). The draw and the mill
take the last two cards, and its next draw loses it the game. Icetill
Explorer now declares its mill (`landfall_payoff.mills`), and with
`Config.LandfallKeepsLibrary` a land drop whose declared landfall draws
and mills reach the cards left in the library is priced as a loss
(bot.md [The library is a clock](bot.md#the-library-is-a-clock-6790-s75)).
`landfall_library_test.go` pins it: no land at one or two cards, the land
at three, and the land with the switch off.

The judged position stays a known miss. Its view is frozen without the
mill, and once the land is refused the bot's next pick is Kodama's Reach
(+5.24), whose search takes the last two cards as well. A search that
empties the library is not covered yet.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (lockstep, rotation, every deal in both
seatings), Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-landfalldecks`, curated table A (simic-ramp runs Tatyova) | 1000–1047 | 96 | 47 / 47 (2 draws), 50.0% (40.1–59.9), Elo +0 (−70 to +70) | 0 / 0, 47 split, 1 drawn both ways |
| against the pin, curated tables | 1000–1023 | 144 | 96 / 48, 66.7% (58.6–73.8), Elo +120 (+61 to +180) | 30 / 6, 36 split |
| strength suite | | 1005 positions | 813, the pin 443; no new misses | |

The rule did not fire in the head to head: every deal split or drew the
same way in both seatings. The two draws are both seatings of seed 1014,
which stall at turn 10 with the switch idle, so they are not this change.
It is kept because it removes a decision that loses the game, with no
regression.

## A one-shot permanent cracked with spare mana (#6759, S75)

`CrackOneShots` (`one_shot.go`, [bot.md](bot.md)): a permanent whose only
use is to sacrifice itself (Wayfarer's Bauble) costs nothing to its own row
in the leftover windows, and the row is taken like a mana sink there. All
runs on develop `fc6fbe719` plus the change, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, lockstep, rotation,
`--block-grace 0`, turn budget 60, 2026-12-18 UTC.

**Activations.** All four seats on one policy, 16 games on each of the
three precon tables that hold the Bauble (dsc, m3c, otc), seeds
30000–30015. The arena's per-card counts, seat-games in which the Bauble's
row was offered and used:

| table | with the change | without (`heuristic-keeponeshots`) |
|---|---:|---:|
| dsc | 6 of 9 | 1 of 9 |
| m3c | 2 of 2 | 1 of 2 |
| otc | 6 of 7 | 2 of 7 |
| **all** | **14 of 18** | **4 of 18** |

**Games.** Wilson 95% intervals; a pair is the two seatings of one deal.

| run | seeds | games | current / other | share | pairs won both ways |
|---|---|---:|---|---|---|
| head to head, `--tables` dsc, m3c, otc `--baseline heuristic-keeponeshots` | 1000–1007 | 48 | 23 / 25, 47.9% (34.5–61.7) | 0 / 1 |
| against the pin, curated tables | 1000–1007 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 6 / 0 |
| develop against the pin, same deals | 1000–1007 | 48 | 30 / 18, identical | 6 / 0 |

The games are noise: a land a turn earlier from a one-mana artifact is a
small edge. It is kept because it removes a clearly wrong decision (the
Bauble kept with the turn's mana unused) with no regression. The suite is
731 of 897 with the change, as on develop `6558dff72` after the rebase (the
pin 422), and the
`leftover-discard-302cc15d-1880-s0` position still casts Thrill of
Possibility before the Bauble, because the Bauble waits as a sink.

## A kill that sets off the opponents' death drains (#6917, S75)

From #3615's round 13 lost games: the bot killed opposing creatures one at
a time without counting what each death set off. Niv-Mizzet, Parun's pings
went into creatures while Falkenrath Noble under Teysa Karlov drained the
bot 2 per death, from 26 to 1 and then dead (C 13011 sw), and a Bolt at a
Frog Lizard went into the drains at 10 life (C 13002 sw).
`Config.PriceKillDrains` (bot.md [A kill that sets off the opponents'
death drains](bot.md#a-kill-that-sets-off-the-opponents-death-drains-6917-s75))
charges the kill #6712's sweep price for one death. `kill_drains_test.go`
pins it: at 2 life the Bolt into a 2-point drain is refused, and at 30 it
is cast. `kill-drains-cdc6b359-1532-s0` is the C 13011 sw window at 1
life, replayed on develop `2c5df9b77` with decision logs: ping an
opponent, never a creature that dies. It passes, and the pin misses it.
The victim's own value on dying is the next section.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, curated
tables, the same dump and settings as #6918 above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-nokilldrains` | 1000–1015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 1 current, 0 other, 47 split |

Within noise, leaning ahead. The change is kept for the decision it fixes
with no regression in the games or the suite.

## A kill priced less what the victim's own death makes (#6917, S75)

`Config.PriceVictimDies` and `Config.PriceCountedTokens` (bot.md [A kill
priced less what the victim's own death makes](bot.md#a-kill-priced-less-what-the-victims-own-death-makes-6917-s75)).
The rest of #6917: Feed the Swarm on Elenda at 24 power (D 13005 ns),
Generous Gift on a five-counter Hangarback Walker over Mycoloth (C 13017
ns), and Wurmcoil Engine the top pick of one-for-one destroy removal in
six of six games of round 12's judged study. Hangarback Walker, Elenda and
Wurmcoil Engine now declare their `self_dies` tokens (the new
`tokens_counted` for a count off the source), and Twitching Doll's
sacrifice row its Spider per counter (#6665). `victim_dies_test.go` pins
the three removal picks and the Doll. Two hand-built strength positions,
`victim-dies-elenda-s0` and `victim-dies-hangarback-s0` (the D 13005 ns
and C 13017 ns boards), pass; develop and the pin miss both.

Measured on develop `e668d7687` plus the change, 2026-12-18 UTC, the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-novictimdies` | all (A–E) | 61000–61007 | 80 | 40 / 38, 51.3% (40.4–62.1), Elo +9 (−68 to +85) | 2 current, 1 other, 37 split |
| against the pin | mixed M1–M8 | 64000–64003 | 64 | 43 / 21, 67.2% (55.0–77.4), Elo +124 (+35 to +214) | 14 current, 3 pinned, 15 split |
| against the pin, develop `e668d7687`, same deals | mixed M1–M8 | 64000–64003 | 64 | 44 / 20, 68.8% (56.6–78.8), Elo +137 (+46 to +228) | 14 current, 2 pinned, 16 split |
| strength suite | | | 1,024 positions | 872 (+2, the new positions; no new miss), the pin 450 | |

Two games of 80 stalled (table E seed 61003, both seatings); the same
deal stalls with both seats at `heuristic-novictimdies`, so it is not
this change. Against the pin the change flipped one game of 64 from
develop (M3 seed 64002, chairs not swapped, lost at turn 18 where develop
won at 17), within noise. Head to head it is within noise too; kept for
the decisions it fixes, with no regression in the suite.

## The land drop priced by the plays it leaves (#6765, S75)

`Config.LandDropBySpend` ([bot.md](bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
Round 10's judged land windows (#6765) played a tapped land on a turn
whose spells needed the untapped one. Three causes, one switch: a
tapland was "idle" when any untapped land on offer cast nothing, even
with a Mountain beside it that cast Grumgully (`judged-dc1b6652-409-s0`);
a fetch that finds a tapped land was never the slow land an unlocking
Swamp goes before (`judged-a50cd815-217-s3`, Terramorphic Expanse over
the Swamp that casts Mind Stone); and a land that pays for a second
spell beside one already castable read as buying nothing
(`judged-6192784d-2204-s3`, Temple of Triumph at 5 life). The same
pricing fixes `judged-1109f082-418-s1` (#6655: the Mountain pays for
Storm-Kiln Artist and Chain Lightning) and `judged-d6dc0fba-638-s1`
(the Swamp before Bojuka Bog for Teysa).

Develop `fc6fbe719` plus the change, `boteval strength`, two seatings,
rotated, lockstep, turn budget 60, 2026-12-18 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-landspendoff`, tables A–E | 1000–1015 | 160 | 76 / 82, 2 draws | 48.1% (40.4–55.8) | −13 (−67 to +41) | 1 / 3 / 74, 2 with a draw |
| against `heuristic-landspendoff`, precon tables | 1000–1007 | 96 | 52 / 44 | 54.2% (44.2–63.8) | +29 (−40 to +98) | 4 / 0 / 44 |
| this change against the pin, curated | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 19 / 5 / 48 |
| develop against the pin, same deals | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 18 / 4 / 50 |

The curated tables A–C come out even against the switch off (16 / 16
each); the wide tables lean one way and the precon tables the other, all
inside the noise. Against the pin it scores the same 86 / 58 as develop
on the same deals. The change is kept for the decisions it fixes, with no
regression in the games or the suite: 753 of 914 against develop
`633c0de8c`'s 748,
the five windows above now pass, and no other position changes. Still
known misses on #6765: `judged-640ed4c9-235-s3` (its frozen view predates
#6824's checkland fields), `judged-9148a977-243-s1` (Myriad Landscape now
for Adeline on curve next turn, a two-turn plan), `judged-2031b6dd-1843-s3`
(an artifact land for the Construct) and `judged-af32aa6c-300-s1`
(Tatyova before Three Visits).

## Battle lands and a spell with no target in the land drop (#6765, #6625, S75)

Two facts the land drop lacked. A battle land's "enters tapped unless
you control two or more basic lands" crossed with no entry, so Prairie
Stream went in tapped beside one basic over the Island that cast Arthur,
Marigold Knight (`judged-d5b862da-874-s0`); it now crosses as
`land_entry_basics_at_least` and `Config.BattleLandEntry` counts the
bot's basics. And a hand spell whose target clause has an empty legal
set counted as a play the untapped land buys, so the Swamp went in over
Bojuka Bog for an Infernal Grasp with no creature on the table
(`judged-199558c5-157-s2`); `Config.LandSpellNeedsTarget` leaves it out
of `landUnlocksSpell` and the spend search. Both are off in
`BaselineConfig` and in the arena's `heuristic-nolandfacts`.
`TestBattleLandWithOneBasicIsATapland` and
`TestLandForASpellWithNoTargetIsIdle` pin the windows.

`boteval strength`, two seatings, rotated, lockstep, turn budget 60,
2026-12-18 UTC. The head to head ran on develop `7dc2e4015` plus the
change; the pin runs on develop `d58cbc8a2` with and without it:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nolandfacts`, tables A–E | 1000–1015 | 160 | 76 / 83, 1 draw | 47.8% (40.2–55.5) | −15 (−69 to +39) | 2 / 5 / 72, 1 with a draw |
| against `heuristic-nolandfacts`, precon tables | 1000–1007 | 96 | 48 / 48 | 50.0% (40.2–59.8) | +0 (−69 to +69) | 2 / 2 / 44 |
| this change against the pin, curated | 1000–1015 | 96 | 68 / 28 | 70.8% (61.1–79.0) | +154 (+78 to +230) | 23 / 3 / 22 |
| develop against the pin, same deals | 1000–1015 | 96 | 68 / 28 | 70.8% (61.1–79.0) | +154 (+78 to +230) | 23 / 3 / 22 |

The games are noise: few deals reach either window. The change is kept
for the two decisions it fixes, with no regression: the suite passes
824 of 1005 against develop's 823, and no position is lost.
`judged-199558c5-157-s2` passes. `judged-d5b862da-874-s0` stays a known
miss because its frozen view was captured before the battle land's
field existed; the unit test plays the same window from a live view.

## A tapped land weighed over two turns (#6765, S75)

`Config.LandDropTwoTurns` ([bot.md](bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
Two of #6765's land windows were left for a plan that looks ahead: the
one-turn spend search played the untapped land whenever it made this
turn's plays bigger. That pushed the tapped land onto a later turn that
needed its mana more. `judged-9148a977-243-s1`: Plains over Myriad
Landscape, and Adeline a turn late. `judged-be9d728a-548-s0`: Swamp over
Goldmire Bridge. Both orders spend the same mana value over two turns
(4 and 4, 7 and 7), and in each the tapped-land order casts the
commander a turn earlier. That is the rule. Two broader versions were
dropped. Playing the tapped land on any equal spend lost three suite
windows where the untapped land is right: `judged-1109f082-418-s1` (no
commander), `judged-287e7f5a-334-s0` (the fastland casts Veyran now) and
`judged-6192784d-2204-s3` (at 5 life; the rule is now off below
`DangerLife`). Playing it on any larger two-turn spend broke #6776's
unit tests: a one-drop on turn 1 would wait for a two-drop on turn 2,
since the search counts no draw. `TestTaplandNowPutsTheCommanderOnCurve`
pins the rule, the same hand without a commander, and the life floor.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, `boteval strength`, two seatings, rotated, lockstep,
turn budget 60, 2026-12-18 UTC, develop `c5fa6470f` plus the change:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-landoneturn`, tables A–E | 1000–1007 | 80 | 40 / 40 | 50.0% (39.3–60.7) | +0 (−76 to +76) | 0 / 0 / 40 |
| this change against the pin, curated | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |
| develop against the pin, same deals | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |

An exact mirror in both runs: the window did not come up on these deals.
(The broader version that also took a larger two-turn spend scored
37 / 37 head to head over 74 games and 31 / 17 against the pin.) The
change is kept for the two decisions it fixes, with no regression. The
strength suite passes 848 of 1014, against develop's 846, and no
position is lost.

## A flashback card cast from hand (#6639, S75)

`Config.PriceHandFlashback` ([bot.md](bot.md#a-flashback-card-cast-from-hand-6639-s75))
reads the new `flashback_cost` on a hand card
([protocol.md](protocol.md#a-hand-cards-flashback-cost-6639)). The judged
window `judged-7f1eb202-49-s2` (turn 1, Strike It Rich the only cast,
passed) stays a known miss: its frozen view predates the field. The new
gated position `hand-flashback-6a522776-86-s0` is the same window from a
live game (table A, seed 16000, captured with the switch off), where the
cast is now +1.48 and was +0.10. The leftover window of the second main
phase already cast the card in those games, so the change mostly moves
the cast earlier.

Develop `fc6fbe719` plus the change, `boteval strength`, two seatings,
rotated, lockstep, turn budget 60, 2026-12-18 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nohandflashback`, tables A–E | 1000–1015 | 160 | 77 / 79, 4 draws | 49.4% (41.6–57.1) | −4 (−59 to +50) | 1 / 2 / 75, 2 with a draw |
| this change against the pin, curated | 1000–1023 | 144 | 87 / 57 | 60.4% (52.3–68.0) | +73 (+16 to +131) | 19 / 4 / 49 |
| develop against the pin, same deals | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 18 / 4 / 50 |

The head to head is noise. The change is kept for the window it fixes,
with no regression: the suite is 749 of 915 against develop `633c0de8c`'s
748 of 914 (the new position), and no other position changes. The
whole-game graveyard-cast and escape tests (`AISEAT_GAME_TESTS=1`) pass.

## Ninjutsu priced by the swap (#6808, S75)

`Config.PriceNinjutsu` is described in [bot.md](bot.md), beside
`SurviveSavesByThreat`. Found by #3615's round 11 self-play scan: in 40
games of wide table E, `dimir-ninjas` had a ninjutsu on offer 222 times
and took none, every row at the flat `ActivateBase` (+0.50), under every
combat window's bar. `ninjutsu-a1a9f6b8-208-s1` (area `combat`) is the
turn 2 window where Yuriko's commander ninjutsu over an unblocked Siren
Stormtamer was passed; develop and the pin miss it, this change passes it.
All runs: develop `fc6fbe719`, table E (`jund-landfall`,
`atraxa-superfriends`, `group-hug`, `dimir-ninjas`), the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, block grace 0, turn budget 60, 2026-12-18 UTC.
Intervals are Wilson 95% over decided games.

Ninjutsu offered and taken by `dimir-ninjas`, all four seats `heuristic`,
seeds 13400–13423 (24 games):

| run | offered | taken | in declare blockers, taken | after combat damage, taken | deck's wins |
|---|---:|---:|---|---|---:|
| develop | 173 | 0 | — | — | 4 of 24 |
| this change | 140 | 17 | 15 of 23 (first version, logged) | 0 of 54 (first version, logged) | 4 of 23 |

Of the 17, Yuriko's commander ninjutsu is 8 of 12 offers, mostly over an
Ornithopter, a Siren Stormtamer or a Faerie Mastermind. The first version
also returned Yuriko for a 1/1 Mistblade Shinobi, giving up her own hit,
so a returned Ninja's hit trigger is now subtracted
(`TestTheBotDoesNotTradeANinjasHitForAnotherOfTheSameSize`). The
declare-blockers offers still passed are Mistblade Shinobi and
Moon-Circuit Hacker at about +1 (under `InstantThreshold`) and two lost
to a hold for an opponent's turn; Sakashima's Student (a 0/0 in hand) and
Ingenious Infiltrator are never taken.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noninjutsu` (first version) | 13400–13447 | 96 | 48 / 47, 50.5% (40.6–60.4), Elo +4, 1 draw; `dimir-ninjas` won 10 / 9 of 48 | 2 / 2, 43 split |
| head to head against `heuristic-noninjutsu` (this change) | 13400–13447 | 96 | 48 / 47, 50.5% (40.6–60.4), Elo +4, 1 draw; `dimir-ninjas` won 9 / 9 of 48 | 2 / 2, 43 split |
| `boteval strength` against the pin, develop | 13400–13423 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; `dimir-ninjas` won 5 of 24 | 4 / 2, 18 split |
| `boteval strength` against the pin, this change | 13400–13423 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44; `dimir-ninjas` won 1 of 24 | 4 / 1, 19 split |

The games cannot separate the change from noise. Over the three runs that
seat it against develop's pricing, `dimir-ninjas` won 14 of 95 games
with the change and 18 of 96 without; the pin runs' 1 against 5 is the
largest gap, on 24 games each. It is kept for the clearly wrong decision
it removes (no ninjutsu ever taken, a labelled position) with no
regression in the suite: 749 of 915 after the rebase onto develop
`633c0de8c` (develop passes the same 748 and misses the new position; the
pin 428).

## Graveyard rows that return their card (#7009, S75)

`Config.PriceGraveyardReturns` (`graveyard_return.go`). Found by #3615's
precon sweep (develop `ed1fd14ef`, 228 games): encore (Amphin Mutineer,
Lamentation), unearth (Salvation Colossus) and Skeleton Crew's "{5}{B}:
Return this card from your graveyard to the battlefield tapped." declared no
purpose and kept the flat `ActivateBase` (0.50); none was used in 84 offers.
The row now declares `returns_source` (`battlefield`, `unearth` or
`encore`; `effects.Encore` and `effects.Unearth` set it for every encore
and unearth card) and is priced by the creature it returns. A graveyard
card's rows ride `zone_abilities`, not `activated_abilities`: the first
build read the wrong list and priced nothing in games, which the arena's
Cards section showed (Skeleton Crew still 0 of 8); the tests now build the
row where the wire puts it. `heuristic-flatgraveyard` turns it off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, develop `2414d1280` plus this change. The mixed tables are a
graveyard-row precon beside an aggro, a combo/aristocrats and a control
curated deck: lcc-ahoy-mateys, mono-red-aggro, orzhov-aristocrats,
esper-control; lcc-blood-rites, mono-white-weenie, mono-black-aristocrats,
izzet-spellslinger; mkc-revenant-recon, boros-voltron, orzhov-aristocrats,
esper-control; m3c-creative-energy, mono-green-stompy,
mono-black-aristocrats, izzet-spellslinger.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatgraveyard`, precon tables | 61000–61005 | 72 | 36 / 36, 50.0% (38.7–61.3), Elo +0 (−80 to +80) | 0 / 0, 36 split |
| head to head against `heuristic-flatgraveyard`, the four mixed tables | 62000–62003 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| `boteval strength` against the pin, precon tables, this change | 60000–60005 | 71 | 43 / 28, 60.6% (48.9–71.1), Elo +75 (−7 to +156) | 12 / 5, 18 split |
| the same deals, develop against the pin | 60000–60005 | 71 | 43 / 28, 60.6%, Elo +75 | 11 / 4, 20 split |
| `boteval strength` against the pin, the four mixed tables, this change and develop | 62000–62003 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22, both; every game the same winner | 3 / 2, 11 split |
| strength suite | | 1032 positions | 891, as develop (the same misses); the pin 454 | |

The 72nd precon deal (m3c table, seed 60000, unswapped) hangs the engine on
develop as here (#7021); both runs are compared over the 71 that finished.
Two changed winner, one each way.

Use, `boteval arena` with four heuristic seats on the lcc precon table, 10
games from seed 50000, rotated, lockstep: Skeleton Crew's return was taken
in 2 of 3 windows with the change and 0 of 8 on develop, and lcc-blood-rites
won 2 games against 1. Encore and unearth came up too rarely on these deals
to show a use. The games cannot tell the change from noise; it is kept for
the clearly wrong price it removes (`TestSkeletonCrewReturnsForItsBody`,
`TestEncoreAttacksEachOpponent`, `TestUnearthAttacksThisTurn`).

## An X spell after the land drop (#6902, S75)

A cast with X is offered at the most the bot's mana pays, so a cast made
before the turn's land drop left the land's mana out of X (#3615 round
11, judged: Jacked Rabbit for X=7 with a Forest in hand,
blc-peace-offering, seed 24505). `Config.LandBeforeX`
(`land_hold.go`, beside #6787's land before a hold) plays an untapped
land drop priced above the bar first, in the bot's own main phase with an
empty stack; the cast is decided again with the land's mana. Off in
`BaselineConfig` and as the arena's `heuristic-xbeforeland`.
`TestXSpellWaitsForTheLandDrop` pins the judged window.

| run | seeds | games | result | same policy won both seatings |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-xbeforeland` (curated) | 1000–1031 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 | 0 / 1, 95 split |
| head to head, `--tables precon --baseline heuristic-xbeforeland` | 1000–1007 | 96 | 47 / 49, 49.0% (39.2–58.8), Elo −7 | 0 / 1, 47 split |
| `boteval strength` against the pin (curated) | 1000–1023 | 144 | 94 / 50, 65.3% (57.2–72.6), Elo +110 | 28 / 6, 38 split |

The rule changes few games: one deal in 96 and one in 48 went
differently, inside noise. The strength suite passes one more judged
position (472 of 680) and loses none.

## A Ninja waits in hand for ninjutsu (#6879, S75)

`Config.HoldNinjas` (`ninja_hold.go`, see bot.md's ninjutsu section), off in
`heuristic-castninjas`. Wide table E (`jund-landfall`,
`atraxa-superfriends`, `group-hug`, `dimir-ninjas`), seeds 13400–13423,
#6878's branch `9822012a8` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
`--rotate --lockstep --block-grace 0`, turn budget 60, 2026-12-18 UTC, no
stalls. Intervals are Wilson 95%.

**Offered and taken.** These are all-heuristic games, 24 with every seat `heuristic-castninjas` and
24 with every seat `heuristic`, read from the arena's Cards section for
`dimir-ninjas` (windows offered / taken):

| row | before | this change |
|---|---:|---:|
| Yuriko, the Tiger's Shadow: commander ninjutsu | 4 / 4 | 38 / 14 |
| Fallen Shinobi: ninjutsu | 0 / 0 | 6 / 6 |
| Ninja of the Deep Hours: ninjutsu | 7 / 2 | 7 / 5 |
| Moon-Circuit Hacker: ninjutsu | 2 / 0 | 28 / 2 |
| Ingenious Infiltrator: ninjutsu | 0 / 0 | 7 / 2 |
| Mistblade Shinobi: ninjutsu | 27 / 0 | 77 / 0 |
| Sakashima's Student: ninjutsu | 7 / 0 | 57 / 0 |
| **all ninjutsu rows** | **47 / 6** | **220 / 29** |
| `dimir-ninjas` wins | 4 of 23 decided | 6 of 24 |

A Ninja kept in hand is offered its ninjutsu in every later combat, so
offers grow more than takes. Mistblade Shinobi and Sakashima's Student
are still never taken: their swaps price under `InstantThreshold`
(#6879's other half).

## Card selection in the end step, and Fact or Fiction's pile (#6593, round 13, S75)

`Config.HoldSelectionForEndStep` and `Config.PricePileHalf`
([bot.md](bot.md#draw-instants-in-the-end-step-before-the-bots-turn-6593-s75)),
both off in `heuristic-noselection`. Develop `2c5df9b77` plus the change,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, `--rotate --lockstep --block-grace 0`, turn budget
60, 2026-12-18 UTC, no stalls. Intervals are Wilson 95%.

**Casts.** All-heuristic games with decision logs, 24 on curated table A
(seeds 9100–9123) and 24 on table C (9300–9323), develop and then the
change. Counted from the logs: games the card was offered in, games it
was cast in, and where each cast was made.

| card | develop | this change |
|---|---|---|
| Dig Through Time | 9 of 11 games; 9 casts, all in its own main phase or beginning of combat | 6 of 11; 4 in its own main phase, 2 in an opponent's end step |
| Fact or Fiction | 6 of 15; 4 in its own main phase, 2 in the end step before its turn | 5 of 13; 3 and 2 |
| Pull from Tomorrow | 2 of 14; both in its own main phase | 3 of 14; 2 and 1 in the end step before its turn |

Dig Through Time's remaining main-phase casts leave mana for what it
finds, or come in a game that ended before the end step (seed 9309: held
on turns 7 and 8, the bot then won in combat). Fact or Fiction and Pull
from Tomorrow still lose most of their windows to a land drop, the
commander, a wipe or a bigger creature at sorcery speed, as in rounds 4
and 5 (#6593's comments); the half-card the pile gains moves few of those.

**Games.**

| measurement | seeds | games | result | deals won both seatings (current / other) |
|---|---|---:|---|---|
| `boteval strength --baseline heuristic-castninjas` | 13400–13423 | 48 | 24 / 23, 1 draw, 51.1% (37.2–64.7), Elo +7 (−91 to +105); `dimir-ninjas` won 6 holding, 4 casting | 3 / 2, 18 split |
| this change against the pin | 13400–13423 | 48 | 27 / 19, 2 draws, 58.7% (44.3–71.7), Elo +61 (−40 to +162) | 7 / 2, 13 split |
| #6878 against the pin, same deals (its PR) | 13400–13423 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 4 / 1 |

The games are noise. **Suite:** develop `009b43f68` and this change both
pass 799 of 1003; no position changes.

## The end step's edge for a held draw (#6593, last slice, S75)

`Config.EndStepDrawEdge`
([bot.md](bot.md#draw-instants-in-the-end-step-before-the-bots-turn-6593-s75)),
off in `heuristic-noeotedge`. Decks from the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened, `--rotate --lockstep
--block-grace 0`, turn budget 60, 2026-12-18 UTC, no stalls. Intervals
are Wilson 95%. Two samples: the first on develop `e668d7687` plus the
change, the second rebased on `ed1fd14ef` (after #6987's draw ladder).

**Casts.** All-heuristic arena games, 12 on curated table A and 12 on
table C per sample, every seat today's heuristic or every seat
`heuristic-noeotedge`, from the Cards section (games the card was offered
in, games it was cast in):

| card (deck) | sample | with the edge | without |
|---|---|---|---|
| Fact or Fiction (esper-control, mono-blue-artifacts) | A 9100–9111, C 9300–9311 | 5 of 6 | 3 of 5 |
| Fact or Fiction | A 9112–9123, C 9312–9323 | 3 of 8 | 3 of 8 |
| **Fact or Fiction, both** | | **8 of 14** | **6 of 13** |
| Pull from Tomorrow (esper-control, simic-ramp) | first | 1 of 6 | 2 of 5 |
| Pull from Tomorrow | second | 3 of 9 | 2 of 7 |
| **Pull from Tomorrow, both** | | **4 of 15** | **4 of 12** |

Fact or Fiction now reaches #6593's bar of half its games. Pull from
Tomorrow does not: simic-ramp's copy is offered with a full hand, where
the cards past the hand-size room are worth a quarter of a card
(`PriceDrawRoom`), and the ladder (#6987) already develops beside it.

**Games.**

| run | tables | seeds | games | result | deals won both seatings (this / other), split |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-noeotedge` | A and C | 9100–9111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | — |
| head to head, rebased | A and C | 9112–9123 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 1 / 1, 22 split |
| against the pin, this change | mixed M1–M8 | 1000–1003 | 64 | 34 / 29, 1 draw, 54.0% (41.8–65.7), Elo +28 | 4 / 2, 25 split |
| against the pin, develop `e668d7687`, same deals | mixed M1–M8 | 1000–1003 | 64 | 35 / 28, 1 draw, 55.6% (43.3–67.2), Elo +39 | 5 / 2, 24 split |

The mixed tables are #3615 round 12's M1–M8. Against the pin the change
moved three games (two on M4, one on M8) and flipped one. The games are
noise. **Suite:** 873 of 1022 rebased (870 of 1022 before), no new
misses.

## Ninjutsu at the pass bar; Sakashima's Student (#6879, S75)

`Config.NinjutsuPassBar` (`ninjutsu.go`): a ninjutsu in the
declare-blockers step that gains a hit clears `PassThreshold`. A Ninja that
enters as a copy is priced as the best creature it could copy.
`ninjutsu_bar_test.go` covers three cases:

- Mistblade Shinobi's swap for a Thopter token is taken before damage and
  not after it. `heuristic-ninjutsubar` passes it.
- Sakashima's Student is taken with a 6/6 Dragon to copy.
- The Student is declined with nothing to copy.

`TestTheBotDoesNotTradeANinjasHitForAnotherOfTheSameSize` still holds.

**Offered and taken** on table E, 24 all-heuristic games, seeds
13400–13423, `--rotate --lockstep --block-grace 0`. The "before" counts are
#6914's on the same seeds.

| card | before | with the change |
|---|---|---|
| all ninjutsu rows | 29 of 220 | 58 of 296 |
| Mistblade Shinobi | 0 of 77 | 1 of 62 |
| Moon-Circuit Hacker | 2 of 28 | 5 of 44 |
| Sakashima's Student | 0 of 57 | 5 of 18 |
| Ingenious Infiltrator | 2 of 7 | 3 of 10 |

**Games.**

| measurement | seeds | games | result | deals won both seatings (current / other) |
|---|---|---:|---|---|
| `boteval strength --baseline heuristic-ninjutsubar`, table E | 13400–13423 | 48 | 21 / 22, 3 draws, 48.8% (34.6–63.2), Elo −8 (−110 to +94) | 0 / 0, 21 split |
| this change against the pin, table E | 13400–13415 | 32 | 20 / 11, 1 draw, 64.5% (46.9–78.9), Elo +104 (−21 to +229) | 5 / 1, 9 split |

The games are noise. **Suite:** 831 of 1010, no new misses.

| `boteval strength --baseline heuristic-noselection`, tables A and C | 9100–9123 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 1 / 0, 47 split |
| this change against the pin, curated | 9100–9107 | 48 | 21 / 27, 43.8% (30.7–57.7), Elo −44 | 4 / 7, 13 split |
| develop against the pin, same deals | 9100–9107 | 48 | 22 / 26, 45.8% (32.6–59.7), Elo −29 | 5 / 7, 12 split |

The games are noise: one game apart against the pin on the same deals.

**Suite.** New gated position `eot-select-cc8f4e2c-1210-s3` (table C,
seed 9318, round 7: Dig Through Time delving two, the turn's only cast,
taps the bot out after its land drop; pass). Develop `009b43f68` passes
799 of 1004 and misses it; this change passes 800 of 1004, no other
position changes. The pin passes 444.

## A tap cost that sends the blockers away (#6791, S75)

At 10 life, in the beginning of combat, Captivating Vampire tapped all
five of the bot's Vampires to steal a 2/3 (#3615 round 11, Ds-9009 seq
2223, `judged-f3367ff6-2223-s0`). The five taps were charged a flat
blocker each (1.5 in all), and not the attack they gave up, because the
step was not the precombat main phase; the bot took 8 on the backswing.
`Config.TapKeepsBlockers` (`tap_keep.go`) charges an activation the
crack-back's cost with every creature it taps (its own {T} source, crew,
waterbend, "tap untapped creatures you control") taken from the bot's
blockers together, as `AttackKeepsBlockers` (#6608) charges an attacker.
What the taps were already charged (the flat blocker and the attack given
up) counts toward it, so a creature costs the larger of its attack and its
defence, not both. A creature tapped in the beginning of combat on the
bot's turn now gives up its attack, as in the precombat main phase (the
attackers are declared later, CR 508.1a). Off in `BaselineConfig` and as
the arena's `heuristic-notapkeep`. `TestATapCostPaysForTheBlockersItTaps`
pins the judged window, which now scores the activations below −20.

| run | tables | seeds | games | result | deals won both seatings (this / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-notapkeep` | A, B | 1000–1031 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0 / 64 |
| head to head, `--baseline heuristic-notapkeep` | wide (D, E) | 1000–1031 | 128 | 61 / 59, 8 draws, 50.8% (42.0–59.6), Elo +6 | 1 / 0 / 59, 4 with a draw |
| against the pin | A, B | 1000–1031 | 128 | 86 / 42, 67.2% (58.7–74.7), Elo +124 | 27 / 5 / 32 |

On tables A and B the head to head is an exact mirror (every deck won
the same games either way; mono-white-weenie 12 / 12, mono-green-stompy
6 / 6), so the run against the pin is develop's on the same deals. On the
wide tables it changed one deal, won both ways by the change with
mardu-vampires (17 / 16). The 8 draws are table E games that hit the
wall clock in both seatings. The change is kept for the judged decision it
fixes, with no regression in games or the suite (825 of 1006 on develop
`a732e6c8d`, one more than develop).
## Own counters and shields where they add (#6895, S75)

`Config.PriceOwnPickGain` (`own_pick_gain.go`). Found by #3615's round-11
judged study: a trigger's pick among the bot's own creatures was priced
flat, so the first creature listed won. Summon: Ixion's last +1/+1
counters went on Ixion as chapter III resolved (`judged-3a8dc282-873-s3`),
Earthbender Ascension's counter on a 24/24 trampling Mountain over a 3/3 Ape
(`judged-84ffaaad-2469-s1`), Singer of Swift Rivers' shield counter on an
animated Forest over Hakbal (`judged-96678cbd-766-s3`). Each candidate is
now priced by what the effect adds to it, as a tiebreak under
`OwnPermanentTarget`: nothing on a Saga creature whose lore has reached its
last chapter (CR 704.5s), for a keyword grant it already has, or for growth
on a creature whose power already meets every opponent's life; a shield,
indestructible or hexproof by what losing the creature costs
(`sacrificeLoss`, the commander's recast included); otherwise its body. The
same gain is the tiebreak of a Beneficial pick. Wording that moves, kills or
fights with the pick is left alone. The three positions pass
(`TestOwnPickGoesWhereItAdds`).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls:

| measurement | base | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-flatownpicks`, tables A–E | develop `49a28e9e7` + #6904 | 1000–1015 | 160 | 79 / 81, 49.4% (41.7–57.0), Elo −4 | 0 / 1, 79 split |
| `boteval strength` against the pin, curated | develop `1b2cd33d4` + this change | 1000–1011 | 72 | 50 / 22, 69.4% (58.0–78.9), Elo +143 | 16 / 2, 18 split |
| strength suite | | | 1004 positions | 805 (+3, the three positions; no new miss), the pin 443 | |

The head to head is a mirror within noise: one deal of 80 turned on the
policy. It is kept for the clearly wrong decision it removes.
## A ward it cannot pay, and a goad by the body (#6896, S75)

`Config.PriceUnpaidWard` (`ward_targets.go`). Found by #3615's round-11
judged study (`judged-9e8d50de-1102-s3`): Nelly Borca's suspect went at
Watcher of Hours (ward {3}) with every land tapped. Ward counters the
ability unless its cost is paid (CR 702.21a), so a pick of an opponent's
permanent whose ward the bot cannot pay now (mana against its untapped
sources and pool, "Pay N life" against its life, a discard against its
hand) is priced as no pick. A cost the reader does not know is taken as
payable. With the Watcher out the bot then took a summoning-sick 1/3, since
a suspect or goad was priced as removal (a tapped creature discounted, a
commander "coming back"); a suspect or goad is now priced by the whole
untapped body it turns away, so it goes at Morska, heuristic0's commander.
The switch also passes `judged-43361acf-1072-s0` (Rhino Warrior, filed
under #6724).
## A planeswalker near its ultimate, and no focus bonus for a tax (#6897, S75)

`Config.AttackUltimates` and `Config.UntaxedFocus` (`attack_ultimate.go`).
Found by #3615's round-11 judged study. Lord Windgrace two turns from its
−11 board wipe was left to the race and attrition plans, which price seats
only: vigilant Atraxa went at a player through Propaganda
(`judged-618ddef7-1033-s0`), and Evolution Sage at Windgrace's controller
(`judged-b21546e3-2424-s2`). An attack that puts the ultimate of a
planeswalker within two turns of it back by at least a turn (the ultimate
being a loyalty cost larger than the walker enters with, CR 306.5b) is now
taken before those plans when its walker price plus the walker's worth
again clears the pass bar, and an attack a plan sends at that walker's
controller goes at the walker instead: the same creatures can block either.
Tireless Provisioner paid {2}{2} into Ghostly Prison and Sphere of Safety
because the focus seat was behind them (`judged-b21546e3-1604-s1`); the
focus bonus no longer goes to a taxed attack when the same attacker has an
untaxed seat to hit.

Left on #6897: the three windows that pick a seat by life or threat
(`judged-cad8f2fb-2679-s0`, a seat at 104 over one at 11;
`judged-9e8d50de-1264-s1`, Nelly Borca's draw; `judged-88b1c169-895-s3`,
Ghalta into a 15/10 Adeline that trades).
## Choice prompts: kills, Food and a death draw (#6901, S75)

Found by #3615's round-11 judged study: three choice prompts answered by
the first option.

- `Config.DamageByKills` (`damage_kills.go`): a combat damage division of
  the bot's attacker (CR 510.1c) is priced by the blockers it gives lethal
  damage, each at its removal price, an anthem lord ("Other Vampires you
  control get +1/+1") with the bonus it gives its controller's creatures of
  that type. Five damage now kills Legion Lieutenant, not a Vampire token
  (`judged-84351bed-1779-s1`).
- `Config.FoodByLife` (`food_treasure.go`): "a Food or a Treasure" weighs 3
  life at `MarginalLife` against one mana, a mana source's worth while the
  hand or command zone holds a card the bot's sources cannot cast yet, half
  that otherwise. At 8 life under Sheoldred with mana to spare the bot
  takes the Food (`judged-2b2f7add-2178-s0`).
- `Config.SacrificeDiesCredit` (`sacrifice_dies.go`): a sacrificed creature
  with a dies row costs its body less what the row pays (Solemn
  Simulacrum's draw at the Hand weight), and a land costs a mana source more
  while a card in hand or the command zone waits on mana. Korvold eats
  Solemn, not a Mountain, with Ureni (8) in hand and The Ur-Dragon (9) in the
  command zone on seven lands (`judged-ad052ef7-1306-s1`).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `1b2cd33d4` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-ignoreward`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 51 / 21, 70.8% (59.5–80.1), Elo +154 | 17 / 2, 17 split |
| strength suite | | 1004 positions | 804 (+2; no new miss), the pin 443 | |

An exact mirror head to head: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes.
| head to head against `heuristic-flatdefenders`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 51 / 21, 70.8% (59.5–80.1), Elo +154 | 17 / 2, 17 split |
| head to head against `heuristic-flatchoices`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 52 / 20, 72.2% (61.0–81.2), Elo +166 | 17 / 1, 18 split |
| strength suite | | 1004 positions | 805 (+3; no new miss), the pin 443 | |

An exact mirror head to head. It is kept for the clearly wrong decisions it
removes.

## A block's kill the attacker can undo, and the Bauble's crack rate (#6701, #6666, S75)

`Config.BlockKillSaves` (`block_saves.go`). The last open window of #6701,
`judged-8b0e9057-535-s1`: Teysa Karlov (2/4, a commander) attacked beside
Selfless Spirit, and the bot double-blocked her with a Thopter and Master
of Etherium, scoring a commander kill (+1.68) over the Thopter's trade
with the Spirit (+1.55). Selfless Spirit's "Sacrifice this creature:
creatures you control gain indestructible" costs no mana and no tap, so
its controller keeps Teysa for the Spirit and the bot loses Master for a
Spirit. With the switch on, killing an attacker in a block is worth at
most what the attacking player's cheapest free save of it costs them: a
row declared `survive` with a Saves class covering the attacker and no
mana, life or tap of a tapped or creature source; the saver's own kill
value for a row that sacrifices it, nothing for a free one. A save with a
mana cost is left to `BlockTradeCosts`' trick risk. Two fixes #6913 tried
for this window broke the Aurelia and Boros Reckoner pairs; this one
passes all three and adds no new miss. The arena seats the switch off as
`heuristic-noblocksaves`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `62c8ccc61` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noblocksaves`, curated tables 2 and 3 (every Selfless Spirit deck) | 50000–50023 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | none: 48 split |
| `boteval strength` against the pin, mixed tables M1–M8 | 52000–52003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 (+2 to +176) | 12 current, 4 pinned, 16 split |
| strength suite | | 1013 positions | 846 (+1, this window; no new miss), the pin 448 | |

An exact mirror head to head: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes.

**Wayfarer's Bauble after #6846 (#6666).** 80 all-heuristic four-seat
games on the five mixed tables that hold a Bauble deck (M1, M4, M5, M7,
M8 of #3615's round 12, 16 games each, their base seeds, `--block-grace
0`, turn budget 60, same develop): the Bauble was cast in 24 seat-games,
its crack was offered in 22 of them, and it was cracked in **14 of 22,
64% (43–80)**: otc-most-wanted 2 of 3, dsc-endless-punishment 3 of 4,
dsc-death-toll 3 of 5, m3c-creative-energy 3 of 3, dsc-miracle-worker 3
of 7. Miracle Worker's 7 sat through 116 offered windows: its hand
rarely asks for a fifth or sixth land. No curated, wide, mixed or precon
deck holds Lotus Petal or Lion's Eye Diamond, so their use is not
measured in games; `TestOneShotCastIsNotChargedItsCard` pins the cast.


## An outlet that costs a little life, for a creature losing its combat (#6961, S75)

Round 15's mixed-table study (#3615) counted, for every combat, the
creatures each seat lost while a sacrifice outlet able to sacrifice them
was offered after blocks. Develop `89426c2cd`, today's heuristic against
`heuristic-pinned`, mixed tables M1–M8, seeds 38000–38712 (deals 0–12),
both seatings, 208 games. Of the creatures today's heuristic lost while
killing nothing, 24 of 31 were sacrificed first; 6 of the 7 left died
beside an untapped Warren Soultrader. A creature that traded was rightly
kept in combat (38 of 42).

`dyingAnywayEligible` refused any cost with life in it, so Soultrader's
"Pay 1 life, Sacrifice another creature: Create a Treasure token." was
held to the ordinary bar. `Config.DoomedLifeOutlets`
(`doomed_life_outlet.go`) lets at most 2 life through, none of it for a
Phyrexian symbol or a target tax, while the bot keeps 10 after paying;
the life is still priced. `heuristic-nodoomedlife` seats today's
heuristic without it. `TestSoultraderSacrificesTheChumpBlocker` fails
without the switch. Replaying seed 38102 against the switch off, the
doomed Meren goes to Soultrader for a Treasure (+0.73) rather than to
Carrion Feeder (+0.50).

| measurement | games | result |
|---|---:|---|
| `heuristic` vs `heuristic-nodoomedlife`, mixed tables M1, M2, M6, M7 (the ones holding Soultrader), seeds 42000–42615 (deals 0–15), both seatings | 128 | 64 / 64, 50.0% (41.5–58.5); every one of the 64 deals split |
| `boteval strength --seeds 8` against the pin, with the switch and with it off | 48 each | 34 / 14, 70.8% (56.8–81.8), Elo +154, both ways (pairs 10 / 0 / 14) |
| strength suite | 1010 positions | 831 with and without the switch |

The change wins no game it did not already win; it is kept because it
removes a clearly wrong decision with no regression in games or the suite.

## A held X draw and the development beside it (#6770, S75)

`Config.EndStepDrawLadder` (`eot_draws.go`). The enumerator offers an X
spell at its largest X only, and the turn plan keeps one candidate per
card, so a draw instant held for the end step before the bot's turn
(#6593) entered the plan at that X. On twenty lands Pull from Tomorrow
for 18 alone outscored a 5/5 for five, and the main phase held the draw
and cast nothing, where the 5/5 and Pull from Tomorrow for 13 together
are worth more. With the switch on, before the main phase passes to hold
the draw, it prices the draw at its offered X and at seven smaller ones
(each as the move it would be), each held as a reserve beside the best
set of this turn's other casts that leaves it open (`holdSet`, as
`HoldUpMana` weighs a hold). When the best of those beats the draw alone
by `PassThreshold`, the bot casts that set's first card; the draw stays
held, and the next window offers it at the X the rest of the mana pays.
The arena seats the switch off as `heuristic-nodrawladder`.

The window is rare: in 12 all-heuristic decision-logged games on tables
with simic-ramp, esper-control, azorius-counters and izzet-spellslinger
(seeds 56000–56005, 56100–56105) the main phase held a draw 14 times, and
none of them had a development worth casting beside it.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `d433e3758` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nodrawladder`, curated table 1 and M4 (the Pull from Tomorrow decks) | 54000–54011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| `boteval strength` against the pin, mixed tables M1–M8 | 52000–52003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 (+2 to +176), the same games as develop | 12 current, 4 pinned, 16 split |
| strength suite | | 1013 positions | 845, as develop (no new miss), the pin 448 | |

Both are exact mirrors: no game changed. It is kept for the clearly wrong
decision it removes (`TestHeldXDrawLeavesRoomForDevelopment`).

## A block's deaths that grow the attacking team (#6899, S75)

Found by #3615's round-11 judged study (`judged-4b0d0181-1971-s2`, seed
24306, round 9): at 42 life the bot blocked a 2/2 Solemn Simulacrum with a
2/2 Soldier. Both die, and the attacking seat's Cordial Vampire ("Whenever
this creature or another creature dies, put a +1/+1 counter on each
Vampire you control") puts a counter on each of its twenty Vampires twice.
The row declared no purpose, so the trade scored as an even one (+0.79).

- Cordial Vampire's row now declares what one death puts: `death_payoff`,
  `death_payoff_any_creature`, `team_counters: 1`, `team_subtype: Vampire`.
  `Purpose.TeamCounters` was allowed on an activated row only (#6665); a
  triggered death payoff row may now declare it too, and the new
  `Purpose.TeamSubtype` narrows it (on the wire, `team_subtype`).
- `Config.BlockDeathGrowth` (`block_growth.go`): every creature a block
  kills (the attacker, when the block turns its death on, and each
  blocker it adds to the losses) fires each opposing team-counter death
  payoff that sees that death, times one plus that seat's
  `death_extra_triggers`. The counters on the seat's surviving matching
  creatures are priced like any +1/+1 counter (Power + Toughness) and
  charged through `giftsValue`, the opposition weights' share of what that
  seat gains. A chump the bot needs is not charged: when it is desperate or
  the next attack is lethal, surviving comes first (`judged-422b22be-2040-s3`,
  Warriors chumping a Vampire table at 53 life against 71 power, still
  passes). `heuristic-noblockgrowth` turns it off.

The eight strength positions whose frozen views show Cordial Vampire on
the battlefield now carry the row's declaration, as a live view does
(additive). Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, develop `e668d7687` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noblockgrowth`, the wide tables and the lcc precon table (Cordial Vampire is in mardu-vampires, lcc-blood-rites and lcc-ahoy-mateys) | 1000–1015 | 96 | 46 / 46 of 92 decided, 50.0% (40.0–60.0), Elo +0; 4 draws (stalls on the jund-landfall table, on both sides) | none: 46 split |
| `boteval strength` against the pin, the three mixed tables | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; develop the same, all 48 games the same winner and turn | 7 / 0, 17 split |
| strength suite | | 1022 positions | 871 (+1: `judged-4b0d0181-1971-s2`; no new miss), the pin 450 | |

An exact mirror head to head: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes.

## A priced row that leaves its creature untapped (#7008, S75)

`Config.PurposedRowsKeepBlocker` (`moves.go`). Found by #3615's precon
sweep: 228 all-heuristic four-seat games on develop `ed1fd14ef`, the six
precon set tables (`PreconStrengthTables`, seeds 50000 + 100·t + g,
g = 0–9) and 24 mixed tables, each one precon beside an aggro, a
combo/aristocrats and a control deck (seeds 51000 + 100·i + g, g = 0–6),
lockstep, rotation, `BlockGrace` off, turn budget 60. A row of the bot's
creature that declares a priced purpose and does not tap it still paid
the flat `tappedBlocker`. Ant Queen's token row priced 0.50 − 0.30 = 0.20,
under the 0.25 pass bar, and was offered 88 times in 5 seat-games without
a use. In the bot's own main phase such a row now pays no blocker. A row
with no priced purpose keeps the charge (ADR 0126 owner decision 6), and
so does every row outside a sorcery-speed window: without it Lion Sash's
graveyard exile crossed `InstantThreshold` by 0.02 in
`judged-bd532d32-1262-s0`, whose judged answer is a pass.

Rerun of the same 228 deals with the change: Ant Queen is used in both
blc-animated-army seat-games it was offered in, and Izoni's sacrifice
row in m3c-graveyard-overdrive leaves the never-used list. 9 of 228
games changed winner. The precons won 13 of 168 mixed-table seats
before and 12 after.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-rowblocker`, precon tables | 61000–61011 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56), no stalls | 1 / 1, 70 split |
| `boteval strength` against the pin, precon tables, this change | 60000–60007 | 96 | 59 / 36, 62.1% (52.1–71.2), Elo +86 (+14 to +157), 1 stall | 15 / 4, 28 split |
| the same deals, `heuristic-rowblocker` (develop's pricing) against the pin | 60000–60007 | 96 | 60 / 35, 63.2% (53.1–72.2), Elo +94 (+22 to +166), 1 stall | 16 / 4, 27 split |
| strength suite | | 1022 positions on `ed1fd14ef`, 1029 on `96c664185` | 873 and 884, as develop on each (no new miss); the pin 450 and 453 | |

Against the pin, 5 of 96 games played differently and one changed
winner. The change is inside noise in games. It is kept for the clearly
wrong price it removes (`TestAntQueenMakesATokenWithSpareMana`).

## Yuma's land, Ghostly Pilferer's discard and Chatterfang's Squirrels (#6984, #6809, #6665, S75)

`Config.SacrificeSurplusLands`, `Config.PriceSelfEvasion` and
`Config.PricePlusMinusX` (bot.md, beside the sacrifice payoffs and
Tinybones). Three rows the heuristic never used in #3615's judged13 and
round-11 scans: Yuma, Proud Protector's "you may sacrifice a land. If you
do, draw a card" (0 of 49 prompts), Ghostly Pilferer's "Discard a card:
This creature can't be blocked this turn" (0 of 641 windows) and
Chatterfang, Squirrel General's "{B}, Sacrifice X Squirrels: Target
creature gets +X/-X" (0 of 1,086 offers). `sacrifice_payoff_test.go`
pins Yuma both ways (a basic for a card at eight lands and an empty hand;
the land kept at three lands with a five-drop in hand),
`self_evasion_test.go` Pilferer (unblockable for the kill at 2 life
behind a 3/3; the card kept with no blocker to slip, and a spell kept at
40 life), and `plus_minus_x_test.go` Chatterfang (two Squirrel tokens for
an opponent's 3/2; a pass against a 6/6).

`sacrifice-payoff-a998c7fc-820-s0` is a Skyfisher Spider entry from a
logged game on develop `2414d1280` (blc-squirreled-away beside
otc-desert-bloom, lcc-veloci-ramp-tor and otc-grand-larceny, seed 70004):
the bot gives up a tapped 1/3 Trailtracker Scout, not its commander, to
destroy an opponent's 7/7 Gonti. Develop already passes it (#6984's
`PriceSacrificePayoffs`); it guards the answer. `judged-0b77ff66-863-s1`
(copy Pantlaza's discover X with Strionic Resonator) stays a known miss
with its label marked wrong: Pantlaza's "Do this only once each turn"
limits the copy too, and the engine keeps one tally per source, so the
pass is right.

Measured on develop `2414d1280` plus the change, 2026-12-19 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-noengines9` | blc-squirreled-away / otc-desert-bloom / otc-grand-larceny / dimir-ninjas, and mixed M2, M3, M5 | 71000–71011 | 96 | 51 / 45, 53.1% (43.2–62.8), Elo +22 (−47 to +91), no stalls | 4 current, 1 other, 43 split |
| against the pin, this change | mixed M1–M8 | 72000–72003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 (+2 to +176) | 10 current, 2 pinned, 20 split |
| against the pin, develop `2414d1280`, same deals | mixed M1–M8 | 72000–72003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 (−9 to +164) | 9 current, 2 pinned, 21 split |
| strength suite | | | 1,033 positions | 892 on both (no new miss); the pin 454 | |

In 16 logged all-heuristic games on that blc / otc-desert-bloom /
lcc-veloci-ramp-tor / otc-grand-larceny table (seeds 70000–70015), Yuma
traded a land in 12 of the 13 seat-games it was offered (develop 0): 34
of 40 prompts, a basic 26 times, a dual or Command Tower 6, and Dunes of
the Dead twice (its own death makes a Zombie, which the sacrifice cost
already credits); Pilferer was made unblockable in 1 of 3
(develop 0); Chatterfang's row (1 seat-game, 19 windows) met no creature
its Squirrels could kill and stayed unused.

Against the pin, 5 of 64 games played differently (all on M2 and M3, the
Yuma and Pilferer tables) and one changed winner, to today's seat. The
games are inside noise; the change is kept for the clearly wrong prices
it removes, with no regression in games or the suite.

## A cast waits for the bot's own fetch land (#7015, S75)

`heuristic-castonownfetch` is today's heuristic with
`Config.CastWaitsForOwnLandSearch` off: a cast with only the bot's own
land search on the stack (a fetch land cracked before the casts,
#6903) is priced as before. Decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls. Develop `2414d1280` plus this change.

| measurement | seeds | games | result | pairs (both seatings won by: change / old / split) |
|---|---|---:|---|---|
| head to head against `heuristic-castonownfetch`: curated tables 0 and 1, M1, M4, M7 | 70000–70007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | 0 / 0 / 40 |
| `boteval strength` against the pin, mixed M1–M8, this change | 52000–52003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 10 / 3 / 19 |
| the same deals, `heuristic-castonownfetch` against the pin | 52000–52003 | 64 | 38 / 26, 59.4% (47.1–70.5), Elo +66 | 10 / 4 / 18 |

Noise in games: the head to head changed no deal's winner. The five
judged14 games of #7015 were replayed from their seeds with the change:
none of today's seats casts with only its own land search on the stack
(25 such windows, 12 passes and 13 search choices), and `583832c7`
(curated 0, seed 52008, seating A) now casts Damnation first, as its plan
said, and esper-control wins it where Syr Konrad's deck did. The
Cyclonic Rift window is strength position `stack-hold-00f4d716-1931-s2`
(the replay's game id): today's heuristic passes, the switch off casts
the Rift. Suite 892 of 1033, up from 891 of 1032, no new misses.

## Menace past one blocker, and a mana engine kept out of a sacrifice payoff (#6610, #6724, S75)

Two kills the judged study found the bot missing (see
[Menace past a single blocker](bot.md#menace-past-a-single-blocker-6610-s75)
and [A mana engine is dear fodder](bot.md#a-mana-engine-is-dear-fodder-for-a-sacrifice-payoff-6724-s75)):
an all-in swing at a seat on 4 that opened with a 0/1 because one blocker
was counted as stopping a menace 5/4 (`judged-2f7be6bc-1300-s2`), and
Ziatora's end-step fling with a seat at 2 (`judged-2a7bade5-1417-s0`).
#6984's sacrifice-payoff price already takes the fling on a live board;
the frozen view now carries its declaration and the bot then sacrificed
the tapped Jegantha, so `PayoffManaEngines` charges the fodder for the mana
its tap makes. Both positions pass with the change and fail without it
(`TestAMenaceAttackerPastOneBlockerIsTheKill`,
`TestZiatoraFlingsTheDragonNotJegantha`). This replaces the returned
`feat/bot-r11-kills3-1`, whose `FlingKills` read the prompt's text beside
#6984's declared seam.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `2414d1280` plus this change, 2026-12-19 UTC. The mixed tables
are #3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| `boteval strength` against the pin, mixed M1–M8 | 62000–62007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 14 current, 12 pinned, 38 split |
| the same, develop alone | 62000–62007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 14 current, 12 pinned, 38 split |
| head to head against `heuristic-nopayoffmana`, curated | 63000–63007 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| strength suite (develop `f0f0d56f6`) | | 1033 positions | 895 against develop's 893: the two positions, no new miss | |

The menace rule's own head to heads (kills3, 272 games on curated and wide
tables) were mirrors. Against the pin every game has develop's winner; 5 of
128 played differently, and two of the bot's wins came one and two turns
sooner. The changes are kept for the clearly wrong decisions they remove.

## Creature tokens priced by their body, and precon rows that declared nothing (#7011, #7010, S75)

`Config.PriceTokenBodies` (`token_body.go`) and catalog declarations.
Found by #3615's precon sweep (develop `ed1fd14ef`, 228 games): Migratory
Route's four 1/1 fliers priced 0.80 at the flat `TokenWeight` and were
never cast in 5 seat-games; Wolfwillow Haven's Wolf and Ant Queen's Insect
were the same flat token. Olivia, Opulent Outlaw's counters row declared no
purpose (−0.50, 0 of 85 offers), and so did Bloodtracker's counter and every
"Monstrosity N" row (only `answers: pump`). A token with a declared body is
now priced as a summoning-sick creature of that body, times `TokenBodyShare`
(0.80), never below `TokenWeight`; the three cards declare their bodies
(`creature_token_keywords` is new on the wire). Olivia declares
`team_counters: 2`, Bloodtracker `source_counters: 1`, and
`effects.Monstrosity` `source_counters: N`, priced once (a `monstrous`
creature's row prices under passing). `heuristic-flattokens` turns the token
price off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, develop `2414d1280` plus this change. The mixed tables are one
changed precon beside an aggro, a combo/aristocrats and a control curated
deck: blc-family-matters, mono-red-aggro, mono-black-aristocrats,
esper-control; blc-squirreled-away, mono-white-weenie, orzhov-aristocrats,
izzet-spellslinger; blc-animated-army, boros-voltron,
mono-black-aristocrats, esper-control; otc-most-wanted, mono-green-stompy,
orzhov-aristocrats, izzet-spellslinger; lcc-ahoy-mateys, mono-red-aggro,
orzhov-aristocrats, esper-control; mkc-blame-game, mono-white-weenie,
mono-black-aristocrats, izzet-spellslinger.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flattokens`, precon tables | 61000–61005 | 72 | 36 / 36, 50.0% (38.7–61.3), Elo +0 (−80 to +80) | 0 / 0, 36 split |
| head to head against `heuristic-flattokens`, the six mixed tables | 62000–62003 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 1 / 0, 23 split |
| `boteval strength` against the pin, precon tables, this change | 60000–60005 | 71 | 45 / 26, 63.4% (51.8–73.6), Elo +95 (+12 to +178) | 13 / 4, 18 split |
| the same deals, develop against the pin | 60000–60005 | 71 | 43 / 28, 60.6% (48.9–71.1), Elo +75 (−7 to +156) | 11 / 4, 20 split |
| `boteval strength` against the pin, the six mixed tables, this change and develop | 62000–62003 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44, both; every game the same winner | 7 / 4, 13 split |
| strength suite | | 1032 positions | 891, as develop (no new miss); the pin 454 | |

The 72nd precon deal (m3c table, seed 60000, unswapped) never finishes, on
develop as on this change: the engine hangs in Ulalek's copy answer (#7021),
so both runs were stopped there and are compared over the 71 that finished.
Two of them changed winner, both on the otc table and both to the current
side.

Use, `boteval arena` with four heuristic seats, 10 games from seed 50000,
rotated, lockstep, this change against develop on the same deals:

| table | card / row | develop: taken / windows (seat-games used) | this change |
|---|---|---|---|
| four blc-family-matters | Migratory Route, cast | 1 / 9 (1 of 5) | 5 / 8 (5 of 6) |
| blc precon table | Wolfwillow Haven's Wolf (squirreled-away; peace-offering) | 0 / 28; 0 / 47 | 1 / 20; 2 / 10 |
| blc precon table | Ant Queen's Insect (squirreled-away) | 1 / 30 (1 of 3) | 8 / 48 (2 of 3) |
| otc precon table | Olivia, Opulent Outlaw's counters | 1 / 123 (1 of 10) | 24 / 31 (10 of 10) |

otc-most-wanted won 5 of those 10 games with the change and 4 without, and
mkc-blame-game (Giggling Skitterspike's monstrosity) 5 and 4. The games
cannot tell the change from noise; it is kept for the clearly wrong prices
it removes (`TestMigratoryRoutePricedByItsBirds`,
`TestOliviaPutsCountersOnTheTeam`, `TestMonstrosityPricedOnce`).

## The runaway-leader positions (#6985, S75)

judged13 (#3615) did not record its 3-seat deck triples, so its two
runaway-leader windows were first kept as a unit test only. Replaying
every candidate triple and seating at develop `62c8ccc61` (the run's own
head, lockstep, `--block-grace 0`) found both games: seed 27604 is
m3c-tricky-terrain, mono-white-weenie, group-hug, and seed 28102 is
blc-peace-offering, lcc-ahoy-mateys, orzhov-aristocrats, each in that
chair order with no rotation. The decision logs reproduce the issue's
reasons word for word, so the windows were harvested as they were played:

| position | window | accept | reject |
|---|---|---|---|
| `runaway-leader-61e71761-471-s2` | 27604 T5: group-hug at 35, the leader at 40 with 11 power and one untapped 4-power blocker, the trailing seat at 23 | Agitator Ant at the leader | Agitator Ant at the trailing seat |
| `runaway-leader-9cbd63c0-518-s2` | 28102 T6: orzhov-aristocrats at 41, the leader at 36 with 10 power and one untapped 3-power blocker, the trailing seat at 31 | Fractal at the leader | Fractal at the trailing seat |

Both are `multiplayer` / `politics` / `runaway-leader`. Today's heuristic
passes both (`PressRunawayLeader`, #7012). With the switch off it misses
both (`TestRunawayLeaderPositions`). The pin misses the Fractal window.
The suite goes to 903 of 1038, the two new positions, with no other
change.

## A counted draw after what it counts: Armorcraft Judge (#6655, S75)

`judged-f542c2b6-444-s3` (#6655's opening windows): under Grumgully, the
Generous, with Armorcraft Judge, Birds of Paradise and Elvish Mystic all
castable, the turn plan cast the Judge first (`Armorcraft Judge → Birds
of Paradise → Elvish Mystic`, +3.91) and drew one card. Cast after the
dorks, each entering with Grumgully's counter, it draws three. Neither
card declared what it does: the Judge's draw is counted at resolution,
and Grumgully's counter is a replacement.

- Armorcraft Judge declares `draws_counted: creatures_with_plus_one_counter`,
  a new count on #6593's seam, and Grumgully declares #6595's
  `creature_entry_counters: 1` (Rhythm of the Wild's field; the guard now
  accepts it on a card with a Replacement as well as a Static). Grumgully's
  counter skips Humans, the one case the field overstates.
- `Config.PlanCountedDrawsLast` (`plan_counted_draw.go`) orders a plan
  member whose draw counts the bot's creatures (`creatures`), or those
  with a +1/+1 counter, after the creature members that add to the count,
  and counts a creature whose counted draw reads its own counter (the Judge
  under Grumgully). Off in `heuristic-nocounteddrawslast`.

The frozen views of the 236 suite positions that hold either card now
carry its purpose, as a live view sends (additive, as the `help-opp`
re-capture was). Three known misses pass, and none is lost:
`judged-f542c2b6-444-s3` (plan: Birds of Paradise → Elvish Mystic →
Armorcraft Judge, +5.11), `judged-5e0944e9-1292-s1` (#6659: recast
Grumgully, then Hardened Scales, now that Grumgully's counters are priced
as its yield) and `judged-221bc386-580-s1` (Farseek over Voracious Hydra
for X=1, by +4.14 to +4.13).

Two more of #6655's opening windows close in the same change, neither by
a code change:

- `judged-479e2886-436-s2` (Lyra over Adeline on curve): the frozen view
  was captured before a live view sent a command-zone card's ability rows,
  so Adeline crossed as a 0/4 vigilance body. The 72 positions whose views
  hold Adeline without her rows now carry the rows and
  `power_counts_creatures` a live view sends since #6659 and #6723
  (additive). Adeline is cast, and no other position changes.
- `judged-479e2886-393-s1` (Arcane Signet over Birds of Paradise and Arbor
  Elf, no land in hand, two Forests): rounds 12 and 13 judged it arguable.
  Signet, then Birds with the Signet's mana, gives the same 4 mana next
  turn as the two dorks and keeps the Elf in hand. Its label now accepts
  either line and rejects only Mind Stone (colourless, so no Birds) and
  passing.

The suite goes from 901 to 906 of 1036 (develop `2908e671d`), and none is
lost; the pin goes from 455 to 456.

Measured 2026-12-21 UTC on develop `2908e671d` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The mixed tables are #3615 round 12's M1–M8 as explicit
`--tables` lineups. The head to head is the first submission's (develop
`2414d1280` plus the same code):

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nocounteddrawslast` | curated C, mixed M6 (both hold gruul-counters) | 71000–71015 | 64 | 32 / 32, 50.0% (38.1–61.9) | 0 / 0 / 32 |
| against the pin, this change | mixed M1–M8 | 80000–80003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 14 / 7 / 11 |
| against the pin, develop, same deals | mixed M1–M8 | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 / 6 / 12 |

The head to head is noise: every deal split. Against the pin one game
changed winner (M5, seed 80001, second seating), on a table that holds
none of the changed cards; replayed alone twice with `--parallel 1`, that
deal gives the same winners and turns for both builds, so it is
run-to-run variation under `--parallel 2`. The change is kept for the
judged decisions it fixes, with no regression in the games or the suite.

## Lifelink drains before a block (#6791, S75)

`Config.BlockLifeGainDrains` (`block_drains.go`; `heuristic-noblockdrains`
turns it off). Before a block calls a combat survivable, each opposing
triggered row that declares `fires: life_gain` and
`lose_life_each_opponent` N takes N from the bot for each life-gain event
its controller's attackers make: one per attacking lifelink creature with
power, two with double strike, blocked or not. Marauding Blight-Priest's
row now declares that purpose. At #6791's Dn-9027 the Blight-Priest turned
the Vampires' lifelink into a drain the block solver never counted.
`TestABlockCountsTheAttackersLifelinkDrains`: at 16 life against three 2/2
lifelink tokens, the Bears block with the Blight-Priest on the attacking
side, and they do not block without it or with the switch off.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noblockdrains`, wide table A (with mardu-vampires) | 70000–70015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| head to head, mardu-vampires with mono-white-weenie, mono-green-stompy and boros-voltron | 71000–71011 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| `boteval strength` against the pin, curated, this change | 1000–1007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 10 / 0, 14 split |
| the same deals, develop `2908e671d` against the pin | 1000–1007 | 48 | 34 / 14, every game the same winner and turn | |
| strength suite | | 1036 positions | 901, as develop (no new miss) | |

The rule needs lifelink attackers and a drain row on the same side, which
these deals rarely deal, so it is neutral in games. It is kept for the
combat it no longer calls survivable.

## A held draw's room, and Aetherize held against a lethal attack (#6770, S75)

Two switches, both on in `DefaultConfig` and off in `BaselineConfig`.

`Config.EndStepDrawRoom` (`draw_value.go`). `PriceDrawRoom` prices a card
drawn past the hand the bot can hold through its next cleanup at a
quarter of a card. In the bot's own main phase that cleanup was this
turn's, so a draw instant held for the end step before the bot's turn
(#6593) was priced as if its cards were discarded tonight. They are not:
drawn in that end step, they are in hand through the bot's whole next
turn. While a held draw is priced (`HoldUpMana`'s draw hold and
`drawLadder`), the cards played before the next cleanup are now one per
three mana sources (the land drop and that turn's spells, less the card
its draw step adds), never fewer than the two of any opponent's turn.
`HoldUpMana`'s draw hold now also weighs the smaller X values
`drawLadder` prices (`drawRungs`): without them a richer hold priced only
at the largest X outbid every development beside it. Pinned by
`TestEndStepDrawIsPricedThroughTheNextTurn` (on ten lands and a hand of
two, Pull from Tomorrow is held for 8 instead of a 3/3 and Pull for 5)
and `TestEndStepDrawRoomStillDevelopsBesideAFullHand`. The arena seats the
switch off as `heuristic-noeotdrawroom`.

`Config.HoldAttackBounce` (`attack_bounce_hold.go`). `holdCards` knew
draws, held removal, shields and counterspells, not an attackers-only
sweep: Aetherize declares no `survive`, `protect` or `prevent`, and
answers nothing in the bot's own main phase, so the turn plan spent its
mana (C 11000: Thought Vessel at the leftover bar, then 25 damage from an
Elemental swarm). It is now a hold card while an opponent can attack for
the bot's life (the reach the shield's hold reads), at the shield's
lethal chance and save. Against a board that cannot kill the bot it is
none. Pinned by `TestAetherizeIsHeldAgainstALethalAttack`. The arena
seats the switch off as `heuristic-noattackbouncehold`.

The branch was first queued as `feat/bot-r11-holds3-1` and returned: it
conflicted with #7012's `Config.EndStepDrawEdge` in `holdup.go`. Carried
onto develop `2908e671d` as `feat/bot-r11-instant5-1`, the two prices are
combined as one reason: a held draw's value is the larger of its
end-step room price and the edge over its plain price (`endStepEdge`),
not their sum. Summed, `judged-0dcc07de-1350-s3` turned into a new miss
(Pull from Tomorrow X=5 held for 7 of 8 mana, +3.90, over Read the Bones
then Divination, +3.00, with Mana Drain in hand); with the larger of the
two it passes again.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2908e671d` plus this change, 2026-12-21
UTC. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups. Head to head runs seat two chairs of each.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noeotdrawroom`: curated table A, M1, M4, M7, M8 (the draw-instant decks) | 81000–81005 | 60 | 30 / 30, 50.0% (37.7–62.3), Elo +0 | 0 current, 0 baseline, 30 split |
| head to head against `heuristic-noattackbouncehold`: curated tables C and A, M4, M8 (the Aetherize decks) | 82000–82005 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 current, 0 baseline, 24 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 current, 6 pinned, 12 split |
| the same deals, develop `2908e671d` | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 current, 6 pinned, 12 split |
| strength suite | | 1036 positions | 901, as develop (no new miss); the pin 455 | |

Against the pin every game has develop's winner; two M7 games ended on
another turn. Both windows are rare and the games cannot tell; the
switches are kept for the clearly wrong decisions they remove
(`TestEndStepDrawIsPricedThroughTheNextTurn`,
`TestAetherizeIsHeldAgainstALethalAttack`), with no regression in games
or the suite.

## A mana sink leaves a held card's mana (#6770, S75)

`Config.SinkKeepsHeldMana` (`sink_hold.go`, described in
[bot.md](bot.md)). Found by #3615's precon sweep (develop `ed1fd14ef`,
seed 50406, dsc-endless-punishment): Suspended Sentence was offered in 8
windows over 2 seat-games and never cast. Main phase 2 held it (`hold up:
4 mana for Suspended Sentence`), then Theater of Horrors' `{3}{R}: 1
damage to target opponent` took the same mana in the next opponent's
beginning of combat (`mana sink last`), and again in upkeep. The sink now
waits when the mana left after paying it no longer casts a held card
(held removal, a held end-step draw, a held flash creature) that the same
mana pays now; the end step before the bot's turn is exempt. Pinned by
`TestSinkKeepsHeldRemovalMana` (Lion Sash's exile on an opponent's
beginning of combat, Infernal Grasp held for Torbran on a Swamp and a
Plains: the bot passes; with the switch off it exiles) and
`TestSinkSpendsManaTheHoldDoesNotNeed` (a second Swamp: the sink is
taken). `heuristic-sinkspendsheld` turns it off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2908e671d` plus this change, 2026-12-21
UTC. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups (M4 holds dsc-endless-punishment).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-sinkspendsheld`, mixed M1–M8 | 83000–83002 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 current, 0 baseline, 24 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 80000–80003 | 64 | 41 / 23, 64.1% (51.8–74.7), Elo +100 | 14 current, 5 pinned, 13 split |
| the same deals, develop `2908e671d` | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 current, 6 pinned, 12 split |
| strength suite | | 1036 positions | 901, as develop (no new miss); the pin 455 | |

Against the pin one game changed winner, to today's seat (M5, seed
80000, swapped), and one ended a turn later. The head to head is a
mirror. The change is kept for the clearly wrong spend it removes, with
no regression in games or the suite.

## An attacker's release weighed against the card's best pick (#6767, S75)

`Config.BestPickInCombat` (`held_pick.go`, described in
[bot.md](bot.md)). Found by #3615's judged16 round: 63 windows in 52
all-heuristic games where a removal card went at an attacker priced 2.0 or
more below the same card's held best pick, nearly all in an opponent's
declare-attackers step. Position `held-pick-7902cea1-883-s0` is judged16's
window `1bb0c424-883` (table T5, seed 81511) replayed on develop
`ca9f29188`: at 16 life, Swords to Plowshares went at a 2/4 attacker
(+4.52) with a 12/12 Ghalta at home (+18.19). It passes with the switch
and misses without it (`TestSwordsLeavesTheSmallAttackerForGhalta`). Unit
tests: `TestRemovalAtASmallAttackerGoesAtTheBestPick`,
`TestRemovalAtABigAttackerIsNotHeldForABetterPick`,
`TestRemovalAtALethalAttackerIsNotMoved`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `ca9f29188` plus this change, 2026-12-21
UTC. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-attackerpick`, mixed M1–M8 | 86000–86007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 current, 0 baseline, 64 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 87000–87003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 9 current, 8 pinned, 15 split |
| the same deals, `heuristic-attackerpick` | 87000–87003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 | 9 current, 7 pinned, 16 split |
| strength suite | | 1039 positions | 914, against develop's 913 of 1038: the new position passes (with the switch off it misses), no new miss; the pin 458 | |

Against the pin two games differ: one changed winner to the pin (M4,
seed 87000, swapped), and one (M7, seed 87001) ended two turns later with
the same winner. The head to head is a mirror. The change is kept for the
clearly wrong spend it removes, with no regression in games or the suite.

Replaying judged16's table T5 (seeds 81500–81517, all `heuristic`, decision
logs), the rule moved 3 casts in 18 games, all in an opponent's
declare-attackers step: Swords to Plowshares from Six to Ghalta (seq 883,
seed 81511), Stroke of Midnight from a 1/1 to Avenger of Zendikar (+2.34 to
+38.00, seed 81506, judged16's `beb371eb-931`) and Assassin's Trophy from a
small attacker to Wurmcoil Engine (+1.56 to +11.65).

## A blocker's release weighed against the card's best pick (#6767, S75)

`Config.BestPickBlockers` (`held_pick.go`'s `blockerSaved`, described in
[bot.md](bot.md)). judged16's `99f7bbe5-587` (table T3, seed 81307): in its
own declare blockers step wubrg-dragons cast Mortify at a 0/2 Ornithopter
blocking its Dragon (+2.52), with Lyra Dawnbringer held (+12.58). The window
is not a suite position (judged16's decks for T3 are not recorded); the
unit tests pin the rule: `TestRemovalAtAHarmlessBlockerGoesAtTheBestPick`
(fails with the switch off), `TestRemovalAtABlockerThatKillsTheAttackerIsKept`
and `TestRemovalAtATramplersLethalBlockerIsKept`.

On develop after roll-ups 24 and 25, `PriceCombatDoom` (#7099) priced a
pick at any blocker the bot's attacker kills at nothing, so the bot passed
with Mortify in hand while a 1/2 deathtouch blocker traded with its 4/4,
and while a 0/2 soaked a trampler's lethal damage. The last two tests
failed on that. `Config.CombatDoomFreesAttackers` (`combat_doom.go`'s
`combatDoomedAtNothing`, off = `heuristic-doomblockers`) prices those
blockers as before; `TestCombatDoomSparesABlockerThatKillsTheAttacker`
pins it. The Drake kills judged16's 0/2 too, so combat doom already keeps
Mortify off it with either switch (the harmless-blocker test checks that).
The switch now decides a blocker that survives the combat, and the test
uses a 0/5 Wall for it.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, curated tables A–C, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls, develop `a27a19a08` (roll-up 25) plus
both commits, 2026-12-22 UTC.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-blockerpick` | 147000–147023 | 144 | 74 / 144, 51.4% (43.3–59.4), Elo +10 | 2 current, 0 baseline, 70 split |
| head to head against `heuristic-doomblockers` | 147400–147423 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 current, 0 baseline, 72 split |
| `boteval strength` against the pin, this change | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 9 current, 1 pinned, 14 split |
| the same deals, develop `a27a19a08` | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 9 current, 1 pinned, 14 split |
| strength suite | | 1233 positions | 1085, as develop (no new miss) | |

Against the pin every game has the same winner as develop, one of them a
turn sooner. The head to heads cannot tell the change from noise: the
windows are rare (a blocker picked in the bot's own combat). Both
switches are kept for the clearly wrong spend or pass they remove, with no
regression in games or the suite.

## An opened attack waits for the stack (#6767, S75)

`Config.OpensAttackOnEmptyStack` (`hold_removal.go`, described in
[bot.md](bot.md)). judged17's `judged-4871e3e6-1443-s2` (mardu-vampires,
seed 96800, round 9): with its own Chaos Warp on the stack at Baneslayer
Angel, in its own precombat main phase, the bot cast Abrade at heuristic3's
3/3 Cazur (+2.80), released by the attack Cazur's removal opens, with Abrade's
best pick Arahbo (+3.60) held. Priority comes back in the same main phase
once the Warp resolves, so the opened attack now releases the cast only
with the stack empty. The position passes and leaves `known-misses.txt`;
unit tests `TestOpenedAttackWaitsForTheBotsOwnSpell` (fails with the switch
off) and `TestOpenedAttackOnAnEmptyStackIsCastNow`. #6696's
`cast_own_stack_test.go` cast its Murder for the attack it opens, so its
tests now turn this switch off to keep showing their own.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, curated tables A–C, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls, develop `26468e061` (roll-up 26) plus
both #6767 branches unless a row says otherwise, 2026-12-22 UTC.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-opensonstack`, on develop `a27a19a08` | 147100–147123 | 144 | 69 / 75, 47.9% (39.9–56.0), Elo -14 | 0 current, 3 baseline, 69 split |
| the same, a second batch | 147500–147523 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 current, 0 baseline, 72 split |
| **both** | | **288** | **141 / 147, 49.0% (43.2–54.7), Elo -7** | **0 current, 3 baseline, 141 split** |
| earlier, on develop `42a4048f4` | 147100–147123, 147300–147323 | 288 | 144 / 144, 50.0% (44.3–55.7) | 1 current, 1 baseline, 142 split |
| `boteval strength` against the pin, this change | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 10 current, 2 pinned, 12 split |
| the same deals, develop `26468e061` | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 10 current, 2 pinned, 12 split |
| strength suite | | 1233 positions | 1090 (develop 1089): `judged-4871e3e6-1443-s2` passes, no new miss | |

Against the pin every game has the same winner as develop; three end a
turn sooner or later. The head to head cannot tell the change from noise:
the three deals the old policy won in both seatings are inside the
interval, and the second batch and the earlier 288 games are mirrors. The
change is kept for the judged decision it fixes, with no regression in
games or the suite.

## Knapsacks bounded by their items, not by a power (#7047, S75)

A 100-game early-turn study (develop `2908e671d`, curated table C, seed
91205) died with `fatal error: out of memory` in its first game:
Bristly Bill's "double the +1/+1 counters" had run until the loop
breaker stopped it (CR 732), so a creature's power was near 2^30, and
`losses` (combat.go) sized its knapsack table by the attacker's power, an
8.6 GB allocation. The bot seat runs inside the game server, so a live
table could crash every game on it. `gangKills` (gang.go, sized by the
attacker's power) and `castableManaWithin` (resolution_mana.go, sized by
the mana budget) had the same shape.

`knapsack_bound.go` caps each table at the sum of its items' costs (a
larger capacity buys nothing: every item already fits, so the answer is
the same), and past 4096 solves the knapsack by trying every subset of
its at most 16 items, with the table's tie rule (the later items left
out). `castableManaWithin` returns the whole hand's mana value when the
budget covers it. `knapsack_bound_test.go` calls each with a power or
budget of 2^30 and holds the allocation under 1 MB, and checks over 2,000
random small knapsacks that the subset search and the table pick the same
set. The seed now plays past the point where it crashed, with the
process under 2.8 GB. That game is still slow on a board that size (the
stack sample was in the view build), which this change does not touch.

The answers are unchanged on every ordinary board. Measured 2026-12-21
UTC, the dump from `work/s82-cards` with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| against the pin, this change | mixed M1–M8 | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89; pairs 14 / 6 / 12 |
| against the pin, develop, same deals | mixed M1–M8 | 80000–80003 | 64 | 40 / 24, the same winner and turn in every game |
| strength suite | | 1036 positions | | 901, as develop; the pin 455 |

The pinned heuristic (`aiseat/pinned/heuristic`) is frozen and keeps
the unbounded `losses`, so a strength run against the pin can still die
on such a board.

## Llanowar Loamspeaker's animated land (#6665, S75)

Llanowar Loamspeaker's "{T}: Target land you control becomes a 3/3
Elemental creature with haste until end of turn" declared only a benefit
to its pick and kept the flat `ActivateBase`, so it was never used. Its
target entry now declares `animates` with the creature's size in its
`pump`, and `Config.PriceAnimateAttacks` (`animate_attack.go`; off as the
arena's `heuristic-noanimateattacks`) prices the row, in the bot's own
precombat main phase or beginning of combat, by the animated land's best
attack (`attackGivenUp`). `animate_attack_test.go` pins it: the Forest
swings into an open board (a pass with the switch off), stays home from a
5/5 that would block and kill it, and a tapped Forest is left alone.

Measured 2026-12-21 UTC on develop `4d39eb5f7`, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-noanimateattacks` | precon blc (the three Loamspeaker decks and family-matters) | 91000–91015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| the row's use, all four chairs `heuristic` | precon blc | 91000–91015 | 16 | used 3 times in 2 of 9 seat-games offered (65 windows) |
| the row's use, all four chairs `heuristic-noanimateattacks` | precon blc | 91000–91015 | 16 | used 0 times in 67 windows |
| against the pin | mixed M1–M8 | 92000–92003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22; the same winner as `heuristic-noanimateattacks` on the same deals in all 64 games (63 the same turn) |
| strength suite | | 1038 positions | | 915, as develop; no new miss |

No mixed table holds Loamspeaker, so the run against the pin is a check
that nothing else moved. The games cannot tell; the change is kept for
the decision its tests pin.

## Monstrosity X, one-shot counter rows and Professor Onyx's edict (#7010, #3615, S75)

`Config.PriceMonstrosityX` (`source_counter.go`),
`Config.OneShotCountersNotSinks` (`mana_sink.go`) and
`Config.PriceEdictRows` (`edict_row.go`); `heuristic-flatprecons3` turns
all three off. Found by #3615's third precon sweep: 102 all-heuristic
four-seat games on develop `2908e671d` (2026-12-21 UTC), the six precon
set tables, seeds 80000 + 100·t + g (g = 0–16), `--rotate --lockstep
--block-grace 0`, turn budget 60. Hydra Broodmaster's "{X}{X}{G}:
Monstrosity X." declared no counters, so its X was priced at the {X}
proxy (2.60 at X=4); priced by its X, it was still a mana sink that
`SinkManaLast` takes after every cast, and lost its main phase to a 1.69
cast. Zegana, Utopian Speaker's Adapt 4 (5.80) had the same fate. A
monstrosity or adapt row puts its counters once, so it is no longer taken
last; it still waits for the main phase and for the stack as a sink does
(`sink-on-stack-bd532d32-1098-s2`, Polukranos in the bot's draw step,
still passes). Professor Onyx's −3, "Each opponent sacrifices a creature
with the greatest power", priced −0.70 beside the +1's 0.90; it is now
priced by `edictValue`, each live opponent's least valuable creature (a
floor: Onyx takes the greatest power).

Rerun of the same deals (`boteval arena`, the dsc, m3c, lcc and otc
tables, 17 games each) with the change, against the sweep on develop:

| deck | row | develop: taken / windows (seat-games used of offered) | this change |
|---|---|---|---|
| dsc-death-toll | Professor Onyx, −3 | 0 / 32 (0 of 5) | 4 / 18 (3 of 5) |
| dsc-endless-punishment | Professor Onyx, −3 | 0 / 16 (0 of 3) | 2 / 12 (2 of 4) |
| m3c-tricky-terrain | Hydra Broodmaster, Monstrosity X | 0 / 27 (0 of 4) | 4 / 100 (4 of 4) |
| lcc-explorers-of-the-deep | Zegana, Utopian Speaker, Adapt 4 | 0 / 19 (0 of 4) | 1 / 17 (1 of 4) |
| otc-desert-bloom | Incubation Druid, Adapt 3 | 1 / 91 (1 of 5) | 4 / 90 (4 of 5) |
| dsc-endless-punishment | Giggling Skitterspike, Monstrosity 5 | 1 / 34 (1 of 5) | 4 / 31 (4 of 5) |

Once monstrous, Hydra Broodmaster's row stays on offer at its idle price
(−0.25), which is why its windows rose.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2908e671d` plus this change. The mixed
tables are #3615 round 12's M1–M8.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatprecons3`, the dsc, m3c, lcc and otc precon tables | 1000–1007 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 (−73 to +95) | 1 / 0, 31 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 82000–82003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 (−63 to +106) | 7 / 5, 20 split |
| the same deals, develop against the pin | 82000–82003 | 64 | 34 / 30, the same; 62 of 64 games the same winner and turn, the other two the same winner a turn or two sooner (M4) | 7 / 5, 20 split |
| strength suite | | 1036 positions | 901, as develop (no new miss); the pin 455 | |

The games cannot tell the change from noise; it is kept for the clearly
wrong prices it removes (`TestMonstrosityXPricedByItsX`,
`TestMonstrosityXIsNotASink`, `TestOnyxEdictsThreeBigCreatures`).

## Waiting for the main phase past untargeted triggers (#6719, S75)

`judged-aa4f5409-1047-s2` (round 11, lost games on the wide tables): in its
own draw step, with two opponents' "draw an additional card" triggers on
the stack (Dictate of Kruphix and Kami of the Crescent Moon), the bot cast
Assassin's Trophy at Kaito. The judge kept the removal and the mana for the
main phase. WaitForMain held an instant only with an empty stack, so the
triggers opened the window. `Config.WaitPastTriggers` (`waitmain.go`)
holds the same casts and activations when every item on the stack is a
triggered ability that targets nothing. `judged-a8d07aa9-807-s2` (#6700,
Bite Down in the draw step under a Smothering Tithe trigger) passes with it
too. Off in `heuristic-answerstriggers`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `eb070c56f` plus this change, 2026-12-21 UTC. The mixed tables are
#3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-answerstriggers`, mixed M1–M8 | 84000–84007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 4 current, 2 baseline, 58 split |
| `boteval strength` against the pin, mixed M1–M8 | 84000–84007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 15 current, 13 pinned, 36 split |
| the same, develop alone | 84000–84007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 15 current, 13 pinned, 36 split |
| strength suite | | 1038 positions | 910 against develop's 908, no new miss (pin 457) | |

Against the pin, 12 of 128 games played differently and 4 changed winner,
2 each way (to the bot: M4 seed 84000 and M7 seed 84003, both second
seatings; to the pin: both seatings of M4 seed 84005). The games cannot
tell; the change is kept for the two judged decisions it fixes.

## A rock cast this turn in the land drop's spend (#7050, S75)

`Config.LandSpendRocks` (`land_spend.go`, `land_two_turns.go`): the land
drop's spend search pays for a mana permanent cast this turn first and
counts its mana for the spells after it (`castAddsMana`, the turn plan's
"a rock enters untapped"), and reads a land's `trigger_adds` mana
(Wolfwillow Haven's extra {G}). Off in `heuristic-nolandspendrocks`.

The window is `judged-2e4c6255-374-s1` (`judged` / `land`,
`suite/issue7050_test.go`): blc-animated-army on turn 3 (blc precon table,
seed 91416, seq 374), with a Haven Forest, a Forest and Skullclamp out and
Gruul Signet, Temple of Abandon, Wooded Ridgeline and a Forest in hand.
Before, the Forest read as idle ("this turn's mana goes unused") and the
bot played the Temple. Now it plays the Forest: Gruul Signet off the Haven
Forest's two green, the Signet's {R}{G} and the last Forest for Bello,
Bard of the Brambles on turn 3. Both the rock and the Haven's mana are
needed; either alone leaves Bello a mana short.

Next turn's set in the two-turn rule (`taplandNowOverTwoTurns`) still
reads a rock as a spell. Counting it there made `judged-be9d728a-548-s0`
play a Swamp for Sanguinary Priest now and Commander's Sphere plus
Clavileño next turn, over Goldmire Bridge now and Clavileño on curve. A
rock cast now is counted next turn as a source, as `nextTurnMana` counts it.

The suite goes from 908 of 1038 to 909 of 1039 (the new position), none
lost.

Measured 2026-12-21 UTC on develop `eb070c56f` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The mixed tables are #3615 round 12's M1–M8 as explicit
`--tables` lineups.

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nolandspendrocks` | blc precon, curated C | 91400–91411 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0 / 24 |
| against the pin, this change | mixed M1–M8 | 81000–81005 | 96 | 55 / 41, 57.3% (47.3–66.7), Elo +51 | 12 / 5 / 31 |
| against the pin, develop, same deals | mixed M1–M8 | 81000–81005 | 96 | 55 / 41, 57.3% (47.3–66.7), Elo +51 | 12 / 5 / 31 |

The head to head is an exact mirror: the window is rare. The change is
kept for the judged decision it fixes, with no regression in games or the
suite.

## Five disputed attack windows relabelled arguable (#6897, #6723, #6608, S75)

Owner decision, 2026-12-21: five judged attack windows that later
reviewers disputed are relabelled **arguable**, the way
`judged-479e2886-393-s1` was: the label now accepts the bot's move as
well as the judge's, the note says why and gives the decision date, and
the `known-misses.txt` line is gone. They stop counting as misses.

| position | why it is arguable |
|---|---|
| `judged-88b1c169-895-s3` (Ghalta) | Ghalta 12/12 trample against Adeline 15/10 is an even trade that costs the defender its commander, not a free kill. |
| `judged-cad8f2fb-2679-s0` (Trostani) | At the judged seat Meren 3/4 blocks Trostani 2/5 with nothing dying, so that attack deals about nothing. |
| `judged-6161ab79-1495-s1` (Syr Konrad) | Torbran makes either blocker kill Konrad, and the death ping leaves the seat on 1. |
| `judged-f54d9806-2788-s3` (Birds of Paradise) | The judged swing is not lethal on a recount (8 through against 11). |
| `judged-df04bd5c-692-s1` (Goblin) | Goreclaw gives the infect Hydra trample, so a Goblin at home saves at most 1 poison. |

The suite goes from 915 to 920 of 1038 for today's heuristic and from 457
to 461 for the pin; no position's board changed.

## An answer kept for the Alexios the bot holds (#6924, S75)

#6951 prices removing Alexios, Deimos of Kosmos as removing the
opponent's threat it becomes, even while the bot holds it, and #7016
keeps the wipe that kills it. A single-target answer was still kept or
discarded by its mana value alone: holding Alexios, the bot could give up
Deadly Rollick at cleanup though Alexios would come back at it as an
opponent's hasty trampler after the next upkeep.

`Config.KeepAnswerForPassing` (`passing_damage.go`; off as the arena's
`heuristic-nopassingkeep`) gives an answer in hand whose legal targets
include a permanent the bot holds that passes on at the next upkeep
(`ControlPassesEachUpkeep`) a keep value of at least the larger of:

- the damage it is expected to deal the bot over the opponents' next
  turns: its power shared among the players each holder can attack (less
  any player its attack restrictions name, such as Alexios' owner),
  priced with `Weights.LifeCostValue` from the bot's life;
- the removal price of the opponent's threat it becomes
  (`cardTargetValue`, the price #6951's cast uses).

At 30 life life is cheap (a 9/9's 12 expected damage costs 1.44), so the
removal price keeps the answer; at 9 life a 5/5's damage does
(`passing_damage_test.go`). The hold decision needs no change: the bot
holds Alexios only in its own turn, where instant removal is held for the
opponents' turns, and from the next upkeep Alexios is an opponent's
creature priced as one.

Measured 2026-12-21 UTC on develop `ca9f29188`, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-nopassingkeep` | wide table 2 (jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas) | 87000–87015 | 32 | 16 / 16, 50.0% (33.6–66.4); pairs 0 / 0 / 16 split |
| against the pin, this change | mixed M1–M8 | 85000–85003 | 64 | 30 / 34, 46.9% (35.2–58.9), Elo −22 |
| against the pin, develop, same deals | mixed M1–M8 | 85000–85003 | 64 | 30 / 34; every game the same winner (63 the same turn) |
| strength suite | | 1038 positions | | 913, as develop; no new miss |

The window is rare (Alexios is in one wide deck), so the games cannot
tell; the change is kept for the decision its tests pin.

## Dead to the crack-back anyway: the swing is the only out (#6724, #6791, S75)

`judged-127a9d40-2445-s0` (Kynaios and Tiro at 7 life against the last
opponent on 1, whose 7/7 land, Atraxa and 3/2 kill the bot whichever one
Kynaios blocks) and `judged-74ce2d84-1903-s1` (Hakbal at 11 against 14
flying power, the last opponent on 4): the bot passed, pricing each
attacker by what it would be worth at home. `Config.DeadAnywayAttacks`
(`dead_anyway.go`) sends every attacker with power at the last opponent
when the crack-back kills the bot whatever stays home and the swing could
kill unblocked. Both positions pass and leave `known-misses.txt`;
`TestDeadAnywaySwings` fails with the switch off. Off in
`heuristic-nodeadanyway`.

## Vito's drain in the block's read of a combat (#6791, S75)

`Config.BlockLifeGainDrains` left the attacking seat's "target opponent
loses that much life" rows (Vito, Thorn of the Dusk Rose, Sanguine Bond,
Exquisite Blood) out of the life a combat costs, because their controller
may pick another opponent. `Config.BlockTargetDrains` (`block_drains.go`)
counts them, each lifelinker's whole combat damage per row, when the bot
is that seat's only live opponent, or when that drain on top of the
combat's damage would kill the bot, since its controller then takes the
kill. `block_target_drains_test.go` covers both cases, at 16 life in a
two-player game and at 18 in a four-player one, and each fails with the
switch off. Off in `heuristic-noblocktargetdrains`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `4d39eb5f7` plus this change, 2026-12-21 UTC. The mixed tables are
#3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nodeadanyway`, mixed M1–M8 | 85000–85007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| `boteval strength` against the pin, mixed M1–M8 | 85000–85003 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11 | 4 current, 5 pinned, 23 split |
| the same, `heuristic-nodeadanyway` | 85000–85003 | 64 | 30 / 64, 46.9% (35.2–58.9), Elo −22 | 3 current, 5 pinned, 24 split |
| strength suite | | 1038 positions | 917 against develop's 915, no new miss (pin 457) | |

The rule needs a two-player endgame, so it is rare in four-seat games.
Against the pin one game of 64 changed: M5 seed 85001, first seating, went
from a pin win on turn 16 to a bot win on turn 15. The change is kept for
the two judged decisions it fixes, with no regression in games or the
suite.

## A land search that empties the library (#6696, S75)

`judged-9685ef5d-1999-s2` (round 9): two cards left in the library, with
Tatyova's landfall draw and Icetill Explorer's landfall mill out.
`LandfallKeepsLibrary` already refused the land drop, and the bot's next
picks were Kodama's Reach (+5.24) and Evolving Wilds (+4.14). Each takes
its lands from the library, and each land sets off the same draw and
mill. `Config.SearchKeepsLibrary` (`landfall_library.go`, `searchDecks`)
refuses a cast or activation that declares `lands` when the cards it
takes (its `lands`, `tutors` and `self_mill_tutor`) plus the landfall
draws and mills for each land reach the cards left. The 17 frozen views
holding Icetill Explorer's landfall row now carry its `landfall_payoff`
`mills: 1`, as a live view sends it (additive). The position still
misses: the bot now casts Courser of Kruphix and taps out over Swan Song,
which its known-misses line says. `TestALandSearchThatDecksTheBotIsNotMade`
pins the rule. Off in `heuristic-searchdecks`.

## A blocker sacrificed before combat damage (#6700, S75)

`judged-babdf269-1398-s1` (round 9): in the declare blockers step the
bot sacrificed its blocking Meren of Clan Nel Toth to Umbral Collar
Zealot for one surveil. Meren dies in combat anyway, which is why
sacrifice.go's "dying anyway" bar took it. But dying now, it fired the
attacking seat's Cordial Vampire before damage: a +1/+1 counter on each
of five unblocked Vampires at the bot. `Config.EarlyDeathGrowth`
(`early_death_growth.go`) keeps such a sacrifice off that bar when an
opposing `death_payoff` row that sees any creature die declares
`team_counters` and its controller has a matching attacker at the bot that
nothing blocks or that tramples. The position passes; its known-misses
line is removed. `TestBlockerIsNotSacrificedIntoCordialVampire` fails with
the switch off. Off in `heuristic-earlydeaths`. Yahenni's own counter is
not declared, so it is not counted.

Develop `4d39eb5f7` plus this change, 2026-12-21 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls. The
mixed tables are #3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-searchdecks`, curated A–C | 91000–91023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0, 72 split |
| `boteval strength` against the pin, mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 5 current, 4 pinned, 23 split |
| the same deals, `heuristic-searchdecks` against the pin | 93000–93003 | 64 | 33 / 31, the same; every game the same winner, one on another turn | 5 / 4, 23 split |
| strength suite | | 1038 positions | 915, no new miss; the pin 457 | |

The rule did not fire in these games: a library a few cards from empty is
rare inside the turn budget. It is kept for the clearly wrong pick it
removes, with no change in games or the suite.
| head to head against `heuristic-noblocktargetdrains`, mixed M1–M8 | 86000–86007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| `boteval strength` against the pin, mixed M1–M8 | 85000–85003 | 64 | 30 / 64, 46.9% (35.2–58.9), Elo −22 | 3 current, 5 pinned, 24 split |
| the same, develop's behaviour | 85000–85003 | 64 | 30 / 64, 46.9% (35.2–58.9), Elo −22 | 3 current, 5 pinned, 24 split |
| strength suite | | 1038 positions | 915, the same as develop, no new miss (pin 457) | |

Against the pin every game has develop's winner; one (M7 seed 85000,
second seating) ends on turn 13 instead of 22. The games cannot tell; the
change is kept for the combat it no longer calls survivable.

## Judged positions, judged17: lost seats and the middle game (#3615, S75)

The round-10 method on develop `47423f476`, weighted towards the seats
that lost and the middle of the game. 240 all-heuristic four-seat games on
20 new mixed tables, each two curated or wide decks and two precons from
different sets (seeds 95000 + 100·*t* + *g*, *t* = 1–20, *g* = 0–11,
`--rotate --lockstep --block-grace 0`, turn budget 60, decision logs in
the default escalated mode, decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened). 0 stalls, 0 draws, median game
12 rounds. 16 windows were sampled per table (320). The weights were ×4
for a seat that lost, ×3 for rounds 4–10 and ×1.5 for three or more
non-mana moves. Each table's quota was 3 cast (own main phase, empty
stack), 2 activate (own main phase, empty stack, no cast offered), 3
target, 3 block and 2 attack (each at the first declaration of a step),
1–2 pass/hold, 1 choice, and 1 land drop on odd tables. 284 of the 320
windows are from seats that lost.

Eighteen blind passes judged the sheets. A sheet is the board, the hand,
the stack, commander damage, the last 30 log lines, the oracle text of
every card in view, and the moves without mana taps. Each pass named the
best moves and marked a window clear, arguable or trivial. The 38 clear
windows the bot got wrong were then re-derived by a second reviewer with
the bot's move shown: 29 kept, 9 arguable. An arguable window accepts the
bot's move and is never counted as a miss. The in-game picks matched
`suite run` on every window.

| kind | judged | heuristic | misses | heuristic-pinned |
|---|---:|---|---:|---|
| cast | 60 (16 arguable) | 55 (92%, 82–96) | 5 | 43 (72%) |
| activate | 40 (9 arguable, 13 trivial) | 37 (92%, 80–97) | 3 | 37 (92%) |
| target | 60 (24 arguable) | 45 (75%, 63–84) | 15 | 39 (65%) |
| block | 60 (20 arguable) | 57 (95%, 86–98) | 3 | 53 (88%) |
| attack | 40 (20 arguable) | 39 (98%, 87–100) | 1 | 31 (78%) |
| pass / hold | 30 | 29 (97%, 83–99) | 1 | 17 (57%) |
| choice | 20 (8 trivial) | 19 (95%, 76–99) | 1 | 16 (80%) |
| land | 10 | 10 (100%, 72–100) | 0 | 7 (70%) |
| **all** | **320 (102 arguable, 40 trivial)** | **291 (91%, 87–94)** | **29** | **243 (76%)** |

Targeting is again the weakest kind. Two shared causes are filed:
- #7098: a benefit that the catalog declares neither Beneficial nor
  Harmful goes to an opponent. Dusty Parlor's, Tenured Inkcaster's and
  Obsessive Skinner's +1/+1 counters went to an opponent 29 of 29 times,
  Ukkima's and Cazur's partner tutors 12 of 12, and Omo's everything
  counter 202 of 204.
- #7099: damage and copy picks that do nothing. Examples are pings and
  Grapeshot copies at creatures they cannot kill, a Reality Shift copy on
  the bot's own Atraxa, Boros Reckoner at a creature combat already kills,
  and a second stun.

The other misses are windows on #6719, #6767, #7061, #6765, #6699, #6768
and #6724, and nine single windows on #3615.

**In the suite.** 88 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`:
- the 29 disagreements, with the bot's move as a reject (27 have a line in
  `known-misses.txt`);
- the 51 windows that only the pin misses;
- one agreement per kind.

The judged area grows from 685 to 773 positions, of which today's
heuristic passes 632 and the pin 253.

### Undeclared +1/+1 counter picks (#7098)

`Config.PriceUndeclaredCounterPicks` (`counter_picks.go`) handles a
trigger's `pick_target` that is declared neither Beneficial nor Harmful.
If the prompt's wording only puts +1/+1 counters on target creature
("put a +1/+1 counter on target creature", "put +1/+1 counters equal to
the spell's mana value on up to one target creature"), the pick is priced
as a Beneficial one, so the bot's own creature comes first. Wording that
also moves, kills or taps the pick, or that names an opponent's creature,
is left alone. Off, as the arena's `heuristic-undeclaredcounters`, the
counter is priced as removal, as before.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-undeclaredcounters` | precon OTC and DSC, and judged17's tables 5 and 15 (each holds one of the three cards) | 95900–95911 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; pairs 1 / 1 / 46 split |
| against the pin, with the change | precon | 97100–97103 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; pairs 7 / 5 / 12 split |

The games cannot tell it from noise, because the pick is rare and it
decides a game only through the counter's size. It is kept because it
removes a clearly wrong decision: `judged-5326aac5-1279-s1` (Inkcaster)
and `judged-ce3bcbc2-2149-s2` (Dusty Parlor) now pass. There is no
regression in the suite.

### Omo, the partner tutor and a second stun (#7098, #7099)

What #7098's first slice left, and the stun window of #7099. Omo, Queen
of Vesuva's two everything-counter clauses and the shared partner-with
"target player" (Ukkima, Cazur and every other "Partner with" card) are
now declared `Beneficial` in the catalog. The three judged positions'
frozen views carry the declaration (additive), as
`judged-dc5224ba-1038-s3` carries Teferi's. Both policies read a
declaration, so it has no switch. Two switches go with it:

- `Config.BeneficialLandsSkipCreatures` (`beneficial_pick.go`): a
  Beneficial pick whose own clause picks a land and no creature ranks a
  land that is also a creature (Forest Dryad) below the bot's other
  lands, since the counter goes when the creature dies. Without it Omo's
  counter went on Forest Dryad in `judged-b4b51b43-505-s1`. Off, the
  arena's `heuristic-landpickcreatures`.
- `Config.StunSkipsStunned` (`stun_picks.go`): a tap-and-stun trigger of
  the bot's own prices an opposing creature already tapped with a stun
  counter at nothing. Under its own stun lock (Fear of Sleep Paralysis's
  static row), a stun is priced as removal with no commander discount, so
  the lock goes on Yuriko, not a summoning-sick Morbid Opportunist. Off,
  the arena's `heuristic-restun`.

`judged-b4b51b43-505-s1` (Omo), `judged-6262457a-1499-s3` (Ukkima),
`judged-ecaf6e2e-1531-s3` (Cazur) and `judged-694b0452-2110-s0` (the
stun) pass and leave `known-misses.txt`. `TestABeneficialLandPickSkipsACreatureLand`,
`TestAStunUnderTheLockSkipsTheStunnedAndLocksTheCommander`,
`TestAStunSkipsACreatureAlreadyStunned` and `TestPicks1ClausesAreBeneficial`
reproduce the old picks.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-restun` | precon DSC (Fear of Sleep Paralysis) | 110000–110023 | 48 | 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 1 / 0 / 23 split |
| head to head against `heuristic-landpickcreatures` | precon M3C (Omo) | 110100–110123 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every deal split |
| against the pin, with the change | precon | 110300–110303 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 8 / 2 / 14 split |
| against the pin, `feat/bot-r11-judged17-1` without the change | precon | 110300–110303 | 48 | 30 / 18, the same winner in all 48 games (7 end on another turn) |

The games cannot tell it from noise: the picks are rare. It is kept
because it removes clearly wrong decisions. On develop `ae5257a38` the
suite goes from 991 to 995 of 1132 (judged 632 to 636 of 773), with no
new miss.

### A copy's new target (#7099)

`Config.PriceCopyRetargets` (`copy_retarget.go`) prices the bot's new
target for a copy of a spell by what the copied spell declares it does,
when it removes, exiles or deals damage: its own permanent at what losing
it costs, an opposing creature or planeswalker the copy damages at its
removal price only where the stack's damage plus the copy's kills it, and
an opponent at the copy's damage. Off, the arena's
`heuristic-nocopyretargets`, the pick is priced as a plain target.

`judged-3bcf5371-1016-s2` (a Tempt with Mayhem copy of Reality Shift on
its own Atraxa) and `judged-9aa44a66-1373-s0` (a Grapeshot copy at a 3/4
Liberator it cannot kill rather than a 2-loyalty Kiora) pass and leave
`known-misses.txt`. `judged-92088670-2244-s1` stays: the first of two
Grapeshot copies kills nothing by itself, and the prompt does not say how
many copies are still to come, so it goes at a player. Its line now says
so. `TestACopyOfRemovalNeverTakesItsOwnPermanent` and
`TestAPingCopyGoesWhereTheTotalKills` reproduce the old picks.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-nocopyretargets` | precon OTC (Grapeshot), precon M3C, wide B (atraxa-superfriends) | 110200–110215 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; every deal split |
| against the pin, with the change | precon | 110300–110303 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; the same winner in all 48 games as without it |
| against the pin, with the change | wide B | 110400–110407 | 16 | 10 / 16, 62.5% (38.6–81.5), Elo +89; every game the same as without it |

Copies are rare in these games, so they cannot tell the change from
noise. It is kept because it removes clearly wrong picks. On develop
`ae5257a38` with #7098's change above, the suite goes from 995 to 997 of
1132 (judged 636 to 638 of 773), with no new miss.

## Judged positions, judged18: does judged17's 9% hold? (#3615, S75)

judged17's method on develop `ae5257a38` (roll-up 18), with fresh games
and a sample weighted towards target picks and activated abilities.
240 all-heuristic four-seat games on 20 new lineups: ten of two curated or
wide decks and two precons from different sets, five of three curated or
wide decks and one precon, and five of one curated or wide deck and three
precons, drawn with Python's `random.Random(122000)` and checked against
every judged17 lineup. Table *t* (1–20) played 12 games at seeds 122000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened). 0 stalls, 0 draws,
median game 11 rounds.

Each table gave 16–17 windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted as judged17 did (×4 a seat that
lost, ×3 rounds 4–10, ×1.5 three or more non-mana moves, at most one window
per game and kind). The quota per table was 5 target (a `pick_target`
prompt), 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and,
on odd tables, 1 land drop: 330 windows, 291 from seats that lost. Twenty
blind passes judged the sheets (judged17's sheet). The 48 clear windows the
bot got wrong were re-derived by seven second reviews with the bot's move
shown: 38 kept, 9 arguable, 1 where the first judge was wrong. Five kept
windows the reviewer called close were then marked arguable, which left
33. The in-game pick matched `suite run` on every window `suite run`
accepts (293; the other 37 accept every legal move).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged17 misses |
|---|---:|---|---:|---|---:|
| cast | 40 (21, 0) | 35 (88%, 74–95) | 5 (12%) | 31 (78%) | 8% |
| activate | 60 (21, 8) | 58 (97%, 89–99) | 2 (3%) | 57 (95%) | 8% |
| target | 100 (55, 7) | 85 (85%, 77–91) | 15 (15%) | 64 (64%) | 25% |
| block | 40 (17, 1) | 38 (95%, 83–99) | 2 (5%) | 31 (78%) | 5% |
| attack | 40 (24, 1) | 38 (95%, 83–99) | 2 (5%) | 32 (80%) | 2% |
| pass / hold | 20 (6, 2) | 18 (90%, 70–97) | 2 (10%) | 14 (70%) | 3% |
| choice | 20 (4, 5) | 16 (80%, 58–92) | 4 (20%) | 16 (80%) | 5% |
| land | 10 (4, 2) | 9 (90%, 60–98) | 1 (10%) | 7 (70%) | 0% |
| **all** | **330 (152, 26)** | **297 (90%, 86–93)** | **33 (10%, 7–14)** | **252 (76%)** | 9% (6–13) |

Reweighted to judged17's mix of kinds, the miss rate is 9.6%, so
judged17's 9% holds on new games. Target picks are still the weakest
large kind, at 15% (9–23) against judged17's 25%. 29 of the 33 misses are
shared with the pin. Three new issues: #7118 (Coercive Recruiter's threaten
priced as removal), #7119 (a replacement accepted that is worse than what
it replaces: a free cast at X = 0, a dredge with lands in hand, a Mimic Vat
downgrade) and #7120 (free activations left unused before the bot's own
untap). The other misses are windows on #6699, #7085, #6719, #6724, #7099,
#6765 and #7098, and eleven single windows on #3615.

**In the suite.** 90 more `judged` positions, tagged by kind with a third
tag for the reviewer's mistake class, `pin-miss` or `agree`: the 33
disagreements, with the bot's move as a reject (32 have a line in
`known-misses.txt`; the Cazur window passes, see below), the 49
windows only the pin misses, and one agreement per kind. The judged area
grows from 778 to 868 positions, of which today's heuristic passes 708 on
develop `2fa3864fc` (roll-up 22). The whole suite is 1233 positions
(today 1073, pin 489), and every position already on develop passes or
misses as before. One of the 49, `judged-11908ba4-1450-s3`, is a miss
since roll-up 20: `rockBeforeHold` (#7061) casts Orzhov Signet in place
of the pass the judge wanted, because nothing prices Teval's life loss
per cast at 8 life. It has a `known-misses.txt` line naming #7061.

### Partner with tutors (#7098)

judged18 found the enters trigger of partner with [name] (CR 702.124j,
"target player may put [name] into their hand from their library")
going to an opponent, who has no copy of the partner: Cazur, Kamber and
Laurine, 25 of 25 picks in these 240 games. picks1 (above) fixed it in
the catalog: the shared partner with target player is now declared
`Beneficial`, which both policies read, so judged18's own switch for it
was dropped before it merged. `judged-10b6e843-1349-s2` passes with it.

## Judged positions, judged20 (#3615, S75)

judged19's method on develop `a27a19a08` (roll-ups 24 and 25). 240
all-heuristic four-seat games on 20 new lineups, shaped like judged18's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(150000)` and checked against every lineup listed on #3615.
Table *t* (1–20) played 12 games at seeds 156000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face, name included).
0 stalls, 0 draws, median game 12 rounds.

The sample is judged19's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target (a `pick_target`,
`choose_cards` or `search_library` prompt), 3 activate, 2 cast, 2 block,
2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop. That is
330 windows, 293 from seats that lost. A window whose record has no `seq`
(one that committed nothing) is skipped. Eight blind passes judged the
sheets. The 33 clear windows the bot got wrong were re-derived by a second
review with the bot's move shown: 24 kept, 8 arguable, 1 where the judge
was wrong. That leaves 24 misses. `suite run` reproduced the in-game pick
on every window it accepts but one, `judged-6946637d-905-s3` (Lightning
Greaves' free equip, passed in the game and taken by the frozen view),
which therefore has no `known-misses.txt` line.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged19 misses | judged18 misses |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (21, 1) | 35 (88%, 74–95) | 5 (12%) | 30 (75%) | 10% | 12% |
| activate | 60 (27, 2) | 53 (88%, 78–94) | 7 (12%) | 54 (90%) | 13% | 3% |
| target | 100 (44, 16) | 93 (93%, 86–97) | 7 (7%) | 88 (88%) | 12% | 15% |
| block | 40 (16, 3) | 38 (95%, 83–99) | 2 (5%) | 33 (82%) | 2% | 5% |
| attack | 40 (30, 0) | 39 (98%, 87–100) | 1 (2%) | 30 (75%) | 0% | 5% |
| pass / hold | 20 (5, 6) | 20 (100%, 84–100) | 0 (0%) | 15 (75%) | 5% | 10% |
| choice | 20 (6, 5) | 19 (95%, 76–99) | 1 (5%) | 17 (85%) | 0% | 20% |
| land | 10 (2, 2) | 9 (90%, 60–98) | 1 (10%) | 10 (100%) | 10% | 10% |
| **all** | **330 (151, 35)** | **306 (93%, 89–95)** | **24 (7.3%, 5–11)** | **277 (84%)** | 8.2% (6–12) | 10% (7–14) |

On judged17's mix of kinds the rate is 7.0%. Target picks fell again, to
7% (3–14), and three of their seven misses are one cause, Evercoat
Ursine's hideaway (below). 16 of the 24 misses are shared with the pin.
Two new issues: #7183 (activations that only cost: Hourglass of the Lost
at X = 0, a Glass-Cast Heart token into the bot's own Marauding Raptor)
and #7184 (land searches that ignore the entry cost and the colour
needed). The other misses are windows on #7147, #7148, #7149, #7150,
#6765, #6719, #6770, #7141 and #6763, and five single windows on #3615.

**In the suite.** 69 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 24 misses, with
the bot's move as a reject (20 have a `known-misses.txt` line; the three
hideaway windows pass with the fix below, and the Greaves window does not
reproduce), the 37 windows only the pin misses, and one agreement per
kind. The whole suite is 1302 positions: today's heuristic passes 1134
and the pin 505.

### A hideaway hides its best free play (#7147)

`Config.PriceHideawayPicks` (`hideaway_pick.go`) prices a hideaway's
face-down exile as the free play the hidden card becomes: a nonland card
at what it resolves into plus `SpellPerMana` per mana saved, a land at
the take floor. Off, as the arena's `heuristic-hideawaysearch`, the pick
keeps the library tutor price (`searchValue`), which hid a Mountain over
Kalonian Hydra (`judged-61e186dc-1686-s0`), Woe Strider over Rolling
Hamsphere (`judged-e19d2389-1857-s3`) and Jacked Rabbit over Kalonian
Hydra (`judged-3e45ec18-681-s0`). All three pass, and no other suite
position changes. The prompt declares no destination, so the rule keys on
`effects.Hideaway`'s question, and `TestHeuristicHidesTheSpellNotTheLand`
(aiseat) drives a real hideaway to pin it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-hideawaysearch`, the BLC and DSC precon tables (every arena deck with a hideaway card) | 158500–158523 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; pairs 1 / 0 / 47 split |
| `boteval strength --tables precon` against the pin, with the change | 158600–158603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 split |
| the same deals on develop | 158600–158603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: a hideaway resolves a few times
a game at most, and the hidden card is played only when its condition is
met. The change is kept because it removes a clearly wrong decision with
no regression in the suite or the games.

## Judged positions, judged21 (#3615, S75)

judged20's method on develop `a27a19a08` (roll-ups 24 and 25). 240
all-heuristic four-seat games on 20 new lineups shaped like judged20's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(175000)` and checked against every lineup listed on #3615.
Table *t* (1–20) played 12 games at seeds 175000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face, name included).
0 stalls, 0 draws, median game 12 rounds.

The sample is judged20's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2 cast,
2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop.
That is 330 windows, 294 from seats that lost. Ten blind passes judged the
sheets, two tables each. The 43 clear windows the bot got wrong were
re-derived by a second review with the bot's move shown: 27 kept, 10
arguable, 6 where the judge was wrong (three of them read two moves the
mana pays for both as either/or). That leaves 27 misses. `suite run`
reproduced the in-game pick on 328 of the 330 windows; the two it does not
(an Esper Sentinel payment and a Lightning Greaves equip) are not misses.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged20 misses | judged19 misses | judged18 misses |
|---|---:|---|---:|---|---:|---:|---:|
| cast | 40 (13, 0) | 34 (85%, 71–93) | 6 (15%) | 27 (68%) | 12% | 10% | 12% |
| activate | 60 (18, 3) | 55 (92%, 82–96) | 5 (8%) | 51 (85%) | 12% | 13% | 3% |
| target | 100 (22, 10) | 92 (92%, 85–96) | 8 (8%) | 85 (85%) | 7% | 12% | 15% |
| block | 40 (7, 4) | 38 (95%, 83–99) | 2 (5%) | 34 (85%) | 5% | 2% | 5% |
| attack | 40 (11, 3) | 36 (90%, 77–96) | 4 (10%) | 32 (80%) | 2% | 0% | 5% |
| pass / hold | 20 (5, 0) | 19 (95%, 76–99) | 1 (5%) | 17 (85%) | 0% | 5% | 10% |
| choice | 20 (6, 4) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 5% | 0% | 20% |
| land | 10 (0, 0) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) | 10% | 10% | 10% |
| **all** | **330 (82, 24)** | **303 (92%, 88–94)** | **27 (8.2%, 6–12)** | **272 (82%)** | 7.3% (5–11) | 8.2% (6–12) | 10% (7–14) |

On judged17's mix of kinds the rate is 8.3%. Five rounds in a row now sit
between 7% and 10%. Attacks rose to 4 of 40 (two of them mana creatures
sent for a point of damage, #7191, and one a missed commander-damage kill)
and casts to 6 of 40; targets held at 8%. The blind passes called fewer
windows arguable (82, against 151 in judged20), so more windows reached
the second review. 24 of the 27 misses are shared with the pin. Two new
issues: #7190 (Winter, Cynical Opportunist's delirium picks, fixed below)
and #7191 (mana creatures attacking for 1). The other misses are windows
on #6724, #7149, #7150, #7140, #6719, #7099, #6767, #7184 and #7148, and
six single windows on #3615.

**In the suite.** 69 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 27 misses, with
the bot's move as a reject (25 have a `known-misses.txt` line; the two
Winter windows pass with the fix below), the 34 windows only the pin
misses, and one agreement per kind. The whole suite is 1371 positions:
today's heuristic passes 1178 and the pin 516.

### Winter's delirium picks (#7190)

`Config.PriceExilePuts` (`exile_put.go`) prices both of Winter, Cynical
Opportunist's end-step picks by the permanent they put: the exile pick as
the best permanent among the named cards less 0.05 for each card exiled,
and the put, whose prompt now declares the battlefield, at the take floor
plus `cardValue`, with a 0/0 that has an {X} cost at the floor. Off, as the
arena's `heuristic-exileputflat`, the exile is a graveyard take that sums
every named card, which exiled a nine-card graveyard where three cards held
the same Nightmare Shepherd (`judged-b68c3f9c-1039-s1`), and the put keeps
choose_cards' flat price, which put Walking Ballista as a 0/0 over
Demolisher Spawn (`judged-74c8f391-1827-s2`). Both pass, and no other
suite position changes. `TestHeuristicWinterExilesLittleAndPutsTheBestPermanent`
(aiseat) drives the real card and pins the exile question's wording.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-exileputflat`, each policy holding dsc-death-toll (Winter) and dsc-jump-scare, rotated | 178000–178015, 178100–178115, 178200–178215, 178300–178315 | 64 | 42 / 22, 65.6% (53.4–76.1), Elo +112; with Winter, 35 wins on, 12 off |
| `boteval strength --tables precon` against the pin, with the change | 178600–178603 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58; pairs 6 / 2 / 16 split |
| the same deals without it (`feat/bot-r11-judged20-1`) | 178600–178603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; 46 games identical, one DSC game the same winner a turn sooner, one DSC game flipped to the pin |

The head to head beats noise: Winter's delirium triggers at every end
step of a seat holding a four-type graveyard, so the whole-graveyard
exile cost the off seats their graveyard each turn. Against the pin the
change moves only DSC-table games, one each way in winner or turn.

## Judged positions, judged22 (#3615, S75)

judged21's method on develop `26468e061` (roll-up 26) plus the queued
`feat/bot-r11-judged21-1` (Winter's picks and judged20's hideaway). 240
all-heuristic four-seat games on 20 new lineups shaped like judged21's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(195000)` and checked against every lineup listed on #3615.
Table *t* (1–20) played 12 games at seeds 195000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face, name included).
0 stalls, 0 draws, median game 11 rounds.

The sample is judged21's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2 cast,
2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop
(each table sampled with `random.Random(195022 + t)`). That is 330
windows, 293 from seats that lost. Twenty blind passes judged the sheets,
one table each. The 35 clear windows the bot got wrong were re-derived by
a second review with the bot's move shown: 27 kept, 6 arguable, 2 where
the judge was wrong (a {0} equip that can move again, and a Temple Bell
still usable at the end step). That leaves 27 misses. `suite run`
reproduced the in-game pick on all 330 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged21 misses | judged20 misses | judged19 misses |
|---|---:|---|---:|---|---:|---:|---:|
| cast | 40 (17, 1) | 37 (92%, 80–97) | 3 (8%) | 33 (82%) | 15% | 12% | 10% |
| activate | 60 (18, 3) | 47 (78%, 66–87) | 13 (22%) | 41 (68%) | 8% | 12% | 13% |
| target | 100 (39, 4) | 92 (92%, 85–96) | 8 (8%) | 84 (84%) | 8% | 7% | 12% |
| block | 40 (13, 8) | 40 (100%, 91–100) | 0 (0%) | 38 (95%) | 5% | 5% | 2% |
| attack | 40 (24, 0) | 38 (95%, 83–99) | 2 (5%) | 33 (82%) | 10% | 2% | 0% |
| pass / hold | 20 (8, 1) | 19 (95%, 76–99) | 1 (5%) | 18 (90%) | 5% | 0% | 5% |
| choice | 20 (2, 6) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 5% | 0% |
| land | 10 (2, 0) | 10 (100%, 72–100) | 0 (0%) | 10 (100%) | 10% | 10% | 10% |
| **all** | **330 (123, 23)** | **303 (92%, 88–94)** | **27 (8.2%, 6–12)** | **275 (83%)** | 8.2% (6–12) | 7.3% (5–11) | 8.2% (6–12) |

On judged17's mix of kinds the rate is 6.7%. On the round's own mix, six
rounds in a row now sit between 7% and 10%. Activations rose to 13 of 60 (22%,
13–34): three mana rocks sacrificed for a card while the hand needs their
mana (#7149, a fix queued), two Skullclamp draws left unused (#7146), and
three instant-speed activations spent in the bot's own main phase (#7217,
new). Blocks, choices and land drops had no miss. 25 of the 27 misses are
shared with the pin. Two new issues: #7216 (token-copy picks, fixed below)
and #7217. The other misses are windows on #7149, #6764, #7146, #7184,
#6665, #6699, #6700, #6719, #6770, #7099 and #7183, and five single
windows on #3615.

**In the suite.** 65 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 27 misses, with
the bot's move as a reject (26 have a `known-misses.txt` line; the Satya
window passes with the fix below), the 30 windows only the pin misses, and
one agreement per kind. The whole suite is 1436 positions: today's
heuristic passes 1220 and the pin 526.

### Token-copy picks (#7216)

`Config.PriceTokenCopyPicks` (`copy_pick.go`) prices a trigger's pick
among the bot's own permanents for a token copy by the copies it makes:
each candidate's board value as an untapped body without its counters,
twice for "or two if it's a" one of its subtypes, as a tiebreak under
`OwnPermanentTarget`. A copy of a legendary permanent adds nothing (the
legend rule). Off, as the arena's `heuristic-copypickflat`, every
candidate keeps the flat price and the first offer wins: Satya copied
Ledger Shredder over Wurmcoil Engine at 4 life
(`judged-727b229f-1458-s3`). With it that window passes, and so do three
earlier known misses: judged21's Hazel Treasure over a Squirrel
(`judged-b8c63973-1844-s3`), and judged18's Hazel Insect over a Beast
(`judged-0246f065-846-s0`) and Satya copy of Overclocked Electromancer
(`judged-b18bb6c1-2024-s2`). judged18's Echoing Assault window
(`judged-b75645cb-1126-s0`) still misses: it no longer copies the
legendary Bello but takes Echoing Assault over Alchemist's Talent. No
other position changes. `copy_pick_test.go` pins the Satya and Hazel
windows with the switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-copypickflat`, decks m3c-creative-energy (Satya) and blc-squirreled-away (Hazel) at alternate chairs, both seatings, rotated | 198000–198031 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 4 / 3 / 25 split |
| `boteval strength --tables precon` against the pin, with the change | 198600–198603 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 9 / 2 / 13 split |
| the same deals without it (`--current heuristic-copypickflat`) | 198600–198603 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; 45 games identical, one M3C game flipped to today's, two end a turn later with the same winner |

The games cannot tell the fix from noise: a token-copy pick comes up a few
times a game on two decks. The fix is kept because it removes a clearly
wrong decision with no regression in the suite or the games.

## Judged positions, judged23 (#3615, S75)

judged22's method on develop `38a03a4e0` (roll-up 29) plus the queued
`feat/bot-r11-judged22-1` (with judged20's and judged21's branches under
it). 240 all-heuristic four-seat games on 20 new lineups shaped like
judged22's (ten of two curated or wide decks and two precons from
different sets, five of three and one, five of one and three), drawn with
Python's `random.Random(230000)` and checked against every lineup listed
on #3615. Table *t* (1–20) played 12 games at seeds 230000 + 100·*t* +
*g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60,
escalated decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face). 0 stalls, 0
draws, median game 12 rounds.

The sample is judged22's, with one difference: the ×3 weight meant for
rounds 4–10 was applied to the view's `turn.number` read as a turn count,
so it went to windows in rounds 13 and later instead (the sampler's bug,
found after judging). Every other rule held: windows with two or more
distinct non-mana moves and no two moves sharing a label, ×4 for a seat
that lost and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land
drop (each table sampled with `random.Random(230022 + t)`). That is 330
windows, 286 from seats that lost. Twenty blind passes judged the sheets,
one table each. The 49 clear windows the bot got wrong were re-derived by
a second review with the bot's move shown: 35 kept, 11 arguable, 3 where
the judge was wrong. Two more kept windows are not misses either: the
decision log shows the bot used the free activation the judge wanted
(Steel Overseer, Teferi, Master of Time's +1) later the same turn, in the
end step. That leaves 33 misses. `suite run` reproduced the in-game pick
on 329 of the 330 windows; the one it does not
(`judged-a4ad57e1-2425-s1`) is not a miss.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged22 misses | judged21 misses | judged20 misses | judged19 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (17, 4) | 39 (98%, 87–100) | 1 (2%) | 34 (85%) | 8% | 15% | 12% | 10% |
| activate | 60 (13, 14) | 58 (97%, 89–99) | 2 (3%) | 55 (92%) | 22% | 8% | 12% | 13% |
| target | 100 (30, 8) | 80 (80%, 71–87) | 20 (20%) | 71 (71%) | 8% | 8% | 7% | 12% |
| block | 40 (17, 1) | 36 (90%, 77–96) | 4 (10%) | 40 (100%) | 0% | 5% | 5% | 2% |
| attack | 40 (18, 0) | 36 (90%, 77–96) | 4 (10%) | 33 (82%) | 5% | 10% | 2% | 0% |
| pass / hold | 20 (2, 8) | 19 (95%, 76–99) | 1 (5%) | 18 (90%) | 5% | 5% | 0% | 5% |
| choice | 20 (6, 6) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 0% | 5% | 0% |
| land | 10 (1, 0) | 9 (90%, 60–98) | 1 (10%) | 7 (70%) | 0% | 10% | 10% | 10% |
| **all** | **330 (104, 41)** | **297 (90%, 86–93)** | **33 (10.0%, 7–14)** | **276 (84%)** | 8.2% (6–12) | 8.2% (6–12) | 7.3% (5–11) | 8.2% (6–12) |

The arguable count holds the 88 windows the blind passes called arguable
and the 16 clear ones the review set aside. The overall rate, 10.0%
(7–14), is inside the last four rounds' intervals, though at the top of
them; the late-round weighting above may account for part of it. Target
picks are the outlier this round: 20 of 100 (20%, 13–29), against 7–12%
in judged19–22. Six of the twenty are graveyard returns priced by
`cardValue` alone (#6699: Meren of Clan Nel Toth and Metamorphosis
Fanatic over a lethal Gray Merchant of Asphodel, Amphin Mutineer left in
the graveyard with Danitha at 28 power, Rot Farm), three are land-or-card
choices (#6764), two land searches (#7184) and two discards (#7177).
Activations fell back to 2 of 60. Blocks rose to 4 of 40, and the pin
got all four right: three of them are #7235 (new): two free blocks
today's heuristic skips and one block by the creature that gains
nothing. 27 of the 33 misses are shared with the pin. One new
issue: #7235. The other misses are windows on #6699, #6764, #6765,
#7147, #7177, #7184 and #7216, and thirteen single windows on #3615.

**In the suite.** 68 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 33 misses, with
the bot's move as a reject (32 have a `known-misses.txt` line; the
Gearhulk window passes with the fix below), the 27 windows only the pin
misses, and one agreement per kind. judged19's
`judged-83f8642e-725-s0` (Evercoat Ursine's hideaway) passes on this base
since judged20's hideaway pricing, so its line leaves
`known-misses.txt`. On develop `01fb93709` (roll-up 30) three earlier
Commander's Sphere known misses (#7149, judged20–22) pass too and leave
it. The whole suite is 1582 positions: today's heuristic passes 1323 and
the pin 552.

### Destroy another target (#6699)

`Config.DestroyAnotherOnly` (`destroy_targets.go`) reads a trigger's or
row's `destroy another target …` as a destroy and nothing else, so
`PriceDestroyIndestructible` (#6699) drops an opposing indestructible
pick from it as it does from `destroy target …`. Off, as the arena's
`heuristic-destroyanotherflat`, Noxious Gearhulk's enters trigger went to
Heliod, Sun-Crowned (`judged-f94b2687-1558-s3`), which it cannot destroy:
no creature left and no life gained, with Archangel of Thune on the same
board. With it that window passes, and no other position changes.
`destroy_another_test.go` pins the window and the label reading with the
switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-destroyanotherflat`, decks golgari-reanimator (Noxious Gearhulk) and mono-white-weenie (Heliod, Sun-Crowned) at alternate chairs, both seatings, rotated | 238000–238015, 238100–238115, 238200–238215, 238300–238315 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0; pairs 0 / 0 / 64 split |
| `boteval strength --tables precon` against the pin, with the change | 238600–238603 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; pairs 6 / 4 / 14 split |
| the same deals without it (`--current heuristic-destroyanotherflat`) | 238600–238603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: Gearhulk is in one arena deck,
its trigger resolves once or twice a game, and only an indestructible
creature on the other side changes its pick. Every head-to-head deal was
won by the same deck in both seatings. The change is kept because it
removes a clearly wrong decision with no regression in the suite or the
games.

## Judged positions, judged24 (#3615, S75)

judged23's method on develop `6d270a474` (roll-up 31) plus the queued
`feat/bot-r11-judged22-1` and `feat/bot-r11-judged23-1`. 240
all-heuristic four-seat games on 20 new lineups shaped like judged23's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(240000)` and checked against every lineup listed on
#3615. Table *t* (1–20) played 12 games at seeds 240000 + 100·*t* +
*g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60,
escalated decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face). 0 stalls, 0
draws.

The sample is judged22's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10 (the view's `turn.number` read as the round, which fixes
judged23's sampler bug), ×1.5 for three or more non-mana moves, at most
one window per game and kind, and a quota per table of 5 target, 3
activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd
tables, 1 land drop (each table sampled with `random.Random(240022 +
t)`). That is 330 windows, 300 from seats that lost. Ten blind passes
judged the sheets, two tables each. A first pass ran on sheets that had
lost most cards' oracle text (an art-series row in the dump shadowed the
real card); those verdicts were thrown away and every sheet was judged
again on corrected sheets. The 37 clear windows the bot got wrong were
re-derived by a second review with the bot's move shown and the log of
the rest of the turn: 26 kept, 5 arguable, 6 where the judge was wrong
(four of them because the bot made the same play a moment later: the
Aftermath Analyst sacrifice after combat, two land drops after the
commander, the Cemetery Reaper Zombie before Coercive Recruiter). `suite
run` reproduced the in-game pick on all 330 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged23 misses | judged22 misses | judged21 misses | judged20 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (25, 0) | 36 (90%, 77–96) | 4 (10%) | 27 (68%) | 2% | 8% | 15% | 12% |
| activate | 60 (25, 6) | 57 (95%, 86–98) | 3 (5%) | 48 (80%) | 3% | 22% | 8% | 12% |
| target | 100 (41, 6) | 87 (87%, 79–92) | 13 (13%) | 76 (76%) | 20% | 8% | 8% | 7% |
| block | 40 (16, 6) | 37 (92%, 80–97) | 3 (8%) | 34 (85%) | 10% | 0% | 5% | 5% |
| attack | 40 (22, 2) | 39 (98%, 87–100) | 1 (2%) | 31 (78%) | 10% | 5% | 10% | 2% |
| pass / hold | 20 (8, 0) | 19 (95%, 76–99) | 1 (5%) | 14 (70%) | 5% | 5% | 5% | 0% |
| choice | 20 (3, 4) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 0% | 0% | 5% |
| land | 10 (6, 0) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) | 10% | 0% | 10% | 10% |
| **all** | **330 (146, 24)** | **304 (92%, 89–95)** | **26 (7.9%, 5–11)** | **256 (78%)** | 10.0% (7–14) | 8.2% (6–12) | 8.2% (6–12) | 7.3% (5–11) |

The arguable count holds the 135 windows the blind passes called
arguable and the 11 clear ones the review set aside; the judges called
more windows arguable than in judged23 (88). The overall rate, 7.9%
(5–11), is back in the band of judged19–22 and inside judged23's
interval: six rounds in a row now sit between 7% and 10%. Target picks
fell from judged23's 20% to 13% (8–21). Of the 13, three are discards
that ignore a card's graveyard value or castability (#7242, new: Deep
Analysis's flashback, Bloodghast, Anguished Unmaking at 1 life), three
are Kynaios and Tiro or Hakbal land offers taken at 7 to 15 lands
(#6764, waiting on the owner's decision), two are land searches (#7184:
Plains over the only green source, Command Tower over the Urza's Mine
that completes Tron), and one is a sacrifice pick (#7241, new, fixed
below). 23 of the 26 misses are shared with the pin. The pin agrees on
78% of windows (judged23 84%), so today's lead is 48 windows. The other
misses are windows on #6764 (Dire Fleet Daredevil), #6765, #7139, #7141,
#7147, #7149 and #7150, and eight single windows on #3615.

**In the suite.** 56 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 26 misses, with
the bot's move as a reject, the 22 windows only the pin misses, and one
agreement per kind. judged22's `judged-388767fd-157-s0` passes since
acts3-1 (roll-up 31), so its line leaves `known-misses.txt`. The whole
suite is 1638 positions: on the base, today's heuristic passes 1358 and
the pin 563.

### Sacrifice picks keep the death payoffs (#7241)

`Config.SacrificePickPayoffs` (`sacrifice_pick.go`) credits a sacrifice
the bot chooses among its own creatures (an edict's pick, a
sacrifice_choice) with `DeathPayoff` for each `death_payoff` row it keeps
on its battlefield, per creature sacrificed, as `sacrificeCost` already
does for a sacrifice paid as a cost. Off, as the arena's
`heuristic-sacpickflat`, the bot's own Fleshbag Marauder took Vindictive
Vampire (2/3, "whenever another creature you control dies") over the
spent 3/1 Marauder (`judged-03cd5e05-1125-s3`). With it that window
passes, and no other position changes: 1359 of 1638.
`TestASacrificePickKeepsTheDeathPayoff` pins both pick paths with the
switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sacpickflat`, decks mono-black-aristocrats, orzhov-aristocrats, mardu-vampires and golgari-reanimator, both seatings, rotated | 243000–243023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables curated` against the pin, with the change | 243600–243603 | 24 | 15 / 9, 62.5% (42.7–78.8), Elo +89; pairs 4 / 1 / 7 split |
| the same deals without it (`--current heuristic-sacpickflat`) | 243600–243603 | 24 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: an edict over the bot's own
board comes up a few times a game on the aristocrats decks, and every
head-to-head deal was won by the same deck in both seatings. The change
is kept because it removes a clearly wrong decision with no regression in
the suite or the games.

### Keep picks and an engine's sacrifice (#7401)

`Config.SacrificeKeepsEngines` (`sacrifice_engine.go`) fixes two picks
from #3615 judged37, both reviewed a second time. Promise of Loyalty asks
"choose a creature you control to keep; you sacrifice the rest" as a
one-of-N own_permanents pick, which `ownPermanentsValue` priced as a
give-up: the bot kept a 1/1 Bird token and sacrificed Emeria Angel
(`judged-38b22dfb-1723-s1`, seed 975507, T5). A question carrying
`KeepPickMarker` is now priced by the candidates it does not name. The
Eldest Reborn's chapter I priced Stridehangar Automaton at its 1/4 body
and took it over the 2/2 Thopter it pumps (`judged-cda17709-1743-s2`,
seed 975605, T6); a sacrifice of the bot's own permanent now also costs
`engineLoss`: what its declared anthems give the creatures that stay,
what its landfall rows pay over the lands it expects, and its declared
yield. Off, as the arena's `heuristic-sacengineflat`, both picks are as
before. `TestAKeepPickKeepsEmeriaAngel` and
`TestASacrificeKeepsTheAnthemOverItsThopter` pin both with the switch on
and off; `TestPromiseOfLoyaltyQuestionCarriesTheKeepMarker` (`aiseat/`)
resolves the real card and fails if its question loses the marker. The
two judged positions were frozen from a bot that had already chosen, so
they are pinned by the unit tests rather than the suite.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sacengineflat`: blc-family-matters, mono-blue-artifacts, mono-white-weenie, orzhov-aristocrats; mono-black-aristocrats, blc-peace-offering, dsc-death-toll, group-hug; both seatings, rotated | 7401000–7401015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables curated` against the pin, with the change | 7401500–7401507 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; pairs 9 / 1 / 14 split |
| the same deals without it (`--current heuristic-sacengineflat`) | 7401500–7401507 | 48 | identical: every game the same winner on the same turn |
| strength suite | | | 1396 of 1733 judged, every other area full, on the branch and on develop `3ded33523`, position by position; no new miss |

The games cannot tell the fix from noise: a keep pick or an edict with an
engine beside a token is rare, and every head-to-head deal was won by the
same deck in both seatings. The change is kept because it removes two
clearly wrong decisions with no regression in the suite or the games.

### A Treasure is not leftover mana (#7244)

`Config.LeftoverKeepsTreasures` (`leftover_treasure.go`) keeps a move out
of the leftover window when its mana is more than the bot's untapped
repeatable sources make (the source a row taps left out). Paying it
would crack a Treasure, a Gold or a Lotus Petal, which keeps to the next
turn. Such a move keeps the normal threshold. Off, as the arena's
`heuristic-leftovertreasures`, the bot activated Tocasia's Dig Site
({3}, {T}: surveil 1) in the end step before its turn with every other
land tapped, and cracked three Treasures for the surveil
(`judged-8537368e-2470-s1`). With it that window passes, and no other
position changes: 1360 of 1638. `TestLeftoverManaKeepsTheTreasures`
pins the window with the switch on and off. Its guard holds too: with
the lands untapped, the surveil is leftover again.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-leftovertreasures`, decks lcc-ahoy-mateys, otc-grand-larceny, mono-red-aggro and mkc-blame-game, both seatings, rotated | 244000–244023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables curated` against the pin, with the change | 244600–244603 | 24 | 13 / 11, 54.2% (35.1–72.1), Elo +29; pairs 2 / 1 / 9 split |
| the same deals without it (`--current heuristic-leftovertreasures`) | 244600–244603 | 24 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise. A leftover activation that has
to crack a Treasure is rare: every head-to-head deal was won by the same
deck in both seatings. The change is kept because it removes a clearly
wrong decision with no regression in the suite or the games.

## Judged positions, judged26 (#3615, S75)

judged24's method on develop `4c0cc390d` (roll-up 33) plus the queued
`feat/bot-r11-judged23-1`, `feat/bot-r11-judged24-1` and
`feat/bot-r11-judged24-2`. 240 all-heuristic four-seat games on 20 new
lineups shaped like judged24's (ten of two curated or wide decks and two
precons from different sets, five of three and one, five of one and
three), drawn with Python's `random.Random(260000)` and checked against
every lineup listed on #3615. Table *t* (1–20) played 12 games at seeds
260000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace
0`, turn budget 60, escalated decision logs, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
to their front face and its art-series rows dropped). These seeds miss
judged24's (240000 + …) and judged25's (262000 + 100·*t* + …, *t* ≥ 1).
0 stalls, 0 draws, median game 12 rounds.

The sample is judged24's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10 (the view's `turn.number`), ×1.5 for three or more non-mana
moves, at most one window per game and kind, and a quota per table of 5
target, 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice
and, on odd tables, 1 land drop (each table sampled with
`random.Random(260022 + t)`). That is 330 windows, 293 from seats that
lost. Target windows are the bot's own pick prompts (a target, a search,
a reveal, a discard, a sacrifice); choice windows are the other prompts
(a may, a mode, a pay-unless), with trigger orders and commander returns
left out. Ten blind passes judged the sheets, two tables each. A sheet
is the board, the hand, graveyards, the stack, the pending choice,
commander damage, the last 30 log lines, the oracle text of every card
in view and the moves without mana taps. The 32 clear windows the bot
got wrong were re-derived by a second review with the bot's move shown
and the log of the rest of the turn: 22 kept, 6 arguable, 4 where the
judge was wrong (two because the bot made the same play a moment later:
Prismatic Vista after Birds of Paradise, and a Mind Stone draw that
found the Purphoros trigger that won the turn). `suite run` reproduced
the in-game pick on 328 of the 330 windows. The two it does not
(`judged-d8c5f62a-1042-s1`, `judged-8094ff85-2010-s1`) are not misses.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged24 misses | judged23 misses | judged22 misses | judged21 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (12, 2) | 34 (85%, 71–93) | 6 (15%) | 31 (78%) | 10% | 2% | 8% | 15% |
| activate | 60 (11, 6) | 54 (90%, 80–95) | 6 (10%) | 45 (75%) | 5% | 3% | 22% | 8% |
| target | 100 (32, 16) | 95 (95%, 89–98) | 5 (5%) | 80 (80%) | 13% | 20% | 8% | 8% |
| block | 40 (15, 7) | 38 (95%, 83–99) | 2 (5%) | 35 (88%) | 8% | 10% | 0% | 5% |
| attack | 40 (22, 0) | 39 (98%, 87–100) | 1 (2%) | 27 (68%) | 2% | 10% | 5% | 10% |
| pass / hold | 20 (6, 1) | 18 (90%, 70–97) | 2 (10%) | 12 (60%) | 5% | 5% | 5% | 5% |
| choice | 20 (5, 3) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) | 0% | 0% | 0% | 0% |
| land | 10 (2, 0) | 10 (100%, 72–100) | 0 (0%) | 8 (80%) | 10% | 10% | 0% | 10% |
| **all** | **330 (105, 35)** | **308 (93%, 90–96)** | **22 (6.7%, 4–10)** | **258 (78%)** | 7.9% (5–11) | 10.0% (7–14) | 8.2% (6–12) | 8.2% (6–12) |

The arguable count holds the 99 windows the blind passes called
arguable and the 6 clear ones the review set aside. The overall rate,
6.7% (4–10), is the lowest judged rate so far, but its interval
overlaps every round's since judged20, so it cannot be told from them. Target picks fell again
(13% to 5%). Cast and activate are the highest kinds (15% and 10%, both
inside earlier rounds' ranges). 21 of the 22 misses are shared with the
pin, which agrees on 78% of windows (judged24 78%), so today's lead is 50
windows. Two misses are new classes, fixed below: #7264 (a payment that
sacrifices its own target) and #7265 (a spare-rock test that caps the
hand's want). The other misses are windows on #6655, #6699, #6700,
#6719 (2), #6765, #6770, #7040, #7139, #7146, #7150 (2) and #7253, and
seven single windows on #3615.

**In the suite.** 62 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 22 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 32 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1700 positions: on the base,
today's heuristic passes 1405 and the pin 572.

### A payment does not sacrifice its own target (#7264)

`Config.PaymentKeepsTarget` (`payment_target.go`) prices below the pass a
cast or activation whose every target is the bot's own creature that
makes mana by sacrificing itself (an Eldrazi Spawn), when only those
targets can pay its mana. It also charges a payment that must crack such
a creature for that creature: its sacrifice loss, or the cards a
Skullclamp of the bot's would draw from it, whichever is more. Off, as
the arena's `heuristic-paysfromtarget`, the bot equipped Skullclamp
({1}) to its only Eldrazi Spawn with every land tapped
(`judged-b1a7f030-1590-s2`). It paid by sacrificing the Spawn, and the
equip was countered for want of a target. With the target check alone it
equipped Omo, Queen of Vesuva instead, still cracking the Spawn, at
+0.90. With both checks it passes, and that window leaves
`known-misses.txt`; no other position changes: 1406 of 1700. `TestAPaymentDoesNotSacrificeItsTarget`
pins the window with the switch on and off, and its guard: with a land
untapped, the clamp goes onto the Spawn for the draws.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-paysfromtarget`, two tables of Skullclamp and Eldrazi Spawn precons (m3c-eldrazi-incursion, m3c-tricky-terrain, m3c-graveyard-overdrive, m3c-creative-energy; dsc-death-toll, dsc-endless-punishment, blc-animated-army, lcc-veloci-ramp-tor), both seatings, rotated | 266000–266011, 266100–266111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables curated` against the pin, with the change | 266600–266603 | 24 | 13 / 11, 54.2% (35.1–72.1), Elo +29; pairs 3 / 2 / 7 split |
| the same deals without it (`--current heuristic-paysfromtarget`) | 266600–266603 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 2 / 2 / 8 split; 23 of 24 games the same winner on the same turn |

The games cannot tell the fix from noise. A move paid only by
sacrificing its own target is rare, and every head-to-head deal was won
by the same deck in both seatings. The change is kept because it removes
a clearly wrong decision with no regression in the suite or the games.

### A spare rock counts the hand's dearest card (#7265)

`Config.SpareRockFullWant` (`spare_rock_want.go`) has `spareManaSource`
(#5085) read the dearest card in the bot's hand or command zone at its
full cost, its commander tax included, instead of `manaWant`, which caps
that cost at `RampWantCap` (7). Off, as the arena's
`heuristic-sparerockcapped`, the bot had seven lands, a tapped
Commander's Sphere and Zacama, Primal Calamity (9) in hand, and it
cashed the Sphere in for a card (`judged-ee83a4e5-1404-s2`): seven lands
covered the capped want, so the Sphere was spare. With it that window
passes, and so do two earlier #7149 windows held up by an 11-mana
Worldspine Wurm (`judged-0f65ed8f-500-s0`, a Mind Stone draw, and
`judged-317cc054-1037-s0`, a Sphere draw). All three leave
`known-misses.txt`, and no other position changes: 1409 of 1700.
`TestASpareRockCountsTheDearestCard` pins the window with the switch on
and off, and its guard: with Zacama gone and Pantlaza's tax cleared, the
Sphere is spare again.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sparerockcapped`, two tables of decks with mana rocks and big spells (lcc-veloci-ramp-tor, dsc-death-toll, wubrg-dragons, simic-ramp; dsc-jump-scare, m3c-eldrazi-incursion, atraxa-superfriends, lcc-explorers-of-the-deep), both seatings, rotated | 267000–267011, 267100–267111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 1 / 1 / 22 split |
| `boteval strength --tables curated` against the pin, with the change | 267600–267603 | 24 | 19 / 5, 79.2% (59.5–90.8), Elo +232; pairs 7 / 0 / 5 split |
| the same deals without it (`--current heuristic-sparerockcapped`) | 267600–267603 | 24 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the two deals one policy won
in both seatings split one each way. The change is kept because it
removes a clearly wrong decision, and two more known misses, with no
regression in the suite or the games.

## Judged positions, judged28 (#3615, S75)

judged26's method on `feat/bot-r11-judged26-2` (develop `4c0cc390d`,
roll-up 33, plus the queued judged23-1, judged24-1, judged24-2,
judged26-1 and judged26-2). 240 all-heuristic four-seat games on 20 new
lineups shaped like judged26's (ten of two curated or wide decks and two
precons from different sets, five of three and one, five of one and
three), drawn with Python's `random.Random(370000)` and checked against
the 235 lineups listed on #3615 and #6980. Table *t* (1–20) played 12
games at seeds 370000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep
--block-grace 0`, turn budget 60, escalated decision logs, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
to their front face and its art-series rows dropped). No earlier judged
round, nor judged27 (285000 + …) or trigaudit5 (280000 + … and
290000 + …), used these seeds. 0 stalls, 0 draws.

The sample is judged26's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(370022 + t)`). That is
330 windows, 290 from seats that lost. Ten blind passes judged the
sheets, two tables each (judged26's sheet). Two second reviews
re-derived the 31 clear windows the bot got wrong, with its move shown
and the log of the rest of the turn: 21 kept, 6 arguable, 4 where the
judge was wrong (two of them because the bot made the judge's play a
moment later: Reveillark sacrificed and an Eldrazi Spawn sacrificed once
the stack resolved). For a kept miss the accepted moves are the judge's
and the reviewer's together. `suite run` reproduced the in-game pick on
all 319 windows it accepts; the other 11 accept every non-mana move.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged27 misses | judged26 misses | judged24 misses | judged23 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (28, 0) | 36 (90%, 77–96) | 4 (10%) | 25 (62%) | 2% | 15% | 10% | 2% |
| activate | 60 (28, 1) | 57 (95%, 86–98) | 3 (5%) | 51 (85%) | 15% | 10% | 5% | 3% |
| target | 100 (52, 5) | 94 (94%, 88–97) | 6 (6%) | 77 (77%) | 16% | 5% | 13% | 20% |
| block | 40 (14, 1) | 38 (95%, 83–99) | 2 (5%) | 33 (82%) | 12% | 5% | 8% | 10% |
| attack | 40 (24, 0) | 36 (90%, 77–96) | 4 (10%) | 31 (78%) | 5% | 2% | 2% | 10% |
| pass / hold | 20 (5, 2) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 10% | 5% | 5% |
| choice | 20 (11, 2) | 18 (90%, 70–97) | 2 (10%) | 17 (85%) | 0% | 0% | 0% | 0% |
| land | 10 (9, 0) | 10 (100%, 72–100) | 0 (0%) | 7 (70%) | 10% | 0% | 10% | 10% |
| **all** | **330 (171, 11)** | **309 (94%, 90–96)** | **21 (6.4%, 4–10)** | **259 (78%)** | 10.3% (7–14) | 6.7% (4–10) | 7.9% (5–11) | 10.0% (7–14) |

The arguable count holds the 165 windows the blind passes called
arguable and the 6 clear ones the review set aside. The overall rate,
6.4% (4–10), is judged26's within noise, and its interval overlaps every
round's since judged20, judged27's 10.3% (7–14) included. Attack (10%)
and cast (10%) are the highest kinds. The pin agrees on 78% of windows,
so today's lead is 50 windows; 20 of the 21 misses are shared with the
pin. One miss class is new, #7284 (two attack windows, one fixed below).
The other misses are windows on #6719, #6765, #7146, #7147 (2) and
#7150 (2), and twelve single windows on #3615: Conduit of Worlds' cast
that locked out The Eldest Reborn, a commander chump at 18 life, Thought
Monitor before Chief of the Foundry, a land drop played over Lord
Windgrace's +2 discard at 9 life, an Island played before Growth Spiral,
no Olivia block to trade with Syr Konrad, Agitator Ant's counters on
Stella Lee over a 7/7 flying Shark, a surveil that kept every card with
an empty creature graveyard, a Plains discarded over a fifth Island,
Yuriko held back from a safe attack at 38 life, Kaust attacking instead
of turning a face-down attacker up, and a suspect aimed at a player
about to die.

**In the suite.** 45 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 21 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 17 clear windows only the pin misses, and one
agreement per kind (land has none: its one clear window is a pin miss).
The whole suite is 1745 positions: on the base, today's heuristic passes
1433 and the pin 580.

### The attack reserve counts summoning-sick blockers (#7284)

`Config.ReserveCountsBlockers` (`attack_reserve.go`) has the attack
reserve, which keeps `AttackReserve` (1) bodies home below
`ReserveLife` (25), count the bot's untapped creatures that can block
(not goaded away, not suspected) rather than only the creatures offered
an attack. Off, as the arena's `heuristic-reservebyattackers`, the bot
at 13 life kept Olivia, Opulent Outlaw home beside the summoning-sick
Kamber and Laurine, with no untapped flyer at the table
(`judged-27c82f68-1139-s0`). With it that window passes, and so does
judged18's `judged-2bb3d6df-1041-s2` (Thundermaw Hellkite kept home
beside two face-down creatures). Both leave `known-misses.txt`, and no
other position changes: 1435 of 1745.
`TestTheAttackReserveCountsSummoningSickBlockers` pins the window with
the switch on and off, and its guard: with Kamber and Laurine tapped,
Olivia is the reserve again.

#7284's second window (`judged-d2b2ab61-871-s1`, Shredder, Shadow Master
alone at 17 life) stays a known miss. Dropping the flat reserve whenever
`AttackKeepsBlockers` prices the crack-back passes it, but sends
Kynaios and Tiro, the bot's only blocker at 8 life, at Lord Windgrace in
judged18's `judged-61af93ae-1230-s3`, so that change was not kept; the
issue asks the owner which way to go.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-reservebyattackers`, two creature tables (otc-most-wanted, dimir-ninjas, boros-voltron, mono-white-weenie; mardu-vampires, selesnya-tokens, mkc-deadly-disguise, gruul-counters), both seatings, rotated | 373000–373011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 1 / 1 / 22 split |
| `boteval strength --tables curated` against the pin, with the change | 373600–373603 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120; pairs 5 / 1 / 6 split |
| the same deals without it (`--current heuristic-reservebyattackers`) | 373600–373603 | 24 | 15 / 9, 62.5% (42.7–78.8), Elo +89; pairs 5 / 2 / 5 split. 21 games are identical, two have the same winner sooner (turns 16 → 12, 15 → 12), and one flips to today's heuristic |

The games cannot tell the fix from noise: the two deals one policy won
in both seatings split one each way. The change is kept because it
removes a clearly wrong decision, and one more known miss, with no
regression in the suite or the games.

### A rock the hand still wants is kept (#7276)

`Config.SpareRockHandNeed` (`spare_rock_hand.go`) asks more of the
spare test in `spareManaSource` (#5085): the bot's other sources must
cover the two dearest cards in hand or the command zone together, and no
mana permanent in hand may be castable in this window. Off, as the
arena's `heuristic-sparerockdearest`, only the dearest card was counted,
and #3615 judged27 found six windows in rounds 4–7 where Mind Stone or
Commander's Sphere was cashed in for a card while the hand still wanted
its mana. With it, three of them pass and leave `known-misses.txt`,
with two earlier windows:
`judged-770c1b56-723-s0` (five lands, three four-drops in hand),
`judged-27e4ee25-938-s2` (Izoni at 6 beside a four-drop),
`judged-d381aa57-1064-s1` (a castable Talisman and Glittering Stockpile)
and, from #7149, `judged-ea9da9bb-1019-s2` (two four-drops next turn)
and `judged-2adbef1a-1361-s2`. `judged-48e4bed4-1210-s3` keeps Mind
Stone but passes instead of casting Thought Vessel, so it stays a miss
for that reason. Two stay misses as they were:
`judged-0625629c-1357-s3`, where seven other sources cover the two
dearest cards (4 + 3) exactly, and `judged-746f15a1-2729-s2`, where the
cost is the instants' mana held this turn, not the hand's want. Suite
1471 → 1476 of 1793, no new miss. `TestARockTheHandStillWantsIsKept`
pins four judged27 windows (no draw with the switch on, the draw off), and
`TestARockIsSpareOnceTheHandIsCovered` the guard: cut the hand to what
the other sources cover and the rock is spare again.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sparerockdearest`, `--tables precon` (a Commander's Sphere in every deck), both seatings, rotated | 376000–376007 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; pairs 3 / 2 / 43 split |
| `boteval strength --tables curated` against the pin, with the change | 376600–376607 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 3 / 3 / 18 split |
| the same deals without it (`--current heuristic-sparerockdearest`) | 376600–376607 | 48 | 22 / 26, 45.8% (32.6–59.7), Elo −29; 46 of 48 games the same winner, two (table 0, seeds 376601 and 376602, first seating) flip to today's heuristic with the change |

The games cannot tell the fix from noise. The change is kept because it
removes a clearly wrong decision in four judged27 windows and two
older ones, with no regression in the suite or the games.

### A rock in hand must match the mana it holds back (#7412)

`Config.HandRockMatchesMana` (`spare_rock_hand.go`) narrows #7276's
castable-rock gate: a castable mana rock in hand keeps a rock on the
battlefield from reading as spare only when it makes at least as much
mana a turn, so that casting it first can take the old rock's place.
strength9 (#3615) found the gate starting the one M3C flip toward the
21:00Z code that a single changed decision explains. On seed 560004,
second seating, turn 8, m3c-creative-energy had nine other sources. It
held Dreamstone Hedron's "draw three cards" ({C}{C}{C}) for a castable
Commander's Sphere ({C}) that it priced at −0.20 and never cast. It took
Conversion Apparatus's energy instead and drew a turn late, a land drop
short. Replayed with the switch, against the same 21:00Z code, it draws
three there (+3.10). Today's side then wins the deal on turn 13; without
the switch it lost on turn 14. The new position
`spare-rock-3bc6b83a-1342-s3` (area mana) pins the window.
`TestALesserRockInHandHoldsNoDraw` fails with the switch off. #7276's
four judged27 windows (a Talisman or Thought Vessel against a one-mana
rock) and `TestARockIsSpareOnceTheHandIsCovered` pass unchanged.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-handrockanycast`, precon M3C (the deals strength9 traced), both seatings, rotated | 560000–560023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| the same on new M3C deals | 561000–561023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| head to head against `heuristic-handrockanycast`, `--tables precon` | 562000–562007 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; pairs 0 / 0 / 48 split |
| `boteval strength --tables precon` against the pin (`7f9090ce8b6f`), with the change | 563000–563003 | 48 | 38 / 10, 79.2% (65.7–88.3), Elo +232; pairs 14 / 0 / 10 split |
| the same deals without it (`--current heuristic-handrockanycast`) | 563000–563003 | 48 | 38 / 10; all 48 games the same winner on the same turn |
| strength suite | | | 1587 / 1847 (develop 1586 / 1846, plus the new position); pin 605; no new miss |

All games ran one at a time per process with `GOMAXPROCS=1` (#7387).
The games cannot tell the switch from noise: every deal was won by the
same deck in both seatings. The change is kept because it removes a
clearly wrong hold with no regression in the suite or the games.

## A loyalty ability before a hold: two judged16 positions (#7060, S75)

`Config.FreeBeforeHold` (`free_before_hold.go`, described in
[bot.md](bot.md)) now has strength-suite positions from the windows #7060
names, re-played on develop `2908e671d` (judged16's develop) with
`boteval arena --rotate --lockstep --block-grace 0` and decision logs:

- `free-before-hold-09be7838-1024-s1`: judged16's `65d743b3-1024` (T1,
  seed 81111, turn 28). esper-control holds Archivist of Oghma (+2.18) for
  the end step and passed with Elspeth, Sun's Champion's +1 (+0.90) unused.
- `free-before-hold-da8ca022-794-s1`: judged16's `3bde76d6-794` (T4, seed
  81412, turn 21). orzhov-aristocrats holds four mana up for Utter End and
  passed with Sorin, Lord of Innistrad's +1 (+0.90) unused.

Both pass with the switch and fall back to the hold's pass without it
(`TestLoyaltyAbilityBeforeTheHoldPositions`).

## Removal under its own sweep, a gifted token's enter damage, and returns under your control (#7070, #7057, #7071, S75)

Two positions from #3615's data rounds, each re-played on the develop it
was found on with `boteval arena --rotate --lockstep --block-grace 0`,
decision logs `all`, the same seats as the round's driver (today's
heuristic in spec chairs 0 and 2, `heuristic-pinned` in chair 1):

- `stack-sweep-86316ab8-1348-s0` (#7070, `Config.PriceStackSweeps`):
  3-seat 56601 A, round 13, data20 on `ca9f29188` (m3c-creative-energy,
  selesnya-tokens, esper-control). With its own Wrath of God on the stack
  the bot cast Mortify at Benthic Anomaly (+12.70), which the Wrath
  destroys anyway; the label takes Doubling Season or Parallel Lives.
- `resolution-life-49140958-818-s2` (#7057, `Config.PriceResolutionLife`):
  3-seat 56709 A, turn 20 (round 7), data19 on `2908e671d`
  (dsc-miracle-worker, mono-red-aggro, izzet-spellslinger). At 4 life the
  bot cast Rapid Hybridization at Goldspan Dragon (+6.32), and the 3/3
  entered under Purphoros, God of the Forge for 2; the label passes.

Each passes with its switch and misses without it
(`TestRemovalPositionsFromData19And20`).

#7071's catalog sweep: twenty rows that put a card from any graveyard, or
an opponent's, onto the battlefield under their controller's control for
good now declare `ForTargets(Reanimates(0))`, so `reanimationValue` (under
`Config.PriceReanimation`) prices an opponent's card as the permanent it
becomes, not at the flat graveyard-target 0.40
(`TestReturnsUnderYourControlDeclareReanimation` lists them). Temporary
steals, Aura and land returns and a return that rewrites the card are left
out. Of the swept rows only Ink-Eyes (dimir-ninjas) is in an arena deck, so
the games cannot tell; they show no regression.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, 2026-12-21 UTC. The games ran on develop `47423f476`
plus `feat/bot-r11-judged16fix-2` and these positions, before roll-up 16
(#7082) merged that branch; the suite is on develop `7e6c6e377`. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups.

| measurement | seeds | games | result | deal pairs: current / baseline / split |
|---|---|---:|---|---|
| head to head against `heuristic-nofreebeforehold`, mixed M1–M8 | 93000–93003 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0 / 32 |
| `boteval strength` against the pin, mixed M1–M8 | 74000–74003 | 64 | 37 / 27, 57.8% (45.6–69.1), Elo +55 | 9 / 4 / 19 |
| strength suite, on `7e6c6e377` | | 1042 positions | 928, the pin 464 (develop 926 of 1040); the two new positions pass, no new miss | |

Against the pin the total is the one `feat/bot-r11-judged16fix-2` measured
on the same deals on develop `ca9f29188` (37 / 64, with either switch
off too). The head to head is a mirror: the walker decks rarely reach a
held main phase with a loyalty ability on offer.
plus `feat/bot-r11-removal7-1` and this change, before roll-up 16 (#7082)
merged that branch; the suite is on develop `7e6c6e377`.

| measurement | seeds | games | result | deal pairs: current / pin / split |
|---|---|---:|---|---|
| `boteval strength` against the pin, mixed M1–M8 | 92000–92003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 | 7 / 5 / 20 |
| strength suite, on `7e6c6e377` | | 1042 positions | 928, the pin 463 (develop 926 of 1040); the two new positions pass, no new miss | |

On the same deals develop `4d39eb5f7` won 34 / 64 and
`feat/bot-r11-removal7-1` alone 35 / 64.

## Beastmaster Ascension's anthem in the swing (#6724, S75)

`judged-1aa7416f-1626-s3`: Beastmaster Ascension on six quest counters,
five untapped creatures and a seat on 7 with three blockers. Attacking
with all five makes the seventh counter and every attacker at least 6/7,
so two unblocked ones kill. The bot read its 1/2 Spiders as they stood
and cast Austere Command on its own board. With `Config.CounterAnthems`
(`counter_anthem.go`; the trigger declares `counter_anthem`, ADR 0241's
amendment of 2026-12-21) the swing counts the +5/+5 the attack switches
on, `SweepAfterKill` holds the wrath, and the bot plays its land: "the
swing kills heuristic-pinned2: Austere Command waits for the second main
phase". The frozen view's Ascension row carries the declaration, as a
live view does (additive). `TestAscensionSwingsInsteadOfTheWrath` fails
with the switch off, and `TestCounterAnthemPumpsAtTheThreshold` pins the
count: only declared attackers add counters, an Ascension already at
seven adds nothing, and nothing is added once the attack is declared.

The suite goes from 917 of 1039 to 918 on develop `47423f476` (the pin
458 on both), and from 926 of 1040 to 927 on develop `7e6c6e377` (roll-up
16; the pin 463 on both), no new miss.

Measured 2026-12-21 UTC on develop `47423f476` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The head to head is on the two tables that hold
selesnya-tokens (the Ascension's deck): wide table D and mixed M7.

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nocounteranthems` | wide D, mixed M7 | 95000–95011 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 1 / 0 / 23 |
| against the pin, this change | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |
| against the pin, `heuristic-nocounteranthems` (develop's behaviour), same deals | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |

Against the pin every game has the same winner on the same turn both
ways: the window is rare. The change is kept for the judged decision it
fixes, with no regression in games or the suite.

## A hit that halves the bot's life, in a block (#6791, S75)

`judged-3b1af09b-2088-s1`: the bot on 14, a token copy of Shredder, Shadow
Master (5/5) attacking it, and Omnath, Locus of Rage (5/5) untapped.
Shredder's hit makes the player it damages lose half their life, rounded
up, so unblocked it takes 14 to 9 and then to 4. The block read only the
5 damage, called 9 survivable and took the hit. With
`Config.BlockHalvingHits` (`block_halving.go`; the row declares
`halves_life`, ADR 0241's amendment of 2026-12-21) the combat's loss is 10,
the bot is inside `BlockChumpLife`, and Omnath blocks. The frozen view's
Shredder rows carry the declaration, as a live view does (additive).
`TestOmnathBlocksShredder` fails with the switch off, and
`TestHalvingHitsLossAndSaved` pins the count: the damage first, then each
connecting halver halves what is left, and a block saves the halving only
when it stops the halver outright.

The suite goes from 917 of 1039 to 918 on develop `47423f476` (the pin
458 on both), and from 926 of 1040 to 927 on develop `7e6c6e377` (roll-up
16; the pin 463 on both), no new miss.

Measured 2026-12-21 UTC on develop `47423f476` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The head to head is on the two tables that hold
dimir-ninjas (Shredder's deck): wide table E and mixed M5.

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nohalvinghits` | wide E, mixed M5 | 96000–96011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0 / 24 |
| against the pin, this change | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |
| against the pin, develop's behaviour, same deals | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |

Against the pin every game has the same winner on the same turn both
ways: the window is rare. The change is kept for the judged decision it
fixes, with no regression in games or the suite.

## Ramp first on turns 2 and 3 (#6655, #6625, S75)

The owner's decision of 2026-12-21 (ADR 0126 §2's amendment of that
date): on the bot's own turns 2 and 3 a mana rock or a ramp spell goes
before a small creature, or before removal aimed only at small
creatures, and a real threat is still answered (`ramp_first.go`,
`Config.RampFirstEarly`, `heuristic-norampfirst` without it).

Measured on develop `47423f476` (the curated runs on `7e6c6e377`),
2026-12-21 UTC, the mixed tables M1–M8 of #6850 and the curated tables A–C, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, both seatings
of every deal, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-norampfirst` | 96000–96012 | 208 | 109 / 99, 52.4% (45.6–59.1), Elo +17 (−30 to +64) | 5 / 0, 99 split |
| against the pin, switch on | 96100–96103 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 8 / 4, 20 split |
| against the pin, switch off | 96100–96103 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 | 7 / 5, 20 split |
| against the pin, switch on, curated A–C (`--seeds 24`) | 96200–96223 | 144 | 87 / 57, 60.4% (52.3–68.0), Elo +73 | 27 / 12, 33 split |
| against the pin, switch off, curated A–C | 96200–96223 | 144 | 85 / 59, 59.0% (50.9–66.7), Elo +63 | 26 / 13, 33 split |
| strength suite, on develop `7e6c6e377` | | 1,040 positions | judged 573 / 685 (571 off), no new misses | |

The head to head is noise on its own, but every deal that one policy won
in both seatings went to ramp first. The two judged windows it was built
for, `judged-a7a7de1a-261-s1` (Mind Stone over Arc Trail at an X=1
Goldvein Hydra) and `judged-ad718dd3-369-s2` (Arcane Signet or Nature's
Lore over Goldvein Hydra for X=1), now pass and left `known-misses.txt`.

## Attacks that bounce off a blocker (#6795, S75)

`Config.AttackBounceOff` (docs/bot.md, "An attack that bounces off a
blocker") builds the owner's decision of 2026-12-21: a vigilant attack
that bounces off a blocker with no downside is worth 0.10 and is sent
when nothing clears the bar; the bot's attack triggers are counted on
every attack it prices one at a time; a bounce-off with neither stays
worth nothing. `heuristic-nobounceoff` is the switch off.

**Positions.** Three hand-built `combat` / `bounce-off` positions, a 2/4
into three seats that each hold one untapped 2/3:
`bounce-off-vigilant-s0` (vigilance: attack), `bounce-off-trigger-s0`
(an attack trigger that draws a card: attack) and `bounce-off-plain-s0`
(neither: pass). Today's heuristic passes all three; with the switch off
it misses the first two (`TestBounceOffPositions`). The pin attacks in
all three, so it misses the plain one. `judged-41b97135-1738-s3` (#3615)
now sends the vigilant Ms. Bumbleflower at the player instead of
passing; the judge wanted Garruk, so it stays a known miss with its new
pick. The suite goes from 917 of 1039 (develop `47423f476`) to 920 of
1042; the pin from 458 to 460.

**Games.** Measured on develop `4d39eb5f7` plus the change, 2026-12-21
UTC, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no
stalls. The mixed tables are #6850's M1–M8. The 3-seat tables are
`boteval arena` runs over four deck triples (boros-voltron,
mono-white-weenie, selesnya-tokens; atraxa-superfriends,
mono-green-stompy, mardu-vampires; otc-most-wanted, golgari-reanimator,
esper-control; dsc-death-toll, izzet-spellslinger, gruul-counters), 12
games each, seeds 91000–91011, once with one chair of the first policy
and two of the second and once the other way round, so each side holds
half the chairs (`boteval strength` needs an even number of chairs).

| run | tables, seeds | games | result | paired |
|---|---|---:|---|---|
| head to head against `heuristic-nobounceoff` | mixed M1–M8, 90000–90003 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| against the pin, switch on | mixed M1–M8, 90000–90003 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 9 / 5, 18 split |
| against the pin, switch off, same deals | mixed M1–M8, 90000–90003 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 9 / 5, 18 split; 62 of 64 games the same winner and turn as the switch on |
| head to head against `heuristic-nobounceoff` | 3-seat, 91000–91011 | 96 | 41 / 55, 42.7% (33.3–52.7), Elo −51 (−121 to +19) | 94 of 96 games the same winner and turn as all three chairs switched off; the other 2 keep their winner |
| against the pin, switch on | 3-seat, 91000–91011 | 96 | 60 / 36, 62.5% (52.5–71.5), Elo +89 (+17 to +160) | |
| against the pin, switch off, same deals | 3-seat, 91000–91011 | 96 | 60 / 36, 62.5% (52.5–71.5), Elo +89 (+17 to +160) | 95 of 96 games the same winner and turn as the switch on |

The 3-seat head to head's lean is the chair split, not the switch: run
again against a table with every chair switched off, on the same seeds,
94 of the 96 games replay move for move and the other two have the same
winner. In 48 all-heuristic games with decision logs (seeds 92000–92003
on M1–M8 and the four triples), the switch decided 13 vigilant
bounce-off attacks (12 sent under the bar) and priced attack triggers
into 14 of 1808 attack decisions (12 for Adeline's Humans, 2 for the
bot's own Aurelia, the Law Above's attack-count draw). The
games cannot tell it from noise. It ships on, for the decisions the owner
named, with no regression in games or the suite.
wide tables hold mardu-vampires (Cordial Vampire) and golgari-reanimator
(Umbral Collar Zealot).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-earlydeaths`, wide D–E | 92000–92023 | 96 | 46 / 50, 47.9% (38.2–57.8), Elo −14 | 0 current, 2 baseline, 46 split |
| the same, second batch | 92100–92123 | 96 | 47 / 47 and 2 draws, 50.0% (40.1–59.9), Elo +0 | 0 / 0, 47 split, 1 drawn |
| **both** | | 192 | 93 / 97, 48.9% (41.9–56.0) | 0 current, 2 baseline |
| `boteval strength` against the pin, mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; every game the same winner and turn as develop | 5 current, 4 pinned, 23 split |
| strength suite | | 1038 positions | 916 against develop's 915, no new miss; the pin 457 | |

The games cannot tell the change from noise. It is kept for the judged
decision it fixes, with no change against the pin.

## Sacrifices under an opponent's Bloodroot Apothecary (#7023, S75)

With `PriceSacrificePunishers` each permanent a move sacrifices, and each
Treasure its payment cracks, costs the poison an opponent's
`opponent_sacrifice` row gives (`sacrifice_punisher.go`), and a move that
reaches ten counters is refused. `sacrifice_punisher_test.go` pins 54000 B
turn 28: at 34 life and 8 poison the Blood token's draw is a pass
(`heuristic-nosacpunishers` cracks it), a cast the lands pay is priced as
without the Apothecary, one that needs the Treasure is charged its two
counters, and at 8 poison it is refused.

## Triggers that stack together, one pick each (#7025, S75)

With `SpreadTriggerPicks` a trigger of the bot's own does not aim at a pick
an item of its own already takes, on the stack or announced in the pending
batch (`spread_triggers.go`). `spread_triggers_test.go` pins the issue's
three windows: Hullbreaker Horror's second bounce goes at Meren once the
first is announced at Mondrak (53010 B turn 28), Omnath's second 3 at
Elspeth once the first kills The Eternal Wanderer (53106 A turn 47), and
Coercive Recruiter's second steal at Hakbal once the first takes Thassa
(54106 A turn 29). `heuristic-nospreadtriggers` repeats each pick.

Develop `4d39eb5f7` plus this change, 2026-12-21 UTC, the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, lockstep, rotation,
turn budget 60:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nosacpunishers` | precon blc (the Apothecary's table) | 91000–91023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| head to head, the same | precon blc | 91024–91119 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 (−53 to +45) | 1 current, 2 baseline, 93 split |
| the issue's deal against the pin | precon blc | 54000 | 2 | 1 / 1; `heuristic-nosacpunishers` 0 / 2, as filed | the swapped seating flips to current |
| against the pin, this change | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 5 current, 4 pinned, 23 split |
| against the pin, develop (`heuristic-nosacpunishers`), same deals | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, every game the same | the same |

Strength suite: 915 of 1038, the same as develop, no new miss. The window is
rare (one deck holds the Apothecary), so the games cannot tell; the change
is kept for the game it stops throwing away. The auto-tapper already spends
a source that sacrifices itself last (`autotap.go` `lastResort`), so a
Treasure is cracked only when nothing else pays.
| head to head, `--baseline heuristic-nospreadtriggers` | wide B (Omnath, Hullbreaker), precon lcc (Coercive Recruiter) | 94000–94047 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0; wide B 49 / 47, lcc 47 / 49 | 2 current, 2 baseline, 92 split |
| against the pin, this change | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 5 current, 4 pinned, 23 split |
| against the pin, develop, same deals | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, every game the same | the same |

Strength suite: 915 of 1038, the same as develop, no new miss. The games
cannot tell; the change is kept for the fizzled triggers it removes.
Threaten clauses (Coercive Recruiter) still declare no purpose, so a God
below devotion is still priced as a creature to steal: left on #7025.

## A granted row pays for the card it sacrifices (#7079, S75)

`Config.ChargeGrantedSacrifice` (`granted_sacrifice.go`);
`heuristic-freegrantedsacrifice` turns it off. Found by #3615's fourth
precon sweep: 228 all-heuristic four-seat games on develop `4d39eb5f7`
(roll-up 14), the six precon set tables (seeds 50000 + 100·t + g,
g = 0–9) and 24 mixed tables, one per precon beside an aggro, a combo and
a control curated deck (seeds 51000 + 100·i + g, g = 0–6). Gourmand's
Talent makes the bot's artifacts Foods on its turn. The granted row,
"{2}, {T}, Sacrifice this artifact: You gain 3 life.", declares only
`value` and has no target, so it kept the flat `ActivateBase` with its
source free: Sol Ring at 41 life (50000 T12), Swiftfoot Boots (50006 T8),
Helm of the Host, Lightning Greaves and a 7-mana Rolling Hamsphere
(50007 T8, T9, T11) and Arcane Signet (51206 T16) went for 3 life each.
A granted row on a nontoken source now pays `selfSacrificeCost`, as a
priced row does; a token keeps the proxy.

Replaying the 228 deals with the change: no nontoken artifact sacrificed
for life (Food and Treasure tokens still are), 224 games the same winner
and turn, 1 changed winner (50006).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
2026-12-21 UTC. The mixed tables M1–M8 are #3615 round 12's, as explicit
## Exile at an indestructible permanent, and Eldrazi Confluence's picks (#7088, #7086, S75)

`Config.ExileIgnoresIndestructible` keeps `PriceWastedTargets`' whole
removal price on a pick of an indestructible opposing permanent by a cast
that declares `RemovesByExile` (Anguished Unmaking at Purphoros, 52012 A
T8). `Config.StackShrinkPicks` (`stacked_shrinks.go`) adds up Eldrazi
Confluence's +3/-3s on one creature, and `Config.PriceFlickers`
(`flicker_picks.go`) prices its flicker as removal only on a token (54505
A T5). `exile_indestructible_test.go` and `confluence_picks_test.go` cover
them, each failing with its switch off. `heuristic-noremovalpicks` turns
all three off.

On roll-up 18 the exile price made Despark at Purphoros outrank
Elspeth's free +1 in #7060's `free-before-hold-09be7838-1024-s1`, so
`Config.LoyaltyBeforeCast` (`loyalty_before_cast.go`) makes a free plus
loyalty ability before an instant or a sorcery that declares no sweep
(`loyalty_before_cast_test.go`; `heuristic-loyaltyaftercast` turns it
off). Measured first on every cast, it was 30 / 64 head to head with one
deal to three won twice, so it was narrowed to instants and sorceries:
a +1 may want a permanent out first (a counter on the new creature, a
token doubler).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
2026-12-21 UTC. The first two head to heads ran on develop `7e6c6e377`
plus the three prices, the rest on `ae5257a38` (roll-up 18) plus the
whole branch. The mixed tables are #3615 round 12's M1–M8 as explicit
`--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-freegrantedsacrifice`, the blc precon table and the three Gourmand decks' mixed tables | 61000–61007 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength` against the pin, precon tables | 62000–62003 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 10 current, 0 pinned, 14 split |
| the same, with the switch off (develop) | 62000–62003 | 48 | 34 / 14, the same | the same |
| `boteval strength` against the pin, mixed M1–M8 | 62100–62103 | 64 | 41 / 23, 64.1% (51.8–74.7), Elo +100 | 15 current, 6 pinned, 11 split |
| the same, with the switch off (develop) | 62100–62103 | 64 | 41 / 23, the same | the same |
| strength suite | | 1038 positions | 915, as develop (no new miss); the pin 457 | |

The games cannot tell: the window is rare (Gourmand's Talent on the
battlefield, a nontoken artifact and two spare mana with nothing better).
The change is kept for the clearly wrong trade it removes
(`TestGrantedFoodRowPaysForSolRing`, `TestGrantedFoodRowOnATokenKeepsItsProxy`).

## Growth Spiral's draw and Chitterspitter's Squirrel declared (#7081, S75)

Two precon rows declared nothing the heuristic prices (#3615's fourth
precon sweep, develop `4d39eb5f7`): Growth Spiral only `value`, so its
draw counted for nothing (cast in 0 of 94 windows on m3c-tricky-terrain),
and Chitterspitter's "{G}, {T}: Create a 1/1 green Squirrel creature
token." only `makes_blocker`, so #7011's token body was not read and the
row kept the flat 0.50. Both declare them now, as Ant Queen does. Catalog
data only, so both policies read it; there is no switch.

Replaying the sweep's blc and m3c deals (20 precon-table games and the
eight decks' 56 mixed-table games, seeds as #7079's): Chitterspitter's
row is priced 1.04 and taken 12 times in 6 seat-games (develop: 7, at
0.50), Growth Spiral cast once in 46 windows (develop: 0 of 94). No game
changed winner, 74 of 76 the same winner and turn. Growth Spiral is still
priced 0.10 in the bot's main phase, so the end-step cast is what is left
(cf. #6593). Against the pin on the precon tables (seeds 62000–62003, 48
games): 34 / 14, 70.8% (56.8–81.8), Elo +154, the same as develop. The
mixed tables M1–M8 hold neither card. Strength suite 915 / 1038, as
develop.

## Held-up mana: a row's cost, a shield's sink, instant-speed spends (#7083, #7084, S75)

`Config.HoldUpChargesRows` (#7083) charges an activation with no stamped
cost its row's mana in holdUp's line, and keeps a held shield's or
counterspell's mana from a cheaper sink outside the bot's own main phase.
`Config.InstantKeepsHeldMana` (#7084) makes an instant-speed cast or
activation, and an opponent's tax on its own turn, wait or decline when it
would leave held instant removal uncastable and is worth less than half
of it. `held_spend_test.go` pins 54001 A's sink (`heuristic-freerowsinks`),
54406 A's Abrade and 55302 A's Smothering Tithe
(`heuristic-instantspendsheld`).

## Lethal combat: removal at an attacker and a held life gain (#7089, #7087, S75)

`Config.CreditAttackerRemoval` (#7089) credits a pick that takes an
attacker out of combat with `shieldLethalSave` when, blocks known, the
combat damage coming at the bot kills it and without that attacker does
not. `Config.DrawSavesFromLethal` (#7087) releases a draw instant held for
the end step, and credits it the same, when its declared X life gain
(`Purpose.GainLifeX`, new: Sphinx's Revelation, Overrule) keeps the bot
alive through that damage. `attacker_save_test.go` pins 55705 B's Rapid
Hybridization (`heuristic-noattackersave`) and 52014 A's Revelation
(`heuristic-nolifesave`).

Develop `7e6c6e377` plus this change, 2026-12-21 UTC, the mixed tables
M1–M8 of #3615 round 12 as explicit `--tables` lineups, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-instantspendsheld` | 100000–100007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| head to head against `heuristic-freerowsinks` | 100100–100103 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 1 / 1, 30 split |
| `boteval strength` against the pin | 100200–100203 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 9 current, 5 pinned, 18 split |
| develop against the pin, same deals | 100200–100203 | 64 | 37 / 27, 57.8% (45.6–69.1), Elo +55 | 10 / 5, 17 split |
| strength suite | | 1040 positions | 926, the same as develop, no new miss | |

Against the pin 63 of 64 games have develop's winner (62 the same turn);
M1 seed 100202, first seating, went to the pin. A held draw or flash
creature is left out of `InstantKeepsHeldMana`: priced at its whole cast,
it made two end-step wipes wait (`counted-sweep-1d55e848-1303-s3`,
`counted-sweep-5b90cd0c-1019-s1`). The windows are rare and the games
cannot tell; the switches are kept for the clearly wrong spends they
remove.
| head to head against `heuristic-noattackersave` | 100100–100103 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| head to head against `heuristic-nolifesave` | 100100–100103 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11 | 0 / 1, 31 split |
| `boteval strength` against the pin | 100200–100203 | 64 | 37 / 27, 57.8% (45.6–69.1), Elo +55 | 10 current, 5 pinned, 17 split |
| develop against the pin, same deals | 100200–100203 | 64 | 37 / 27, the same; every game the same winner and turn | 10 / 5, 17 split |
| strength suite | | 1040 positions | 926, the same as develop, no new miss | |

The one deal `heuristic-nolifesave` won both ways (M7 seed 100103), played
alone with the switch on and with it off, gives the same winners on the
same turns. The windows are rare and the games cannot tell; the switches
are kept for the deaths they remove.
## A counterspell guards a kill already set up (#6770, S75)

`judged-9685ef5d-1999-s2` (round 9) was the last window on #6696's
near-deck-out board, and it is #6770's "taps out with a counterspell in
hand". The bot is at 100 life against one opponent on 7 with Consecrated
Sphinx; its creatures alone swing for 8 past the Sphinx next turn. With
the land drop and the searches refused (`LandfallKeepsLibrary`,
`SearchKeepsLibrary`), it cast Courser of Kruphix (+3.85) and tapped the
Swan Song mana. HoldUpMana held Swan Song at `holdCounterShare` ×
`CounterValue` less a card, at one opponent's 0.3 chance of a spell:
about 0.4. `Config.CounterGuardsKill` (`kill_guard.go`): while
`nextSwing` already kills the one opponent left on a `killTracks` track
(life, poison or commander damage), a counterspell in hand is held at
`KillGuardValue` (8.0), at a 0.7 chance per live opponent with cards that
it casts an answer. The position now passes ("hold up: 1 mana for Swan
Song (+5.60) over cast permanent (+3.85)") and leaves `known-misses.txt`.
With two or more opponents left the swing is shared, so the guard does
not hold. `kill_guard_test.go` pins it; off in `heuristic-nokillguard`.

Develop `fcce33b6a` plus this change, 2026-12-21 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nokillguard`, curated A–C | 112000–112023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0, 72 split |
| `boteval strength` against the pin, curated A–C | 112200–112207 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 8 current, 2 pinned, 14 split |
| the same deals, `heuristic-nokillguard` against the pin | 112200–112207 | 48 | 30 / 18, the same; every game the same winner, two on another turn | 8 / 2, 14 split |
| strength suite | | 1040 positions | 927, develop 926, no new miss; the pin 463 | |

The window is an endgame with one opponent left, rare inside these games.
The change is kept for the clearly wrong tap-out it removes, with no
regression in games or the suite.
## Draw engines as removal targets (#6719, S75)

`judged-e7bdc0fd-1834-s0` (judged17): Loran of the Third Path's destroy
took a 1/1 Thopter token (+2.12) over an opponent's Rhystic Study (+1.68),
because no draw engine said how often it draws. Rhystic Study now declares
`{fires: opponent_cast, draws: 1}` (ADR 0241's amendment of 2026-12-21),
Guardian Project `{fires: creature_enters, draws: 1}` and Elemental Bond
`{fires: creature_enters, draws: 1, draws_at_power: 3}`, and
`Config.PriceDrawEngines` (`draw_engines.go`) prices the `opponent_cast`
row and an opponent's `draws_at_power` draw. The Study is now 2.64 and is
taken; the position leaves `known-misses.txt`. The frozen views of the
strength suite that hold the three cards carry the declared fields,
additively, as a live view does. `judged-b602e94c-920-s3` still misses:
Guardian Project (3.04) and Elemental Bond (2.16) rise, but a Saga at lore
1, The Mending of Dominaria, is still priced as a whole permanent (3.44).
`TestRemovalTakesAnOpponentsRhysticStudy`,
`TestRhysticStudyIsPricedByOpponentsCasts` and
`TestAnOpponentsElementalBondCountsItsDraws` pin the rule. Off in
`heuristic-nodrawengines`.

Branch `feat/bot-r11-targets6-1` on roll-up 18 (`rollup/s75-18`, which
carries the judged17 positions) plus `feat/bot-r11-targets5-2`
(`opposing_yield.go`), 2026-12-21 UTC, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation, turn
budget 60, Wilson 95% intervals, no stalls. The mixed tables are #3615
round 12's M1–M8 as explicit `--tables` lineups; every draw engine above is
in one of their decks (esper-control, izzet-spellslinger and
azorius-counters hold Rhystic Study, otc-desert-bloom, dsc-death-toll,
m3c-graveyard-overdrive and selesnya-tokens Guardian Project, gruul-counters
Elemental Bond).

| measurement | seeds | games | result | deal pairs: current / other / split |
|---|---|---:|---|---|
| head to head against `heuristic-nodrawengines`, mixed M1–M8 | 111000–111005 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 1 / 1 / 46 |
| `boteval strength` against the pin, mixed M1–M8 | 111100–111103 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 12 / 8 / 12 |
| the same deals, `heuristic-nodrawengines` against the pin | 111100–111103 | 64 | 35 / 29, 54.7% (42.6–66.3), Elo +33; 63 of 64 games the same winner, 59 the same turn | 11 / 8 / 13 |
| strength suite | | 1132 positions | 992, the pin 475 (991 before; only `judged-e7bdc0fd-1834-s0` changes), no new miss | |

The one game that changed winner (M4 111100, first seating) went to the
change. The switch-off arm still reads the three new declarations through
`PriceEngineYield` and `PriceOpposingYield`, so it is develop's pricing of
Rhystic Study and of a draws_at_power row, not the base commit's.
## A castable rock makes the land surplus (#6768, S75)

`judged-2bbd079a-1393-s0` (judged17, izzet-spellslinger, round 8):
Frantic Search's discard of two from Talisman of Creativity,
Thermo-Alchemist and a Mountain, with six lands out and the land drop
used. The Mountain kept `DiscardLandFloor` (2.50), because six sources
and no other land in hand stay below `RampWantCap`, and both spells went.
The Talisman, castable with the lands Frantic Search untaps, is the
seventh source. `Config.RockCoversLand` (`surplus_land.go`,
`castableRock`) counts a mana rock in hand whose mana value the bot's
sources pay as one more source in `landsCoverCap`, so the Mountain is a
surplus land and goes first. The position passes and leaves
`known-misses.txt`. `rock_covers_land_test.go` pins it, and checks that
the land keeps its floor below the cap. Off in `heuristic-rocksnoland`.

Measured on `feat/bot-r11-judged17-1` (`432ae3711`, on develop
`7e6c6e377`) plus this change, then rebased onto develop `ae5257a38`
(roll-up 18, which carries judged17-1), 2026-12-21 UTC, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals, no stalls.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-rocksnoland`, curated A–C | 112100–112123 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 | 1 current, 0 baseline, 71 split |
| `boteval strength` against the pin, curated A–C | 112200–112207 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 8 current, 2 pinned, 14 split |
| the same deals, `heuristic-rocksnoland` against the pin | 112200–112207 | 48 | 30 / 18, the same; every game the same winner, one on another turn | 8 / 2, 14 split |
| strength suite | | 1128 positions | 988, the base branch 987, no new miss; the pin 474. After the rebase onto `ae5257a38`: 992 of 1132, develop 991 | |

Noise in games; the change is kept for the judged discard it fixes.
## Evercoat Ursine's free play (#6764, S75)

#3615's round-12 study found Evercoat Ursine's "you may play one of the
exiled cards without paying its mana cost" answered "choose nothing" 7 of
7 times (seed 27703): the choose_cards prompt did not say what the pick
does, so every answer took the flat price and the empty answer, offered
first, won. The prompt now declares `choose_destination:
"play_free_exile"` (`game.ChoosePlayFreeFromExile`), and
`Config.PricePlayFreePicks` (`free_play_pick.go`) prices the pick as the
play: a land by `putGain` with a land drop left, any other card by what it
resolves into for no mana. `TestEvercoatUrsinePlaysTheBetterCard` and
`TestEvercoatUrsinePlaysALandOnlyWithADropLeft` pin the rule, and the
Ursine's engine test pins the declaration. Off in `heuristic-noplayfree`.

Develop `fcce33b6a` (roll-up 17) plus this change, 2026-12-21 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals, no
stalls. Three of the four Bloomburrow precons hold the Ursine.

| measurement | seeds | games | result | deal pairs: current / other / split |
|---|---|---:|---|---|
| head to head against `heuristic-noplayfree`, precon BLC table | 111200–111215 | 32 | 18 / 14, 56.2% (39.3–71.8), Elo +44 | 2 / 0 / 14 |
| `boteval strength --tables precon` against the pin | 111300–111303 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 5 / 5 / 14 |
| the same deals, `heuristic-noplayfree` against the pin | 111300–111303 | 48 | 24 / 24; all 48 games the same winner on the same turn | 5 / 5 / 14 |
| strength suite | | 1040 positions | 926, the pin 463, the same as develop; no position holds the prompt | |
## Grist's −2: an activated row's optional sacrifice (#7081, S75)

`Config.PriceRowSacrificePayoffs` (`row_sacrifice_payoff.go`);
`heuristic-norowsacpayoffs` turns it off. Found by #3615's precons4 sweep:
Grist, the Hunger Tide's "−2: You may sacrifice a creature. When you do,
destroy target creature or planeswalker." declared nothing, priced −0.30
and was taken in 0 of 251 windows on dsc-death-toll and
atraxa-superfriends. The row now declares
`SacrificePayoff{DestroysCreatureOrPlaneswalker}`, and the switch prices
the activation at the best creature to give up for it and answers the
"you may sacrifice" prompt it asks as it resolves. The first arena run
showed why both halves are needed: with the activation priced alone, the
−2 was taken and its prompt then scored "unrecognised choice", so "choose
nothing" won and the loyalty was spent for nothing.

Jace, the Mind Sculptor's 0 also declares the one card it nets
(`Draws: 1`); that is a catalog declaration both policies read.

Decks from the `work/s82-cards` dump with its `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0`, turn budget 60, Wilson
95% intervals, no stalls, develop `fcce33b6a` plus this change. The
head-to-head tables are the dsc precon table, mixed M5
(`dsc-death-toll, mardu-vampires, dimir-ninjas, azorius-counters`) and two
tables with atraxa-superfriends (`otc-grand-larceny, mono-white-weenie,
orzhov-aristocrats, atraxa-superfriends` and `m3c-graveyard-overdrive,
gruul-counters, mono-black-aristocrats, atraxa-superfriends`), each deal
played twice with the policies' seats swapped.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-norowsacpayoffs`, the four tables | 113000–113011, 113100–113111, 113200–113211, 113300–113311 | 96 | 48 / 48, 50.0% (40.2–59.8) | 0 / 0, 48 split |
| Grist's −2 in those games | | | taken 15 times in 8 games, each time sacrificing an Insect token or a Zulaport Cutthroat and destroying the reflexive pick (the switch off: never) | |
| `boteval strength` against the pin, the six precon tables, this change | 113500–113503 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 8 / 0, 16 mirror |
| the same deals, the switch off | 113500–113503 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; 47 of 48 games the same winner and turn | 9 / 0, 15 mirror |
| strength suite | | 1040 positions | 926 both ways, no new miss | |

The one game that differs (the m3c table, seed 113503 swapped) holds
neither Grist nor Jace; replayed alone it is the same game both ways, and
neither loaded run's, so it is timing under load. The games cannot tell
the change from noise; it is kept for the clearly wrong price and the
declined prompt it removes (`TestGristSacrificesAnInsectToDestroy`,
`TestGristPromptSacrificesTheInsect`).
## A landfall payoff before the land drop (#6765, S75)

`Config.LandfallPayoffFirst` (`landfall_first.go`);
`heuristic-landbeforepayoff` turns it off. Found by #3615's judged17
study: `judged-fcb9299d-1260-s3` played Blood Crypt (+8.03) before
Valakut Exploration (+1.50), so the land paid the payoff nothing that
turn. A land-drop decision is now replaced by the cast of a permanent
with a declared landfall row on offer above the bar, when the mana left
after it, with the land's and the board's landfall mana, still pays for
the biggest other card the turn could cast. The window itself stays a
known miss: Exploration first leaves six mana, and Lord Windgrace costs
seven with its tax, so the expert's line gives up the commander this
turn.

Decks from the `work/s82-cards` dump with its `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0`, turn budget 60, Wilson
95% intervals, no stalls, develop `ae5257a38` plus this change. The
head-to-head tables are wide `jund-landfall, atraxa-superfriends,
group-hug, dimir-ninjas`, curated A, and the m3c and lcc precon tables,
each deal played twice with the policies' seats swapped.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-landbeforepayoff`, the four tables | 114000–114011, 114100–114111, 114200–114211, 114300–114311 | 96 | 46 / 50, 47.9% (38.2–57.8) | 0 / 2, 46 split |
| the rule in those games | | | fired 12 times in 8 games (Avenger of Zendikar 4, Valakut Exploration 2, Tatyova, Lotus Cobra, Tireless Tracker, Tireless Provisioner, Sporemound, Omnath, Locus of Rage); the land was played later the same turn every time | |
| `boteval strength` against the pin, curated and wide tables, this change | 114500–114503 | 40 | 26 / 14, 65.0% (49.5–77.9), Elo +108 | 9 / 3, 8 mirror |
| the same deals, the switch off | 114500–114503 | 40 | 24 / 16, 60.0% (44.6–73.7), Elo +70; 38 of 40 games the same winner and turn, the other two (simic-ramp, 114500 and 114501 swapped) won by this change | 7 / 3, 10 mirror |
| strength suite | | 1132 positions | 991 both ways, no new miss | |

The games cannot tell the change from noise; it is kept for the clearly
wrong order it removes (`TestLandfallPayoffIsCastBeforeTheLand`,
`TestLandfallEnchantmentIsCastBeforeTheLand`).

**54001 A's own window (#7083).** `held-shield-294eda54-2063-s3` (`mana`
area, second tag `mana-sink`) is the turn-13 window itself, captured by
replaying precon blc seed 54001, first seating, on develop `4d39eb5f7`
(where data21 measured it; the game ends on turn 13 with the pin's win,
as measured). Riot Control is held up on exactly Sea of Clouds and two
Islands, and Wizard Class's `{2}{U}` level, a row with no stamped cost,
would tap them. It accepts the pass and rejects the level; the pin casts
Riot Control into an empty stack and misses it.
`TestWizardClassKeepsRiotControlsMana` (`suite/issue7083_held_shield_test.go`)
fails with `HoldUpChargesRows` off. Suite: 927 of 1041 against 926 of 1040
without the position, no new miss. It adds a position and changes no
behaviour, so its games are the ones above.

**Burn and drains on the stack (#7087, `Config.LifeSaveReadsStack`).**
`DrawSavesFromLethal`'s test also counts the damage and life loss that
opponents' stack items declare at the bot (`stack_life_save.go`).
`TestRevelationCastAgainstBurnOnTheStack` (4 life under a Lava Axe:
Revelation for 3 is cast in response) fails with the switch off;
`TestRevelationHeldWhenTheBurnDoesNotDecide` keeps it held at 10 life and
at 1. Develop `7e6c6e377` plus `feat/bot-r11-holds6-2` plus this change,
2026-12-21 UTC, mixed M1–M8, otherwise as above:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nostacklifesave` | 121000–121003 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength` against the pin | 121100–121103 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 11 current, 3 pinned, 18 split |
| `heuristic-nostacklifesave` against the pin, same deals | 121100–121103 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4, 17 split |
| strength suite | | 1040 positions | 926, the same as without it, no new miss | |

63 of 64 games against the pin have the same winner (62 the same turn).
The one flip, M7 seed 121103 second seating, went to the change: lockstep
games differ only by the switch, and esper-control, which holds the
Revelation, won it on turn 20 where the pin had won on 16.
| head to head against `heuristic-noremovalpicks`, precon | 101000–101007 | 96 | 47 / 96, 49.0% (39.2–58.8), Elo −7 | 0 current, 1 baseline, 47 split |
| head to head against `heuristic-noremovalpicks`, mixed M1–M8 | 104000–104007 | 128 | 62 / 128, 48.4% (40.0–57.0), Elo −11 | 0 current, 2 baseline, 62 split |
| head to head against `heuristic-loyaltyaftercast`, mixed M1–M8 | 107000–107003 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11 | 0 current, 1 baseline, 31 split |
| `boteval strength` against the pin, mixed M1–M8 | 106000–106003 | 64 | 34 / 64, 53.1% (41.1–64.8), Elo +22 | 8 current, 6 pinned, 18 split |
| the same, develop `ae5257a38` | 106000–106003 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11 | 7 current, 6 pinned, 19 split |
| strength suite | | 1132 positions | 991, the same positions as develop, no new miss (pin 475) | |

Against the pin 6 of 64 games played differently and one changed winner,
to today's (M7 seed 106001, first seating). In the head to heads, both
mixed deals the baseline won twice are on M1. The first, 104000, diverges
at T5: esper-control casts Feed the Swarm at Sheoldred and plans Despark
at Purphoros, God of the Forge, where without the change it cast Sol
Ring; exiling the indestructible engine is the decision #7088 asks for,
and the game it loses later is the divergence. The games cannot tell;
the change is kept for the decisions it fixes.

## A copy of an opponent's creature, and a sweep's aftermath (#7085, #7090, S75)

`Config.PriceForeignPermanentPicks` (`foreign_picks.go`) keeps an
`own_permanents` pick of a permanent the bot does not control from the
give-up price, and prices Benthic Anomaly's "choose one of those
creatures to copy" by the copy (54501 B T5).
`Config.PriceActivatedSweepDrains` charges an activated sweep the death
drains it sets off, and `Config.PriceSweepAftermath`
(`sweep_aftermath.go`) gives a sweep's price back its victims' death
tokens and charges the edicts their deaths set off, both times Teysa's
extra triggers (55205 B T16). `foreign_picks_test.go` and
`sweep_aftermath_test.go` cover them, each failing with its switch off.
`heuristic-nocopysweeps` turns all three off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
2026-12-21 UTC. The head to heads ran on develop `7e6c6e377` plus the
three prices. The pin runs ran on `ae5257a38` (roll-up 18) plus this
branch, which is stacked on #7088's and #7086's
(`feat/bot-r11-sweeps1-1`). The mixed tables are #3615 round 12's M1–M8
as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nocopysweeps`, precon | 103000–103007 | 96 | 48 / 96, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| head to head against `heuristic-nocopysweeps`, mixed M1–M8 | 105000–105007 | 128 | 64 / 128, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| `boteval strength` against the pin, mixed M1–M8, both branches | 106000–106003 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11 | 8 current, 7 pinned, 17 split |
| the same, develop `ae5257a38` | 106000–106003 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11 | 7 current, 6 pinned, 19 split |
| strength suite | | 1132 positions | 991, the same positions as develop, no new miss (pin 475) | |

Against the pin 8 of 64 games played differently. Two changed winner,
both on M7: seed 106001's first seating went to today's (the other
branch's change, as measured there), and seed 106003's second seating
went to the pin's, on turn 19 where develop won on turn 25 (this
branch's, as on the earlier base). The windows are rare: no deal of
either head to head was won twice by one side. The games cannot tell;
the change is kept for the decisions it fixes.

## Burn at a duel opponent's face (#7186, S75)

`Config.DuelFaceBurnReach` (`duel_burn.go`, `heuristic-earlyfaceburn`
without it). Tests that fail with it off:
`TestDuelCastsItsOneDropOverFaceBurn` (gr-gr seed 200119's turn-one
Burst Lightning over Fanatical Firebrand) and
`TestDuelDoesNotBurnTheFaceOverAManaCreature` (gr-og 200105's Llanowar
Elves); `TestDuelBurnsTheFaceInReach` and `TestFaceBurnReachIsForDuelsOnly`
hold what it leaves alone.

The arena has no Standard table, so the games are Standard 1v1 through
`botarena.Play` with `Lists` and `StartingLife: 20` (the draft decks'
path): the curated Standard decks `standard-goblin-rush` (gr, which holds
Burst Lightning) and `standard-overgrowth` (og), from the `work/s82-cards`
dump, lockstep, `BlockGrace` off, turn budget 40, each seed played in both
seatings, develop `a27a19a08` plus the change, 2026-12-22 UTC, no stalls:

| run | seeds | games | today's seat wins | deal pairs won both ways (today's / old) |
|---|---|---:|---|---|
| Goblin Rush mirror | 201000–201039 | 80 | 45 / 80, 56.2% (45.3–66.6) | 6 / 1, 33 split |
| today's Goblin Rush against the old Overgrowth | 201000–201039 | 80 | 20 / 80, 25.0% (16.8–35.5) | |
| today's Overgrowth against the old Goblin Rush | 201000–201039 | 80 | 61 / 80, 76.2% (65.9–84.2) | |
| the three together | | 240 | 126 / 240, 52.5% (46.2–58.7), Elo +17 | |
| Overgrowth mirror (no burn: the control) | 201000–201039 | 80 | 40 / 80, every deal split | 0 / 0 |
| `boteval strength --seeds 8` against the pin, curated tables | 1000–1007 | 48 | 30 / 48, 62.5% (48.4–74.8), Elo +89 | 8 / 2, 14 split |
| the same, develop `a27a19a08` | 1000–1007 | 48 | 30 / 48: all 48 games the same winner on the same turn | 8 / 2, 14 split |
| strength suite | | 1,233 positions | 1085 on both, the pin 489, no new miss | |

Goblin Rush won 20 of 80 against Overgrowth with the change and 19 of 80
without it: the matchup is Overgrowth's either way. In the mirror the
change's seat won both seatings of 6 deals to the old pricing's 1. The
games are within noise; the change is kept for the 48 wrong casts it
removes, with no regression against the pin or in the suite. Four-seat
games reach it only once one opponent is left, and none of the 48 did.
`opening_roll_pin_test.go`'s two-seat seed 31 is re-pinned by hand: its
battle-deck Lightning Bolt at a seat on 40 life is no longer cast (move
38), the first 37 moves identical.

## Held mana for special actions and commander damage, life as a cost, threatens, replaced and free value (#7115, #7116, #7117, #7025, #7118, #7112, #7119, #7120, S75)

Six switches, each with a unit test that fails with it off:

| switch | contestant without it | test |
|---|---|---|
| `HoldUpChargesSpecials` (#7115) | `heuristic-freespecials` | `TestForetellKeepsHeldRemovalMana` (54402 B) |
| `HoldCommanderShields` (#7116) | `heuristic-shieldlifeonly` | `TestShieldIsHeldAgainstCommanderDamage`, `TestFlashShieldIsCastAgainstTheLethalHit` (54206 A) |
| `DeclaredRowsPayLife` (#7117) | `heuristic-lifeproxystack` | `TestDeclaredDrawIsNotPaidForUnderALethalBoard` (54508 A) |
| `PriceThreatens` (#7025, #7118) | `heuristic-threatenremoval` | `TestThreatenHastesTheSickCreatureForTheKill`, `TestThreatenSkipsAGodBelowDevotion` (54106 A) |
| `PriceReplacedValue` (#7119) | `heuristic-blindswap` | `TestDiscoverKeepsAnXSpellForALaterCast`, `TestDredgeForLandsLooksAtTheHand`, `TestImprintSwapKeepsTheBetterCard` |
| `PriceFreeActivations` (#7120) | `heuristic-idlefree` | `TestTeamCounterForAFreeTap`, `TestSacrificeTheEndStepReturns` |

The seven judged18 windows these issues count are answered as the judge did
(run from the judged18 branch, which is not on develop yet):
`judged-d7889e01-582-s2` and `judged-ca6e3e44-1515-s3` (#7118),
`judged-93eb2719-710-s0`, `judged-ac21c868-2304-s0` and
`judged-f991b103-1222-s0` (#7119), `judged-0066d9fe-1424-s3` and
`judged-e650f24c-794-s3` (#7120). #7112 changes what six cards
declare, not a switch (`TestStripRowsDoNotMatchAnOpponentsWindows`).

Games: `boteval strength --no-suite --tables precon`, revision `5f820f80d5`,
2026-12-21 UTC, no stalls. Each switch against today's heuristic without it, 2
deals from seed 7100 (24 games):

| contestant without the switch | games won with it | share (95% CI) | deals the switch changed |
|---|---|---|---|
| `heuristic-freespecials` | 12 of 24 | 50.0% (31.4–68.6%) | 1 of 12 |
| `heuristic-shieldlifeonly` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-lifeproxystack` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-threatenremoval` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-blindswap` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-idlefree` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |

A deal counts as changed when its two seatings differ in winner or last turn.
These tables hardly reach the six rules, so the 50% says nothing about their
strength either way: the evidence for them is the unit tests and the judged
windows above.

Against `heuristic-pinned`, 3 deals from seed 7200 (36 games):

| revision | games won | share (95% CI) |
|---|---|---|
| `5f820f80d5` (this change) | 19 of 36 | 52.8% (37.0–68.0%) |
| `2fa3864fca` (develop before it) | 20 of 36 | 55.6% (39.6–70.5%) |

33 of the 36 games end with the same winner on the same turn in both runs.

## Leads the heuristic lost: an audit, attack taxes and free saves (#7121, #7123, S75)

#3615's `closeout1` lane audited 240 all-heuristic four-seat games for
leads that slipped. Develop `ae5257a38`, 2026-12-21 UTC, 24 mixed tables
(a curated or wide deck, a precon, a curated or wide deck and a precon,
drawn by a throwaway driver over `botarena.Play` with Go's `math/rand`
seeded 124000; the lineups are in #3615's closeout1 report), 10 games a
table at seeds 124000 + 100·*t* + *g*,
lockstep, turn budget 60, `BlockGrace` off, decks from the `work/s82-cards`
dump with its `reversible_card` printings flattened.

**The definition, written before any game was read.** At the start of each
of its own turns from round 4, a seat is *clearly ahead* when, against every
live opponent, it has at least 20 life and the most life (under 5 poison
and 11 commander damage), at least 8 creature power and 1.5× the largest
opponent's, the most nonland permanents, and the most cards in hand plus
nonland permanents. A *clear lead* is that at two of its turns in a row. A
lead is *lost* when the seat did not win, and *slow* when it won 5 or more
rounds after the median lead-to-win time (2 rounds).

| | seats | share |
|---|---:|---|
| clear leads | 63 (in 60 games) | 26% of games |
| won | 52 | 83% (71–90%) |
| lost | 11 | 17% (10–29%) |
| won slowly (7+ rounds after the lead) | 5 | 8% (3–17%) |

**Lost leads by cause** (the first decision that let the lead slip, read
from the logs): 5 to an opponent's wipe the leader could not play around
(luck: weenie with 0–5 cards in hand, tokens, Esper Control's Farewell,
Austere Command and Olivia's Wrath); 5 to decking, all simic-ramp, at
40–142 life (#7124), two of them after a kill the bot could have made was
dropped behind an attack tax or Orzhov Advokist (#7121); 1 to the leader's
own Blasphemous Act into an opponent's untapped Selfless Spirit (#7123).
Slow wins: 2 behind attack taxes (group hug, Baird), 2 behind the keep-home
price (#6652's decision, not retested), 1 to a countered lethal line and a
wipe.

Of the 117 lethal-line casts in the games, 14 killed nobody that turn: 8 at
the group-hug deck's tables (#7121), the rest on #6610.

### The kill checks and attack taxes (#7121)

Seed 124803, round 10: simic-ramp on 124 life cast Overrun ("lethal line:
Overrun kills heuristic#33 (92 to spare)") and declared no attacker with 25
untapped tramplers. `lethalPush` said yes for the seat on 45 and for the
group-hug seat on 15, which the bot could not attack: it had taken Orzhov
Advokist's counters, and Windborn Muse taxed {2} a creature. The trim kept
the seat with the least life left, and nothing was offered at it.

`Config.KillPaysAttackTax` (`kill_tax.go`, `heuristic-killfreetax` without
it): in a window that offers attacks, an all-in swing at a seat counts only
the creatures offered an attack at it; at a taxed seat, only as many as the
untapped mana pays the tax for, most power first. Before combat the tax is
read off the seat's permanents (a fixed {N}, Sphere of Safety's {X}), and
the kill search pays it from what its line leaves.

### A wipe into a free save (#7123)

Seed 125105, round 9: mardu-vampires on 134 life cast Blasphemous Act
against the last opponent, whose Selfless Spirit made its board
indestructible; only the bot's 7 creatures died, and the lead was gone.

`Config.SweepSeesFreeSaves` (`sweep_saves.go`, `heuristic-sweepsfreesaves`
without it): a destroy or damage sweep the bot casts takes nothing of an
opponent's permanent when that opponent controls a free save row
(`freeSaveRow`, as `block_saves.go` reads it) whose Saves class covers it,
half for a partial save.

### Measured

Measured 2026-12-21 UTC on the closeout1 tables (lineups in #3615's
report), lockstep, rotation, both seatings of every deal, Wilson 95%
intervals, no stalls in any run:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-killfreetax` (develop `ae5257a38` plus #7121), 12 tables, 6 of them with the group-hug, Baird, Propaganda or Orzhov Advokist decks | 127000–127008 | 216 | 110 / 106, 50.9% (44.3–57.5), Elo +6 (−40 to +53) | 2 / 0, 106 split |
| head to head against `heuristic-sweepsfreesaves`, 12 tables, 7 of them with a Selfless Spirit deck (mono-white-weenie, orzhov-aristocrats) | 129000–129008 | 216 | 108 / 108, 50.0% (43.4–56.6), Elo +0 | 0 / 0, 108 split |
| against the pin, both switches on | 128000–128003 | 96 | 54 / 42, 56.2% (46.3–65.7), Elo +44 (−26 to +113) | 11 / 5, 32 split |
| against the pin, develop `0835b749f`, same deals | 128000–128003 | 96 | the same: every game the same winner, 3 end on another turn | 11 / 5, 32 split |
| strength suite, both switches on | | 1,134 positions | 997 (develop 997); judged 636 / 773, no new misses | |

Both head to heads are noise on their own. The two deals the tax switch
won in both seatings are at group-hug tables, and the save switch changed
no winner: its window is rare. Both are kept because each removes a
clearly wrong decision (no attack with a 92-damage kill on the table; a
wipe that kills only the bot's own board), with no regression in games or
the suite. #7124 (the ramp seat decking itself while ahead) is left open.


## The crack-back reads goad (#7170, S75)

`Config.CrackBackReadsGoad` (`goad_crack.go`, [bot.md](bot.md)): a
creature of the bot's marked `must_attack` is not a blocker at home, and
an opponent's creature the bot goaded stays out of the crack-back while
its controller has someone else to attack. `heuristic-blindgoad` turns
it off. Found by #3615's `attacks8` audit of where the bot attacks (48
all-heuristic games on develop `a27a19a08`, the curated, wide and mkc
tables, seeds 154000–154507): the bot had a `must_attack` creature in 55
of 1,818 attack windows and an opposing creature it had goaded in 23,
all on the mkc table, the only one with goad decks. Re-deciding every
logged mkc window with the read on and off changes 5 of 8,928 decisions;
in seed 154504 round 7 the bot passed an attack because Morska and
Overseer of the Damned, both goaded by it, were counted swinging back.

All runs: lockstep, rotation, turn budget 60, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| Run | Seeds | Games | Result |
|---|---|---:|---|
| head to head vs `heuristic-blindgoad`, mkc table | 154600–154631 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11, pairs 1 / 0 / 31 split |
| against the pin, `--tables precon` | 154700–154703 | 48 | 29 / 48, 60.4% (46.3–73.0), Elo +73, pairs 6 / 1 / 17; develop on the same deals the same, game for game |

Strength suite 1085 / 1233 on develop and with the change (judged 720 /
868), no new miss. Kept as a read the board shows and the old crack-back
missed, not for a win-rate change: goad is rare at the arena's tables.
`goad_crack_test.go` pins both halves (each fails with the switch off)
and the cases that still crack back: a goad by another seat, and the
bot's goad with no other player to attack.

## Leads the heuristic lost, again: draws into the last turn (#7174, S75)

#3615's `closeout2` lane repeated closeout1's audit on develop `a27a19a08`
(roll-up 25), 2026-12-22 UTC: 365 all-heuristic four-seat games on new
mixed lineups (a curated or wide deck, a precon, a curated or wide deck and
a precon, drawn with Go's `math/rand` seeded 152000 and 154400), seeds
152000 + 100·*t* + *g* (24 tables × 10) and 154400–155605 (13 tables, the
run stopped at 125 games), lockstep, turn budget 60, `BlockGrace` off, no
stalls, 12.4 rounds a game.

| definition | leads | won | lost |
|---|---:|---|---|
| closeout1's clear lead (two own turns in a row) | 61 | 59, 97% (89–99%) | 2 |
| a looser one, written before it was read: one own turn, power 1.25× | 174 | 150, 86% (80–91%) | 24 |

Of the 24 looser losses, 10 were opponents' wipes (Farewell, Austere
Command, Toxic Deluge, Blasphemous Act, Kindred Dominance), 6 of them
against selesnya-tokens, which commits its board; 4 were decking (2 the
ramp and landfall drain of #7124, 1 Treasure Cruise into the last turn,
below, 1 optional self-mill, #7175); 2 were all-out swings that two
opponents' crack-back then killed (#6791); 1 commander damage behind a
tap-down spent on the bot's own turn; 7 were not diagnosed.

### A draw spell cast into the library's last turn (#7174)

Seed 152706: esper-control on 55+ life at a group-hug table, its library
losing three or more cards a turn, cast Ambition's Cost at 13 cards,
Divination at 10 and Treasure Cruise at 4 (or, in another run of the same
deal, at 2), and decked at its next draw step against an opponent on 3–20
life. Two gaps let it: the library clock prices cards drawn under its floor
at nothing, not as the turn they cost, and a draw past the last card,
priced as the loss it is, was lifted back to `SpellFloor` as an untargeted
spell (+0.10 after the card), so the turn plan cast it beside Feed the
Swarm.

`Config.DrawsKeepNextTurn` (`library_next_turn.go`,
`heuristic-drawspastnextturn` without it): a draw the bot chooses that
leaves its library fewer cards than the next turn's clock (rounded up, at
least one) is refused like a draw past the last card, and a spell whose
draw is refused is not lifted to the floor.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-drawspastnextturn`, 4 tables: esper-control with group-hug; group-hug with dsc-death-toll and jund-landfall; dsc-death-toll with jund-landfall and orzhov; simic-ramp with group-hug | 157000–157015 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| against the pin, the first two tables; develop `a27a19a08` on the same deals | 158000–158007 | 32 | 23 / 31 decided, 74.2% (56.8–86.3), Elo +183, 1 draw; develop the same, every game the same winner, 1 a turn later | 8 / 0, 7 split |
| strength suite | | 1,233 positions | 1,085 on the branch and on develop; judged 720 / 868, no new misses | |

The head to head is noise and changed no winner: the window is rare (on
those tables the bot seldom casts a draw that close to the bottom). The
switch is kept because it removes a clearly wrong decision, with no
regression in games or the suite. #7175 (an optional "mill three?" at 3
cards, and Skola Grovedancer's mill as a mana sink) needs a declaration on
the prompt and the row first.

## A pick at what combat already kills (#7099, S75)

`Config.PriceCombatDoom` (`combat_doom.go`, described in [bot.md](bot.md))
prices a removal or damage pick at an opposing creature that the bot's
creatures in combat with it still deal lethal damage this combat at
nothing. Off, the arena's `heuristic-nocombatdoom`.

`judged-02507ae5-587-s1` (Boros Reckoner's damage at the Kellogg that
Ainok Survivalist's regular damage kills, over the unblocked Olivia)
passes and leaves `known-misses.txt`. `TestReckonerSkipsWhatCombatAlreadyKills`
reproduces the old pick, and `TestCombatDoomReadsTheDamageStillToCome`
covers first strike, double strike, deathtouch and indestructible.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-nocombatdoom` | precon (all six) | 136000–136011 | 144 | 72 / 144, 50.0% (41.9–58.1), Elo +0; every deal split |
| against the pin, with this and the Saga change below | precon | 136200–136203 | 48 | 28 / 48, 58.3% (44.3–71.2), Elo +58; pairs 6 / 2 / 16 split |
| against the pin, develop `2fa3864fc` | precon | 136200–136203 | 48 | 28 / 48, the same winner and length in all 48 games |

The windows are rare, so the games cannot tell it from noise. It is kept
because it removes a clearly wrong pick. The suite goes from 1016 to 1017
of 1143 on develop `2fa3864fc`, with no new miss.

## A Saga is worth the chapters it has left (#6719, S75)

`Config.PriceSagaChapters` (`saga_chapters.go`, described in
[bot.md](bot.md)) prices removal at an opposing noncreature Saga at the
share of its chapters still to come. Off, the arena's
`heuristic-wholesagas`.

`judged-b602e94c-920-s3` (Loran destroys The Mending of Dominaria at lore
1 of 3, 3.44, over Guardian Project, 3.04) passes and leaves
`known-misses.txt`: the Saga is now 2.29. `TestLoranSkipsASagaWithChaptersSpent`
reproduces the old pick, and `TestSagaShareLeft` covers lore 0 to 3, a
Saga creature and a Saga that transforms.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-wholesagas` | precon OTC, DSC, LCC (the precons with a Saga) | 136100–136107 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every deal split |
| against the pin | precon | 136200–136203 | 48 | see the combat-doom table above: the same winner as develop in all 48 games |

Sagas are rare targets in these games, so they cannot tell the change
from noise. It is kept because it removes a clearly wrong pick. With the
combat-doom change below it, the suite goes from 1017 to 1018 of 1143,
with no new miss.
## A counter at an edict engine (#6696, S75)

`Config.PriceEdictEngines` (`edict_engine.go`, described in [bot.md](bot.md))
prices a counter at an opponent's Grave Pact by the creatures its edicts
take from the bot. The stack now carries a card's `ability_rows`
([protocol.md](protocol.md)), so the counter can read the triggered row.

`judged-048b60bb-2057-s2` (round 9, turn 38: Grave Pact cast beside Dictate
of Erebos and Teysa Karlov with twenty creatures behind them, and the bot
holding Force of Negation with Mana Drain to pitch) passes and leaves
`known-misses.txt`. Its frozen view's Grave Pact on the stack gains the
triggered row a live view now sends (additive, no other field touched).
`TestForceOfNegationAtGravePactPosition` fails with the switch off;
`TestForceOfNegationCountersAFedGravePact` and
`TestForceOfNegationKeepsItsCardsOffAnUnfedGravePact` pin the price.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2fa3864fc` (roll-up 22) plus the change,
2026-12-21 UTC.

| measurement | seeds | games | result | deal pairs: current / baseline / split |
|---|---|---:|---|---|
| head to head against `heuristic-noedictengines`, curated A–C | 139000–139023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0 / 72 |
| `boteval strength` against the pin, curated A–C | 139200–139207 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 3 / 3 / 18 |
| strength suite | | 1143 positions | 1017, the pin 477 (develop 1016); no new miss | |

Against the pin, every game had the same winner on the same turn as
`heuristic-noedictengines` on the same deals. Develop's binary on those
deals went 23 / 25: the stack's new `ability_rows` reach both sides'
policies, and 3 of the 48 games differ from develop with the switch on
or off. Seed 139200 on table A (first seating) went to today's seat on
turn 9 where develop's pin won on turn 12; two other games kept their
winner and ended on another turn. The head to head is a mirror: Grave Pact and Dictate of Erebos
are in mono-black-aristocrats and orzhov-aristocrats, which meet the
counter decks on tables A and C, but no game reached the window. The
change is kept for the judged decision it fixes.
## Frozen views refreshed: Alexios's control pass (#6696, S75)

Alexios, Deimos of Kosmos declares `control_passes_each_upkeep` (#6924), but
the judged windows that hold it were frozen before that, so those positions
still read a creature that stays with the bot. As with #6655's Grumgully
refresh, the views now carry what a live view sends (additive, no other
field touched): the purpose on each Alexios on the battlefield or in a hand,
in 7 positions. A graveyard Alexios is left alone, since a live view sends a
graveyard card's purpose only when it can be cast from there, and so is
`judged-2761663f-3565-s2`'s `final_board`, which is a summary with no
`purpose` field.

This is `feat/bot-r11-removal6-2`'s Alexios half, which was returned from
#6980 and never re-queued; its `bites` half is left out, because
`judged-a8d07aa9-807-s2` passes on develop without it (#7069) and the
refresh made `judged-199558c5-1241-s3` a new miss.

- `judged-1e740b5f-1625-s0` (#6696: Beast Within at the bot's own Alexios as
  its control-change trigger waits, at 4 life) passes and leaves
  `known-misses.txt`.
- `judged-1e740b5f-1581-s0` (#6722) now passes with
  `Config.DevelopAfterKill` off too, so it leaves `TestKillTurnOrder`, as
  the kills5 lane agreed on #6980. `TestSwingBeforeTheDryad` still pins
  that switch.

Test data only, so no game plays differently. Strength suite on develop
`2fa3864fc` (roll-up 22): 1017 of 1143 against develop's 1016, the pin 477
on both, no new miss.

## Landfall payoffs before a land spell and by the turn's spend (#6765, S75)

`Config.LandfallPayoffBeforeRamp` and `Config.LandfallPayoffBySpend`
(`landfall_first.go`, [bot.md](bot.md)); `heuristic-oldpayofforder`
turns both off. Found by lands7's land audit.

**The audit.** 176 all-heuristic four-seat games on develop `2fa3864fc`
plus `feat/bot-r11-judged18-1`, 16 on each of the 11 curated, wide and
precon tables (seeds 142000–142015, 142100–142115, … 143000–143015),
`--rotate --lockstep --block-grace 0`, turn budget 60, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
2026-12-22 UTC. Every game had a winner; none stalled. Of 5,608
seat-turns with a land on offer in a main phase, 5 ended with no land
played. 120 windows were judged blind (the judge saw the board, hand,
command zone, oracle text and the legal moves, never the pick): 60
landfall-sequencing windows (a landfall payoff or a land spell on offer
beside a land drop), 40 choices between lands that are not all basics,
and 20 own-turn fetch windows.

| kind | windows | the judge's pick | other | the judge calls the bot's move a clear mistake |
|---|---:|---:|---:|---:|
| landfall sequencing | 60 | 27 | 20 | 13 |
| which land | 40 | 31 | 9 | 0 |
| fetch | 20 | 15 | 5 | 0 |

Every clear mistake is the same family: the land (or a land spell)
before a landfall payoff the turn could cast first. Replayed on this
branch, 4 of the 13 take the judge's pick (Avenger of Zendikar, Omnath,
Locus of Rage, Valakut Exploration, Lotus Cobra) and 4 more of the 20
"other" windows move to it; no window moves away from the judge's pick.
`feat/bot-r11-lands7-2` declares Nissa, Resurgent Animist's landfall
mana, which takes 4 more (rounds 4, 7, 8 and 9 on jund-landfall). The
rest are filed: Mossborn Hydra, Seer's Sundial and Titania, Nature's
Force declare no payoff (#7135); Magus of the Candelabra untaps
untapped lands, most of them opponents' (#7134); and a Ghalta cast that
leaves Craterhoof a mana short is #6724's.

**Measured** (this branch on `feat/bot-r11-judged18-1`, otherwise as
above):

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-oldpayofforder`, curated A, wide jund-landfall, m3c and lcc tables | 143000–143011 | 96 | 50 / 46, 52.1% (42.2–61.8), Elo +14 | 3 / 1, 44 split |
| `boteval strength` against the pin, curated and wide (`--tables all`) | 144000–144003 | 40 | 22 / 18, 55.0% (39.8–69.3), Elo +35 | 7 / 5, 8 split |
| `heuristic-oldpayofforder` against the pin, same deals | 144000–144003 | 40 | 22 / 18, 55.0% (39.8–69.3), Elo +35 | 6 / 4, 10 split |
| strength suite | | 1233 positions | 1076 (judged 711 / 868), 3 more than the base, no new miss | |

37 of the 40 pin games have the same winner and turn both ways; one
flipped each way (curated A seed 144002, second seating, to the pin;
selesnya-tokens' table seed 144000, second seating, to today's). The
games cannot tell; the change is kept for the clear mistakes it removes:
`judged-af32aa6c-300-s1` (Tatyova before Three Visits), and
`judged-41788010-574-s1` (Tireless Tracker before the Plains) and
`judged-7b89f72a-1106-s0` (Tatyova before Nature's Lore) pass and leave
`known-misses.txt`. `TestTatyovaBeforeThreeVisitsPosition`,
`TestLandfallPayoffFirstBySpend` and
`TestLandfallManaPayoffFirstCountsItsOwnMana` fail with their switch
off.

**Nissa, Resurgent Animist's landfall mana** (`feat/bot-r11-lands7-2`,
#7135). Her landfall row now declares `LandfallPayoff{Mana: 1}`, as Lotus
Cobra's does, so `LandfallPayoffFirst` casts her before the land. The
audit's four Nissa windows (jund-landfall seeds 142400 round 4 and 142413
rounds 7, 8 and 9), replayed with the declaration added to their views,
all take the judge's pick. It is a catalog declaration, read only through
the switches above. Against the pin on the wide jund-landfall table,
seeds 145000–145011, 24 games: 14 / 23 decided (60.9%, 40.8–77.8, Elo
+77) with it and the same without it; 20 of 24 games the same winner and
turn, two flips each way. Suite 1076 / 1233 both ways.

## Blocks, judged blind (blocks1): a held Fog and a double striker's second hit (#3615, S75)

**Games.** 240 all-heuristic four-seat games on develop `2fa3864fc`
(roll-up 22), 20 lineups drawn with Python's `random.Random(141000)`:
ten with two curated or wide decks and two precons from different sets,
five with three and one, five with one and three. Table *t* played 12
games at seeds 141000 + 100·*t* + *g*, `boteval arena --rotate
--lockstep --block-grace 0`, turn budget 60, decision logs on, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. 0 stalls. They held 2,065 block declarations, 1,254 with a
block in them.

**Judged.** 12 declarations per table (240), at most two per game,
weighted towards several attackers or blockers, an attack worth 40% of
the bot's life, a commander attacking, and deathtouch, first strike or
double strike in the combat. Ten blind judges each saw 24 sheets (the
board with seats renamed, life, commander damage, poison, hands, the
last 25 log lines, the oracle text in view, and which creature can block
which attacker) and named the best whole declaration. A second reviewer
re-derived every clear disagreement with both declarations shown in
random order.

| | windows | the bot agrees | misses after review |
|---|---:|---:|---:|
| clear | 114 | 87 | 16 |
| arguable | 73 | (accepted) | 0 |
| trivial | 53 | (accepted) | 0 |
| **all** | **240** | **224 (93%, 89–96)** | **16 (6.7%, 4.1–10.6)** |

Eleven clear disagreements the review called close. The 16 misses by
cause: a held Fog (3, fixed here), a double striker counted once (1,
fixed here), a planeswalker left undefended (2, #7139), the costlier
blocker chosen (3, #7140), what a card does beyond its body (4, #7141),
toxic poison and a kill with nothing to spare (2, #7142), and no chump of
12 at 34 (1, the kind #6791 tracks).

**The changes.** `Config.BlockHeldFog` (`block_fog.go`) and
`Config.BlockDoubleStrike` (`block_double_strike.go`); the rules are in
[bot.md](bot.md#no-chump-under-a-held-fog-3615-blocks1-s75). Four
strength positions, each failing on develop and passing with the change:
`judged-84297617-2894-s2`, `judged-f372d3b3-1994-s2` and
`judged-3fae0bef-2446-s1` (Riot Control held; tagged `held-fog`), and
`judged-02f1bdf9-1326-s3` (Aurelia's double strike; `double-strike`).
On develop `42a4048f4` the suite goes from 1016 to 1020 of 1147, with
no other position changed; the pin passes 479. `block_fog_test.go` and
`block_double_strike_test.go` fail with their switch off.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-chumpunderfog` | precon BLC, wide E, and the audit's tables 10 and 14 (each holds Riot Control or Fog) | 143000–143025 | 208 | 104 / 104, 50.0% (43.3–56.7), Elo +0 | 0 / 0, 104 split |
| head to head against `heuristic-blockonehit` | the four tables below, each with boros-voltron (Aurelia) | 143100–143125 | 208 | 103 / 105, 49.5% (42.8–56.3), Elo −3 | 0 / 1, 103 split |
| `boteval strength --seeds 12` against the pin, with both | curated | 143200–143211 | 72 | 45 / 27, 62.5% (51.0–72.8), Elo +89 | 13 / 4, 19 split |
| the same, develop `2fa3864fc` | curated | 143200–143211 | 72 | 44 / 28, 61.1% (49.6–71.5), Elo +79 | 13 / 5, 18 split |

The double strike tables were curated 2, the audit's table 8, table 15,
and mono-red-aggro, boros-voltron, dsc-death-toll, selesnya-tokens.
Against the pin, 71 of 72 games have the same winner on both builds;
the flip (seed 143207, second seating) went to the change. Neither
window is common enough for the games to tell. The changes are kept
because they remove clearly wrong decisions, with no regression in the
games or the suite.

## Blocks, judged blind (blocks2): toxic poison and a kill with no damage to spare (#7142, S75)

**Windows.** Both of #7142's windows from blocks1's blind audit (above):
t17w09 (seed 142701, round 6, seat 1), no block of Bloodroot Apothecary
(3/3, toxic 2) at 4 poison, and t15w04 (seed 142510, round 11, seat 1),
two Elephants on a 5/5 Psychosis Crawler with four blue mana open and
the Elemental left home. blocks1's lineups and decision logs were not
kept, so the frozen views could not be re-captured. Each window is a
hand-built `judged` / `block` position cut down to the facts the review
gave: `blocks2-toxic-apothecary-s0` and `blocks2-spare-kill-crawler-s0`.
Both fail on `feat/bot-r11-blocks1-1` (`47a347a6c`) and pass with the
change, and `TestBlocks7142Positions` holds each to its switch. The
suite goes from 1020 to 1022 of 1149, with no other position changed;
the pin passes 479 (it misses both).

**The changes.** `Config.BlockToxicPoison` and `Config.BlockSpareKill`
(`block_poison.go`); the rules are in
[bot.md](bot.md#toxic-poison-and-a-kill-with-damage-to-spare-7142-blocks2-s75).
`block_poison_test.go` fails with each switch off.

**Games.** Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls. The two head-to-head tables hold
every arena deck with Bloodroot Apothecary or Psychosis Crawler:
blc-animated-army, blc-squirreled-away, atraxa-superfriends,
azorius-counters; and blc-peace-offering, mkc-blame-game,
mkc-deep-clue-sea, dsc-endless-punishment.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blockignorespoison` | the two above | 160000–160015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| head to head against `heuristic-blockexactkills` | the two above | 160100–160115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with the change | curated | 160200–160207 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58 | 7 / 3, 14 split |
| the same, `feat/bot-r11-blocks1-1` | curated | 160200–160207 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73 | 8 / 3, 13 split |

Against the pin, 45 of 48 games have the same winner on both builds; of
the three flips, two went to the build without the change. In 8
all-heuristic games with decision logs on the two tables (seeds
162000–162003), 62 block declarations held a block, and neither rule
decided one. The windows are too rare for the games to tell. The
changes are kept because each removes a clearly wrong decision, with no
regression in the games or the suite.

## Judged positions, judged19: the round after #7131 (#3615, S75)

judged18's method on develop `42a4048f4` (#7131 merged), with fresh games.
240 all-heuristic four-seat games on 20 new lineups, drawn the way
judged18 drew them (ten of two curated or wide decks and two precons from
different sets, five of three and one, five of one and three), with
Python's `random.Random(149000)` and checked against every earlier judged
lineup on #3615. Table *t* (1–20) played 12 games at seeds 149000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened). 0 stalls, 0 draws,
median game 13 rounds.

The sample is judged18's: windows with two or more distinct non-mana
moves and no two moves sharing a label, weighted ×4 for a seat that lost,
×3 for rounds 4–10 and ×1.5 for three or more non-mana moves, at most one
window per game and kind, and per table 5 target, 3 activate, 2 cast,
2 block, 2 attack, 1 pass/hold, 1 choice and 1 land on odd tables: 330
windows, 295 of them from seats that lost. A cast or activate window
needs an empty stack *and* no stack item: six windows first drawn with
the bot's own trigger or activation on the stack were redrawn. One blind
judge per table saw judged18's sheet. Second reviewers re-derived the 37
clear windows the bot got wrong, with its move shown: 29 kept, 3
arguable, 5 where the judge misread the board (three were double blocks
the judge took for single ones). Two more were marked arguable where the
call was close. `suite run` reproduced the in-game pick on all 330.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged18 | judged17 |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (19, 0) | 36 (90%, 77–96) | 4 (10%) | 31 (78%) | 12% | 8% |
| activate | 60 (25, 3) | 52 (87%, 76–93) | 8 (13%) | 50 (83%) | 3% | 8% |
| target | 100 (35, 14) | 88 (88%, 80–93) | 12 (12%) | 80 (80%) | 15% | 25% |
| block | 40 (13, 7) | 39 (98%, 87–100) | 1 (2%) | 38 (95%) | 5% | 5% |
| attack | 40 (30, 0) | 40 (100%, 91–100) | 0 (0%) | 29 (72%) | 5% | 2% |
| pass / hold | 20 (6, 0) | 19 (95%, 76–99) | 1 (5%) | 16 (80%) | 10% | 3% |
| choice | 20 (8, 6) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 20% | 5% |
| land | 10 (4, 1) | 9 (90%, 60–98) | 1 (10%) | 9 (90%) | 10% | 0% |
| **all** | **330 (140, 31)** | **303 (92%, 88–94)** | **27 (8.2%, 6–12)** | **271 (82%)** | 10% | 9% |

New issues: #7146 (Skullclamp's draws), #7147 (a pick from a revealed set
takes the weaker card), #7148 (player picks blind to who gains), #7149
(Commander's Sphere sacrificed while its mana is needed), #7150 (free
value passed over on the bot's own turn). The other misses are windows on
#7099, #6699, #6765 and #7061, and two on #3615.

**In the suite.** 68 more `judged` positions: the 27 disagreements with
the bot's move as a reject (25 in `known-misses.txt`), the 33 windows only
the pin misses, and one agreement per kind. Seven judged18 lines are
dropped from `known-misses.txt`: develop now passes them.

### Skullclamp's draws (#7146)

`Config.PriceClampDraws` (`clamp_draws.go`, `heuristic-noclampdraws`
without it). Skullclamp's rows declare no purpose, so its equip had the
flat activation price, or `idleEquipMove` when it moved off a creature.
Now an equip that puts its new host's toughness at 0 (the Equipment's
static "Attached creature gets +a/−b" row against the host's toughness
less its marked damage), on an Equipment with a "Draw N cards" trigger,
is priced as `drawsValue` of those cards less `sacrificeLoss` of the
creature. A commander is never clamped. `judged-d4e01848-832-s1` and
`judged-792813ba-1903-s0` now pass, and no other position changes.

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-noclampdraws`: precon OTC, precon DSC and wide table 2 (every deck but one holds Skullclamp), both seatings of each deal, seeds 151500–151531 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0; pairs 3 / 3 / 90 split |
| `boteval strength --tables precon` against the pin, with the change | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; pairs 5 / 3 / 16 |
| the same deals on develop `42a4048f4` | 48 | the same: every game the same winner on the same turn |
| strength suite | 1,301 positions | 1,123 (judged 758 / 936), the pin 498; with the switch off 1,121 |

The games cannot tell it from noise: a clamped creature is a small edge,
and the draws re-randomise the rest of the game. The fix is kept because
it removes a clearly wrong decision with no regression in games or the
suite. What #7146 still has: the first equip of an unattached clamp
still prices a big host flat over an elf (`judged-d4e01848-821-s1`), a
clamp on a creature a later sacrifice kills (`judged-fe3289e2-1638-s2`),
and a chump block's death draw (`judged-d4e01848-1784-s1`).

## A held X draw keeps its X (#6770, draws2)

`Config.InstantKeepsHeldX` (`held_xdraw.go`, `heuristic-instantshrinksx`
without it). Outside the bot's own main phase and the end step before its
turn, a cast, activation or mana sink waits when it would leave a draw
held for that end step (Pull from Tomorrow) a smaller X and the draw's
price falls by more than the spend is worth. The window is curated 150000,
game `2375e93c`, seat 0, round 9 (`judged-2375e93c-1835-s0`): Return of
the Wildspeaker's +3/+3 mode over one tapped Wurmcoil Engine in an
opponent's main phase took Pull from X=9 to X=3. Develop misses the
position; the pin passes it.

Measured 2026-12-22 UTC on develop `42a4048f4` plus the change, curated
table A (mono-red-aggro, simic-ramp, esper-control,
mono-black-aristocrats) unless noted, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation,
turn budget 60, `--block-grace 0`, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-instantshrinksx`, both seatings | 151000–151047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| `boteval strength --seeds 8` against the pin, curated tables | 152000–152007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 split |
| the same, develop's binary | 152000–152007 | 48 | 34 / 14: every game the same winner, one a turn later | 13 / 3, 8 split |
| strength suite | | 1,144 positions | 1017 (develop 1016 of the same 1,144); `judged-2375e93c-1835-s0` passes, no new miss | |

All-heuristic self-play on table A, seeds 150000–150023 (24 games, decision
logs): the guard fired in 9 windows over 2 seat-games. In the deal above,
Pull from Tomorrow was cast for X=9 in the end step (develop: X=3). It did
not move the half-the-games bar of #6593: Pull from Tomorrow was cast in 6
of the 18 seat-games where it was offered, the same as develop. The head
to head is a mirror, so the switch is kept for the wrong decision it
removes, with no regression in games or the suite. #7155 is the cause
upstream of this window: the pump mode is priced at the generic floor.

## Blocks, judged blind (blocks2): the cheaper creature spent (#7140, S75)

**Windows.** Two of #7140's three windows from blocks1's blind audit:
t05w03 (seed 141503, round 8, seat 0), Kessig Flamebreather chumping
Adeline so Veyran later trades with a Human, and t09w03 (seed 141907,
round 15, seat 0), Trostani as a deathtouch Wurm's partner on The Lord
of Pain. As for #7142, the frozen views could not be re-captured, so
each is a hand-built `judged` / `block` position cut down to the
review's facts: `blocks2-spend-adeline-s0` and
`blocks2-spend-menace-pair-s0`. Both fail on `feat/bot-r11-blocks2-1`
and pass with the change, and `TestBlocks7140Positions` holds them to
the switch. The suite goes from 1022 to 1024 of 1151, with no other
position changed; the pin passes 479. The third window, t04w12 (Siren
Stormtamer and Yuriko on Professional Face-Breaker at 6), is not
reproduced on a cut-down board: there the bot's first block is a double
block on Scrawling Crawler instead, so it needs the real view.

`judged-8b0e9057-535-s1` (#6701) now also passes with
`BlockKillSaves` off, since the double block on Teysa is charged the
Master of Etherium her damage would kill. `TestBlockKillTheAttackerCanSaveIsNoKill`
turns `BlockSpendsCheapest` off too, so it still isolates its own switch.

**The change.** `Config.BlockSpendsCheapest` (`block_spend.go`); the
rules are in
[bot.md](bot.md#a-block-spends-the-cheaper-creature-7140-blocks2-s75).
`block_spend_test.go` fails with the switch off.

**Games.** As for #7142 above. The head-to-head tables are curated and
wide decks that chump and gang often: selesnya-tokens, mardu-vampires,
izzet-spellslinger, golgari-reanimator; and otc-most-wanted,
dimir-ninjas, jund-landfall, orzhov-aristocrats.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blockspendsany` | the two above | 161000–161015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 1 / 1, 30 split |
| `boteval strength --seeds 8` against the pin, with the change | curated | 160200–160207 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73 | 7 / 2, 15 split |
| the same, `feat/bot-r11-blocks2-1` | curated | 160200–160207 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58 | 7 / 3, 14 split |

Against the pin, 47 of 48 games have the same winner on both builds,
and the flip (seed 160201) went to the change. The games cannot tell it
from noise. It is kept because it removes two clearly wrong declarations,
with no regression in the games or the suite.
## A spell mode's team pump (#7155, rows3)

`Config.PriceModeTeamPumps` (`mode_team_pump.go`, `heuristic-modepumpflat`
without it). Return of the Wildspeaker's second mode now declares
`team_pump` +3/+3 with `team_pump_except_subtype` `Human`, and a cast of
that mode alone is priced as an activated team pump is, in place of the
mana-value proxy (1.80). The position is `judged-f4529dcd-1597-s2`: the
issue's game `4797f0f7`, seat 2, seq 1597, replayed on develop `5a79ba555`
(game ids are random per run): its own main phase, Kodama's Reach on the
stack, no creature, and the bot cast the pump. Develop and the pin miss
it. The frozen view carries the new declaration on the card's pump mode,
added as the server now sends it.

Measured 2026-12-22 UTC on develop `5a79ba555` plus the change, curated
table A (mono-red-aggro, simic-ramp, esper-control,
mono-black-aristocrats) unless noted, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation,
turn budget 60, `--block-grace 0`, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-modepumpflat`, both seatings | 151000–151047 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 | 4 / 3, 41 split |
| `boteval strength --seeds 8` against the pin, curated tables | 152000–152007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 mirror |
| the same, develop's binary | 152000–152007 | 48 | 34 / 14: every game the same winner, five a turn or more apart | 13 / 3, 8 mirror |
| strength suite | | 1,234 positions | 1081 (develop 1080 of the other 1,233); the new position passes, no new miss; pin 489 | |

All-heuristic self-play on table A, seeds 150000–150023 (24 games,
decision logs): develop cast the pump mode in 4 windows, the four of the
issue's table (no creature; an opponent's main over a tapped Wurmcoil;
a lone Hydroid Krasis; 16 creatures before a wide attack). With the
change the first three pass (two hold Pull from Tomorrow for the end
step, X=9 and X=5), and the pump was cast twice, both on a 16-creature
board: once after blocks (+43.29) and once before combat for the kill
(+23.80). The head to head is noise, as a card in one deck of four
makes it; the switch is kept for the wrong casts it removes, with no
regression in games or the suite.

### Goblin Surprise's pump mode (#7188, duel1)

Goblin Surprise's first mode ("Creatures you control get +2/+0 until end
of turn") declares `team_pump` +2/+0, so `PriceModeTeamPumps` prices it
as above; the tokens mode is unchanged. Tests:
`TestGoblinSurprisePumpModeDeclaresItsTeamPump` (the catalog) and
`TestGoblinSurpriseMakesGoblinsOnAnEmptyBoard` (the pump with no creature
is not cast; with the switch off the proxy casts it). The card is in the
`standard-goblin-rush` deck only, so the games are Standard 1v1 through
`botarena.Play` with `Lists` and `StartingLife: 20`, the curated Standard
decks from the `work/s82-cards` dump, lockstep, `BlockGrace` off, turn
budget 40, both seatings, on `feat/bot-r11-rows3-1` plus the change,
2026-12-22 UTC, no stalls:

| run | seeds | games | today's seat wins | deal pairs won both ways (today's / `heuristic-modepumpflat`) |
|---|---|---:|---|---|
| Goblin Rush mirror | 202000–202039 | 80 | 42 / 80, 52.5% (41.7–63.1) | 4 / 2, 34 split |
| today's Goblin Rush against the flat Overgrowth | 202000–202039 | 80 | 21 / 80, 26.2% (17.9–36.8) | |
| today's Overgrowth against the flat Goblin Rush | 202000–202039 | 80 | 62 / 80, 77.5% (67.2–85.3) | |
| the three together | | 240 | 125 / 240, 52.1% (45.8–58.3), Elo +14 | |
| `boteval strength --seeds 8` against the pin, curated tables | 1000–1007 | 48 | 30 / 48, 62.5% (48.4–74.8), Elo +89: every game the winner develop `a27a19a08` had, four a turn or more apart (rows3-1's) | 8 / 2, 14 split |
| strength suite | | 1,234 positions | 1086 (develop 1085 of the other 1,233), the pin 489, no new miss | |

Before, all 66 casts in 120 self-play games were the pump in the bot's
own first main phase with nothing attacking, nine with no creature. With
the change, 40 decision-logged mirror games (seeds 200100–200119) cast it
54 times: the two Goblins at an opponent's end step 40 times (8 of them
with no creature of the bot's), the pump after blocks 10 times, and the
pump before combat 4 times, each a lethal line. The games are noise, as
one card in one deck makes them; the declaration is kept for the wrong
casts it removes, with no regression against the pin or in the suite.

### A tapped rock's sacrifice, and the clamp's host (#7149, #7146)

`Config.SacrificedRockUntaps` (`sacrificed_rock.go`,
`heuristic-tappedrocksac` without it). A mana rock that its own row
sacrifices was charged its board value, and a tapped permanent's board
value is discounted for being tapped. That discount is for this turn
only. A tapped Commander's Sphere cost 0.55, so "Sacrifice this
artifact: Draw a card" netted +0.65 over the bar. Now a tapped rock that
untaps as usual costs its untapped value (1.00), and the draw nets +0.20,
under it. A spare rock (`spare_mana.go`) still costs
`SpareManaSourceCost`, so a Sphere the hand no longer needs is cashed in.
`judged-0cd3667a-561-s0` (the only green source on turn 4) and
`judged-c996218c-1466-s2` (the seventh mana for Broodmate Tyrant) now
pass.

`Config.ClampKillsFirst` (`clamp_draws.go`, `heuristic-clampanyhost`
without it). An equip of a clamp onto a creature it does not kill kept
the flat activation price (+0.90), over the equip onto a 1/1 elf that
draws two (+0.45). While an equip of the same clamp onto another of the
bot's creatures kills it for a price over the bar, the surviving host's
equip is now priced 0.05 under that. In `judged-d4e01848-821-s1` the
clamp no longer goes on Turntimber Sower, but the window still misses:
Thrill of Possibility (+0.60) now outranks the elf's equip, which pays
the elf's whole board value (1.95) for two cards (2.40).

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-tappedrocksac`: the six precon tables (every deck holds Commander's Sphere), both seatings of each deal, seeds 153000–153007 | 96 | 46 / 96, 47.9% (38.2–57.8), Elo −14; pairs 0 / 2 / 46 split |
| head to head against `heuristic-clampanyhost`: the six precon tables, seeds 155000–155003 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every pair split |
| `boteval strength --tables precon` against the pin, with both changes and #7148's (`feat/bot-r11-picks2-2`), seeds 156000–156003 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; pairs 11 / 2 / 11 split |
| the same deals without them (`feat/bot-r11-judged19-1` on develop `5a79ba555`) | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; 47 of 48 games the same winner, one flipped to today's |
| strength suite | 1,301 positions | 1,123 → 1,125 (judged 758 → 760), the pin 498, no new miss |

Neither switch can be told from noise in games: Sphere's draw and a
clamp's host are small edges. Both are kept because they remove a
clearly wrong decision with no regression in games or the suite.

### A clamped creature's Equipment stays (#7243)

`Config.ClampKeepsEquipment` (`clamp_equipment.go`,
`heuristic-clampequipped` without it). `Config.PriceClampDraws` charged
the creature a clamp kills its whole board value, keywords and pump from
its own Equipment included. But an Equipment does not die with its
creature: it stays on the battlefield and takes its grant to the next
host. Swiftfoot Boots' hexproof and haste added 2.10 to the loss of a
Birds of Paradise (data26, wide 53111 A, turn 11: the equip priced
−2.15). Lightning Greaves' haste and shroud added 1.10, enough to pass
on two cards for a 1/1 elf. The creature is now priced without the
power, toughness and keywords its attached Equipment's static rows grant
("Attached creature gets +N/+M and has …", "… has …"). An Aura's grant
is still charged, because the Aura goes with the creature. A keyword
granted until end of turn (Localized Destruction's indestructible, 56603
A) is still charged too, because the view does not mark it as
temporary. Unit tests: `TestClampTakesTheCardsFromACreatureWearingEquipment`,
`TestClampPricesBootedBirdsAsTheBareBirds` and
`TestClampTakesOffAnEquipmentPump`, each failing with the switch off.

Measured 2026-12-22 UTC on develop `01fb93709` (roll-up 30) plus the
change. Decks come from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. Lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-clampequipped`, `--tables all`, seeds 260000–260015 | 160 | 80 / 80, 50.0% (42.3–57.7), Elo +0; every pair split |
| against the pin, `--seeds 8` (curated, 1000–1007), branch and develop | 48 | 30 / 18 on both, 62.5% (48.4–74.8), Elo +89; all 48 games identical |
| data26's 33 flipped deals (develop against `26468e061`), branch against develop | 33 | all 33 identical |
| strength suite | 1,311 | 1,148 on both (judged 783), the pin 501, no new miss |

The games can't tell the switch apart. In 53111 A the bare Birds still
prices at −0.05 against two cards (its flying is 1.50 of a 1.95 body), so
the game does not change. It is kept for the price it fixes.

### Player picks by who gains (#7148)

`Config.PricePlayerPickGains` (`player_picks.go`,
`heuristic-playerpickharm` without it). A "target player" or "target
opponent" pick was priced as harm to the opponent the bot fears most,
whoever gains from the choice.

- Oblivion Sower takes every land card the target owns in exile. The pick
  is now worth 1.00 plus a land (`ManaSource`) for each one already
  there, with the usual price only as a tie-break.
  `judged-a56e3e03-1049-s2` (two lands in exile at heuristic0) passes.
- "Target player mills N cards" (Hedron Crab) goes to the bot itself
  when a row on its own permanents or commander reads "from / in your
  graveyard" (Lazav, Mirko, Unshakable Tail) and its library keeps 30
  cards past the mill, priced `SelfMillWeight` × `Hand` a card. Milling
  an opponent is then worth 0.05 a card. `judged-e2348c1f-1374-s3` and
  judged18's `judged-cdd808dc-685-s2` pass.

Gifts to a chosen opponent (Ms. Bumbleflower's draw) came later:
[Gifts to a chosen opponent](#gifts-to-a-chosen-opponent-7148).

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-playerpickharm`: precon M3C and precon MKC (Oblivion Sower in two decks, Hedron Crab in one), seeds 154000–154011 | 48 | 23 / 48, 47.9% (34.5–61.7), Elo −14; pairs 0 / 1 / 23 split |
| `boteval strength --tables precon` against the pin | 48 | see #7149's table above (both branches together) |
| strength suite | 1,301 positions | 1,125 → 1,128 (judged 760 → 763), no new miss |

### Gifts to a chosen opponent (#7148)

`Config.PriceOpponentGifts` (`opponent_gifts.go`,
`heuristic-giftatthreat` without it). A "target opponent" pick that gives
the opponent a card, a token or life was priced as harm, so the gift went
to the seat the bot fears most. It is now read from the trigger's label
and priced by `giftsValue`. A card given to the player whose turn it is
costs half a card more, and one drawn outside its drawer's turn is worth
a token beside Tataru Taru. Generous Plunderer's reflexive prompt names no
row, so its gift is known by the source's two rows.

`judged-e0205111-1501-s0`, `judged-c2908436-1131-s2` (Ms. Bumbleflower),
`judged-c0709acc-1450-s3` (Generous Plunderer) and
`judged-75853e3d-1318-s3` (a forced draw) pass.

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-giftatthreat`: the first curated table (Generous Plunderer) and precon BLC (Ms. Bumbleflower), seeds 157400–157411 | 48 | 28 / 48, 58.3% (44.3–71.2), Elo +58; pairs 5 / 1 / 18 split; no difference detectable |
| strength suite, on develop `47c6ad6ab` | 1,514 positions | 1,302 → 1,306, no new miss |

## Landfall rows that pay by a count, a cost or a land type (#7135, S75)

lands7's audit (#6765) judged the land played before Mossborn Hydra, Seer's
Sundial and Titania, Nature's Force a clear mistake: their rows declared no
`landfall_payoff`. They now declare `doubles_counters`, `cost` (with `draws`)
and `land_subtype` (with `tokens`), read by `Config.LandfallPayoffKinds`
(`landfall_kinds.go`); `heuristic-landfallplain` reads those rows as no
landfall row. Unit tests, each failing with the switch off:
`TestMossbornHydraIsCastBeforeTheLand`,
`TestSeersSundialIsCastBeforeTheLandWhenTheDrawIsPaid`,
`TestTitaniaIsCastBeforeAForest`; and two that keep the land first,
`TestSeersSundialWaitsWhenTheDrawCannotBePaid` and `TestTitaniaWaitsForAMountain`.

Measured 2026-12-22 UTC on develop `5a79ba555` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls. Tables:
the wide jund-landfall table (Mossborn Hydra), the m3c precons (Seer's
Sundial in m3c-tricky-terrain) and the dsc precons (Titania in dsc-jump-scare).

| run | seeds | games | result | deal pairs |
|---|---|---:|---|---|
| head to head against `heuristic-landfallplain` | 151000–151015 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| against the pin | 152000–152007 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 9 / 1, 14 split |
| against the pin, develop `5a79ba555`, same deals | 152000–152007 | 48 | the same: 44 games identical, 4 the same winner on another turn | 9 / 1, 14 split |
| strength suite | | 1,233 | 1,080 on both; judged 715 / 868, no new miss | |

In 12 four-heuristic games per table (seeds 151000–151011), the switch's rows
came up beside a land drop 7 times. Titania went before the land twice. Once
a 9.78 Hydra Omnivore cast came first. The Hydra once, and the Sundial three
times, stayed behind the land because of `LandfallPayoffFirst`'s
biggest-other-cast check (Tannuk at five, Desert Warfare at four), not this
switch. The games can't tell the change apart; it is kept for the decisions
it fixes.

## A searched shockland and a basic for next turn (#7184, S75)

`Config.SearchLandFit` ([bot.md](bot.md#a-searched-shockland-pays-for-its-life-and-a-basic-counts-next-turn-7184-s75))
fixes the two judged20 land searches of #7184: `judged-6946637d-1115-s3`
(Watery Grave over Underground Sea) and `judged-ab85b87b-617-s0` (an
Island over the Forest Kynaios and Tiro needs). Both leave
`known-misses.txt`; `search_land_fit_test.go` pins them and a shockland
still taken over a basic of one of its colours. Runs: the `judged20-1`
branch (`959cc2a6b`) plus the change, `boteval strength`, lockstep,
rotation, turn budget 60, curated tables, the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchlandflat` | 171000–171015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; deal pairs 3 / 2 / 43 split |
| `heuristic` vs `heuristic-pinned`, the change | 171100–171107 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; pairs 10 / 1 / 13 |
| `heuristic-searchlandflat` vs `heuristic-pinned`, same deals | 171100–171107 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154; pairs 11 / 1 / 12 |

38 of the 48 pin games end the same way both runs. Strength suite: 1136
of 1302 against 1134 without the change, the pin 505 on both, and no
other position changes its answer. The change is kept for the two
decisions it fixes; the games do not tell it apart from noise.

## Activations that only cost the bot (#7183, S75)

`Config.RefuseEmptyActivations` ([bot.md](bot.md#an-activation-that-only-costs-the-bot-7183-s75))
fixes the two judged20 activations of #7183: `judged-9d3d033c-616-s0`
(Hourglass of the Lost exiled at X = 0) and `judged-9dc5766f-1253-s0`
(Glass-Cast Heart's Vampire made into the bot's own Marauding Raptor).
Both leave `known-misses.txt`; `empty_activations_test.go` pins them, the
Hourglass with counters and the Heart without the Raptor. The 15 frozen
views that show Marauding Raptor's or Glass-Cast Heart's rows now carry
their new declarations (`entering_damage` 2; the Vampire's 1/1 lifelink
body), as a live view sends them (additive, no other field touched).
Runs: stacked on `feat/bot-r11-acts3-1` (#7184) over `judged20-1`,
`boteval strength`, lockstep, rotation, turn budget 60, the LCC and M3C
precon tables (every arena deck holding one of the three cards), the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-emptyactivations` | 172000–172015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; every deal pair split |
| `heuristic` vs `heuristic-pinned`, the change | 172100–172107 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66; pairs 3 / 0 / 13 |
| `heuristic-emptyactivations` vs `heuristic-pinned`, same deals | 172100–172107 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66; pairs 3 / 0 / 13 |

29 of the 32 pin games end the same way both runs. Strength suite: the
two positions pass, the pin is unchanged at 505, and no other position
changes its answer. The windows are rare in play; the change is kept for
the two decisions it fixes.

## Games lost holding an answer (survive1): a ward's life paid to stay alive (#7168, S75)

**Games.** 81 all-heuristic four-seat games on develop `a27a19a08`
(roll-up 25). Twenty tables, each a curated or wide deck, a precon, a
curated or wide deck and a precon, drawn with Go's `math/rand` seeded
153000; table *t* deal *g* is seed 153000 + 100·*t* + *g* (deals 0–3 of
every table, and deal 4 of two). Lockstep, rotation, `BlockGrace` off,
turn budget 60, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. No stalls. A throwaway observer
over `botarena.Play` kept each seat's windows from the round before its
death: life, hand, board, stack, the attackers and the moves offered.

**Method.** For each seat that died to life or commander damage on an
opponent's turn (221 deaths, 189 of them in combat), every instant-speed
cast or activation offered during that combat was tagged from its oracle
text (a fog, removal, a counter, a tap, life gain, protection, a
sacrifice outlet), and the blocks offered were matched greedily against
the attackers. Each flagged death was then read by hand: would the answer
or the block have kept the seat alive through that turn?

**Findings.** 4 deaths were decisions with an answer that would have
saved the seat:
- a ward's life declined below the floor (153001, #7168, fixed here);
- Take the Bait held through a lethal attack, twice (154501, 154403,
  #7169, `feat/bot-r11-survive1-2`);
- Spore Frog bounced on the attacker's turn without being sacrificed in
  response for its Fog (153500, #7172, open, tier 3).

The other flagged deaths had no saving answer: one removal or one block
against two or more lethal attackers, a sacrifice outlet with nothing to
gain, an answer already cast, or lands lost to annihilator. No death came
from a block the bot left undeclared; #6791's chumping is another lane's.

**The change.** `Config.WardPaysToSurvive` (`ward_survive.go`); the rule
is in [bot.md](bot.md#a-wards-life-paid-to-stay-alive-7168-s75).
`TestWardPaysToSurvive` fails with the switch off. Replayed with it, seed
153001's m3c-tricky-terrain pays the 2 life, lives through round 10 and
dies in round 11 (the winner is unchanged).

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-wardfloor` | audit table 0, precon DSC (both hold Valgavoth) | 153500–153515 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with it | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| the same, develop `a27a19a08` | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| strength suite | | | 1,233 positions | 1085 both on develop and with it; the pin 489; no new miss | |

All 48 games against the pin had the same winner on the same turn on
both builds. The window is rare and did not come up in the head to head;
the change is kept because it removes a clearly wrong decision with no
regression in games or the suite.

## Games lost holding an answer (survive1): a fog that does something else (#7169, S75)

The games and the method are survive1's: 81 all-heuristic four-seat
games on develop `a27a19a08`, seeds 153000 + 100·*t* + *g* on twenty
mixed tables, each death on an opponent's turn read for an answer or a
block that would have kept the seat alive (#3615). Twice the answer was
Take the Bait, held through every combat window of the attack that
killed its holder:
- seed 154501, round 12: mkc-blame-game on 16 life, 23 flying damage
  from Thrummingbird and Atraxa, nothing to block a flier with;
- seed 154403, round 18: mkc-deadly-disguise on 4 life, 7 lands
  untapped, Dragonlord Ojutai's 5.

Take the Bait declares `prevent | combat_grant`, so `defensiveAnswerOnly`
kept it off the shield price. **The change**, `Config.ShieldsWithExtras`
(`shield_save.go`), is in [bot.md](bot.md#mana-held-up-for-an-instant-6596-s75):
a spell that declares `prevent` and `shields_controller` takes the
shield price whatever else it declares, and eleven catalog fogs now
declare `shields_controller`. `TestFullShieldIsCastAgainstALethalAttack`
fails with the switch off; `TestFullShieldsDeclareShieldsController`
pins the declarations.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-pureshields` | precon MKC (two decks with Take the Bait), wide 2 (group-hug's Arachnogenesis) | 153600–153615 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11 | 2 / 3, 27 split (all five on wide 2) |
| head to head against `heuristic-pureshields` | survive1 tables 14 and 15 (the two losses above) | 154400–154415 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with it | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| the same, develop `a27a19a08` | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| strength suite | | | 1,233 positions | 1085 both on develop and with it; the pin 489; no new miss | |

All 48 games against the pin had the same winner on the same turn on
both builds. The head to heads are noise: a lethal attack into a held
Take the Bait is rare. The change is kept because it removes a clearly
wrong decision with no regression in games or the suite.

## Mulligan audit (mull1): kept hands against the same hands thrown back (#3615, S75)

`TestMulliganAudit` (botarena, opt in with `MULLAUDIT=1` and a dump)
plays all-heuristic precon games, lockstep and rotated, then replays each
deal with one seat forced the other way at one mulligan window: a
mulligan it took is kept, and a marginal keep (two lands or fewer, five
or more, or no spell its lands' colours cast by three mana) is
mulliganed. The game before that window is the same, so each pair is one
hand kept against the same hand thrown back.

```
MULLAUDIT=1 MULLAUDIT_GAMES=20 CMDCTRL_SCRYFALL_DUMP=<dump> MULLAUDIT_OUT=/tmp/audit.jsonl \
  go test ./internal/botarena/ -run TestMulliganAudit -v -timeout 4h
```

Develop `a27a19a08`, the six precon tables, seeds 155000–155019 on
table 0 up to 160000–160019 on table 5: 120 games (480 seat-games, 136
mulligans) and 335 replays. Every game had a winner.

| windows | pairs | bot's choice: wins | other choice: wins | won only with bot's / only with other | missed land drops, own turns 2–4 (bot / other) |
|---|---:|---|---|---|---|
| mulligans it took | 136 | 33, 24% (18–32) | 27, 20% (14–27) | 25 / 19 | 0.31 / 1.22 |
| — one land | 81 | 19, 23% (16–34) | 16, 20% (13–30) | 15 / 12 | 0.26 / 1.33 |
| — one that cost a card | 27 | 6, 22% (11–41) | 3, 11% (4–28) | 6 / 3 | 0.37 / 1.52 |
| marginal keeps | 199 | 52, 26% (21–33) | 41, 21% (16–27) | 33 / 22 | 0.41 / 0.28 |
| — two mana lands | 147 | 34, 23% (17–31) | 26, 18% (12–25) | 23 / 15 | 0.54 / 0.26 |
| — two lands, one castable spell at 2 or less, no ramp (#6702's shape) | 34 | 6, 18% (8–34) | 5, 15% (6–30) | 4 / 3 | 0.47 / 0.26 |
| — five lands or more | 25 | 8, 32% (17–52) | 7, 28% (14–48) | 5 / 4 | 0.00 / 0.24 |

No keep or mulligan rule loses to the other choice. The London bottom
had two wrong shapes in 105 picks, fixed by `Config.OpeningBottomSpells`
(#7179, [bot.md](bot.md#which-cards-a-keep-puts-on-the-bottom-3615)): five
lands and one spell kept in six (155006, 160005, 160012) or four and one
in five (155019), and an off-colour seven-drop kept over Talisman of
Hierarchy (160008).

| measurement | result |
|---|---|
| the five windows replayed (`MULLAUDIT_JOBS`) | all five picks change: a land under, or Benthic Anomaly; wins 1 of 5 on, 2 of 5 off; casts by own turn 4, 12 on and 8 off |
| head to head against `heuristic-floodbottoms`, precon, 161000–161011 | 72 / 72 of 144, 50.0% (41.9–58.1), Elo +0, pairs 0 / 0 / 72 |
| on against the pin, precon, 161000–161007 | 57 / 39 of 96, 59.4% (49.4–68.7), Elo +66, pairs 15 / 6 / 27 |
| off against the pin, same deals | identical: 57 / 39, pairs 15 / 6 / 27 |
| strength suite | 1085 / 1233, no new misses |

The shapes need two mulligans or more, so no deal of the head to head
reached one; the switch is kept for the wrong picks it removes, with no
regression.

## Life a rider or a Harmful row pays (#7187, S75)

Data24 (#3615) replayed the games roll-ups 23 and 24 and #7131 flipped
toward the pin. In precon DSC 54404 B, dsc-jump-scare's Staff of
Compleation paid 3 life on turns 3 and 4 to proliferate with no counter
on the table (+1.19), because #7117 had charged the declared draw its life
(+2.12 to +0.72) while the two rows that declare nothing priced kept the
LifePayoff proxy. "Pay 1 life: Destroy target permanent you own" at its
own Forest was +1.13.

The catalog declares the proliferate row's `proliferate: 1` rider (#7041)
and the destroy row's clause `Harmful`. `Config.RiderRowsPayLife`
(`declared_life.go`, `heuristic-riderlifeproxy` without it) charges a
rider-only row the life it pays and prices it at the rider alone, without
`ActivateBase`, and charges a row that picks through a Harmful clause too.
On that window the proliferate is −0.36, the destroy −0.17 and the draw
+0.72. Tests: `TestProliferateWithNoCounterIsNotPaidFor`,
`TestProliferateIsPaidForWithCountersToGrow`,
`TestDestroyingItsOwnLandIsNotPaidFor`.

Measured 2026-12-22 UTC on the precon tables that hold the Staff (DSC, M3C,
MKC), lockstep, rotation, both seatings of every deal, `BlockGrace` off,
turn budget 60:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-riderlifeproxy` | 160000–160015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 | 1 / 0, 47 split |
| against the pin, with the change | 161000–161007 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73 | 7 / 2, 15 split |
| against the pin, `feat/bot-r11-design3-1` (the base), same deals | 161000–161007 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58; 47 of 48 the same winner | 6 / 2, 16 split |
| strength suite | | 1,233 positions | 1,080 on both (pin 489), no new misses | |

The head to head is noise: one card in three decks. It is kept because it
removes a clearly wrong decision with no regression. The m3c-tricky-terrain
seat still proliferates a board of counters (+3.69 to +15.59, 54508 B).

## A Fog creature against a lethal attack (#7172, S75)

**The window.** Spore Frog's row ("Sacrifice this creature: Prevent all
combat damage that would be dealt this turn") was held through a lethal
attack: survive1's seed 153500 (round 14) group-hug let Ephara's
Dispersal bounce it in the attacker's precombat main and died to 26
flying power at 26 life, and a unit board shows the same row held in the
declare blockers step with nothing on the stack and 14 unblocked at 10
life. `Config.FogBeforeRemoval` (`fog_removal.go`); the rule is in
[bot.md](bot.md). `TestSporeFrogIsSacrificedUnderTheBounceBeforeALethalAttack`
and `TestSporeFrogIsSacrificedAgainstLethalOnceBlocksAreKnown` fail with
the switch off; six more tests pin the cases that keep today's price (an
attack far from lethal, blockers at home, creatures that can't attack,
after combat, an attack at another seat, a Fog already on the stack).

**Measured** on develop `a27a19a08` plus the change (the branch is rebased on `455ec7d47`, a test-only change); decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
lockstep, rotation, `BlockGrace` off, turn budget 60. group-hug is the
only arena deck with Spore Frog, so the head to head is on two of
survive1's tables that hold it.

| run | tables | seeds | games | result | deals won both seatings (on / off / split) |
|---|---|---|---:|---|---|
| head to head against `heuristic-nofogsave` | jund-landfall, mkc-deep-clue-sea, group-hug, dsc-death-toll | 163000–163015 | 32 | 15 / 32 | 0 / 1 / 15 |
| the same | mono-white-weenie, m3c-tricky-terrain, group-hug, dsc-endless-punishment | 163100–163115 | 32 | 16 / 32 | 0 / 0 / 16 |
| head to head, both tables | | | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11 | 0 / 1 / 31 |
| `boteval strength --seeds 8` against the pin | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2 / 17 |
| strength suite | | | 1,233 positions | 1085 (develop 1085), the pin 489, no new miss | |

Against the pin all 48 games had the same winner on the same turn as
develop on the same seeds. Sixteen all-heuristic games on the two tables
with every decision logged offered the Frog's row 339 times; none was a
removal at the Frog, and no declare blockers window was lethal, so the
rule did not fire. The one deal the switch-off side won in both seatings
(163002) did not reach it either: the same deal went the other way in an
earlier run of the same pair, so it is run-to-run variance. The change is
kept because it removes a clearly wrong decision with no regression in
games or the suite.

## A fight prompt priced by the fight, and Summoner's Sending's counter (#6763, S75)

Two of #6763's judged windows. `judged-e2dc5484-884-s0`: Grothama,
All-Devouring grants every other creature "whenever this creature attacks,
you may have it fight Grothama", and Valgavoth (a 5/5 attacking unblockably
in the air) said yes to the 10/8 and died. `Config.PriceFightPrompts`
(`fight_prompt.go`) answers the bot's own fight prompt by `fightValue`, the
price of a targeted fight. `judged-031e12fe-1316-s2`: Summoner's Sending
exiled a two-drop when an opponent's Grothama or Kykar would also have put
a +1/+1 counter on the Spirit. The exile now declares `exile_counter_at: 4`
(a new additive target-entry field), and `Config.PriceExileTokenCounter`
adds the counter to a pick of that mana value. The two strength views
holding a battlefield Sending carry the field as a live view sends it
(additive, no other field touched). Both windows pass and leave
`known-misses.txt`. `heuristic-freefights` seats both switches off.

Measured on `feat/bot-r11-judged20-1` (`959cc2a6b`, on develop `a27a19a08`)
plus this change, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-freefights`, the BLC precon table (Grothama in two decks, Summoner's Sending in a third) | 179000–179047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; deal pairs 1 / 1 / 46 split |
| `boteval strength --tables precon --seeds 4`, against the pin | 179600–179603 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 7 / 6 / 11 |
| the same, on the base | 179600–179603 | 48 | 25 / 23, 52.1%; 46 of 48 games the same winner on the same turn (the two others, BLC 179601, split both ways) |

Strength suite: 1136 of 1302 against the base's 1134, the pin 505 on both,
no new miss. The games can't tell the two apart; the change is kept for the
two decisions it fixes.

## Steel Overseer's free tap and a haste equip onto a fresh attacker (#7150, S75)

Two of #7150's judged windows, free value passed over. In
`judged-13db76d1-3546-s3` Steel Overseer stayed untapped at an opponent's end
step with the bot's turn next, beside a dozen artifact creatures. #7120's
free-tap price read only "each other creature you control", so the row kept
the flat activation price under the bar. `Config.FreeArtifactTeamCounters`
(`free_activation.go`) gives "each artifact creature you control" the same
price, its source included. In `judged-c442010a-1551-s2` Lightning Greaves'
equip {0} stayed on Ureni (cast on an earlier turn, so it attacks without
them) while the summoning-sick Teval sat out. `equip_move.go` compared the two
bodies only. `Config.EquipHasteToFresh` (`equip_haste.go`) prices a haste
Equipment's equip onto a summoning-sick creature of the bot's own, in its
precombat main phase, by the attack the creature then makes
(`attackGivenUp`). A host that entered this turn needs the haste and keeps
it. Both windows pass and leave `known-misses.txt`.
`heuristic-idlefreevalue` seats both switches off.

Measured on `feat/bot-r11-judged21-1` (`6432c0e52`, which carries
`feat/bot-r11-judged20-1`, on develop `a27a19a08`) plus this change, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-idlefreevalue`, the curated tables (Steel Overseer and Swiftfoot Boots in mono-blue-artifacts; Greaves and Boots in mono-white-weenie) | 180000–180007 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; every deal split |
| `boteval strength --seeds 8`, against the pin | 180100–180107 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16 |
| the same, on the base | 180100–180107 | 48 | 31 / 17, 64.6%; 47 of 48 games the same winner on the same turn |
| against the pin, table C alone, branch and base | 180200–180215 | 32 | 22 / 10 on both, 68.8% (51.4–82.0); every game the same winner |

The one game that changed against the base (C 180102, swapped) had the
current side holding izzet-spellslinger and gruul-counters, neither of which
holds Steel Overseer or a haste Equipment, so it is run-to-run variance, not
the change. Strength suite: 1180 of 1371 against the base's 1178, the pin
516 on both, no new miss. The games can't tell the two apart; the change is
kept for the two decisions it fixes.

## Blocks that keep the planeswalker (#7139, S75)

**Windows.** `judged-ff83211e-1056-s1` and `judged-e9b379f8-716-s2` are
judged24's frozen views. blocks1's own two, t12w05 (seed 142206) and
t01w10 (seed 141105), were never captured and their lineups were not kept,
so `blocks1-keep-windgrace-s0` and `blocks1-keep-sorin-s0` are rebuilt by
hand from the issue's table. The Windgrace board already passed before
this change, on `BlockSavesWalkers`: nothing here shows what made the real
one fail. The other three fail with `Config.BlockKeepsWalkerAlive` off
(`TestBlocks7139Positions`). The rule is in
[bot.md](bot.md#a-block-keeps-the-planeswalker-alive-7139-s75).

Measured 2026-12-22 on develop `a6a5d431e` plus the change, the precon
tables, lockstep, both seatings:

| run | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-walkershareonly` | 271390–271391 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| strength suite | | 1,453 positions | 1,252 (develop 1,248 of 1,449), no new miss | |

Every deal split, so 24 games say only that nothing broke. The change is
kept for the wrong decisions it removes.

## Death tokens, clamp draws and the next sweep in a block (#7140, S75)

**Windows.** Four frozen views pass and leave `known-misses.txt`:
`judged-94c1385b-2824-s1` (`BlockPricesDeathTokens`),
`judged-42ac4ba2-2171-s3` (`BlockBeforeOwnSweep`), and
`judged-d4e01848-1784-s1` (#7146) and `judged-7e2e82a8-2457-s0`
(`BlockReadsClampDeaths`). blocks1's t04w12 (seed 141402) was never
captured. `blocks1-spend-stormtamer-s0` rebuilds it by hand with Yuriko
clamped (2/2), which is what lets the double block kill Face-Breaker, and
Fate Unraveler on the attacker's side. There the old bot trades Yuriko
with Scrawling Crawler rather than double-blocking, and the new one
chumps the Crawler with Siren Stormtamer by a narrow margin (7.20 to
7.15). `TestBlocks7140Positions` holds each to its switch. The review of
judged-42ac4ba2 calls the 4/4 Elemental indestructible and card-drawing;
the frozen view shows a plain token, which Bello does not animate. The
answer still holds, for the 4 damage and the Verdict in hand. The rules
are in [bot.md](bot.md#what-a-blocker-and-a-kill-are-worth-7140-s75).

Measured 2026-12-22 on develop `a6a5d431e` plus #7139's change and this
one, the precon tables, lockstep, both seatings:

| head to head against | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| `heuristic-deathtokensfree` | 271400–271401 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| `heuristic-clampdeathblind` | 271410–271411 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| `heuristic-blocksweepblind` | 271420–271421 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |

The strength suite goes from 1,252 of 1,453 to 1,257 of 1,454, with no new
miss; the pin passes 530. The games cannot tell the switches from noise.
They are kept because each removes a clearly wrong declaration.

## Rows that cheat a card out, steals, combat picks and precon rows (#6665, #7022, #7041, #7061, #7081, #7099, S75)

Five switches, described in [bot.md](bot.md). Unit tests show each
difference with its switch off: `unused_rows_test.go`,
`combat_picks_test.go`, `owner_leaves_test.go`, `precon_rows_test.go` and
`own_cast_life_test.go`.

Measured 2026-12-22 on the precon tables, lockstep, both seatings, seeds
7300–7301 (24 games). The head to heads ran on develop `a6a5d431e` plus the
five switches, the pinned run and the suite on `4c0cc390d` with #7139 and
#7140 too:

| run | games | result |
|---|---:|---|
| `heuristic-unusedrows` | 24 | 12 / 12, every deal split |
| `heuristic-blindpicks` | 24 | 12 / 12, every deal split |
| `heuristic-stealsdoomed` | 24 | 12 / 12, every deal split |
| `heuristic-preconrowsflat` | 24 | 12 / 12 † |
| `heuristic-owncastlifefree` | 24 | 12 / 12 † |
| `heuristic-pinned`, seeds 7200–7202 | 36 | 20 / 16, 55.6% (39.6–70.5), Elo +39 |

† Measured on the change before it was merged onto `a6a5d431e`.

The rows are used. 64 all-heuristic games with decision logs, 16 on each of
the otc, m3c, mkc and blc tables (seeds 17000, 27000, 37000 and 47000 on, no
stalls), count the games where each was used of those where it was offered:

| row | games used / offered |
|---|---|
| Bident of Thassa's forced attack | 6 / 8 |
| Cayth, Famed Mechanist's populate (proliferate: 0 / 3) | 2 / 3 |
| Chitterspitter's Squirrel | 6 / 6 |
| Growth Spiral | 4 / 4 |
| Grist, the Hunger Tide's -2 | 2 / 2 |
| Lobelia, Defender of Bag End's play | 2 / 2 |
| Perception Bobblehead's top-card play | 0 / 0, never out with its mana |
| Redemption Arc's exile (the Arc itself: 2 / 2) | 0 / 1 |
| Jace, the Mind Sculptor's 0 | 0 / 5: it took the -1 or the +2 |

No arena table holds Dauthi Voidwalker or Eladamri, Korvecdal, so those two
have unit tests only.

No stalls. The head to heads say only that nothing broke: these cards are
seldom drawn, and 24 games can't show a small gain. What the change is kept
for is in the strength suite, where four known misses pass:
`judged-11908ba4-1450-s3` (a rock under the bot's own Teval at 8 life),
`judged-190a01a9-1374-s0` (Raging Regisaur's ping beside a lethal swing),
`judged-92088670-2244-s1` (Grapeshot copies still to be aimed) and
`judged-9f2bab54-1650-s1` (Persistent Constrictor's -1/-1 counter).

## Seven disputed positions settled (#6610, #6696, #6724, #6765, #6897, S75)

Owner decision, 2026-12-22. Five are relabelled **arguable**, as
[the first five were](#five-disputed-attack-windows-relabelled-arguable-6897-6723-6608-s75):
the label accepts the bot's move as well as the judge's.

| position | why it is arguable |
|---|---|
| `judged-90f1fdbc-931-s0` (Adeline) | The swing connects for 15 of heuristic3's 17, so it is not a kill. |
| `judged-a0f75f6e-1600-s2` (Incinerate) | It leaves heuristic1 on 2: value, not a kill. |
| `judged-5b100a3a-509-s0` (Harrow) | A later opponent end step casts the same Harrow and keeps more mana open until then. |
| `judged-fcb9299d-1260-s3` (Valakut Exploration) | Windgrace costs 7 with one tax; Exploration first leaves 6 mana. |
| `judged-9e8d50de-1264-s1` (Watcher of Hours) | The attack trades a card each for the bot and the leader against 6 damage to the leader. |

`judged-4ca5d1f8-1527-s1` (Valgavoth) was wrong and is turned round:
heuristic2 has protection from everything (Teferi's Protection), so the
"guaranteed" commander damage is prevented. It now accepts the attack at
heuristic3 and rejects the one at heuristic2.
`judged-93bbde3d-1553-s3` is dropped for its copy with today's view.

`judged-6574b032-1382-s1` keeps its label and stays a known miss. With
Aurelia blocking The Ur-Dragon, heuristic0 goes from 12 to 7, and Ziatora,
put in by the attack trigger, sacrifices Tiamat for 7 at the end step.

## Folio of Fancies under the bot's own Scrawling Crawler (#6724, S75)

`judged-ca6e3e44-1248-s0` (judged18, group-hug, seed 123507, round 6): with
the Crawler out, Folio of Fancies for X=1 makes the seat on 1 draw and lose
its last life, and the bot passed. Scrawling Crawler's drain row now
declares `fires: opponent_draw`, `drawer_loses_life: 1`, and
`Config.PriceOwnDrawPunishers` (`symmetric_draw.go`, off =
`heuristic-blindpunishers`) adds the bot's own punishers' drain and kills to
an each-player draw ([bot.md](bot.md)). The position's frozen view is
refreshed with the Crawler's declaration, as the Grumgully and Alexios
refreshes were (additive, the one row's `purpose`), and it passes and leaves
`known-misses.txt`.

Measured on develop `455ec7d47` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | games | today's side | share (95% CI) | pairs for / against / split |
|---|---:|---:|---|---|
| head to head vs `heuristic-blindpunishers`, the group-hug tables (wide table 2; group-hug with mono-red-aggro, boros-voltron, simic-ramp; with mono-green-stompy, selesnya-tokens, esper-control), seeds 180400–180411 | 72 | 36 | 50.0% (38.7–61.3) | 0 / 0 / 36 |
| against the pin, curated, seeds 180600–180607 | 48 | 30 | 62.5% (48.4–74.8) | 8 / 2 / 14 |

Against the pin, `heuristic-blindpunishers` on the same deals won the same 48
games on the same turns. Strength suite: 1086 of 1233 against develop's
1085 there, and after the rebase onto develop `dbbc781c6` 1141 of 1308
against develop's 1140 (the pin 501 on both), no new miss.

## A mana creature's attack and the casts its mana pays for (#7191, misc7)

`Config.AttackKeepsCastMana` (`attack_cast_mana.go`,
`heuristic-dorksattack` without it). An attack with an untapped mana
creature without vigilance is charged what the bot's hand casts this
turn with the mana it can make now (and a land drop still to come) less
what it casts with that creature tapped. Test:
`TestManaCreatureAttackKeepsTheCastItPays`, judged21's
`judged-a89f0504-652-s2` window rebuilt by hand (Forest, Birds and
Llanowar Elves untapped, Chromatic Lantern in hand, a Bear already
attacking a seat at 42): the Elves stay home, they join the Bear with the
switch off, and they join it with an empty hand.

Measured 2026-12-22 UTC on develop `455ec7d47` plus the change, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, `BlockGrace` off, turn budget 60, Wilson 95%
intervals:

| run | deals | games | result | deal pairs |
|---|---|---:|---|---|
| four seats, chairs A,B,A,B then B,A,B,A on each deal, change against `heuristic-dorksattack`, judged21 tables 4 and 18, curated A and B | 4 × 24, seeds 207000–207023 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 | 0 / 1, 95 split |
| `boteval strength --seeds 8 --seed 205000` against the pin | | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; develop's binary on the same deals: every game the same winner on the same turn | 11 / 2, 11 split |
| strength suite | | 1,233 | 1085 on both, no new miss; pin 489 | |

The window is rare: 24 logged games on judged21's two tables held 8
attacks by a mana creature, so the games cannot move. The change is kept
for the wrong attack it removes, with no regression.

The issue's other window, `judged-d44b2c23-386-s0` (Elvish Mystic at a
seat with an untapped Thieving Skydiver), is a trade and not a free kill:
the Mystic's 1 damage kills the 2/1 Skydiver, so the existing
`soloExchange` read ("blockers can't profit") is not changed.

## Long games: counter offers that bar attacks, and attack grants with no attack (#7208, #7209, S75)

**The audit (`endgame1`).** 111 all-heuristic four-seat lockstep games on
develop `26468e061` (roll-up 26), with a throwaway build-tagged driver over
`botarena.Play` that recorded each seat's life, power, hand and library at
each turn's first window, plus every move. Tables of a curated or wide
deck, a precon, a curated or wide deck and a precon, drawn with Go's
`math/rand` seeded 210000 + *t*; table *t* played seeds 210000 + 100·*t* +
*g*. Decks came from the `work/s82-cards` dump with `s82-cards.json`
merged in and the `reversible_card` printings flattened. Turn budget 40,
`BlockGrace` off. No stalls; median 12 rounds; 24 games ran past 15 rounds,
most of them at the tables with the group-hug deck. Three causes that keep
a winning board from closing were filed:

- **#7208**: Orzhov Advokist's "you may put two +1/+1 counters …; if a
  player does, creatures that player controls can't attack you … until
  your next turn" was priced by its counters alone (free_value.go) and
  taken 25 times in 25, heads-up included: 130 power against a seat on 12
  (211300, round 15), 40 power against the Advokist seat on 4 (211004,
  round 12).
- **#7209**: 38 of 88 precombat attack grants were followed by no attack
  from their target (below).
- **#7210** (tier 3, owner question): the bot spends its mana before
  combat and makes no attack behind an attack tax. In 211001 it went four
  turns heads-up with 24–60 power and no swing at group hug behind Sphere
  of Safety.

**`Config.CounterOfferBarsAttacks`** (`counter_offer_bar.go`, #7208;
`heuristic-counteroffersfree` turns it off). An opponent's counter offer
whose trigger row reads "can't attack you" (Orzhov Advokist) or "gain
protection from each opponent who does" (Noble Heritage, CR 702.16k) costs
the accept, for each of the bot's creatures that could attack that seat,
one hit at `DamageToOpponent`, divided among the live opponents. Agitator
Ant's goad is not charged. The 211300 deal, replayed, declines the offer
at round 15.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-counteroffersfree`, four group-hug tables | 220000–220015 | 128 | 63 / 65, 49.2% (40.7–57.8), Elo −5; mean win turn 13.4 against 13.7 | 1 / 2, 61 split |
| `boteval strength` against the pin, curated, with this branch and `-2` | 240000–240007 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29 | 6 / 4, 14 split |
| the same deals on develop `26468e061` | 240000–240007 | 48 | the same, game for game | 6 / 4, 14 split |
| strength suite | | 1233 positions | 1089 (judged 724 / 868), the same as develop, no new miss | |

The head to head's tables were group-hug with simic-ramp,
mono-blue-artifacts and otc-most-wanted; with dsc-miracle-worker,
blc-animated-army and mono-blue-artifacts; with mono-red-aggro,
gruul-counters and lcc-blood-rites; and with golgari-reanimator,
mono-green-stompy and blc-peace-offering. The games cannot tell the
switch apart (only the group-hug deck makes the offer, and a decline
changes a game only when the seat could have won that turn); it is kept for the clearly wrong
answers it removes. `TestTheBotDeclinesAdvokistsCountersHeadsUpWithABoardToAttackWith`
and `TestTheBotDeclinesNobleHeritagesCountersHeadsUp` fail with it off.

**`Config.GrantsNeedAnAttack`** (`grant_reach.go`, #7209;
`heuristic-grantsanywhere` turns it off, on `feat/bot-r11-endgame1-2`).
`pumpAttackGain` prices a pump or evasion grant until end of turn by the
attack it adds, and now counts no attack in three cases:
- a creature the grant's own {T} taps (Merfolk Sovereign aimed at itself,
  seeds 210706 and 211000);
- a seat in the creature's `AttackTargetRestrictions` (Rogue's Passage on
  a creature Orzhov Advokist bars from the last opponent, 210606 round
  21);
- a seat whose attack tax (`seatAttackTax`) is more than the untapped mana
  left after the grant's cost (Sunhome's {2}{R}{W} double strike behind
  Sphere of Safety, 211001 rounds 15–20).

A creature already attacking keeps its price. The activation path sets
`state.grantPay` around its target pricing so the grant's own cost is
known.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-grantsanywhere` | 230000–230015 | 128 | 65 / 63, 50.8% (42.2–59.3), Elo +5; mean win turn 14.3 against 14.4 | 1 / 0, 63 split |
| against the pin, and the suite | | | as for #7208 above (both branches were measured together) | |

The head to head's tables were otc-most-wanted (Sunhome) and
lcc-explorers-of-the-deep (Merfolk Sovereign) with group-hug and
mono-blue-artifacts; with blc-peace-offering and dimir-ninjas; with
group-hug and dsc-miracle-worker; and mono-blue-artifacts (Rogue's
Passage), blc-family-matters, otc-most-wanted and group-hug. The games
cannot tell the switch apart; it is kept for the wasted grants it removes.
The three `grant_reach_test.go` positions fail with it off.

## Clamp prices and picks by destination (#7243, #7146, #7147)

**The Entomb re-capture.** `judged-acd6d4dd-1164-s3` froze a
`search_library` prompt from before #7147 added
`casts_from_graveyard` to its options. Dread Return (flashback) and Woe
Strider (escape) now carry it in the frozen view, as a live view of the same
prompt sends (additive, as the `help-opp` re-capture was).

**Measured** on develop `a6a5d431ee` plus the change: `boteval strength
--no-suite --tables precon --seeds 2 --seed 7300`, 24 games for each switch
against its own arena variant (`clamptempkept`, `clampwholeloss`,
`clampdeathsfree`, `impulsenomana`, `librarypickflat`, `entombbest`,
`bouncelandflat`, `manifestdiscards`). Every run is 12 / 24, Elo +0 (−136 to
+136), all 12 deals split, and all eight runs have the same winning chair on
the same turn in every game. So no switch changed a result on these seeds:
the runs show no harm and no strength gain. The evidence for the rules is the
suite of 1449 positions: 195 misses against develop's 201, and no new one.

## Attacks for the monarch and the initiative (#7225, S75)

`Config.AttackForCrown` (docs/bot.md, "An attack for the monarch or the
initiative") prices an attack at the seat holding the monarch or the
initiative that is expected to connect at `Config.CrownCards` (2) cards a
crown, once per combat. `heuristic-crownblind` is the switch off.

**The audit table.** No arena table has more than one monarch card
(Court of Locthwain in otc-grand-larceny), so the audit and the head to
head used the otc precon table with monarch and initiative cards swapped
into the first mainboard slots of each deck, in a local file that is not
committed (the list is in #7225). In 16 all-heuristic games on develop
`38a03a4e0` (seeds 310000–310015) the bot sent 16 attacks at another seat
while the monarch had nothing untapped and the same attacker was offered
an attack at it, and 19 for the initiative.

**Unit tests.** `crown_attack_test.go`: with three open seats the attack
goes at the monarch's (or the initiative's) seat, which is last in the
threat order and is not chosen with the switch off; a blocker that can
take the attacker, a creature of the bot's already attacking the holder,
and the bot holding the monarch itself leave the choice as the switch off.

**Games.** Develop `38a03a4e0` plus the change, 2026-12-22 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals, no
stalls.

| run | tables, seeds | games | result | paired |
|---|---|---:|---|---|
| head to head against `heuristic-crownblind` | the audit table, 330000–330023 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 5 / 4, 15 split |
| against the pin | curated, 350000–350007 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| head to head against `heuristic-crownblind` | lcc precons (two Regal Behemoths), 360000–360015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |

The curated tables hold no monarch or initiative card, so the pin run
plays the same games as develop. The suite is unchanged: 1140 of 1308, no
new miss (judged 775 of 943). Replaying the audit's 16 seeds with the
change (and #7226's block), the rule fired on 54 attack decisions, and
attacks past an open monarch fell from 16 to 9 and past an open
initiative holder from 19 to 8. What is left are swings a two-turn race,
the attrition plan or an all-in kill decides as a whole, which price
seats, not crowns. The switch is kept for the wrong decision it removes,
with no regression in games or the suite.

## Blocks that keep the monarch (#7226, S75)

`Config.BlockForCrown` (docs/bot.md, "A block that keeps the monarch or
the initiative") credits a block that stops an attacker at the bot while
it holds the monarch or the initiative with `Config.CrownCards` cards a
crown, when every other attacker that would connect can get a blocker of
its own. `heuristic-crownunguarded` is the switch off. The branch is
based on #7225's (`crownsHeld` and `CrownCards`).

**Unit tests.** `crown_block_test.go`: the monarch (or the initiative) on
36 chumps a lone 4/4 Elemental token with a Squirrel token, which it
passes with the switch off or with the monarch elsewhere; two attackers
against one blocker (seed 310013 turn 8) and a chump in front of a
trampler are unchanged; two attackers with a blocker each start the
blocks. Seed 310014's own window offered a 4/4 card for the token, which
`cardTradeCost` still prices below the crown at 36: it stays a pass.

**Games.** Develop `38a03a4e0` plus #7225's branch and the change,
2026-12-22 UTC, the same setup as #7225's measurement (its audit table is
described there).

| run | tables, seeds | games | result | paired |
|---|---|---:|---|---|
| head to head against `heuristic-crownunguarded` | the audit table, 340000–340023 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 3 / 0, 21 split |
| head to head against `heuristic-crownunguarded` | lcc precons, 360000–360015 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22 | 1 / 0, 15 split |
| against the pin | curated, 350000–350007 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split; the same games as #7225's run |

The suite is unchanged: 1140 of 1308, no new miss. On the audit's 16
seeds the rule fired on 18 block decisions; the bot kept the monarch in
7 of the 54 combats it was attacked in (4 of 42 before) and the
initiative in 2 of 39 (2 of 28). Most crowns are still lost to more
attackers than blockers, where no block keeps them.

## A land search reads the commander out and the lands in hand (#7184, S75)

`Config.SearchColorsAhead` ([bot.md](bot.md#a-land-search-reads-the-commander-out-and-the-lands-in-hand-7184-s75))
fixes two judged22 searches of #7184 in a Lord Windgrace deck:
`judged-4f508dcf-739-s2` (Rampant Growth took a Swamp) and
`judged-54c718ea-736-s0` (Earthbender Ascension took a Forest). Both take
the Mountain now and leave `known-misses.txt`. `search_colors_test.go`
pins them, plus a hand-only case that is unchanged. Runs: the queued
`judged22-1` branch with `acts3-1` merged in, plus the change. `boteval
strength`, lockstep, rotation, turn budget 60, the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchcolorsnow`, curated and wide | 186000–186015 | 160 | 81 / 79, 50.6% (43.0–58.3), Elo +4; deal pairs 4 / 3 / 73 split |
| `heuristic` vs `heuristic-pinned`, curated | 186100–186103, 186200–186207 | 72 | 43 / 29, 59.7% (48.2–70.3), Elo +68 |
| `heuristic-searchcolorsnow` vs `heuristic-pinned`, same deals | 186100–186103, 186200–186207 | 72 | 43 / 29, 59.7% (48.2–70.3), Elo +68 |

70 of the 72 pin games have the same winner both ways. Strength suite
on that base: 1225 of 1436 against 1223, the pin 526 on both. Rebased on
develop `6d270a474` (roll-up 31), where judged22's positions are not yet
in: 1249 of 1449 against develop's 1248 (`judged-54c718ea-736-s0`
passes). No other position changes its answer. The games don't tell the change apart
from noise; it is kept for the two decisions it fixes.

## A searched land's next-turn unlock for a tapped entry (#7184, S75)

`Config.SearchNextTurnAnyEntry` (see bot.md, the section above's
`Config.SearchColorsAhead`) came from a land audit of 16 all-heuristic
games. Seeds 187000–187007 used jund-landfall, simic-ramp, wubrg-dragons
and atraxa-superfriends; seeds 187100–187107 used boros-voltron,
golgari-reanimator, mardu-vampires and esper-control. In those games
Three Visits took a basic Forest over Overgrown Tomb (seed 187000, seat
3, turn 2), and Knight of the White Orchid took a Plains over Sacred
Foundry (seed 187106, seat 2, turn 6). Each of those lands enters tapped
for free and unlocks the same card next turn. Both windows replayed from
the decision logs now take the dual. `search_next_turn_test.go` pins the
first. Runs: `feat/bot-r11-lands8-1` plus the change, the same settings.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchnextuntapped`, curated and wide | 188000–188011 | 120 | 61 / 59, 50.8% (42.0–59.6), Elo +6; deal pairs 1 / 0 / 59 split |
| `heuristic` vs `heuristic-pinned`, curated | 188100–188107 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 |
| `heuristic-searchnextuntapped` vs `heuristic-pinned`, same deals | 188100–188107 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58 |

47 of the 48 pin games are the same game both ways. Strength suite: 1225
of 1436 on both. `judged-7d148c25-702-s1` (Underground Sea for Infernal
Grasp) still passes, because the bonus applies only while one more
untapped mana buys nothing this turn. A first version without that
condition lost it. The change is kept for the decisions it fixes; the
games do not tell it apart from noise.

## A graveyard card by what it does when it comes back (#6699, S75)

`Config.PriceReturnedCards` ([bot.md](bot.md#a-graveyard-card-by-what-it-does-when-it-comes-back-6699-s75))
needs `purpose` and `ability_rows` on every face-up graveyard card, so the
frozen positions that turn on one were given the fields a live view now
carries, computed from the catalog. Ten known misses pass:

| position | picks now | picked before |
|---|---|---|
| `judged-50d1e18c-2395-s0` | Gray Merchant of Asphodel | Massacre Wurm |
| `judged-4b0d0181-2537-s0` | Lumra, Bellow of the Woods | Six |
| `judged-28f751c7-627-s0` | Metamorphosis Fanatic | Ghalta, Stampede Tyrant |
| `judged-e650f24c-1411-s3` | Lumra, Bellow of the Woods | Carrion Feeder |
| `judged-26f227cd-1585-s2` | Fact or Fiction | Preordain |
| `judged-5f384b17-1019-s0` | Day of Judgment | Absorb |
| `judged-cd4b4f5e-1422-s3` | Infernal Grasp | Arc Trail |
| `judged-0ee25883-993-s0` | Intangible Virtue | Esper Sentinel |
| `judged-6bd493b4-1940-s3` | Titania, Protector of Argoth | Umbral Collar Zealot |
| `judged-a633373f-1468-s2` | Master of Etherium | Commander's Sphere |

The last three pass with the switch off too: the new fields and the
cards' declared return are enough. `TestReturnedCardPositions` pins all
ten. Two stay missed. In `judged-aa250e96-1445-s1` Knight of the White
Orchid's trigger counts though its condition fails, and in
`judged-b64d60fb-2001-s0` Cruel Celebrant (3.94) is just under Dusk
Legion Sergeant (4.10), because a drain counts the same against a seat
at 3 life as at 40.

**What it costs on the wire.** The seat view without its legal moves, as
compact JSON, over the 1,518 frozen strength positions with the fields
added to each graveyard card:

| views | before | after | added |
|---|---:|---:|---:|
| all, mean | 85,049 B | 86,592 B | 1,544 B (1.8%) |
| the tenth with the fullest graveyards (46 cards on average) | 118,198 B | 122,883 B | 4,685 B (4.0%) |
| the largest (108 graveyard cards, turn 15) | 143,186 B | 155,266 B | 12,080 B (8.4%) |

The WebSocket does not compress, so these are the bytes sent. Deflated,
the mean would grow from 13,859 to 14,196 B.

**Head to head** against `heuristic-noreturnedcards`, two seats each, 24
games a row, `--rotate --lockstep --block-grace 0`. The second pair of
rows replays the seeds of the first with the two contestants swapped.

| decks | seeds | seats start with | on | off |
|---|---|---|---:|---:|
| Golgari Reanimator ×2, Mono-Black Aristocrats ×2 | 699500–699523 | on | 5 | 19 |
| Esper Control ×2, Golgari Reanimator ×2 | 699600–699623 | on | 10 | 14 |
| as the first row | 699500–699523 | off | 17 | 7 |
| as the second row | 699600–699623 | off | 18 | 6 |
| all | | | 50 | 46 |

It is level (52.1%, 95% interval 42–62%), with no stalls. The first 48
games alone read 15–33, and that is the seating, not the switch.
Replaying their decisions with the switch both ways, a seat with it on
chose differently in only 11 games, which went 4–7; the other 37, played
the same either way, went 11–26. `--rotate` moves the seats but keeps who
sits after whom, so on a table of paired decks play both orders. The
switch is kept for the decisions it corrects, not for games won.

The games were played before a damage spell was capped at what its damage
kills. That cap touches only Diluvian Primordial's and Dire Fleet
Daredevil's picks, and neither is in these decks.

## The commander's clock and the lethal token engine (#6719, S75)

`boteval strength --no-suite --tables precon`, lockstep, rotation, turn
budget 60, no stalls.

| today's heuristic against | seeds | games | won | deal pairs won / lost / split |
|---|---|---:|---:|---|
| `heuristic-clockflat` | 7400–7403 | 48 | 24 | 0 / 0 / 24 |
| `heuristic-tokenengineflat` | 7400–7403 | 48 | 24 | 0 / 0 / 24 |
| the pin | 7200–7202 | 36 | 20 | 3 / 1 / 14 |

Every deal split, so the games show neither a gain nor a loss: the changes
are kept for the positions they correct. `Config.PriceCommanderClock` passes
`judged-719e8ad8-868-s3` (Loran takes Lightning Greaves off a two-hit
Adeline) and `judged-ef3b32d7-1969-s3` (Zinnia, not a Storm Crow token);
`Config.PriceLethalTokenEngine` passes `judged-155507c1-1321-s1` (Krenko
beside Purphoros at 6 life).
## A taxed kill keeps its mana (#7210, S75)

**`Config.HoldTaxedKillMana`** (`taxed_kill_hold.go`;
`heuristic-spendsbeforetax` turns it off). In seed 211001 (#3615's
`endgame1` audit) otc-most-wanted went four turns heads-up against group
hug behind Sphere of Safety with 24 to 60 power and no attack: each first
main phase spent the mana the {2}-a-creature tax needed. With the switch,
in the bot's precombat main phase, when the swing the untapped mana pays
for kills a seat that charges an attack tax (#7121's count) and the pick
is a cast or activation whose mana would leave too little for that swing
to kill, the bot plays its land drop or goes to combat instead. A kill
line's own cast, and a board with a drain or ping kill in reach, are left
as they were. `TestTheBotKeepsTheManaATaxedKillNeeds` (a {4} activation
before a Propaganda kill: held with eight Forests, made with twelve) and
`TestATaxedKillHoldsACastDevelopAfterKillLetsThrough` fail with it off.
A taxed attack that does not kill this turn is not weighed against the
spend; that is the owner question on #7210.

Measured on develop `38a03a4e0` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-spendsbeforetax`, four tables with Propaganda, Ghostly Prison or Sphere of Safety decks, both seatings | 260000–260315 | 125 | 63 / 125, 50.4% (41.8–59.0), Elo +3 | 0 / 0, 61 split |
| `boteval strength --seeds 8` against the pin, curated tables | 320000–320007 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29 | |
| the same deals with `--current heuristic-spendsbeforetax` (the switch off) | 320000–320007 | 48 | 26 / 48: all 48 the same winner on the same turn | |
| strength suite | | 1,308 positions | 1140 on and off (pin 501), no new miss; after the rebase onto develop `6d270a474`, 1248 / 1449 as develop, no new miss | |

The head to head's tables were group-hug with simic-ramp, otc-most-wanted
and mono-blue-artifacts; blc-peace-offering, dimir-ninjas, mono-red-aggro
and gruul-counters; dsc-miracle-worker, blc-family-matters, boros-voltron
and mono-green-stompy; and group-hug with lcc-explorers-of-the-deep,
simic-ramp and otc-most-wanted (three games of the first table's first
half were lost to the machine running out of memory, so 125 of 128). In 16
all-heuristic games on the two group-hug tables (seeds 310000–310107) the
hold fired 8 times (Olivia, Opulent Outlaw's {12} counters, Mulldrifter,
Bladegriff Prototype). The games cannot tell the switch apart; it is kept
for the clearly wrong spends it removes.

## A drain kill against Carmen's life gain (#6724, S75)

judged21's `judged-521bde34-1496-s3` (seed 176208, seat 3, turn 28): the
bot had Teysa Karlov, Bastion of Remembrance and Spawning Pit out and
Carrion Feeder in hand, against heuristic1 on 2 with Carmen, Cruel
Skymarcher. It sacrificed Teysa for a "2 each" drain kill; Carmen gave 1
back, heuristic1 sat on 1, and every later sacrifice netted nothing.
**The change**, `Config.DrainCountsSacrificeGain` (`sacrifice_gain.go`),
is in [bot.md](bot.md#death-drains-6610-6595-s75): Carmen's row declares
`fires: opponent_sacrifice`, `life_gain: 1`, the drain count takes that
back for each creature it sacrifices, and a creature outlet can die to
another outlet. The bot now casts Carrion Feeder ("lethal line: Carrion
Feeder kills heuristic1 (0 to spare)"), and with the Feeder out it
sacrifices the Feeder before Teysa. The position's frozen view carries
Carmen's declaration (additive); it passes and leaves
`known-misses.txt`. `TestCarmensGainKeepsTeysa` (suite) and
`TestCarmensGainKeepsTeysaForTheDrain` and
`TestTheFeederDiesToThePitBeforeTeysa` fail with the switch off.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blindsacgain` | judged21 table 12 (mono-white-weenie, lcc-blood-rites, dimir-ninjas, orzhov-aristocrats), curated C, the LCC precons, curated A | 220000–220007 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with it | curated | 220100–220107 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 split |
| the same, develop `6d270a474` | curated | 220100–220107 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 split |
| strength suite | | | 1,449 positions | 1249 against develop's 1248; the pin 528; no new miss | |

All 48 games against the pin had the same winner on the same turn on
both builds, and the head to head split every deal: a drain kill into
Carmen is rare. The change is kept because it removes a clearly wrong
decision with no regression in games or the suite.

## Oblivion Sower takes the exiled lands (#6764, S75)

judged22's `judged-4edd8c21-588-s0` (m3c-eldrazi-incursion, seed
195609, round 4): Oblivion Sower's cast trigger offered an Island, a
Sunken Hollow and a Swamp from an opponent's exile, to put onto the
battlefield under the bot's control, and the bot chose nothing. The
prompt declared no destination and the exile-put rule read only the
bot's own cards, so the pick had choose_cards' flat price and the
enumerator's first offer won. **The change** is in
[bot.md](bot.md): the prompt declares the battlefield, and
`Config.PriceForeignExilePuts` lets `exile_put.go` price another
player's card when the question ends "onto the battlefield under your
control". `TestOblivionSowerTakesTheExiledLands` fails with the switch
off; the Sower's engine test checks the declaration.

Measured on develop `6d270a474` (roll-up 31) plus judged22-1's two new
commits, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-foreignexileflat` | precon M3C (both Oblivion Sower decks) | 240000–240015 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22 | 1 / 0, 15 split |
| `boteval strength --seeds 4` against the pin, with it | curated | 242000–242003 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120 | 5 / 1, 6 split |
| the same, without it | curated | 242000–242003 | 24 | 16 / 8, the same 24 games | 5 / 1, 6 split |
| strength suite | | | 1,514 positions | 1293 with it, 1292 without; the pin 538; no new miss | |

The head to head is noise: the Sower is one card in two decks. The
change is kept because it removes a clearly wrong decision (three free
lands declined) with no regression in games or the suite.

## A counterspell guards the bot's life against enter damage (#6770, S75)

judged22's `judged-6bb72890-1725-s0` (blc-peace-offering, seed 196703,
round 10): at 1 life against Impact Tremors and Purphoros, with Arcane
Denial in hand and Plains, Glacial Fortress and Island untapped, the bot
equipped Sword of the Squeak for {2} (+0.90; the Sword gave +0/+0) and
could no longer cast Denial. Any creature the opponent cast would have
killed it. The counter's hold was its ordinary share, one opponent's 0.3
chance at a quarter of `CounterValue`. **The change** is in
[bot.md](bot.md#mana-held-up-for-an-instant-6596-s75):
`Config.CounterGuardsLife` (`life_guard.go`) holds a counterspell at
`KillGuardValue` while an opponent with cards has creature-enter damage
of at least the bot's life. The position now passes ("hold up: 2 mana for
Arcane Denial (+5.60) over activate (+0.90)").
`TestCounterspellGuardsLifeAgainstEnterDamage` fails with the switch off;
`TestCounterspellGuardsLifeOnlyWhenItKills` and
`TestCounterspellGuardsLifeNotAgainstAnEmptyHand` pin its limits.

Measured on the same base as the Oblivion Sower section above, with it:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-nolifeguard` | mono-red-aggro (Purphoros, Impact Tremors) against counterspell decks: azorius-counters, dimir-ninjas, esper-control; group-hug, blc-peace-offering, otc-quick-draw | 241000–241011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |
| head to head against `heuristic-nolifeguard` | curated | 241100–241107 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |
| `boteval strength --seeds 4` against the pin, with it | curated | 242000–242003 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120 | the same 24 winners as without it; one game ended on turn 9, not 8 |
| strength suite | | | 1,514 positions | 1294 with it, 1293 without; no new miss | |

The head to heads are exact mirrors: the bot at its last few points of
life against an opponent's enter payoffs, with a counter in hand, is
rare. The change is kept because it removes a clearly wrong decision
with no regression in games or the suite.

## A mass goad priced by the attacks it turns away (#7154, S75)

Disrupt Decorum ("Goad all creatures you don't control") declared no
purpose, so its cast kept the flat proxy. In #3615's `precons5` sweep it
was cast in 0 of 62 windows on the mkc table. Disrupt Decorum, Fast
Forward and Taunt from the Rampart now declare `goads_opponents`, and
`Config.PriceMassGoad` (`mass_goad.go`, [bot.md](bot.md)) prices the
cast by the attacks it turns away. `heuristic-nomassgoad` turns it off.
All runs: develop `6d270a474` (roll-up 31), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0`, turn budget 60.

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| all-heuristic, switch off | mkc (four precons) | 50200–50215 | 16 | Disrupt Decorum offered in 39 windows (4 games), cast in 0 (`never`); Taunt from the Rampart 3 of 15 windows |
| all-heuristic, switch on | mkc | 50200–50215 | 16 | Disrupt Decorum 4 of 10 windows, cast in all 4 games it was offered; Taunt 5 of 7 windows; mkc-blame-game won 8 of 16 both ways |
| head to head against `heuristic-nomassgoad` | mkc | 320000–320031 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11; deals won both seatings 1 / 2, 29 split |
| `boteval strength --seeds 4` against the pin, with it | precon (six tables) | 320100–320103 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 4 / 2, 18 split |
| the same, `--current heuristic-nomassgoad` | precon | 320100–320103 | 48 | 26 / 48, the same; 47 of 48 games the same winner on the same turn (mkc 320103 unswapped: the same winner on turn 17, not 13) |
| strength suite | | | 1,449 positions | 1248 on develop and with it (judged 883 / 1084); the pin 528; no new miss |

The games can't tell it apart: the deck that holds Disrupt Decorum casts
it about once a game at most. The change is kept because it removes a
clearly wrong decision (the deck's goad sweep was never cast) with no
regression in games or the suite. `mass_goad_test.go` pins the cast over
a vanilla creature (it fails with the switch off) and the cases where
the goad adds nothing: an empty board, a wall, a creature the bot has
goaded already, and a lone opponent whose goaded attackers could kill
the bot. `TestMassGoadsDeclareIt` pins the three declarations.

## Chumps before a lethal swing, declined draws and walkers that land removal (#6791, #6764, #6715, S75)

Three owner decisions of 2026-12-22, each head to head against its own
arena variant with `boteval strength --no-suite --seeds 6`: two tables, both
seatings of each deal, lockstep, rotation, turn budget 60, no stalls. The
decks come from a local Scryfall dump. The tables were picked to hold the
cards each switch reads.

| switch (variant) | seeds | games | today's heuristic won | deals won both seatings |
|---|---|---:|---|---|
| `BlockDeadEitherWay` (`heuristic-lostkeepscards`) | 679100–679105 | 24 | 11, 45.8% (27.9–64.9) | 0 / 1, 11 split |
| `PriceDeclineDraws` (`heuristic-declinedrawsfree`) | 679100–679105 | 24 | 15, 62.5% (42.7–78.8) | 3 / 0, 9 split |
| `PriceLandingAbility` (`heuristic-walkerlandsflat`) | 671700–671705 | 24 | 12, 50.0% (31.4–68.6) | 0 / 0, 12 split |

- Tables for the first two: lcc-explorers-of-the-deep, lcc-ahoy-mateys,
  lcc-blood-rites, lcc-veloci-ramp-tor; and group-hug, dsc-jump-scare,
  blc-squirreled-away, selesnya-tokens.
- Tables for the third: atraxa-superfriends, selesnya-tokens,
  blc-family-matters, m3c-eldrazi-incursion; and dsc-jump-scare,
  dsc-endless-punishment, blc-squirreled-away, m3c-tricky-terrain.

24 games show only a large difference, and none of the three shows one. The
switches are kept for the decisions they correct, which their unit tests
and positions pin.
## Blocks that read what cards do beyond their bodies (blocks3, #7141, S75)

Two of blocks1's four #7141 windows, each cut down to the issue's facts as
a hand-built `judged` / `block` position, since blocks1's lineups and
decision logs were not kept. `TestBlocks7141Positions` holds each to its
switch.

- **`Config.BlockOwnDamageBonus`** (`block_own_amps.go`, off =
  `heuristic-blockownamps`). t06w12 (seed 141604, round 9, seat 3,
  mkc-blame-game): the bot's Gisela, Blade of Goldnight doubles its
  blockers' damage and halves what the attackers deal it, so its 6/6
  Imperial Hellkite kills the 10/10 Hydra Broodmaster and lives. Gisela's
  `damage_bonus` now also declares `halves_taken`, and the two frozen views holding her gain it additively (checked by stripping it and comparing bytes). Position
  `blocks3-gisela-broodmaster-s0`: with the switch off the Hellkite goes
  on Goreclaw instead.
- **`Config.BlockFreeGangKills`** (`block_free_gang.go`, off =
  `heuristic-blockfreegang`). t13w05 (seed 142308, round 11, seat 3,
  orzhov-aristocrats): with Dictate of Erebos and Teysa Karlov out, the
  bot's tokens die for free, so five of them kill a 5/5 Valgavoth where
  the bot chumped with one. Position `blocks3-dictate-gang-s0` (one Spirit
  already blocking): with the switch off the bot stops there.
  `TestFreeDeathsGangUpOnTheCommander` plays the whole block step.
- In 8 all-heuristic games on the second aristocrats table below (seeds
  171000–171007), the gang fired in one combat, at 71 life. There, Soldier
  tokens under Dictate, Zulaport Cutthroat and Teysa killed Champion of
  Dusk and Sanguinary Priest. Both gangs finished their kills.
- Not changed: t01w03 (Emeria Angel). On a cut-down board, develop
  already kills the Angel rather than the Aspirant, so the miss depends on
  something the issue does not record. t13w07 (Elenda's growth when
  another creature dies) needs that row declared first.

Develop `6d270a474` (roll-up 31). Decks come from the `work/s82-cards`
dump with `s82-cards.json` merged in, and its `reversible_card` printings
flattened to their front face, name included. The first head to head ran
on the dump before that merge and rename, since its decks resolve without
them. Lockstep, rotation, turn budget 60.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blockownamps` | mkc-blame-game, mkc-deadly-disguise, mono-red-aggro, otc-most-wanted; mkc-blame-game, mkc-deadly-disguise, otc-desert-bloom, otc-quick-draw (every arena deck with Gisela, Torbran or Angrath's Marauders) | 170000–170015 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 1 / 0, 31 split |
| head to head against `heuristic-blockfreegang` | orzhov-aristocrats, mono-black-aristocrats, selesnya-tokens, dsc-death-toll; orzhov-aristocrats, mono-black-aristocrats, lcc-blood-rites, gruul-counters | 171000–171015 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11 | 0 / 1, 31 split |
| `boteval strength --seeds 8` against the pin, with both | curated | 172000–172007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104 | 9 / 2, 13 split |
| the same, develop `6d270a474` | curated | 172000–172007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104 | 9 / 2, 13 split |
| strength suite | | | 1,451 positions | 1248 / 1449 on develop, 1250 / 1451 with both (the two new positions); the pin 528; no new miss | |

All 48 games against the pin had the same winner on both builds, 45 of
them on the same turn. The head to heads are noise, since both windows
are rare. Both changes are kept because each removes a clearly wrong
decision with no regression in games or the suite.

## Currency Converter converts the exiled card (#6764, S75)

judged22's `judged-edc8a9d9-2098-s0` (mkc-revenant-recon, seed 195809,
round 10): Currency Converter's "{T}: Put a card exiled with this
artifact into its owner's graveyard" was activated, then asked which of
Millikin, an Island and Drowned Catacomb to put away, and the bot chose
nothing, as it did 12 times of 12 in round 12. The prompt declared no
destination, so every answer had choose_cards' flat price and the
enumerator's first offer won. **The change** is in [bot.md](bot.md): the
prompt declares `graveyard_for_token`, and `Config.PriceConvertPicks`
(`convert_pick.go`) prices each pick by its token, a land card's Treasure
or any other card's 2/2 Rogue. `TestCurrencyConverterMakesTheRogue`
fails with the switch off; the Converter's engine test checks the
declaration. The known-miss line is removed and the frozen view carries
the new `choose_destination`.

Measured on `feat/bot-r11-older3-1` (develop `6d270a474`, roll-up 31,
plus judged22-1 and the Oblivion Sower change), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-convertflat` | the four Currency Converter precons (mkc-revenant-recon, otc-most-wanted, mkc-deep-clue-sea, lcc-ahoy-mateys) | 260000–260023 | 48 | 25 / 22, 1 draw: 53.2% (39.2–66.7), Elo +22 | 2 / 0, 22 split |
| `boteval strength --seeds 4` against the pin, with it | curated | 262000–262003 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 1 / 1, 10 split |
| the same, without it | curated | 262000–262003 | 24 | 12 / 12, the same 24 games | 1 / 1, 10 split |
| strength suite | | | 1,514 positions | 1294 with it, 1293 without; the pin 538; no new miss | |

The head to head is noise: the Converter's third ability is one window in
a game, and the curated decks hold no Converter. The change is kept
because it removes a clearly wrong decision (an activation paid for and
then wasted) with no regression in games or the suite.

### Elenda's growth in a block (blocks3-2, #7141)

t13w07 (seed 142305, round 12, seat 1, jund-landfall): Evolution Sage
(3/2) blocked a Soldier token. The token's death put two +1/+1 counters on
the attacking Elenda, the Dusk Rose under Teysa Karlov. The Sage could
instead have killed Elenda while she was 1/1 and lived. Elenda's "another
creature dies" row declared nothing. It now declares a `death_payoff` with
`source_counters` 1, and `Config.BlockSourceGrowth` (`block_growth.go`,
off = `heuristic-nosourcegrowth`) charges the block for that growth. The
hand-built position is `blocks3-elenda-growth-s0`. With the switch off,
the Sage takes the Soldier.

The first idea was to price Elenda's dies row by the tokens it declares
(one 1/1 at power 1) and not by a flat card. Alone, that did not move
the block: a 1/1 Elenda's kill was still worth less than the token's.
With the growth read, it was not needed, so it was dropped.

The same settings as blocks3-1 apply. The dump has `s82-cards.json` merged
in.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-nosourcegrowth` | orzhov-aristocrats (the only arena deck with Elenda), mono-black-aristocrats, selesnya-tokens, dsc-death-toll; orzhov-aristocrats, mardu-vampires, lcc-blood-rites, gruul-counters | 173000–173015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with blocks3-1 and this | curated | 172000–172007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104 | 9 / 2, 13 split |
| strength suite | | | 1,452 positions | 1251 / 1452 (blocks3-1's 1250 / 1451 plus the new position); the pin 529; no new miss | |

All 48 games against the pin had the same winner as develop `6d270a474`,
46 of them on the same turn. The frozen views holding Elenda were captured
before her rows carried any purpose, under older labels, so they are left
as they are.

## A discard pick sees flashback and a lethal life loss (#7242, S75)

`Config.DiscardSeesGraveyard` (`discard_graveyard.go`; off =
`heuristic-discardmissesgraveyard`), with the new `flashback_life` on the
wire and Anguished Unmaking's `damages_controller` 3. #3615's judged24
windows `judged-50945cb6-1177-s1` (connive pitched Lightning Strike over
Deep Analysis) and `judged-719f0c8c-1807-s2` (at 1 life, a Mountain over
Anguished Unmaking) are not captured as suite positions yet;
`TestDiscardPitchesTheFlashbackCard` and
`TestDiscardPitchesTheSpellThatWouldKillItsCaster` rebuild them and fail
with the switch off. The third window, `judged-7cfe592e-755-s0`
(Bloodghast's landfall return), waits on the owner's call on #7242.

Same build, settings and pin runs as #7241 above.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-discardmissesgraveyard` | izzet-spellslinger, orzhov-aristocrats, esper-control, wubrg-dragons; esper-control, izzet-spellslinger, wubrg-dragons, mono-red-aggro | 72420–72435 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 2 / 1, 29 split |

The games are noise. The change is kept because it removes clearly wrong
discards with no regression in games or the suite (1248 / 1449 against
develop's 1248, no new miss).

## Kaervek's damage and the near-tie leader boost (#7213, S75)

`feat/bot-r11-removal3-1` shipped `Config.GradeLeaderBoost`'s runaway
half and left `LeaderTieRatio` at 1 (off), because at 1.05 or 1.1 the
suite lost `judged-7ddfb4db-1436-s1`: Kaervek the Merciless's 3 damage
went at Selvala, not Veyran. That loss was the pick's price, not the
boost: Kaervek's trigger declared no damage, so Selvala (2/4, 3.02),
Kynaios and Tiro (3/7, 2.32) and Sai (1/4, 1.84) were priced as removed
though 3 damage kills none of them, and Veyran (2/2, 3.12) led only on
the 1.5. **The change** is in [bot.md](bot.md): the trigger declares
`TargetPurpose.DamageIsCastMV`, `Config.PriceCastMVDamage` prices it as
the stack spell's mana value in damage, `Config.EnterDoomSkipsClock`
drops the commander floor when creature-enter damage on the stack
already kills the bot (`judged-c43c79b5-1427-s0`, which the damage
alone sent at Bello), and `LeaderTieRatio` ships at 1.1.
`TestKaervekDamageKeepsVeyranUnderTheTieHalf` and
`TestADoomedBotSkipsTheCommanderFloor` (suite) each fail with their
switch off. The five frozen views holding Kaervek gain the row's
`purpose` additively.

Measured on `feat/bot-r11-removal3-1` (develop `01fb93709`, roll-up 30,
plus the runaway half), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget
60. `heuristic-castmvflat` is that branch as queued (all three off):

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-castmvflat` | curated | 263000–263007 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 2 / 1, 21 split |
| the same | precon (six tables, DSC's Kaervek deck included) | 263100–263103 | 48 | 23 / 21, 4 stalls (BLC, a loaded host): 52.3% (37.9–66.2), Elo +16 | 1 / 0, 21 split, 2 with a draw |
| `boteval strength --seeds 4` against the pin, with it | curated | 263200–263203 | 24 | 9 / 22 decided, 40.9% (23.3–61.3) | 1 / 2, 7 split, 2 with a draw |
| the same, `--current heuristic-castmvflat` | curated | 263200–263203 | 24 | 9 / 23 decided, 39.1% (22.2–59.2); 20 of 24 games the same | 0 / 2, 9 split, 1 with a draw |
| strength suite | | | 1,311 positions | 1148 with it, 1148 without; the pin 501; no new miss | |

The head to heads are noise. The change is kept because it removes a
clearly wrong price (3 damage priced as removing a 2/4 or a 3/7) and
lets the near-tie half ship with no regression in games or the suite.

## Where a searched land goes (#7184, S75)

`Config.SearchReadsDest` and `Config.NextTurnHandLand` (see bot.md,
after `Config.SearchNextTurnAnyEntry`) came from two Kodama's Reach
windows. The first is judged23's
`judged-0ffa0b68-1280-s2` (seed 231000, table 10, round 8,
atraxa-superfriends). Kodama's Reach's second basic went to the hand
after the land drop, and a Swamp "unlocked" Liliana, Dreadhorde General
this turn, so it beat the Forest the deck's only colour gap asked for.
`feat/bot-r11-lands8-1`'s `SearchColorsAhead` already scored the Forest
higher; the this-turn bonus outweighed it. The search prompt now carries
`search_dest` and `search_enters_tapped`, and a land headed for the hand
with the land drop spent, or put onto the battlefield tapped by the
search, counts only its next-turn unlock. `search_dest_test.go` pins the
window, a Cultivate-tapped twin and two controls. The frozen view passes
once its prompt carries `search_dest: "hand"`.

The second is judged24's `judged-4e4c3f58-458-s3` (seed 240609, table 6,
round 3, atraxa-superfriends). Kodama's Reach's first basic, put onto the
battlefield tapped, took a Plains. The Plains "unlocked" Atraxa
({G}{W}{U}{B}) next turn (`nextTurnUnlock`), though next turn's land drop,
the Godless Shrine in hand, casts her too. With `NextTurnHandLand` the
next-turn read plays one untapped land from the hand with and without the
searched land, and the Forest wins on colour.
`TestKodamasReachTappedBasicCountsNextTurnsLandDrop` pins it. The frozen
view passes as it is. lands8-2's `TestASearchTakesTheShocklandWhenTappedCostsNothing`
turns the switch off with `SearchNextTurnAnyEntry`, since the Plains in
its hand casts Tyvar next turn either way. Runs: `feat/bot-r11-lands8-2`
plus the change, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchdestblind`, curated and wide | 189000–189011 | 120 | 58 / 60, 49.2% (40.3–58.1), Elo −6; deal pairs 1 / 2 / 56 split, 1 with a draw |
| `heuristic` vs `heuristic-pinned`, curated | 189100–189107 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; deal pairs 10 / 2 / 12 split |
| `heuristic-searchdestblind` vs `heuristic-pinned`, same deals | 189100–189107 | 48 | 32 / 16, the same 48 games (winner and turn) |
| head to head, `heuristic` vs `heuristic-searchnodrop` (both switches on against `NextTurnHandLand` off), curated and wide | 190000–190011 | 120 | 61 / 59, 50.8% (42.0–59.6), Elo +6; deal pairs 1 / 0 / 59 split |
| `heuristic` vs `heuristic-pinned` with both switches, curated | 189100–189107 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; the same 48 winners as without either (47 on the same turn) |

The first three rows were measured before `NextTurnHandLand` was added.
Strength suite with both: 1249 of 1449, the same as lands8-2, pin 528,
no new miss.

The games don't tell either switch apart from noise. Both are kept for
the decisions they fix.

## Delve paid with cards nothing uses (#7318, S75)

`Config.DelveSavesMana` (see bot.md, after **Delve**) came from
`judged-078ef0df-2808-s0` (seed 680103, turn 16, esper-control): Treasure
Cruise paid with {7}{U}, thirteen cards the bot could not use in its
graveyard, and Negate, two mana rocks and Loran in hand. It now delves seven.
`TestTreasureCruiseDelvesPosition` pins the window and
`delve_saves_test.go` the cases on either side of it. Runs: two tables,
esper-control and izzet-spellslinger (both hold Treasure Cruise and Dig
Through Time) with blc-animated-army and mono-blue-artifacts, and with
m3c-creative-energy and dsc-jump-scare; lockstep, rotation, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-delveflat` | 792000–792005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; all 12 pairs split |
| `heuristic` vs `heuristic-pinned` | 792100–792105 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120; deal pairs 5 / 1 / 6 split |
| `heuristic-delveflat` vs `heuristic-pinned`, same deals | 792100–792105 | 24 | 16 / 8, the same 24 winners (23 on the same turn) |

Strength suite with it: 1436 of 1645, pin 573, no new miss. The games
cannot tell the switch from noise. It is kept for the decision it fixes.
## Which land Copy Land copies (#7260, S75)

`Config.PriceCopiedLand` ([bot.md](bot.md#which-land-copy-land-copies-7260-s75))
prices a copied land as the bot's own. Head to head against
`heuristic-copylandflat`, `boteval strength --no-suite --seeds 6 --seed
726000` on two tables with both decks that hold Copy Land
(m3c-tricky-terrain, m3c-creative-energy, m3c-eldrazi-incursion,
m3c-graveyard-overdrive; and m3c-tricky-terrain, m3c-creative-energy,
lcc-blood-rites, otc-most-wanted), lockstep, rotation, turn budget 60, no
stalls: 12 of 24, 50.0% (31.4–68.6), all 12 deals split. The land audit found
one such window in 36 games, so games were not expected to tell it apart. The
switch is kept for the decision it corrects: `copy_land_test.go` rebuilds the
audit's board and hand (seed 250201, turn 7), and
`TestHeuristicCopyLandReadsTheRealLands` plays the real card; both fail with
the switch off. The suite has no new miss.

## Sylvan Library names the spare lands (#7302, S75)

judged30's `judged-b373cc7d-1290-s1` (mono-green-stompy, seed 471611,
round 8): of Forest, Sol Ring and Forest drawn, on seven mana sources, all
three answers to Sylvan Library's pick scored 0.30 and the first offered
won. The bot named Forest and Sol Ring and paid 8 life to keep both.
`Config.PriceSylvanPick` (`sylvan_pick.go`, [bot.md](bot.md);
`heuristic-sylvanflat` without it) prices the pick by the cards it keeps
for nothing, a land past the turn's land drops at half, and declines to pay
for such a land. The window passes, and fails with the switch off
(`TestSylvanLibraryNamesTheForests`).

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-sylvanflat`, seeds 730200–730205: lcc-veloci-ramp-tor, m3c-eldrazi-incursion, mono-green-stompy, dsc-endless-punishment; and wubrg-dragons, mono-green-stompy, blc-peace-offering, dsc-jump-scare | 24 | 12 / 24, 50.0% (31.4–68.6), Elo 0; all 12 deals split; no stalls |

Three of the eight chairs hold Sylvan Library, one copy each, so 24 games
show only that nothing else moved.

## Bloodroot Apothecary or Kalonian Hydra (#6715, S75)

Owner decision, 2026-12-22. `judged-d5b862da-1836-s1` (Ms. Bumbleflower's
counter and flying, against a player on 8 poison) is relabelled
**arguable**: the label accepts the bot's Kalonian Hydra as well as the
judge's Bloodroot Apothecary. Neither kills. The Hydra leaves the opponent
at about 6 life; the Apothecary leaves it at about 12 and threatens lethal
poison, but Kodama of the East Tree can block it. No behaviour changed.
## What a computed mana row makes (#7249, S75)

The Tron lands' mana row is computed (a `ProducedFunc`), so the view sent
no `produced` and the heuristic guessed one colourless mana for each
piece. Two judged windows took a land that completes nothing:
`judged-888d4a29-2981-s2` (judged23: Sylvan Scrying took Sunken Hollow
beside an Urza's Mine and Power Plant) and `judged-69625d51-1751-s3`
(judged24: Command Tower beside a Tower and a Power Plant). The server now
sends `produces_now` ([protocol.md](protocol.md)), and
`Config.ReadComputedMana` reads it ([bot.md](bot.md)). The 48 frozen views
that hold a Tron piece on the battlefield or among a search's options
carry the field, added by script and checked additive (each view less
`produces_now` equals the old one).

Runs: develop `4c0cc390d` (roll-up 33) plus the queued
`feat/bot-r11-lands8-1`/`-2`, `-judged23-1` and `-judged24-1`, then the
change. Decks come from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. All runs are lockstep with
rotation, both seatings of every deal, turn budget 60.

| run | tables | seeds | games | result | deal pairs (on / off / split) |
|---|---|---|---:|---|---|
| head to head, `heuristic` vs `heuristic-computedmanablind` | M3C (all four decks hold Tron pieces or other computed lands) | 249000–249023 | 48 | 23 / 25, 47.9% (34.5–61.7), Elo −14 | 1 / 2 / 21 |
| `heuristic` vs the pin | precon | 249600–249603 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | |
| `heuristic-computedmanablind` vs the pin, same deals | precon | 249600–249603 | 48 | 30 / 18; the same winner in all 48 games, 45 identical | |
| strength suite | | | 1,638 positions | 1,368 against the base's 1,366 (pin 563): the two Tron windows pass, no other position changes | |

The games don't tell the change apart from noise. It is kept for the two
decisions it fixes and the wire field it adds.

## A land audit on the precon tables lands8 did not use (lands9, #7258, #7259, S75)

36 all-heuristic games: lcc (seeds 250000–250011), otc (250100–250107),
m3c (250200–250207) and mkc (250300–250307). Decision logs were `all`,
on develop `4c0cc390d` plus `feat/bot-r11-lands9-1`. The games had 643
land-drop windows with two or more different lands and 228 land choices,
125 of them library searches. The searches and drops held up. Three
classes were filed:

- #7258: a land given up was priced the same whatever colours it makes.
  Yuma sacrificed Rootbound Crag with four Forests out and {X}{R}{R} in
  hand (otc, seed 250104, seat 1, turn 11), and Annihilator picks did the
  same (m3c, seed 250207, seat 3, turn 6). Fixed by
  `Config.LandGiveUpColors` ([bot.md](bot.md)).
- #7259: Aminatou's Augury's free land was declined twice (otc, seeds
  250107 and 250103, seat 1). Its prompt declared no destination, so the
  exile-put rule never read it. The prompt now declares
  `game.ChooseOntoBattlefield`, read through the existing
  `PriceExilePuts`.
- #7260 (open): Copy Land copies the first land offered (m3c, seed
  250201, seat 1, turn 7).

Tests: `TestYumaGivesUpAForestNotTheRedSource` and
`TestAGivenUpLandIsARedundantBasicNotTheRedSource` fail with the switch
off. `TestAuguryPutsTheFreeLand` fails without the declaration. Runs use
the same settings as #7249's section above.

| run | tables | seeds | games | result | deal pairs (on / off / split) |
|---|---|---|---:|---|---|
| head to head, `heuristic` vs `heuristic-landgiveupflat` | otc, m3c | 251000–251015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0 / 32 |
| `heuristic` vs the pin | precon | 251600–251603 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | |
| `heuristic-landgiveupflat` vs the pin, same deals | precon | 251600–251603 | 48 | 34 / 14; all 48 games identical | |
| strength suite | | | 1,638 positions | 1,368, as the base; the same misses | |

The games don't tell either change apart from noise. Both are kept for
the decisions they fix.

## A cast offered once is not held (#7269, S75)

data29 played 128 four-seat games on develop `4c0cc390d` (roll-up 33) on eight
cross-set precon tables, each table four Commander precons from four
different sets, a mix no strength table uses. Each deal ran twice, today's
heuristic in spec chairs 0 and 2 against `heuristic-pinned` and then in 1
and 3 (seeds 395000 + 100 × table + game). Today's heuristic won 73 of 128,
with deal pairs 17 / 8 / 39 split. The logs showed one clearly wrong
decision repeated: a free cast declined with `owed: … don't cast`. Nine
windows came up in nine seat-games, and eight of those seats lost.

A resolution prompt (suspend's last counter, discover, Finale of Promise,
Arcane Bombardment, Diluvian Primordial) offers its cast once, with no
pass. `decideGeneral`'s hold rules still set the cast aside for a later
window that never comes: held instant removal, and #6626's keep, which
ignores the phase. So the always-legal decline was the fallback.
Suspended Sentence stayed in exile at +9.58 (395701 A, turn 5); the pin
cast it off suspend all 7 times on the same decks. Discover's Path to
Exile went to the hand at +106.29 (395303 B, turn 6).
`Config.OnceOfferedCastsSkipHolds` (`once_offered.go`) keeps every hold
rule off a move with `resolution_cast` and off a cast whose exile play
closes on pass. All nine recorded windows replay to the cast.
`heuristic-holdsonceoffered` seats the switch off.

Measured on develop `4c0cc390d` plus this change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `BlockGrace` off, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-holdsonceoffered`, four precon tables holding Suspended Sentence, discover, Finale of Promise and Arcane Bombardment, both seatings | 396100–396407 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 8 / 1 / 15 |
| the same, on develop | 1000–1007 | 48 | 31 / 17; 48 of 48 games the same winner, 47 on the same turn |

Strength suite: 1297 of 1514 on both, the pin 538, no new miss. The games
can't tell the two apart; the change is kept for the decision it fixes.

## A free cast of an opponent's card (#7270, S75)

data29's games (see #7269) showed a second decision that was clearly
wrong. Silent-Blade Oni and Extract Brain offer a free cast of a card in an
opponent's hand. `castSource` found a cast's card only in the bot's own
zones, so the cast was priced as an unknown card, a flat −1.20 under the
decline's 0, and the bot never cast one. Eternal Witness, Polygoyf and
Drowner of Hope were declined off Extract Brain (395105 A, turn 6), and
Bloodline Necromancer off the Oni (395100 A, turn 11). The pin has the
same code, and four windows came up in 128 games, all on otc-grand-larceny.
`Config.CastSeesOpponentCards` (`opponent_cards.go`) finds the card in an
opponent's hand or library when the view shows it, as a copy the bot
controls, and prices the cast as that card. The four recorded windows
replay to Drowner of Hope (+6.22), Bloodline Necromancer (+3.75; Wakening
Sun's Avatar, whose sweep takes the bot's own board, is −7.08) and
Propaganda (+0.80). `heuristic-blindtheircards` seats the switch off.

Measured on develop `4c0cc390d` plus this change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `BlockGrace` off, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-blindtheircards`, four precon tables each with otc-grand-larceny, both seatings | 397100–397407 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11; pairs 0 / 1 / 31 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 8 / 1 / 15 |
| the same, on develop | 1000–1007 | 48 | 31 / 17; all 48 games the same winner on the same turn |

Strength suite: 1297 of 1514 on both, the pin 538, no new miss. The games
can't tell the two apart; the change is kept for the decision it fixes.

## Judged positions, judged27 (#3615, S75)

judged25's method on develop `4c0cc390d` (roll-up 33). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged18–26's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's `random.Random(285000)`
and checked against the 237 lineups listed on #3615. Table *t* (1–20)
played 12 games at seeds 285000 + 100·*t* + *g*, *g* = 0–11
(`--rotate --lockstep --block-grace 0`, turn budget 60, escalated decision
logs, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face). 0 stalls, 0 draws, median game
12 rounds.

The sample is judged25's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 (the view's `turn.number`) and ×1.5 for three or more non-mana
moves, at most one window per game and kind, and a quota per table of 5
target, 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and,
on odd tables, 1 land drop (each table sampled with
`random.Random(285022 + t)`). A target window is a `pick_target` prompt or
a cast or activation whose chosen move is one of two or more picks of the
same spell or row. That is 330 windows, 296 from seats that lost. Ten
blind passes judged the sheets, two tables each (the sheet is the model
prompt's board block with the fallback marker removed, the choice's source
and the oracle text of every card in view). The 39 clear windows the bot
got wrong were re-derived by a second review with the bot's move shown:
34 kept, 4 arguable, 1 where the judge was wrong (a crew before combat that
does not compete with a free Everflowing Chalice). `suite run` reproduced
the in-game pick on 293 of the 295 windows it accepts. The other 35 accept
every legal move. The two it did not reproduce are left out of the suite.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---|
| cast | 40 (22, 2) | 39 (98%, 87–100) | 1 (2%) | 34 (85%) |
| activate | 60 (27, 6) | 51 (85%, 74–92) | 9 (15%) | 39 (65%) |
| target | 100 (59, 7) | 84 (84%, 76–90) | 16 (16%) | 66 (66%) |
| block | 40 (13, 1) | 35 (88%, 74–95) | 5 (12%) | 36 (90%) |
| attack | 40 (20, 3) | 38 (95%, 83–99) | 2 (5%) | 31 (78%) |
| pass / hold | 20 (13, 1) | 20 (100%, 84–100) | 0 (0%) | 15 (75%) |
| choice | 20 (2, 5) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) |
| land | 10 (4, 1) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) |
| **all** | **330 (160, 26)** | **296 (90%, 86–93)** | **34 (10.3%, 7–14)** | **249 (75%)** |

29 of the 34 misses are shared with the pin. Three new issues: #7274 (an
undeclared destroy row at the bot's own permanent, fixed below for the
Seal), #7275 (a cast into a ward the bot can't pay, fixed on
`feat/bot-r11-judged27-2`) and #7276 (a mana rock cashed in for a card
while the hand still needs it, 6 windows). The other misses are windows
on #6719 (4), #7146 (3), #6724 (2), #7205 (2), #7235 (2), #6610, #6765,
#7210 and #7217, and seven single windows on #3615.

**In the suite.** 93 more `judged` positions, tagged by kind with a third
tag for the cause, `pin-miss` or `agree`: the 34 misses with the bot's
move as a reject (each with a `known-misses.txt` line; `feat/bot-r11-judged27-2`
removes the Pongify one), the 51 windows only the pin misses, and one
agreement per kind. The suite is 1607 positions.

### An undeclared destroy row at the bot's own permanent (#7274)

`Config.RemovalRowsHarmOwn` (`own_removal_row.go`, described in
[bot.md](bot.md)). In `judged-224d5b5e-877-s1` (seed 286011, round 6,
mkc-deadly-disguise) the bot sacrificed Seal of Cleansing to destroy its own
Arcane Signet in its second main phase ("activate, mana sink last",
+0.90). Across the 240 games the Seal took the bot's own Signet, Hot
Pursuit and Mastery of the Unseen. With the switch the Seal keeps the
Signet. The window is still a known miss: the flat `ActivateBase` now
spends the mana on Boros Reckoner's first strike in main 2, where the
judge passes. `TestASealDoesNotDestroyTheBotsOwnSignet` fails with the
switch off, and `TestASealStillDestroysAnOpponentsArtifact` is its guard.
#7182's `TestSealOfCleansingIsNotSacrificedAtItself` turns this switch off
in its switch-off arm, since this switch also prices the Seal's pick of
itself as a loss.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, 2026-12-22 UTC.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-ownremovalflat`, judged27's table 10 (mkc-deadly-disguise holds the Seal), both seatings | 289000–289015 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --tables precon` against the pin, with this switch and `feat/bot-r11-judged27-2`'s | 289600–289603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 |
| the same deals on develop `4c0cc390d` | 289600–289603 | 48 | identical: every game the same winner on the same turn |
| strength suite | | 1607 positions | 1356 on this branch (1357 with judged27-2), the pin 551; of the 1514 older positions none changes |

The games cannot tell the fix from noise: the Seal is one card in one
deck, and its own-permanent picks are rare. It is kept because it removes
a clearly wrong decision with no regression in the suite or the games.

### A cast into a ward the bot can't pay (#7275)

`Config.CastReadsWard` (`ward_cast.go`, described in [bot.md](bot.md)).
In `judged-6ecc1b17-1291-s0` (seed 286809, round 7, blc-family-matters) the
bot had Island and Mind Stone untapped and cast Pongify ({U}) at Hulking
Raptor, ward {2}, so the ward countered it. With the switch the cast is
declined, the window passes, and its `known-misses.txt` line goes. No other
suite position changes (1357 of 1607, the pin 551).
`TestACastSkipsAWardItCannotPayAfterTheSpell` fails with the switch off;
`TestACastPaysAWardItCanAfford` (three lands) is its guard.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-castignoresward`, judged27's table 18 (lcc-veloci-ramp-tor holds Hulking Raptor), both seatings | 289100–289115 | 32 | 17 / 32, 53.1% (36.4–69.1), Elo +22; pairs 2 / 1 / 13 split |
| `boteval strength --tables precon` against the pin, both judged27 switches | 289600–289603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; identical to develop game for game |

The games cannot tell it from noise; it is kept for the clearly wrong cast
it removes, with no regression.

### Life bars as a share of the starting life (#7192, life1)

`Config.ScaleLifeToStart` (`start_life.go`; off = `heuristic-fixedlife`):
`BlockChumpLife` and `DangerLife` (with the life curve, `BlockCardTradeLife`
and the floors pegged to `DangerLife`) are shares of the starting life, so
a 20-life duel chumps at 4 and a 40-life table keeps 8. Tests:
`start_life_test.go` (on 12 facing 7 at 20 life the Firebrand chump is not
made, and is with the switch off; on 8 it still is; at 40 life the same
chump both ways) and `start_life_internal_test.go` (the bars at 40, 30, 20
and with no settings).

Standard 1v1 through `botarena.Play` with `StartingLife: 20`, the curated
Standard decks (`standard-goblin-rush`, `standard-overgrowth`) from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
four lineups (both mirrors and both cross seatings), lockstep, `BlockGrace`
off, turn budget 40, each deal in both seatings, on develop `38266901b`
plus the change, 2026-12-22 UTC. A "needless chump" is the issue's count:
a `chump to survive` block whose blocker dies and attacker lives, with the
bot on 5 or more life after taking every attacker at it unblocked.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| self-play, both seats `heuristic-fixedlife` (before) | 200100–200119 | 160 | 278 true chumps, 30 needless; mean game 8.19 turns | |
| self-play, both seats with the switch (after) | 200100–200119 | 160 | 238 true chumps, 2 needless; mean game 8.15 turns | |
| head to head against `heuristic-fixedlife` | 210000–210039 | 320 | 168 / 320, 52.5% (47.0–57.9), Elo +17; needless chumps 0 (the change) against 50 | 11 / 3, 146 split |
| `boteval strength --seeds 8` against the pin, curated 4-player Commander tables | 1000–1007 | 48 | 31 / 48, 64.6% (50.4–76.6), Elo +104, the same as `--current heuristic-fixedlife`: all 48 games the same winner on the same turn | 8 / 1, 15 split |
| strength suite | | 1,514 positions | 1299 with the switch on and off, pin 538, no new miss | |

The count reads printed power only, so it is an approximation of the
issue's. The Commander tables start at 40, so the switch changes nothing there by
construction, and the games agree.

`Config.ScaleReserveLife` (#7192's reserve slice, off =
`heuristic-fixedreserve`): `ReserveLife` (25) scales the same way, so a
20-life duel keeps a body home under 13 instead of from its first turn.
`start_life_reserve_test.go`: at 18 of 20 the last 4/4 attacks (home with
the switch off); at 12 of 20, and at 18 of 40, it stays home. Same harness
as above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| self-play, both seats with both switches | 200100–200119 | 160 | 220 true chumps, 2 needless; mean game 7.95 turns (8.15 with the life bars alone) | |
| head to head against `heuristic-fixedreserve` | 220000–220039 | 320 | 163 / 320, 50.9% (45.5–56.4), Elo +6 | 4 / 1, 155 split |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | as above: the same 48 games | |

The head to head is noise. The switch is kept because a duel seat at 18
of 20 holding its only creature home against a 1/1 is the 40-life bar
read at the wrong table, and nothing regresses.

### The rest of #7274: an own fight, an own flicker, and first strike after combat (follow3)

`Config.FightRowsHarmOwn` (`own_fight_row.go`), `Config.OwnFlickersPriced`
(`flicker_picks.go`) and `Config.IdleKeywordGrants`
(`idle_keyword_grant.go`), described in [bot.md](bot.md). Stacked on
`feat/bot-r11-judged27-2`, which holds the positions. Each of #7274's three
judged27 windows now passes and leaves `known-misses.txt`, and
`TestJudged7274Positions` holds each to its own switch:

- `judged-c55638c9-1273-s1`: Wayta no longer fights the bot's own Pantlaza
  with no enrage payoff on the board (`heuristic-ownfightflat` fights);
- `judged-91a9b25e-1500-s2`: Eldrazi Confluence is no longer cast with three
  flickers at the bot's own tapped Endbringer (`heuristic-ownflickerflat`
  casts it at +2.40);
- `judged-224d5b5e-877-s1`: with the Seal held (`RemovalRowsHarmOwn`), Boros
  Reckoner's first strike is no longer bought in main 2
  (`heuristic-idlekeywordgrant` buys it).

Unit tests: `TestWaytaDoesNotFightItsOwnCreaturesForNothing` and
`TestFirstStrikeAfterCombatWaits` fail with their switch off;
`TestWaytaStillFightsItsOwnCreaturesForAnEnragePayoff` and
`TestFirstStrikeBeforeCombatIsNotHeldByTheRule` are the guards.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-ownfightflat`, two tables (lcc-veloci-ramp-tor, m3c-eldrazi-incursion, mkc-deadly-disguise, mkc-blame-game; lcc-veloci-ramp-tor, mkc-revenant-recon, mkc-deep-clue-sea, blc-squirreled-away) | 291000–291007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| the same against `heuristic-ownflickerflat` | 291000–291007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| the same against `heuristic-idlekeywordgrant` | 291000–291007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --tables precon` against the pin | 291600–291603 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44; pairs 8 / 5 / 11 |
| the same deals on `feat/bot-r11-judged27-2` | 291600–291603 | 48 | identical: every game the same winner on the same turn |
| strength suite | | 1607 positions | 1362 on this branch against judged27-2's 1359 (the three windows), the pin 551, no new miss |

The games cannot tell any of the three from noise: each is a rare window in
one or two decks. They are kept because each removes a clearly wrong
decision with no regression in the suite or the games.

### A block that kills an engine attacker (#7141, follow3)

`Config.BlockKillsYield` (`block_value.go`, described in [bot.md](bot.md)),
with Esper Sentinel's tax draw declared `{fires: opponent_cast, draws: 1}`.
In `judged-6c71faf3-969-s2` (judged24, seed 241003, round 6,
m3c-graveyard-overdrive) the bot let Esper Sentinel through rather than
trade Eternal Witness (its enter trigger spent) with it. The kill was the
Sentinel's board value, 1.74, against the Witness's 3.05. With the yield
it is 3.54, the trade is declared (+0.61), and the position leaves
`known-misses.txt`. `TestBlocks7141EnginePosition` holds it to the switch,
and `TestABlockTradesWithATaxEngine` (a 2/1 against a 1/1 with the row)
fails with the switch off. The 50 frozen views that hold Esper Sentinel
gain `fires` on its row additively (checked by stripping it and comparing
the decompressed bytes).

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-blockkillbody`, the wide decks holding Esper Sentinel (atraxa-superfriends, azorius-counters, group-hug, mardu-vampires; selesnya-tokens, azorius-counters, mardu-vampires, group-hug), both seatings | 292000–292007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength` against the pin, curated | 292600–292607 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 9 / 2 / 13 |
| the same deals on `feat/bot-r11-judged24-1` | 292600–292607 | 48 | identical: every game the same winner on the same turn |
| strength suite | | 1638 positions | 1360 against judged24-1's 1359 (the Sentinel window), the pin 563, no new miss |

The games cannot tell it from noise. It is kept because it removes a
clearly wrong decision with no regression in games or the suite.

Limited and the pin in 1v1 (#7192, life2). `start_life_1v1_test.go`
(`TestStartLifeOneVOneHeadToHead`, gated by `AISEAT_GAME_TESTS`) plays
`H2H_ON` against `H2H_OFF` at 20 life. Limited deals are pairs of
neighbouring seats of a c2d fixture draft, drafted and built by the draft
bot. `H2H_DECKS=standard` deals the two curated Standard decks instead.
Each deal is played four times: each contestant on each deck, in each
seating. Lockstep, turn budget 40, on `feat/bot-r11-life1-2`, 2026-12-22 UTC:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| Limited, `heuristic` vs `heuristic-fixedlife` | drafts 230000–230039 | 640 | 325 / 640, 50.8% (46.9–54.6), Elo +5 | 0 / 1, 159 split |
| Limited, `heuristic` vs `heuristic-fixedreserve` | drafts 230000–230039 | 640 | 324 / 640, 50.6% (46.8–54.5), Elo +4 | 0 / 0, 160 split |
| Limited, `heuristic` vs the pin | drafts 230000–230039 | 640 | 373 / 640, 58.3% (54.4–62.0), Elo +58 | 10 / 0, 150 split |
| Limited, `heuristic-fixedlife` vs the pin | drafts 230000–230039 | 640 | 364 / 640, 56.9% (53.0–60.7), Elo +48 | 8 / 1, 151 split |
| Standard, `heuristic` vs the pin | 240000–240019 | 240 | 136 / 240, 56.7% (50.3–62.8), Elo +47 | 7 / 0, 53 split |
| Standard, `heuristic-fixedlife` vs the pin | 240000–240019 | 240 | 128 / 238 (2 undecided), 53.8% (47.4–60.0), Elo +26 | 7 / 4, 49 split |
| `boteval strength --seeds 8`, Commander, `heuristic` and `heuristic-fixedlife` vs the pin | 1000–1007 | 48 each | 31 / 48, Elo +104 both ways, all 48 games the same winner on the same turn; suite 1299 / 1514, no new miss | |

Drafted decks decide most Limited deals: in most of them each deck won with
either policy. The switches change many games: 56 of the 160 deals have
another result against the pin with `ScaleLifeToStart` off. The win rate
does not move outside noise, in Limited or in Standard. Against the pin,
the 1v1 lead is higher with the switches on in both formats.

## A haste Equipment follows the attack the planner makes (#7207, S75)

**`Config.MoveHasteByPlan`** (`haste_equip_move.go`, `attack_dry_run.go`;
`heuristic-hastestays` turns it off). In the aggro2 round's 72 games, 16
turns had Lightning Greaves or Swiftfoot Boots on a creature that could
attack without it beside a summoning-sick creature of power 3 or more,
and the bot left the Equipment where it was. A first cut priced the move
by the sick creature's `pumpAttackGain`, and only 2 of 6 creatures it
moved onto then attacked. Now, in the bot's precombat main phase, the
move is priced by the bot's own attack planner: `plannedAttack` copies the
view to the declare-attackers step, offers each creature that can attack a
plain attack at each live opponent it may attack and can pay the tax for,
and lets `decideAttack` (on a scratch Policy, with a copy of the focus
memory) declare one attacker at a time. It runs on the board as it is and
on the board after the move (the new host hasty, the old host sick again
if it entered this turn). The move is made when the new host is sent and
the swing sent gains damage, at `DamageToOpponent`, plus a shield moved
between the hosts at 0.15 of each one's worth. An Equipment moves this way
once a turn. The static row is read as the wire labels it ("Attached
creature has haste and shroud.").

**One price with #7150's.** Roll-up 33 brought `EquipHasteToFresh`
(`equip_haste.go`), which priced the same move by the new host's lone
attack (`attackGivenUp`) and returned before this rule ran, so with both
on the planner was never asked and a moved Greaves could move again the
same turn. Now, with `MoveHasteByPlan` and `EquipHasteToFresh` both on, a
move off one of the bot's creatures is the planner's alone, and
`equipHasteValue` keeps pricing a first equip. With `MoveHasteByPlan` off
(`heuristic-hastestays`) the move is priced as develop prices it; with
`EquipHasteToFresh` off, nothing moves a haste Equipment by its attack, so
#7150's `TestGreavesMovesToTheFreshAttacker` holds unchanged. The two
prices disagree both ways: a creature the planner keeps home to block, or
a commander that would lose its shroud for a 2/2's 2 damage, makes the
lone price move and the planner stay; a deathtouch blocker that can stop
only one of two attackers makes the lone price stay and the planner move.

Tests (`haste_equip_move_test.go`), each against develop's price with
the switch off: `TestGreavesMovesToTheSickFlierThePlannerWouldSend`
(210302 turn 7, Greaves from Edgar Markov to Malakir Bloodwitch at 30
life; at 5, facing a crack-back, the planner keeps the Bloodwitch home
and the switch off still moves), `TestBootsMoveFromGoreclawToBayouGroff`
(210300 turn 4, here against a Typhoid Rats: off stays, on moves),
`TestGreavesStayOnTheCommanderForASmallAttacker` (off moves, on stays),
`TestGreavesMovesByPlanOnceATurn` (on moves once; off takes the same
offer in both windows); and the guards
`TestGreavesStaysWhenThePlannerWouldNotSendTheNewHost` and
`TestHasteMoveByPlanNeedsEquipHasteToFresh`.

Measured on develop `4c0cc390d` (roll-up 33) plus the change, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals
(`boteval strength`, every deal played in both seatings; the first
measurement, on develop `38a03a4e0` before #7150, is in its first READY
on #6980):

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-hastestays`, aggro2's six tables plus two of Greaves and Boots decks | 300000–300007 | 128 | 63 / 127 decided, 49.6% (41.1–58.2), Elo −3; 1 stalled | 2 / 2, 59 split, 1 with a draw |
| `boteval strength --seeds 8` against the pin, curated tables | 320000–320007 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29 | 7 / 5, 12 split |
| strength suite | | 1,514 positions | 1297 (judged 932 / 1149), every miss a known one, as on develop; the pin 538 | |

The two added tables were mardu-vampires, golgari-reanimator,
selesnya-tokens and dimir-ninjas; and jund-landfall, azorius-counters,
mardu-vampires and selesnya-tokens. Before #7150, in 16 all-heuristic games on them
(seeds 291000–291107), 34 moves of a haste Equipment onto a sick creature
were weighed by the planner and 16 more were refused because the planner
would not send the new host. The games cannot tell the switch apart; it is
kept for the moves it makes that the planner then attacks with, and the
idle moves it still refuses.

## A one-shot answer waits, and a Fog that makes blockers is a shield (#6719, #6770, S75)

Two judged20 windows where the bot gave up the answer it needed:
`judged-c5463711-258-s0` (Seal of Cleansing cracked at a Talisman on turn 2,
the pin holds it) and `judged-caadad97-3019-s3` (Temple Bell cast with the
Arachnogenesis mana at 2 life). `Config.OneShotAnswersWait`
(`one_shot.go`, off = `heuristic-crackanswers`) and
`Config.ShieldsMakeBlockers` (`shield_save.go`, off =
`heuristic-noblockershields`) are in [bot.md](bot.md). Both positions pass
and leave `known-misses.txt`.

Measured again on develop `4c0cc390d` (roll-up 33) plus the change, after
#7169's `Config.ShieldsWithExtras` merged: both switches now go through one
`Policy.shieldSpell`. Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60:

| run | games | today's side | share (95% CI) | pairs for / against / split |
|---|---:|---:|---|---|
| head to head vs `heuristic-noblockershields`, the group-hug tables (wide table 2; group-hug with mono-red-aggro, boros-voltron, simic-ramp; with mono-green-stompy, selesnya-tokens, esper-control), seeds 180000–180007 | 48 | 24 | 50.0% (36.4–63.6) | 0 / 0 / 24 |
| head to head vs `heuristic-crackanswers`, the MKC precon table (three Seal decks), seeds 180200–180207 | 16 | 8 | 50.0% (28.0–72.0) | 0 / 0 / 8 |
| head to head vs `heuristic-crackanswers`, every precon table, seeds 180800–180803 | 48 | 24 | 50.0% (36.4–63.6) | 0 / 0 / 24 |
| against the pin, curated, seeds 180600–180607 | 48 | 28 | 58.3% (44.3–71.2), Elo +58 | 6 / 2 / 16 |

Every head-to-head pair split, so neither switch changed a game result on
these deals. In a live game the four blocker Fogs also declare
`shields_controller`, which #7169's switch already reads, so
`ShieldsMakeBlockers` adds to it only for a view without that field (the
judged20 board). Strength suite on `4c0cc390d`: 1299 of 1514 against
develop's 1297, the pin 538 on both; rebased onto develop `543f0a039`
(roll-up 35 and #7271): 1323 of 1518 against its 1321, the pin 545 on
both, no new miss. `judged-73d04696-1412-s0` (#6714) is still a
miss; its label wants Rampant Growth.

## A token copy that enters as a 0/0 (#7286, S75)

#3615's data28 round replayed its 648 deals on roll-up 32 and found 8 games
that roll-up 33 turned from today's bot to the pin. In one of them, mixed
55601 A turn 5, Satya, Aetherflux Genius's attack trigger copied Walking
Ballista over Cayth, Famed Mechanist. `Config.PriceTokenCopyPicks`
(#7216) prices a copy as the body without its counters. The Ballista's 1/1
is one +1/+1 counter, so its copy is a 0/0 that dies at once (CR 704.5f),
but it was still priced as a body (1.75). `Config.CopyPickSeesToughness`
(`copy_pick.go`) prices it at the flat `OwnPermanentTarget`, as a copy of a
legendary creature already is. `heuristic-copyzerobody` seats it off.
`TestCopyOfAZeroBodyIsWorthNothing` fails with the switch off.

Measured on develop `4c0cc390d` (roll-up 33), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-copyzerobody`, the M3C precon table and M7 (m3c-creative-energy holds Satya and Walking Ballista) | 286000–286015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; every deal split |
| data28's 55601 A, branch against develop | 55601 | 1 | develop: the pin's esper-control at turn 16; branch: today's golgari-reanimator at turn 15, as on roll-up 32 |
| `boteval strength --seeds 8`, against the pin, branch and develop | 1000–1007 | 48 | 31 / 17 on both, 64.6% (50.4–76.6), Elo +104, pairs 8 / 1 / 15; all 48 the same winner on the same turn |

Strength suite: 1297 of 1514 on both, the pin 538, no new miss. The window
is rare, so the games can't tell the two apart. The change is kept because
it removes a clearly wrong price.

**`Config.ImpulsePickPlayable`** (`impulse_pick.go`, #7294;
`heuristic-impulsepickraw` turns it off, on `feat/bot-r11-picks5-1`) and
**`Config.PriceSwitchPicks`** (`switch_pick.go`, #7295;
`heuristic-switchpickflat`, same branch). Both found by judged29: Florian
exiled Demon of Fate's Design with two lands up over Sol Ring
(`judged-5ae88e3b-1762-s2`) and The Lord of Pain with every source tapped
over a land (`judged-d088ae78-1632-s0`); Inversion Behemoth switched its
own summoning-sick Ulalek and itself (`judged-ccb83300-643-s2`). Measured
on develop `543f0a039` plus the change, lockstep, rotation, `--block-grace
0`, turn budget 60, `work/s82-cards` dump with its 35 `reversible_card`
printings flattened; each deal in both seatings (two chairs with the
switch, two without).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-impulsepickraw`: otc-most-wanted, dsc-endless-punishment (Florian), jund-landfall, lcc-blood-rites | 730000–730015 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| head to head against `heuristic-switchpickflat`: dsc-jump-scare, mono-red-aggro, esper-control, m3c-eldrazi-incursion (Inversion Behemoth) | 730100–730115 | 32 | 17 / 32, 53.1% (36.4–69.1), Elo +22 | 1 / 0, 15 split |
| `boteval strength --seeds 8` against the pin, with #7296's switch too | 731000–731007 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120 | 9 / 1, 14 split |
| strength suite | | | 1321 / 1518 on develop and with the change (pin 545); no new miss | |

Judged29's table 10 held azorius-counters, whose Dragonlord Ojutai the
dump lacks, so esper-control took its chair. The games cannot tell
either switch apart; both are kept for the clearly wrong picks they
remove. `TestImpulsePickTakesTheCardItCanCast`,
`TestImpulsePickTakesALandWithEverythingTapped` and
`TestTheSwitchLeavesSickCreaturesAlone` fail with their switch off.

**`Config.DamageKillsWalker`** (`target_purpose.go`, #7296;
`heuristic-walkerkillnet` turns it off, on `feat/bot-r11-picks5-2`).
Found by judged29: a summoning-sick Walking Ballista with one counter
passed with Lord Windgrace on 1 loyalty (`judged-533c30aa-971-s0`). Same
harness as #7294 above.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-walkerkillnet`: group-hug, jund-landfall (Lord Windgrace), otc-quick-draw, dsc-jump-scare (Walking Ballista) | 730200–730215 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| against the pin, and the suite | | | as for #7294 above (the three switches were measured together) | |

The games cannot tell the switch apart; it is kept for the clearly wrong
pass it removes. `TestABallistaPingKillsAOneLoyaltyCommanderWalker` fails
with it off.

## Judged positions, judged30 (#3615, S75)

judged28's method on develop `543f0a039` (roll-up 35 plus #7271). 240
all-heuristic four-seat games on 20 new lineups shaped like judged28's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(470000)` and checked against the 342 lineups listed on
#3615, #6980 and this file; none is judged29's either. Table *t* (1–20)
played 12 games at seeds 470000 + 100·*t* + *g*, *g* = 0–11 (`--rotate
--lockstep --block-grace 0`, turn budget 60, escalated decision logs,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face and its art-series rows
dropped). No earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged28's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(470022 + t)`). Trigger
orders and commander returns are left out; unlike judged29, a London
mulligan's bottom pick was not (one target window). That is 330
windows, 292 from seats that lost. Ten blind passes judged the sheets,
two tables each. Two second reviews re-derived the 16 clear windows the
bot got wrong, with its move shown and the log of the rest of the turn:
11 kept, 3 arguable, 2 where the judge was wrong (the bot attacked with
the stolen Junk Winder a moment later, and a block the judge read alone
was the first of a triple block that killed Thalia). For a kept miss the
accepted moves are the judge's and the reviewer's together. `suite run`
reproduced the in-game pick on every window with a narrower label.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged29 misses | judged28 misses | judged27 misses | judged26 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (21, 0) | 39 (98%, 87–100) | 1 (2%) | 36 (90%) | 2% | 10% | 2% | 15% |
| activate | 60 (25, 5) | 58 (97%, 89–99) | 2 (3%) | 56 (93%) | 2% | 5% | 15% | 10% |
| target | 100 (35, 15) | 94 (94%, 88–97) | 6 (6%) | 87 (87%) | 10% | 6% | 16% | 5% |
| block | 40 (17, 4) | 40 (100%, 91–100) | 0 (0%) | 39 (98%) | 8% | 5% | 12% | 5% |
| attack | 40 (24, 0) | 39 (98%, 87–100) | 1 (2%) | 36 (90%) | 2% | 10% | 5% | 2% |
| pass / hold | 20 (10, 2) | 20 (100%, 84–100) | 0 (0%) | 19 (95%) | 5% | 0% | 0% | 10% |
| choice | 20 (4, 3) | 19 (95%, 76–99) | 1 (5%) | 17 (85%) | 0% | 10% | 0% | 0% |
| land | 10 (5, 0) | 10 (100%, 72–100) | 0 (0%) | 9 (90%) | 10% | 0% | 10% | 0% |
| **all** | **330 (141, 29)** | **319 (97%, 94–98)** | **11 (3.3%, 2–6)** | **299 (91%)** | 5.5% (3–8) | 6.4% (4–10) | 10.3% (7–14) | 6.7% (4–10) |

The arguable count holds the 138 windows the blind passes called
arguable and the 3 clear ones the review set aside. The overall rate,
3.3% (2–6), is the lowest judged rate so far (3.0% without the mulligan
window), but its interval overlaps judged29's, judged28's, judged26's
and judged25's, so it cannot be told from them. Part of the drop is the
judging, as judged25 found: these passes called only 163 windows clear,
and accepted more moves in many of them, so the pin's agreement (91%)
is higher than in any earlier round (78–79%) and today's lead is 20
windows, not 50. Target picks are again the highest kind (6 of 11
misses). 9 of the 11 misses are shared with the pin. Three classes are
new: #7301 and #7303 (fixed below) and #7302 (a Sylvan Library pick). The
other misses are windows on #6764 (2: Currency Converter, and Oblivion
Sower, which the queued `feat/bot-r11-older3-1` fixes), #7147 (2), #7296,
and three single windows on #3615: Gonti sent into a seat that
double-blocks it while another seat has one 1/1, a London bottom that
keeps one land and bottoms the mana creature, and a reanimation cast over
a Chandra's Ignition that clears five opposing creatures.

**In the suite.** 41 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 11 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 22 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1559 positions: on develop,
today's heuristic passes 1351 and the pin 555.

### An Equipment stays on the attacker it is on (#7301)

`Config.EquipStaysOnAttacker` (`equip_reattach.go`) declines an optional
trigger that would move the bot's own Equipment onto a creature that just
entered (Sword of the Squeak; Inventor's Goggles, Hero's Blade and
Quintessential Katana ask the same), on the bot's own turn before
attackers, while the Equipment is on its untapped creature that can
attack, unless the Equipment grants haste. Off, as the arena's
`heuristic-equipfollowsentry`, the prompt kept the may's default yes:
Sword of the Squeak left Rose Room Treasurer, a hasty 10/9 about to
attack, for a summoning-sick Squirrel token (`judged-9ea977e1-1215-s0`).
With it that window passes and leaves `known-misses.txt`; no other
position changes: 1352 of 1559. `TestEquipStaysOnTheAttacker` pins the
window with the switch on and off, and two guards keep the yes: a tapped
host, and the postcombat main.

| measurement | seeds | games | result |
|---|---|---|---|
| head to head against `heuristic-equipfollowsentry`, two tables of decks with Sword of the Squeak or an "attach to it" Equipment (the four Bloomburrow precons; blc-animated-army, mono-green-stompy, blc-squirreled-away, otc-most-wanted), both seatings, rotated | 473000–473015, 473100–473115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with the change | 473600–473603 | 48 | 21 / 48, 43.8% (30.7–57.7), Elo −44; pairs 1 / 4 / 19 split |
| the same deals without it (`--current heuristic-equipfollowsentry`) | 473600–473603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the prompt is rare, and every
head-to-head deal was won by the same seat in both seatings. The pin's
share on these deals is develop's too, game for game. The change is kept
because it removes a clearly wrong decision with no regression in the
suite or the games.

### A tap row is used before the stack destroys its source (#7303)

`Config.DoomedTapRows` (`doomed_tap.go`) lets an activated row whose
costs are mana and tapping its own source be used in response when the
source is dying anyway: `dyingAnyway` above zero, or an activated
ability on the stack whose row declares a sweep that takes it
(Nevinyrral's Disk, which `dyingAnyway` does not read). Such a row no
longer waits for the stack (ADR 0142 decision 6's declared `value`
rule), and `decideGeneral` takes it at the leftover bar, as it takes a
sacrifice of what the bot is losing anyway (ADR 0126 §7). Off, as the
arena's `heuristic-doomedtapwaits`, the bot passed with its own Disk on
the stack and Leyline Dowser's dig on offer, and the Disk destroyed the
Dowser unused (`judged-d01c09d9-1514-s3`). With it that window passes and
leaves `known-misses.txt`; no other position changes: 1353 of 1559.
`TestADoomedTapRowIsUsedBeforeTheWipe` pins the window with the switch on
and off, and its guard: with the Disk's activation gone from the stack,
the row waits as before.

| measurement | seeds | games | result |
|---|---|---|---|
| head to head against `heuristic-doomedtapwaits`, two tables with sweepers and tap rows (otc-quick-draw, esper-control, izzet-spellslinger, mono-blue-artifacts; otc-quick-draw, azorius-counters, m3c-tricky-terrain, orzhov-aristocrats), both seatings, rotated | 474000–474015, 474100–474115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged30 switches | 473600–473603 | 48 | 21 / 48, 43.8% (30.7–57.7), Elo −44; pairs 1 / 4 / 19 split |
| the same deals with `EquipStaysOnAttacker` alone (`--current heuristic` on judged30-1) | 473600–473603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: a tap row on a source the stack
is about to destroy is rare, and every head-to-head deal was won by the
same seat in both seatings. The change is kept because it removes a
clearly wrong decision with no regression in the suite or the games.

## A modal trigger's undeclared bullets read from their text (#7306, S75)

`Config.ModeBulletsReadText` (`mode_bullet_text.go`) prices a mode_pick
bullet that declares no purpose and no target by its printed text when
every sentence is a plain one (a Treasure, a draw, scry, a creature token
of a printed size, "you gain/lose N life"), with the answer's life
charged once on its total. Found by data33 (#3615): Black Market
Connections took Sell Contraband alone at 33–37 life (precon seed 733501
A, seat 1, turns 4–7). Off is `heuristic-modebulletsblind`.

Measured on develop `ff841eeed` (roll-up 36). Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-modebulletsblind`, two tables of four precons each holding Black Market Connections (dsc-death-toll, lcc-blood-rites, m3c-graveyard-overdrive, otc-most-wanted; dsc-endless-punishment, m3c-eldrazi-incursion, dsc-miracle-worker, mkc-blame-game), seeds 735000–735015 | 64 | 35 / 29, 54.7% (42.6–66.3), Elo +33; pairs 3 / 0 / 29 split |
| against the pin, data33's six cross-set precon tables, seeds 733000–733007, branch | 96 | 48 / 48, 50.0% (40.2–59.8); develop the same 48 / 48; 92 of 96 games the same winner, 2 flips each way |
| `boteval strength --seeds 8`, branch and develop | 48 | 29 / 19 on both, 60.4% (46.3–73.0), Elo +73; all 48 games the same winner on the same turn |

The suite is 1363 / 1586 on both (pin 559), with no new miss.
`TestBlackMarketConnectionsBuysTheCardAtHighLife` and
`TestBulletTextLeavesAnUnreadSentenceAlone` fail with the switch off;
`TestBlackMarketConnectionsPaysTheLeastLifeFacingLethal` keeps the
Treasure alone at 5 life facing a 6/6. `TestAScryBulletIsChosen` turns the
switch off for its `PriceRiders`-off half, since the life bullet beside
the scry is now read.

## A tapper stops the attacker it taps (#7319, S75)

`Config.TapStopsAttackers` (`tap_stops.go`) leaves the opposing creature
a tap-only row taps on its controller's turn, before attackers, out of
the crack-backs `TapKeepsBlockers` compares when it charges the tapper's
own {T}, and refuses a tap-only pick of the bot's own permanent. Found by
data33 (#3615): on tapaudit11's 40-card cube decks Giant Killer was used
twice in 948 offers (cube seed 734104 A, seat 0, turns 10–16), passing at
9 life before Goldspan Dragon's attack (the tap priced −2.69, now +0.64)
and once tapping itself in the leftover window. Off is
`heuristic-tapkeepsattacker`.

Measured on develop `ff841eeed` (roll-up 36). Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
the cube decks are `work/tapaudit11-probe`'s `ta11c-*` (built into the
measuring binary only, never committed); lockstep, rotation,
`BlockGrace` off, turn budget 60.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-tapkeepsattacker`: cube ta11c-04-wg (Fan Bearer), ta11c-05-wb (Giant Killer), ta11c-13-wrg (Nomad Decoy), ta11c-14-wug (Elite Arrester); cube ta11c-05-wb, ta11c-06-ur, ta11c-04-wg, ta11c-12-brg; precon m3c-creative-energy, m3c-eldrazi-incursion, m3c-tricky-terrain (Drowner of Hope), m3c-graveyard-overdrive; seeds 736000–736015 | 96 | 52 / 44, 54.2% (44.2–63.8), Elo +29; pairs 6 / 2 / 40 split |
| `boteval strength --seeds 8`, branch and develop | 48 | 29 / 19 on both, 60.4% (46.3–73.0), Elo +73; all 48 games the same winner on the same turn |

The suite is 1363 / 1586 on both (pin 559), with no new miss.
`TestATapperTapsTheFlierItCannotBlock` (the turn-11 board) and
`TestATapperDoesNotTapItsOwnCreature` fail with the switch off.

## Judged positions, judged31 (#3615, S75)

judged29's method on develop `ff841eeed` (roll-up 36). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged29's (ten of two curated
or wide decks and two precons from different sets, five of three and one,
five of one and three), drawn with Python's `random.Random(680000)` and
checked against the lineups listed on #3615 and #6980, judged30's included.
Table *t* (1–20) played 12 games at seeds 680000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face and its
art-series rows dropped). No earlier round used these seeds. 0 stalls, 0
draws.

The sample is judged29's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost, ×3 for rounds
4–10, ×1.5 for three or more non-mana moves, at most one window per game
and kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(680022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows, 276 from
seats that lost. Nine blind passes judged the sheets (board, oracle text in
view, combat assignments, the seat's own pending choice, the last 30 log
lines, the moves without mana taps), two or three tables each. Three
second reviews re-derived the 39 clear windows the bot got wrong, with its
move shown and the log of the rest of the turn: 23 kept, 9 arguable, 7
where the judge was wrong (among them a Sheoldred the judge missed, a Myr
Battlesphere attack that was lethal anyway, a Greaves equip made later in
the turn and a Cactus Preserve that also makes green). For a kept miss the
accepted moves are the judge's and the reviewer's together. `suite run`
reproduced the in-game pick on 323 of the 324 windows it accepts (the
other 6 accept every move).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged30 misses | judged29 misses | judged28 misses | judged27 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (13, 0) | 33 (82%, 68–91) | 7 (18%) | 29 (72%) | — | 2% | 10% | 2% |
| activate | 60 (22, 2) | 56 (93%, 84–97) | 4 (7%) | 53 (88%) | — | 2% | 5% | 15% |
| target | 100 (41, 12) | 92 (92%, 85–96) | 8 (8%) | 89 (89%) | 6% | 10% | 6% | 16% |
| block | 40 (19, 0) | 40 (100%, 91–100) | 0 (0%) | 38 (95%) | — | 8% | 5% | 12% |
| attack | 40 (16, 0) | 38 (95%, 83–99) | 2 (5%) | 38 (95%) | — | 2% | 10% | 5% |
| pass / hold | 20 (7, 5) | 19 (95%, 76–99) | 1 (5%) | 19 (95%) | — | 5% | 0% | 0% |
| choice | 20 (10, 5) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) | — | 0% | 10% | 0% |
| land | 10 (1, 0) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) | — | 10% | 0% | 10% |
| **all** | **330 (129, 24)** | **307 (93%, 90–95)** | **23 (7.0%, 5–10)** | **294 (89%)** | 3.3% (2–6) | 5.5% (3–8) | 6.4% (4–10) | 10.3% (7–14) |

The arguable count holds the 113 windows the blind passes called arguable
and the 16 clear ones the review set aside. "Pin agrees" counts a pin miss
only on a clear window the review kept. The overall rate, 7.0% (5–10), is
inside judged29's 5.5% (3–8) and judged28's 6.4% (4–10), above judged30's
3.3% (2–6) with overlapping intervals, and below judged27's 10.3% (7–14).
Casts carry the most misses this round (7 of 40), four of them a choice
between two castable cards. Five miss classes are new: #7314 (a +1/+1
counter pick named by its trigger summary, fixed below), #7315 (a "becomes
a copy of" pick priced flat, fixed on `feat/bot-r11-judged31-2`), #7316
(combat damage divided onto cheap blockers over the opposing commander, two
windows), #7317 (a creature cast blind to the enter triggers it fires, Gemcutter
Buccaneer beside Coercive Recruiter) and #7318 (Treasure Cruise for full mana
over delve). The other misses are windows on #7242 (2), #6655, #7146, #7207,
#6765, #6719, #7147, #6770 and #7150, and seven single windows on #3615:
Gemcutter Buccaneer over Skysovereign, Garruk's −3 on a token over its 0,
Loran tapped in its own main phase with seven cards in hand, Ranger-Captain
of Eos over Elspeth, Sun's Champion's −3, two free attacks skipped (an
indestructible Giggling Skitterspike, Bello's indestructible Rain of Riches)
and Cactus Preserve animated with the last mana and never attacking.

**In the suite.** 50 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 23 misses, with the bot's move as a
reject (each has a `known-misses.txt` line naming its issue until a fix
removes it), the 19 clear windows only the pin misses, and one agreement
per kind. The whole suite is 1636 positions: on develop `ff841eeed` plus the
positions, today's heuristic passes 1390 and the pin 573.

### A +1/+1 counter pick its trigger summary names (#7314)

`Config.CounterPickReadsSummary` (`counter_picks.go`) reads #7098's
undeclared +1/+1 counter pick from a trigger summary without "put": Heliod,
Sun-Crowned's "— a +1/+1 counter on target creature or enchantment". Off, as
the arena's `heuristic-countersummaryblind`, every own permanent kept the
flat `OwnPermanentTarget` (0.400 each) and the first offer won: Heliod, at
devotion 3 and so not a creature, took its own counter over Adeline,
Resplendent Cathar (`judged-3d3e5064-2213-s1`). With it the pick is priced
by what the counter adds (Adeline 0.510, a Cat 0.429, Heliod 0.400), the
window passes and leaves `known-misses.txt`, and no other position changes:
1391 of 1636. `TestHeliodsCounterGoesOnAdelineNotOnHeliod` pins the window
with the switch on and off, and `TestCounterSummaryWording` the wording: a
removed or a −1/−1 counter is not read.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-countersummaryblind`, two tables with mono-white-weenie (Heliod): with dsc-endless-punishment, azorius-counters and esper-control; with mono-blue-artifacts, blc-animated-army and lcc-ahoy-mateys; both seatings, rotated | 682000–682011, 682100–682111 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 1 / 0 / 23 split |
| `boteval strength --tables precon` against the pin, with the change | 682600–682603 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 6 / 5 / 13 split |
| the same deals without it (`--current heuristic-countersummaryblind`) | 682600–682603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: Heliod is one card in one curated
deck and the trigger needs a life gain. The change is kept because it
removes a clearly wrong decision with no regression in the suite or the
games.

### A "becomes a copy of" pick by the body it copies (#7315)

`Config.PriceBecomeCopyPicks` (`copy_pick.go`) prices a pick among the bot's
own permanents whose source becomes a copy of it (Sunfrill Imitator's
"become a copy of another target Dinosaur you control") as #7286's
`PriceTokenCopyPicks` prices a token copy: by the picked body without its
counters, and nothing for a legendary one. Off, as the arena's
`heuristic-becomecopyflat`, every candidate kept the flat price and the
Imitator copied Ripjaw Raptor (4/5) over Wakening Sun's Avatar (7/7) while
attacking into an empty board (`judged-7edad8b7-2084-s0`). With it the window
passes and leaves `known-misses.txt`, and no other position changes: 1392 of
1636. `TestSunfrillImitatorCopiesTheAvatar` pins the window with the switch
on and off, and `TestBecomeCopyWording` the wording.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-becomecopyflat`, two tables with lcc-veloci-ramp-tor (Sunfrill Imitator): with azorius-counters, m3c-graveyard-overdrive and gruul-counters; with golgari-reanimator, boros-voltron and mono-green-stompy; both seatings, rotated | 683000–683011, 683100–683111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables precon` against the pin, with both judged31 changes | 682600–682603 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 6 / 5 / 13 split |
| the same deals without this one (`--current heuristic-becomecopyflat`) | 682600–682603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the Imitator is one card in one
precon. The change is kept because it removes a clearly wrong decision with
no regression in the suite or the games.
## Judged positions, judged32 (#3615, S75)

judged30's method on develop `f10d211c9` (roll-up 37). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged30's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's
`random.Random(610000)` and checked against the lineups listed on #6980
and this file. Table *t* (1–20) played 12 games at seeds 610000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round, judged31's 680000 + …
included, used these seeds. Two games ran past the 30-minute wall and
were stopped: seed 611506 (table 15: gruul-counters, mardu-vampires,
m3c-graveyard-overdrive, mono-green-stompy), where Mycoloth and
Primordial Hydra filled the board until the decision log hit its 256 MiB
cap, and seed 611802 (table 18: blc-squirreled-away, mkc-deadly-disguise,
selesnya-tokens, dsc-miracle-worker), which made no move after a combat
damage assignment for 29 minutes. The rest of those two tables (611507–
611511, 611803–611811) was played as a second run, so 238 games were
decided and 0 drawn.

The sample is judged30's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(610022 + t)`). Trigger
orders and commander returns are left out. That is 330 windows, 302 from
seats that lost. Eleven blind passes judged the sheets (two tables each,
tables 15 and 18 one each). Three second reviews re-derived the 32 clear
windows the bot got wrong, with its move shown and the log of the rest
of the turn: 23 kept, 5 arguable, 4 where the judge was wrong (three
double blocks the judge read as single blocks, which killed Brightcap
Badger, Hakbal and Teysa Karlov, and Lightning Greaves left on a
face-down creature that then attacked with its haste). For a kept miss
the accepted moves are the judge's and the reviewer's together. `suite
run` reproduced the in-game pick on every clear window.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged31 misses | judged30 misses | judged29 misses | judged28 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (21, 0) | 38 (95%, 83–99) | 2 (5%) | 35 (88%) | 18% | 2% | 2% | 10% |
| activate | 60 (14, 10) | 52 (87%, 76–93) | 8 (13%) | 50 (83%) | 7% | 3% | 2% | 5% |
| target | 100 (37, 26) | 92 (92%, 85–96) | 8 (8%) | 85 (85%) | 8% | 6% | 10% | 6% |
| block | 40 (21, 1) | 40 (100%, 91–100) | 0 (0%) | 40 (100%) | 0% | 0% | 8% | 5% |
| attack | 40 (22, 1) | 37 (92%, 80–97) | 3 (8%) | 36 (90%) | 5% | 2% | 2% | 10% |
| pass / hold | 20 (2, 2) | 20 (100%, 84–100) | 0 (0%) | 14 (70%) | 5% | 0% | 5% | 0% |
| choice | 20 (10, 3) | 18 (90%, 70–97) | 2 (10%) | 17 (85%) | 0% | 5% | 0% | 10% |
| land | 10 (3, 1) | 10 (100%, 72–100) | 0 (0%) | 9 (90%) | 10% | 0% | 10% | 0% |
| **all** | **330 (130, 44)** | **307 (93%, 90–95)** | **23 (7.0%, 5–10)** | **286 (87%)** | 7.0% (5–10) | 3.3% (2–6) | 5.5% (3–8) | 6.4% (4–10) |

The arguable count holds the 121 windows the blind passes called
arguable and the 9 clear ones the review set aside. The overall rate,
7.0% (5–10), is judged31's exactly and inside the intervals of judged28,
judged29 and judged30's upper end, so the round cannot be told from
them. Activations are the highest kind (8 of 23 misses: Skullclamp left
unused or on the wrong host, Karn's +1, a planeswalker minus that left
the walker dead to a ping). 22 of the 23 misses are shared with the pin,
which agrees on 87% of windows, so today's lead is 21 windows. Four
classes are new: #7328 and #7329 (fixed below), #7331 (three surveils
that kept weak cards on top) and #7332 (two attackers not split onto a
planeswalker one blocker could not save). The other misses are windows
on #7146 (3), #7242 (3), #6764, #7150, #7284 and #7316, and six single
windows on #3615: Charismatic Conqueror's tap paid with a summoning-sick
6/6 reach blocker, Devilish Valet cast over Starstorm for X = 1 at Thalia
and a tapped Mother of Runes, Phyrexian Reclamation on a creature Mirko
returns for free, Ugin, the Ineffable's −3 at a 1/3 that left it on 1
loyalty, Wolfwillow Haven sacrificed for a Wolf over the mana for
Counterspell, and Sifter of Skulls held home from an open seat.

**In the suite.** 53 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 23 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 22 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1758 positions: on develop
`9f9f2949a` (roll-up 40) plus the positions, today's heuristic passes 1480
and the pin 588.

### Karn's +1 kills only a mana value 0 artifact (#7328)

`Config.PriceManaValueAnimate` (`mv_animate.go`) prices the pick of the
bot's own ability that makes "target noncreature artifact [become] an
artifact creature with power and toughness each equal to its mana value"
(Karn, the Great Creator's +1, Xenic Poltergeist) by what that does. An
opponent's artifact of mana value 0 dies as a 0/0 and keeps the removal
price; any other opponent's pick is a body handed to them, priced
`manaValueAnimateGift` (0.1) below no pick. Off, as the arena's
`heuristic-mvanimateflat`, the row declared no purpose and its pick was
priced as removal: the +1 went at an opponent's Sol Ring (+2.22) over the
Everflowing Chalice and Silverbluff Bridge it kills (+1.70)
(`judged-00355b0a-1595-s0`), and at an Arcane Signet over no target
(`judged-c081e0eb-886-s0`). With it both windows pass, and so does
`judged-bdfc1feb-1709-s3` (the +1 with no target, an older known miss):
1483 of 1758, no other position changes.
`TestKarnPlusOneKillsAManaValueZeroArtifact` pins the first window with
the switch on and off, and `TestKarnPlusOneTakesNoTargetOverAnOpponentsRock`
the second.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-mvanimateflat`, two tables with Karn, the Great Creator (atraxa-superfriends, blc-peace-offering, mono-blue-artifacts, otc-quick-draw; blc-family-matters, blc-animated-army, mono-blue-artifacts, esper-control), both seatings, rotated | 615000–615015, 615100–615115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged32 switches (`feat/bot-r11-judged32-2`) | 617600–617603 | 48 | 34 / 48, 70.8% (56.8–81.8), Elo +154; pairs 12 / 2 / 10 split |
| the same deals on develop | 617600–617603 | 48 | 33 / 48, 68.8% (54.7–80.1), Elo +137; pairs 11 / 2 / 11 split. 45 games are identical, two have the same winner on another turn, and one flips to today's heuristic |

The games cannot tell the fix from noise: the +1 is one activation among
many, and nearly every deal split. The change is kept because it removes
a clearly wrong decision with no regression in the suite or the games.

### A Walking Ballista put from hand enters as a 0/0 (#7329)

`Config.PutSeesZeroBody` (`puts.go`) prices a creature card put from hand
onto the battlefield whose body is all X counters (printed toughness 0
and an {X} in its cost: Walking Ballista, Hangarback Walker) at minus
what keeping it is worth: put, not cast, it enters with X = 0 and dies at
once. It reuses `exile_put.go`'s `entersDeadWithoutX`, which already read
this for Winter's put. Off, as the arena's `heuristic-putzerobody`, the
put was priced as the card's cast at X = 0: Kodama of the East Tree put
Walking Ballista (+6.30) over Prairie Stream (+5.18) and over nothing
(+4.05) (`judged-efde2bcc-1483-s0`). With it that window passes and
leaves `known-misses.txt`; no other position changes: 1484 of 1758.
`TestKodamaPutsTheLandOverAZeroBodyBallista` pins the window with the
switch on and off, and `TestKodamaPutsNothingOverALoneBallista` keeps the
card when it is the only offer.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-putzerobody`, two tables with Kodama of the East Tree and creatures whose body is X counters (blc-peace-offering, blc-animated-army, gruul-counters, mono-blue-artifacts; blc-squirreled-away, blc-peace-offering, simic-ramp, mono-blue-artifacts), both seatings, rotated | 616000–616015, 616100–616115 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split |
| `boteval strength --tables precon` against the pin, with both judged32 switches (`feat/bot-r11-judged32-2`) | 617600–617603 | 48 | 34 / 48, 70.8% (56.8–81.8), Elo +154; pairs 12 / 2 / 10 split |
| the same deals on develop | 617600–617603 | 48 | 33 / 48, 68.8% (54.7–80.1), Elo +137; pairs 11 / 2 / 11 split. 45 games are identical, two have the same winner on another turn, and one flips to today's heuristic |

The games cannot tell the fix from noise: a free put from hand is rare,
and nearly every deal split. The change is kept because it removes a
clearly wrong decision with no regression in the suite or the games.

## A counter before a salvage of the commander (#7324, S75)

**`Config.SalvageYieldsToOwnAnswer`** (`salvage_answer.go`;
`heuristic-salvageoveranswer` turns it off). #3615's data31 round found it.
Wide 53101 B, turn 4: dimir-ninjas cast Pongify at its own commander
Yuriko (+3.15) under an Assassin's Trophy while it held Arcane Denial and
Counterspell (+2.51 each). It was one of roll-up 34's eight pin-ward flips
on the standard deals. With the switch on, the salvage of the bot's own
commander is not priced while a cast on offer targets the removal's spell
alone, so the bot counters the Trophy, and 53101 B goes back to a win for
today's bot.

A first cut yielded for every permanent. In the head to head's 311012 it
took Swan Song (+2.84, a 2/2 Bird for the caster) over Rapid
Hybridization at its own Prosperous Thief (+3.15) and lost that deal in
both seatings, so the switch covers the commander only.

Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened. Lockstep, rotation, `BlockGrace` off. Measured on
develop `47c6ad6ab` (roll-up 35) plus the change.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-salvageoveranswer`, `--tables all` | 310000–310015 | 160 | 79 / 81, 49.4% (41.7–57.0), Elo −4 | 0 / 1, 79 split |
| the same, three tables with dimir-ninjas, esper-control, azorius-counters and simic-ramp | 311000–311015 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | every pair split |
| `boteval strength --seeds 8` against the pin, branch and develop | 1000–1007 | 48 | 28 / 20 on both, 58.3% (44.3–71.2), Elo +58; all 48 games the same winner and turn | 7 / 3, 14 split |
| strength suite | | 1514 | 1302 on both (pin 538), the same 212 misses | |

The one deal lost both ways, 310010 (jund-landfall, atraxa-superfriends,
group-hug, dimir-ninjas), first differs at turn 4's end step, where one side casts
Brainstorm to avoid a cleanup discard and the other passes. It is not a salvage
decision. The switch had changed the price of Rapid Hybridization at
group-hug's commander under Swords to Plowshares on turn 3 (Swan Song was
chosen either way), and the held-card memo that the end step reads carried the
difference. The games cannot tell the switch apart. It is kept for the decision
it fixes. `TestSalvageYieldsToTheBotsOwnCounter` fails with it off, and
`TestSalvageStandsWithoutACounter` and
`TestSalvageOfANonCommanderStillWeighsTheCounter` are the controls.

## A filter land beside a land that pays it (#7344, S75)

`Config.KeepCountsFilterLands` (`filter_lands.go`; off is the arena's
`heuristic-filterlandsnone`). data35 found it: on cube deal 835104 both
seatings dealt `ta11c-15-wbg` Plains, Forest, Sungrass Prairie and four
spells, and today's bot took the free mulligan as "2 lands in 7" where
the pin kept three lands with Love Song of Night and Day castable on
turn three. Runs: develop `e42b4ef5c` (roll-up 39) plus the change,
tapaudit11's 40-card `ta11c-*` cube decks (`work/tapaudit11-probe`,
built into the measuring binary only), decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, lockstep,
rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-filterlandsnone`, the five `ta11c-*` cube tables (every deck holds one filter land) | 837000 + 100·table + 0…15 | 160 | 80 / 80, 50.0% (42.3–57.7), Elo +0; deal pairs 1 / 1 / 78 split |
| `heuristic` vs `heuristic-pinned`, cube table `ta11c-14`…`17`, develop then the branch | 835100–835107 | 16 | 4 / 16 → 5 / 16; the one flip is 835104 with today's bot holding `ta11c-15-wbg` (pin T17 → today's bot T14) |
| `boteval strength --seeds 8`, develop and the branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 6 / 1 / 17; all 48 games the same winner on the same turn |

The window is rare (a seven at the two-land floor holding the deck's one
filter land), so the games can't tell the switch from noise. It is kept
for the hand it stops shipping. Strength suite: 1403 of 1643 on both,
pin 570, no new miss.

## An edict bullet at a player with nothing to sacrifice (#7346, S75)

`Config.EmptyEdictBullets` (`edict_bullets.go`; off is the arena's
`heuristic-emptyedicts`). data35 found it: on cube deal 835104 A, turn 7,
`ta11c-14-wug` cast Dromoka's Command as a sacrifice at a player with no
enchantment plus a fight (+9.75), over a +1/+1 counter on its own
Undercover Crocodelf with the same fight (+8.35). With the switch the
empty sacrifice prices +7.95 and the counter line is cast. Runs: develop
`e42b4ef5c` (roll-up 39) plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
(the `ta11c-*` cube decks from `work/tapaudit11-probe`, built into the
measuring binary only), lockstep, rotation, `BlockGrace` off, turn
budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-emptyedicts`: cube `ta11c-14`…`17` (Dromoka's Command), the four BLC precons (Rootcast Apprenticeship), the four M3C precons (Riveteers Charm) | 838000 + 100·table + 0…15 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; deal pairs 1 / 1 / 46 split |
| `heuristic` vs `heuristic-pinned`, cube `ta11c-14`…`17`, develop then the branch | 835100–835107 | 16 | 4 / 16 → 5 / 16; the one flip is 835104 A (pin T15 → today's bot T13) |
| `boteval strength --seeds 8`, develop and the branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 6 / 1 / 17; all 48 games the same winner on the same turn |

The bullet is rare, so the games can't tell the switch from noise. It is
kept for the decision it fixes. Strength suite: 1403 of 1643 on both,
pin 570, no new miss.

## Judged positions, judged33 (#3615, S75)

judged29's method on develop `e42b4ef5c` (roll-up 39). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged29's (ten of two curated
or wide decks and two precons from different sets, five of three and one,
five of one and three), drawn with Python's `random.Random(860000)`. Table
*t* (1–20) played 12 games at seeds 860000 + 100·*t* + *g*, *g* = 0–11
(`--rotate --lockstep --block-grace 0`, turn budget 60, escalated decision
logs, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped).
No earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged29's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost, ×3 for rounds
4–10, ×1.5 for three or more non-mana moves, at most one window per game
and kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(860022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows, 293 from
seats that lost. Eleven blind passes judged the sheets (board, oracle text
in view, the seat's own pending choice, commander damage, the last 30 log
lines, the moves without mana taps), one to three tables each. Four second
reviews re-derived the 31 clear windows the bot got wrong, with its move
shown and the log of the rest of the turn: 25 kept, 2 arguable, 4 where the
judge was wrong (among them a Spore Frog that fogs while tapped, a double
block the judge read as a single one, and a discard that keeps the creature
the bot's own Marauding Raptor would not kill). For a kept miss the
accepted moves are the judge's and the reviewer's together. `suite run`
reproduced the in-game pick on all 159 windows it accepts (4 more accept
every move).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged32 | judged31 misses | judged29 misses |
|---|---:|---|---:|---|---|---:|---:|
| cast | 40 (24, 0) | 39 (98%, 87–100) | 1 (2%) | 36 (90%) | — | 18% | 2% |
| activate | 60 (17, 8) | 55 (92%, 82–96) | 5 (8%) | 47 (78%) | 8 of 60 | 7% | 2% |
| target | 100 (41, 10) | 87 (87%, 79–92) | 13 (13%) | 79 (79%) | — | 8% | 10% |
| block | 40 (21, 1) | 37 (92%, 80–97) | 3 (8%) | 36 (90%) | — | 0% | 8% |
| attack | 40 (24, 0) | 40 (100%, 91–100) | 0 (0%) | 38 (95%) | — | 5% | 2% |
| pass / hold | 20 (4, 3) | 20 (100%, 84–100) | 0 (0%) | 15 (75%) | — | 5% | 5% |
| choice | 20 (6, 3) | 17 (85%, 64–95) | 3 (15%) | 16 (80%) | — | 0% | 0% |
| land | 10 (5, 0) | 10 (100%, 72–100) | 0 (0%) | 10 (100%) | — | 10% | 10% |
| **all** | **330 (142, 25)** | **305 (92%, 89–95)** | **25 (7.6%, 5–11)** | **277 (84%)** | 7.0% (5–10) | 7.0% (5–10) | 5.5% (3–8) |

The arguable count holds the 136 windows the blind passes called arguable
and the 6 clear ones the review set aside. "Pin agrees" counts a pin miss
only on a clear window the review kept. The overall rate, 7.6% (5–11), is
within noise of judged32's 7.0% (5–10) and judged31's 7.0% (5–10), above
judged30's 3.3% (2–6) with overlapping intervals, and inside judged29's
5.5% (3–8). Targets carry the most misses this round (13 of 100), nine of
them a land or card picked from a search, a tutor, a hideaway or a
graveyard. The pin misses 53
of the clear windows, so today's lead is 28 windows; 21 of the 25 misses
are shared with the pin.

Three miss classes are new: #7341 (removal held while an opponent's equip
gives its target shroud, fixed below), #7342 (Swiftfoot Boots moved back
and forth, fixed on `feat/bot-r11-judged33-2`) and #7343 (a land search
blind to the colour the hand needs, three windows). The other misses are
windows on #7141 (2), #6699 (2), #7331 (2), #6610, #6764, #6765, #6791,
#7148, #7150, #7242, #7260 and #7317, and five single windows on #3615:
proliferate that skips an opponent's Mystic Remora, Loran of the Third Path
left to die with its tap unused, Winter, Cynical Opportunist exiling the
whole graveyard instead of a four-type set, Charismatic Conqueror's tap
taken on the bot's own summoning-sick commander, and Sunbird's Invocation
cast after the two planeswalkers it would have copied.

| window | kind | seed, table, turn (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-8cd73ef5-1598-s3` | target | 860201, T2, turn 33 (mono-black-aristocrats) | Phyrexian Delver returned Accursed Marauder (3 life lost by the opponent via Konrad) over Gray Merchant, whose devotion-6 drain plus the Konrad trigger takes the last opponent from 9 to 2. | #6699 |
| `judged-55282656-804-s0` | target | 860203, T2, turn 19 (blc-animated-army) | Hideaway exiled a basic Mountain over Command Tower or an untapped Cinder Glade, both of which make either colour, because it prices every land alike. | #7260 |
| `judged-bd04429d-2070-s2` | activate | 860308, T3, turn 47 (blc-family-matters) | With exactly 14 mana for Karn, Jace and Sunbird's Invocation, it cast both planeswalkers before the Invocation and wasted two free reveal-and-cast triggers. | #3615 |
| `judged-f89d3a49-881-s1` | target | 860506, T5, turn 20 (atraxa-superfriends) | Three Visits fetched Canopy Vista, a third white source, over Overgrown Tomb, the second black source that Yawgmoth's {B}{B} in hand needs. | #7343 |
| `judged-bff0022b-2888-s1` | activate | 860507, T5, turn 54 (wubrg-dragons) | At the opponent's end step, with spare mana that untaps next turn, it let Lightning Greaves resolve onto Atraxa instead of killing the lone opposing creature with Go for the Throat before it gained shroud. | #7341 |
| `judged-6bf484b6-633-s1` | choice | 860508, T5, turn 17 (dsc-miracle-worker) | Surveil kept a Swamp on top that it draws this turn, with three lands already in hand, instead of binning it for a fresh card. | #7331 |
| `judged-299253d8-920-s0` | target | 860706, T7, turn 17 (atraxa-superfriends) | Proliferate skipped an opponent's Mystic Remora, where an extra age counter raises the cumulative upkeep on a card that taxes this superfriends deck's noncreature spells. | #3615 |
| `judged-304f69a8-1803-s2` | target | 860806, T8, turn 35 (orzhov-aristocrats) | Falkenrath Noble's drain went to the healthiest opponent at 30 instead of the one at 14, so it closed in on nobody. | #7148 |
| `judged-3b87c178-1365-s2` | block | 860807, T8, turn 30 (wubrg-dragons) | It took 6 from Sun Titan unblocked instead of blocking with Wurmcoil Engine, whose deathtouch kills the Titan (or forces the Selfless Spirit sacrifice), whose lifelink gains 6, and whose death leaves two Wurms. | #7141 |
| `judged-73611313-893-s3` | target | 860902, T9, turn 21 (wubrg-dragons) | Put its only land in hand onto the battlefield for Kynaios and Tiro's trigger instead of drawing a card, when Breeding Pool could still be next turn's land drop. | #6764 |
| `judged-cfe6fd3e-2720-s3` | activate | 860907, T9, turn 45 (azorius-counters) | Moved Swiftfoot Boots back and forth between Liberator and Archmage Emeritus five times, spending all its open mana (and Dovin's Veto's) for no gain. | #7342 |
| `judged-ef3707ec-1685-s2` | activate | 861211, T12, turn 33 (esper-control) | Let Loran of the Third Path die in combat without using its tap-to-draw ability, which also fires Consecrated Sphinx for two more cards. | #3615 |
| `judged-5cc7c03c-972-s3` | target | 861310, T13, turn 21 (dsc-jump-scare) | Fetched an Island with Rampant Growth over a Forest that would trigger Titania for a 5/3 Elemental, with an Island already in hand. | #7343 |
| `judged-9d38fcd0-1535-s1` | target | 861401, T14, turn 30 (wubrg-dragons) | Fetched Raffine's Tower for colors it already had plenty of over Sacred Foundry, the dual for its scarcest color (red) needed by The Ur-Dragon and Ziatora. | #7343 |
| `judged-ff7f3bc2-1933-s3` | block | 861402, T14, turn 35 (otc-quick-draw) | Took 27 damage from 40 (including 10 commander damage) without chumping with two 2/1s whose attacks couldn't get through the opponent's flying blockers anyway, leaving itself dead to the next swing. | #6791 |
| `judged-1ae1fb6d-1552-s3` | choice | 861409, T14, turn 30 (dsc-miracle-worker) | Surveiled Swords to Plowshares into the graveyard for one extra point of Polluted Cistern drain, throwing away its only answer to the opposing dragons. | #7331 |
| `judged-8f3ddf9f-1395-s2` | target | 861611, T16, turn 27 (dsc-death-toll) | Exiled its whole graveyard to Winter and returned Grim Flayer, losing delirium for Ursine Monstrosity and Grim Flayer, when a minimal four-type set returns Demonic Covenant. | #3615 |
| `judged-3d2d1a20-1544-s1` | choice | 861610, T16, turn 28 (dsc-death-toll) | Tapped its summoning-sick commander Winter to Charismatic Conqueror on its own turn, leaving no deathtouch blocker against Apex Altisaur and Regal Behemoth through both opponents' turns, to deny a 1/1 token. | #3615 |
| `judged-e42a20b2-1755-s3` | cast | 861708, T17, turn 42 (mono-blue-artifacts) | Played a ninth Island over Rogue's Passage with ample blue, giving up the unblockable activation for nothing. | #6765 |
| `judged-7833f2c6-658-s2` | target | 861802, T18, turn 16 (izzet-spellslinger) | The bot discarded Abrade, a live removal spell, to connive for a +1/+1 counter instead of the spare tapped Swiftwater Cliffs after its land drop was already made with Mountain still in hand. | #7242 |
| `judged-96b6bf79-2199-s0` | activate | 861801, T18, turn 42 (orzhov-aristocrats) | The bot passed its own end step with seven mana untapped and an opponent tapped out instead of turning the 0/1 Goat and Spawning Pit's counters into 2/2 Spawns and doubled Blood Artist drains. | #7150 |
| `judged-e5628af8-1402-s0` | target | 861904, T19, turn 29 (mono-red-aggro) | Tutored Krenko, Mob Boss over Siege-Gang Commander with six mana up, ignoring that Siege-Gang's four bodies fire Purphoros for 8 to each opponent. | #7317 |
| `judged-ea817602-1673-s2` | target | 862008, T20, turn 33 (mono-black-aristocrats) | Took Wurmcoil Engine (and never cast it) over Damnation, which with Syr Konrad deals 8 to each opponent and kills heuristic0 at 7 through shroud. | #6610 |
| `judged-3654fe08-2089-s0` | target | 862010, T20, turn 41 (mono-black-aristocrats) | Reanimated Plague Belcher for 3 life over Carrion Feeder, the sac outlet that with Dictate of Erebos and Syr Konrad strips the opponent's two blockers and makes the attack lethal. | #6699 |
| `judged-fbaba31b-1270-s1` | block | 862004, T20, turn 25 (mkc-deep-clue-sea) | Left Shredder unblocked though Selfless Squire trades with it, taking 6 plus the lose-half-your-life trigger and a Yuriko reveal. | #7141 |

**In the suite.** 65 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 25 misses, with the bot's move as a
reject (each has a `known-misses.txt` line naming its issue until a fix
removes it), the 32 clear windows only the pin misses, and one agreement
per kind. The whole suite is 1770 positions: on develop `9f9f2949a` (roll-up
40) plus the positions, today's heuristic passes 1490 and the pin 591.

### Removal before an equip gives its target shroud (#7341)

`Config.RemovalBeforeShroud` (`shroud_window.go`) lets an instant-speed move
aimed at an opponent's creature clear `PassThreshold` when an opponent's
equip on the stack is attaching shroud or hexproof to it (see
[bot.md](bot.md#removal-before-an-equip-gives-its-target-shroud-7341-s75)).
Off, as the arena's `heuristic-noshroudwindow`, Go for the Throat at Atraxa
priced 0.40 under the 1.50 instant bar and the bot let Lightning Greaves
resolve onto it (`judged-bff0022b-2888-s1`). With it the window passes and
leaves `known-misses.txt`, and no other position changes: 1491 of 1770.
`TestRemovalGoesBeforeGreavesGivesShroud` pins the window with the switch
on and off; `TestOnlyTheEquipTargetIsAboutToBeShrouded` and
`TestAnEquipWithoutShroudKeepsTheInstantBar` pin what is read.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-noshroudwindow`, two tables with Lightning Greaves or Swiftfoot Boots and instant removal: wubrg-dragons, atraxa-superfriends, azorius-counters, dimir-ninjas; wubrg-dragons, atraxa-superfriends, esper-control, mono-black-aristocrats; both seatings, rotated | 863000–863015, 863100–863115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged33 switches | 864000–864003 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 split |
| the same deals without this switch (`--current heuristic-noshroudwindow`) | 864000–864003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: an opponent's shroud equip with
removal in hand and the target on the stack is a rare window. The change is
kept because it removes a clearly wrong decision with no regression in the
suite or the games.

### A haste Equipment stays on the fresh creature it hastes (#7342)

`Config.EquipKeepsFreshHaste` (`equip_move.go`) reads a move of a haste
Equipment off a creature that entered this turn, before the attack, onto
one that did not as idle (see
[bot.md](bot.md#a-haste-equipment-stays-on-the-fresh-creature-it-hastes-7342-s75)).
Off, as the arena's `heuristic-equipleavesfresh`, Swiftfoot Boots went
back and forth between Archmage Emeritus and Liberator five times
(`judged-cfe6fd3e-2720-s3`). With it the bot passes, the window leaves
`known-misses.txt`, and no other position changes: 1492 of 1770 with
judged33-1's switch. Neither `feat/bot-r11-equip2-2` (#7207) nor
`feat/bot-r11-judged30-2` (#7301) changes this pick.
`TestBootsStayOnTheCreatureTheyHaste` pins the window with the switch on
and off, and `TestHostNeedsHasteReadsTheBoard` the host and target it reads.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-equipleavesfresh`, two tables with haste Equipment: azorius-counters, wubrg-dragons, group-hug, blc-squirreled-away; azorius-counters, atraxa-superfriends, gruul-counters, boros-voltron; both seatings, rotated | 863200–863215, 863300–863315 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged33 switches | 864000–864003 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 split |
| the same deals without this switch (`--current heuristic-equipleavesfresh`) | 864000–864003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise. It is kept because it removes a
loop that spends the bot's mana for nothing, with no regression in the
suite or the games.
## Judged positions, judged34 (#3615, S75)

judged30's method on develop `9f9f2949a` (roll-up 40). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged30's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's
`random.Random(840000)` and checked against the 437 lineups listed on
#3615, #6980 and this file; none repeats. Table *t* (1–20) played 12
games at seeds 840000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep
--block-grace 0`, turn budget 60, escalated decision logs, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened to
their front face and its art-series rows dropped). No earlier round used
these seeds. 0 stalls, 0 draws.

The sample is judged30's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(840022 + t)`). Trigger
orders, commander returns and mulligans are left out. That is 330
windows, 300 from seats that lost. Ten blind passes judged the sheets
(two tables each). Three second reviews re-derived the 25 clear windows
the bot got wrong, with its move shown and the log of the rest of the
turn: 18 kept, 5 arguable, 2 where the judge was wrong (heuristic2's
empty board was Teferi's Protection, and the Llanowar Elves the judge
wanted was cast after combat). For a kept miss the accepted moves are
the judge's and the reviewer's together. `suite run` reproduced the
in-game pick on 161 of the 162 clear windows; the other is a Lightning
Greaves equip that the runner's loop breaker (CR 732) turned into a pass
in the game, and the pass is an accepted move.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged33 misses | judged32 misses | judged31 misses | judged30 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (18, 1) | 37 (92%, 80–97) | 3 (8%) | 33 (82%) | 2% | 5% | 18% | 2% |
| activate | 60 (22, 8) | 55 (92%, 82–96) | 5 (8%) | 49 (82%) | 8% | 13% | 7% | 3% |
| target | 100 (51, 8) | 95 (95%, 89–98) | 5 (5%) | 89 (89%) | 13% | 8% | 8% | 6% |
| block | 40 (16, 3) | 37 (92%, 80–97) | 3 (8%) | 37 (92%) | 8% | 0% | 0% | 0% |
| attack | 40 (24, 0) | 38 (95%, 83–99) | 2 (5%) | 38 (95%) | 0% | 8% | 5% | 2% |
| pass / hold | 20 (10, 4) | 20 (100%, 84–100) | 0 (0%) | 19 (95%) | 0% | 0% | 5% | 0% |
| choice | 20 (6, 2) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) | 15% | 10% | 0% | 5% |
| land | 10 (2, 0) | 10 (100%, 72–100) | 0 (0%) | 9 (90%) | 0% | 0% | 10% | 0% |
| **all** | **330 (149, 26)** | **312 (95%, 92–97)** | **18 (5.5%, 3–8)** | **294 (89%)** | 7.6% (5–11) | 7.0% (5–10) | 7.0% (5–10) | 3.3% (2–6) |

The arguable count holds the 142 windows the blind passes called
arguable and the 7 clear ones the review set aside. The overall rate,
5.5% (3–8), is inside the intervals of judged30 to judged33, so the round
cannot be told from them; it is the second lowest since judged25. The
target kind falls to 5% from judged33's 13%. Activations and casts carry
the most (5 and 3): two Commander's Sphere sacrifices for a card in
rounds 4–5 with the mana still needed (#7276), and the two Carrion Feeder
and Echoing Assault kills left on the table (#6724). The pin misses 41
of the 162 clear windows, 15 of the 18 misses among them, so today's lead
is 23 windows. Two classes are new: #7351 (fixed below) and #7352 (a
Ninja hard-cast in the main phase with ninjutsu open, owner question).
The other misses are windows on #6724 (2), #7141 (2: Enduring
Curiosity's free trade not taken, Valgavoth blocking into wither), #7276
(2), #7331 (2: surveils that keep H.E.R.B.I.E. over Mirko's free return
and Ancient Stone Idol over Necromancy), #6765, #7147, #7148 (Archon of
Cruelty's edict at the seat with a token rather than the seat whose only
creature is its commander), #7332 (Solemn Simulacrum held home from
Kaito on 2 loyalty) and #7342 (`feat/bot-r11-judged33-2` may fix it),
and three single windows on #3615: Sinister Starfish held when convoke
still paid Pile On, Elvish Rejuvenator taking a Forest over Urza's Tower
with an everything-counter Island out, and a block that saved Tezzeret on
2 loyalty at 13 life against Yuriko and Satoru.

**In the suite.** 46 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 18 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), 20 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1751 positions: on develop
`9f9f2949a` (roll-up 40) plus the positions, today's heuristic passes 1478
and the pin 590.

### A hit trigger needs a player (#7351)

`Config.AttackPricesHitTriggers` (`attack_hit_triggers.go`) adds, to an
attack at a player that connects, what the attacker's own "deals combat
damage to a player" triggers are worth, and charges an attack at a
planeswalker the most those triggers would pay at an opponent it could
attack instead (CR 120.3c: damage to a planeswalker is not damage to a
player). Off, as the arena's `heuristic-hitblind`, Yuriko, the Tiger's
Shadow took 1 of Nissa, Who Shakes the World's 8 loyalty through
`urgentWalkerAttack` (+7.03, the −8 put back a turn) when neither
opponent had a blocker and heuristic2 was on 9
(`judged-02a5dffd-1664-s1`). With it the near-ultimate attack no longer
clears the pass bar and Yuriko goes at heuristic2: 1479 of 1751, no other
position changes. `TestYurikoHitsAPlayerOverAPlaneswalker` pins the
window with the switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-hitblind`, two tables with Yuriko and the Ninjas (dimir-ninjas, atraxa-superfriends, mono-black-aristocrats, lcc-blood-rites; dimir-ninjas, mono-blue-artifacts, otc-grand-larceny, orzhov-aristocrats), both seatings, rotated | 843000–843015 on each table | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --tables precon` against the pin | 843600–843603 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; pairs 10 / 2 / 12 split |
| the same deals with the switch off (`--current heuristic-hitblind`) | 843600–843603 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; all 48 games have the same winner on the same turn |

The games cannot tell the fix from noise: it changes one target choice,
for a creature with a hit trigger, when a planeswalker is also open.
The change is kept because it removes a clearly wrong decision with no
regression in the suite or the games.

## A Ninja held past blockers that only die (#7352, S75)

judged34 (`judged-7eb69bae-820-s3`, seed 841209, turn 19): dimir-ninjas
hard-cast Ingenious Infiltrator for {2}{U}{B} in its first main phase
beside Yuriko, Solemn Simulacrum and Ink-Eyes, and tapped out. Its
ninjutsu {U}{B} off an unblocked attacker would have returned Solemn for
its enter trigger again, fired the Infiltrator's draw and Yuriko's reveal,
and left {1}{U} for Sakashima's Student or Negate. `HoldNinjas` (#6879)
held the cast only beside an attacker some opponent could not block at
all. `Config.HoldNinjasPastBlockers` (`ninja_hold.go`) also counts an
attacker that each of that opponent's untapped creatures able to block it
would die blocking alone, without killing it (strike order read).
`heuristic-ninjaholdopen` seats the switch off.

`TestNinjaWaitsPastBlockersThatOnlyDie` (the window's board, cut down,
against a 1/1 and a 2/2) fails with the switch off;
`TestNinjaIsCastWhenABlockProfits` (a 6/6 that kills Ink-Eyes and a 2/4
that blocks Yuriko for free) is the guard. judged34's position is not on
any branch yet, so it is not in the suite here.

Measured on develop `80a1b7bfc` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
and its art-series rows dropped, lockstep, rotation, `BlockGrace` off,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-ninjaholdopen`, dimir-ninjas with lcc-blood-rites, mono-black-aristocrats and atraxa-superfriends, and with atraxa-superfriends, esper-control and wubrg-dragons, both seatings | 914300–914315, 914400–914415 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split |
| four `heuristic` seats against four `heuristic-ninjaholdopen` seats, the first table | 914300–914307 | 8 + 8 | holds for ninjutsu 6 against 5, ninjutsu taken 8 against 7; 6 of 8 games end on the same turn |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 |
| the same with `--current heuristic-ninjaholdopen` | 1000–1007 | 48 | 29 / 19; all 48 games the same winner on the same turn |

Strength suite: 1483 of 1706 on both, the pin 582, no new miss. The
window is rare; the change is kept for the decision it fixes.

## A combat grant is not stacked on itself (#7353, S75)

`Config.GrantsOnStack` (`own_stack.go`) prices an activation of a row
with no picks that declares only a combat grant below a pass while the
bot's own activation of the same row of the same source is on the stack:
a keyword does not stack. Found by data36 (#3615): seed 836904 B, turn 9,
Aethersphere Harvester's "Pay {E}: This Vehicle gains lifelink until end
of turn" went 26 times in one declare-attackers step, and the 26
resolutions then tripped the CR 732 loop breaker and stalled the table
(the engine half is #7354). Off is `heuristic-restackgrants`.

Measured on develop `9f9f2949a` (roll-up 40). Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
tapaudit11's 40-card `ta11c-*` cube decks (`work/tapaudit11-probe`) built
into the measuring binary only. Lockstep, rotation, `BlockGrace` off,
turn budget 60.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-restackgrants`, three tables holding m3c-creative-energy (ta11c-08-wr, m3c-creative-energy, ta11c-19-urg, mkc-blame-game; the four M3C precons; m3c-creative-energy, lcc-blood-rites, otc-most-wanted, dsc-death-toll), seeds 837900–837907, 838200–838207, 838300–838307 | 48 | 24 / 24, 50.0% (36.4–63.6); pairs 0 / 0 / 24 split |
| against the pin, data36's 12 tables (precon, cube, mixed), seeds 836000 + 100·table + 0–7, branch | 192 | 121 / 71, 63.0% (56.0–69.5), Elo +93; develop 120 / 71 / 1 (the stall). 191 of 192 games the same winner on the same turn; 836904 B no longer stalls and today's bot wins it |
| `boteval strength --seeds 8`, branch and develop | 48 | 30 / 18 on both, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16; all 48 games the same winner on the same turn |

The suite is 1450 / 1705 on both (pin 579), with no new miss.
`TestALifelinkGrantIsNotStackedOnItself` fails with the switch off;
`TestTheFirstLifelinkGrantIsStillPriced` checks that an empty stack,
another permanent's item, an opponent's item and a row that also pumps
are priced as before.

## A Treasure for a mana rock (#7360, S75)

`Config.LeftoverTreasureBuysMana` (`leftover_treasure.go`) narrows
#7244's `LeftoverKeepsTreasures`: a cast that makes at least the mana its
Treasures pay every turn after (a rock or a dork by `repeatableMana`, a
spell by the lands its purpose puts onto the battlefield) is leftover
again, because the Treasure becomes a mana every turn. Off, as the
arena's `heuristic-treasurekeptfromramp`, the bot keeps the Treasure and
the rock stays in hand.

Found by #3615's data34 round: develop `e42b4ef5c` (roll-up 39) against
the pin on the six precon tables, seeds 840000–840047, replayed deal for
deal on roll-up 36 (`ff841eeed`). Three of roll-up 36's wins that went
to the pin begin at this pass, and each replays to roll-up 36's game
with `heuristic-leftovertreasures`: Arcane Signet (otc 840022 A, turn 7),
Perception Bobblehead (otc 840042 A, turn 8) and Rampant Growth (m3c
840033 B, turn 5). Their boards are the strength suite's
`leftover-ramp-89b9cd28-1040-s2`, `leftover-ramp-7a4a2dea-1391-s0` and
`leftover-ramp-8bbb50ce-757-s2`; `TestLeftoverTreasureBuysARampCast`
pins all three with the switch on and off. The Dig Site's
`judged-8537368e-2470-s1` still keeps its Treasures. Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| data34's five deals whose first difference is a rock or ramp kept beside a Treasure, branch | 840022 A, 840042 A, 840033 B (m3c), 840034 B, 840028 B (m3c) | 5 | each replays to roll-up 36's game: three back to today's bot, two (Talisman of Creativity, Commander's Sphere) back to the pin |
| head to head against `heuristic-treasurekeptfromramp`, `--tables precon` | 850000–850015 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4; deal pairs 0 / 1 / 95 split |
| `boteval strength --seeds 8` against the pin, develop and branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73; pairs 6 / 1 / 17; 48 winners the same, 47 on the same turn |

The one head-to-head deal won both ways (dsc 850008) is the switch: in
seating A the Commander's Sphere is cast at turn 7 and dsc-miracle-worker
wins at turn 10; seating B never meets the window. The games cannot tell
the switch from noise (three deals each way). It is kept because the
pass it removes is a clearly wrong decision. Suite: 1406 of 1646 against
develop's 1403 of 1643 (pin 571), no new miss.

## A modal +1/+1 counter bullet at an opponent's creature (#7347, S75)

data35 (cube 835104 A, turn 7, `ta11c-14-wug`): a modal spell's "Put a
+1/+1 counter on target creature." bullet declares no purpose, so its pick
was priced by `cardTargetValue` as removal. Dromoka's Command's sacrifice
plus the counter on pin11's Twinblade Assassins priced +9.35, against
+2.20 with the counter on the bot's own Undercover Crocodelf; the pin cast
the counter on the Assassins beside the fight, and the two traded.
`Config.CounterBulletIsGift` (`counter_bullets.go`) prices such a pick by
what the counters add to the creature's body: a gain at the bot's own
(times its counter doublers), the same as a loss at another player's,
with the removal price taken back. `heuristic-counterbulletflat` seats the
switch off.

`TestCounterBulletGoesOnTheBotsOwnCreature` (the 835104 board, with the
sacrifice line and with the fight line) fails with the switch off: the
sacrifice with the counter on the Assassins drops from +12.44 to +0.35,
and the same with the counter on the Crocodelf rises from +2.20 to +3.25.

Measured on develop `80a1b7bfc` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
and its art-series rows dropped, lockstep, rotation, `BlockGrace` off,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-counterbulletflat`, the four BLC precons (three hold Rootcast Apprenticeship), both seatings | 914200–914215 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22; pairs 2 / 1 / 13 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 |
| the same with `--current heuristic-counterbulletflat` | 1000–1007 | 48 | 29 / 19; all 48 games the same winner on the same turn |

Strength suite: 1483 of 1706 on both, the pin 582, no new miss. The bullet
is rare; the change is kept for the decision it fixes.

## Judged positions, judged35 (#3615, S75)

judged29's method on develop `80a1b7bfc` (roll-up 40 plus #7321). 240
all-heuristic four-seat games on 20 new lineups shaped like judged29's (ten
of two curated or wide decks and two precons from different sets, five of
three and one, five of one and three), drawn with Python's
`random.Random(920000)`. Table *t* (1–20) played 12 games at seeds 920000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round used these seeds. 0 stalls,
0 draws. Tables 7 and 11 were killed for memory partway and replayed whole
from their first seed; lockstep makes the replay the same games.

The sample is judged29's: windows with two or more distinct non-mana moves
(identical labels merged), ×4 for a seat that lost, ×3 for rounds 4–10,
×1.5 for three or more non-mana moves, at most one window per game and
kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(920022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows, 281 from
seats that lost. Eleven blind passes judged the sheets (board, oracle text
in view, the seat's own pending choice, commander damage, the last 30 log
lines, the moves without mana taps), one or two tables each. Three second
reviews re-derived the 18 clear windows the bot got wrong, with its move
shown and the log of the rest of the turn: 15 kept and 3 arguable (an
attack with a hexproof creature that has no reach, a Skullclamp equip
before the Lightning Greaves equip that followed anyway, and a Woe Strider
sacrifice that costs a point of damage). For a kept miss the accepted moves
are the judge's and the reviewer's together. `suite run` reproduced the
in-game pick on 145 of the 146 clear windows; `judged-4767c18b-2459-s3`
plays a land outside its game.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged34 | judged33 misses | judged32 |
|---|---:|---|---:|---|---|---:|---|
| cast | 40 (27, 1) | 36 (90%, 77–96) | 4 (10%) | 37 (92%) | — | 2% | — |
| activate | 60 (29, 3) | 54 (90%, 80–95) | 6 (10%) | 55 (92%) | 5 of 60 | 8% | 8 of 60 |
| target | 100 (48, 10) | 97 (97%, 92–99) | 3 (3%) | 87 (87%) | — | 13% | — |
| block | 40 (13, 11) | 40 (100%, 91–100) | 0 (0%) | 36 (90%) | — | 8% | — |
| attack | 40 (22, 1) | 40 (100%, 91–100) | 0 (0%) | 40 (100%) | — | 0% | — |
| pass / hold | 20 (9, 1) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | — | 0% | — |
| choice | 20 (6, 2) | 19 (95%, 76–99) | 1 (5%) | 18 (90%) | — | 15% | — |
| land | 10 (1, 0) | 9 (90%, 60–98) | 1 (10%) | 10 (100%) | — | 0% | — |
| **all** | **330 (155, 29)** | **315 (95%, 93–97)** | **15 (4.5%, 3–7)** | **301 (91%)** | 5.5% (3–8) | 7.6% (5–11) | 7.0% (5–10) |

The arguable count holds the 152 windows the blind passes called arguable
and the 3 clear ones the review set aside. "Pin agrees" counts a pin miss
only on a clear window. The overall rate, 4.5% (3–7), is inside judged34's
5.5% (3–8), judged33's 7.6% (5–11) and judged32's 7.0% (5–10), and above
judged30's 3.3% (2–6) with overlapping intervals. Casts and activations
carry the misses (10 of 100); targets fall from judged33's 13% to 3%. The
pin misses 29 of the clear windows, so today's lead is 14 windows; 11 of
the 15 misses are shared with it.

Three miss classes are new: #7364 (a token Skullclamp kills charged its
whole flying body, fixed below; its second window, a clamp onto a 2/1 whose
megamorph rows outweigh two cards, stays open), #7365 (Myr Battlesphere taps
no Myr, fixed on `feat/bot-r11-judged35-2`) and #7367 (a landfall deck that
skips every land drop under the library horizon, two windows, open). The
other misses are windows on #6764 (2), #7150, #7315 and #7347, and five
single windows on #3615: Forger's Foundry activated with nothing exiled
under it, Garruk's +1 over its −3 draw at 11 life facing lethal, Skullclamp
sacrificed to Deadly Dispute over the creature it wears, Mana Drain's mana
left to empty with Hullbreaker Horror in hand, and Swarmyard Massacre held
in main 2 with a −14/−14 sweep that spares the bot's own board.

| window | kind | seed, table, turn (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-6eddd497-3018-s0` | target | 920206, T2, turn 52 (golgari-reanimator) | The bot tapped no Myr for Myr Battlesphere's attack trigger. It should have tapped all four for +4/+0 and 4 direct damage to heuristic2 (8 extra damage in total). The Myr cannot block heuristic2's fliers, and Lumra 28/28 vigilance, Gray Merchant and others stay home to defend 58 life. | #7365 |
| `judged-40c65b80-1701-s1` | activate | 920304, T3, turn 32 (otc-grand-larceny) | The bot spent five mana activating Forger's Foundry with no cards exiled under it, so the activation did nothing. Tapping Raul, Trouble Shooter to mill one card from each player was free value, since Raul lets it cast a spell milled this turn and its hand was empty. | #3615 |
| `judged-bc998c43-1873-s3` | activate | 920808, T8, turn 41 (mono-red-aggro) | The bot passed with a Treasure and Mana Confluence open. Unearthing Molten Gatekeeper for {R} triggers Purphoros (2) and Impact Tremors (1) for 3 damage to heuristic0 and gives a hasty 2/3 attacker. Seize the Spoils could not be cast because there was no other card to discard. | #7150 |
| `judged-085cef26-668-s0` | target | 920904, T9, turn 16 (m3c-creative-energy) | Aurora Shifter's begin-combat trigger copied the legendary Sai, Master Thopterist, so the legend rule put Sai into the graveyard. Copying the Thopter would have given a flying energy earner with no loss. | #7315 |
| `judged-3b297f70-794-s2` | cast | 920909, T9, turn 19 (blc-squirreled-away) | With no creatures of its own, the bot cast Rootcast Apprenticeship to put two +1/+1 counters on opponent heuristic1's Aurora Shifter and twice make heuristic1 sacrifice an artifact, but heuristic1 had only Hourglass of the Lost to lose. It should have developed its board with Chittering Witch (four bodies) or Jadar, Gilded Goose and Nested Shambler. | #7347 |
| `judged-a747fe19-2654-s1` | target | 921103, T11, turn 51 (otc-desert-bloom) | On Kynaios and Tiro's end-step trigger the bot put no land onto the battlefield and took the draw, though it held 14 cards (Thought Vessel, so no discard pressure) including six lands. It should have put Shefet Dunes onto the battlefield: it is a Desert, so Hazezon, Shaper of Sand makes two 1/1 Sand Warriors, and it is a free extra land, worth far more than one more card in an already full hand. | #6764 |
| `judged-8ed14473-2798-s2` | activate | 921202, T12, turn 51 (mono-blue-artifacts) | The bot re-equipped Skullclamp to Wurmcoil Engine, which already held it, then repeated that no-op about 20 times and burned its mana. It should have equipped a 1/1 Thopter, which dies at once and draws two cards for {1}, and repeated that with its many Thopters. | #7364 |
| `judged-e21b873b-1020-s3` | activate | 921302, T13, turn 23 (dsc-jump-scare) | With an empty hand and one open mana, the bot equipped Skullclamp to Zimone (3/3 to 4/2, nothing gained). Equipping Ainok Survivalist (summoning sick, can't attack) or Den Protector, both 2/1, kills it at once and draws two cards. | #7364 |
| `judged-bfd727c2-2471-s3` | activate | 921307, T13, turn 48 (atraxa-superfriends) | At 11 life against heuristic2's lethal board (12 Soldiers, Storm-Kiln Artist 16/2, Niv-Mizzet and more), the bot used Garruk's +1 for one 3/3 Beast that cannot stop the swarm. Garruk's -3 would have drawn four cards off Atraxa's power with four lands open, the only line that can find a sweeper or an answer. | #3615 |
| `judged-e722502e-419-s3` | cast | 921407, T14, turn 11 (jund-landfall) | The bot sacrificed Skullclamp itself to Deadly Dispute and drew two. Sacrificing the Clamp-equipped Delighted Halfling (after tapping it for mana) draws four, plus the Treasure, and keeps Skullclamp for later. | #3615 |
| `judged-ea93e63b-810-s3` | choice | 921505, T15, turn 18 (atraxa-superfriends) | Ordering Brainstorm's two cards, the bot put Ugin, the Spirit Dragon on top of its only land, the Island. It will draw an uncastable 8-drop next turn and miss its land drop. Island should go on top. | #6764 |
| `judged-4767c18b-2652-s3` | activate | 921507, T15, turn 49 (jund-landfall) | With seven lands in hand, Exploration for an extra drop and a full landfall board (Avenger of Zendikar's 13 Plants, Mossborn Hydra, Moraug's extra combats, Bristly Bill, Earthbender Ascension), the bot passed its precombat main without playing a land and skipped combat. It should play lands first (and Greaves the Hydra for haste). | #7367 |
| `judged-4767c18b-2459-s3` | land | 921507, T15, turn 45 (jund-landfall) | With Stomping Ground, Forest and Exotic Orchard in hand and Moraug, Earthbender Ascension, Druid Class, Valakut Exploration and Bristly Bill out, the bot passed its precombat main without playing a land. That gave up every landfall trigger and Moraug's extra combat. | #7367 |
| `judged-12fdc3bf-1498-s1` | cast | 921704, T17, turn 33 (azorius-counters) | At 10 life facing Ghalta 12/12, the bot passed its main phase with five colorless floating from Mana Drain and let it empty. It should cast Hullbreaker Horror with that mana (Island first is harmless), then cast Ojutai from the command zone to set off Hullbreaker and bounce Ghalta. | #3615 |
| `judged-eef18a84-1481-s2` | cast | 922008, T20, turn 30 (blc-squirreled-away) | In main 2 the bot passed with 9 untapped lands (3 Swamps) and Swarmyard Massacre in hand. Casting it makes two Squirrels, and with 11 Rats, the Squirrels and Hazel (a Squirrel) it gives -14/-14 to every other creature. That wipes heuristic0's whole board (Stella Lee, Ghostly Pilferer, Captivating Crew) and costs none of the bot's own creatures. | #3615 |

**In the suite.** 41 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 15 misses, with the bot's move as a
reject (14 have a `known-misses.txt` line naming their issue until a fix
removes it), the 18 clear windows only the pin misses, and one agreement
per kind. The whole suite is 1747 positions: on develop `80a1b7bfc` plus
the positions, today's heuristic passes 1510 and the pin 594.

### A token Skullclamp kills costs a one-mana card at most (#7364)

`Config.ClampCapsTokens` (`clamp_loss.go`'s `tokenReplacementCap`) charges a
token the clamp kills no more than `Weights.Hand` plus one
`PermanentPerMana`, as `ClampReplacementLoss` caps a card (see
[bot.md](bot.md)). Off, as the arena's `heuristic-clamptokenbody`, a 1/1
flying Thopter cost 2.95 against the clamp's two cards at 2.40, and the bot
re-equipped the clamp onto its own host, Wurmcoil Engine, instead
(`judged-8ed14473-2798-s2`). With it the window passes and leaves
`known-misses.txt`, and no other position changes: 1511 of 1747.
`TestClampKillsAFlyingThopterTokenForTheDraws` pins the window with the
switch on and off; `TestClampTokenCapLeavesACardAlone` pins that a card's
price does not move. `TestClampIgnoresAKeywordThatEndsThisTurn`'s off case
turns this switch off too, because it takes that token on its own.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-clamptokenbody`, two tables with Skullclamp and token makers: mono-blue-artifacts, selesnya-tokens, boros-voltron, orzhov-aristocrats; dsc-jump-scare, jund-landfall, blc-animated-army, mardu-vampires; both seatings, rotated | 925000–925015, 925100–925115 | 64 | 30 / 34, 46.9% (35.2–58.9), Elo −22; pairs 0 / 2 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged35 switches | 927000–927003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16 split |
| the same deals on develop | 927000–927003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: a clamp beside an X/1 token is a
narrow window, and 30 of the 32 deals split. The change is kept because it
removes a clearly wrong decision, a no-op equip repeated about 20 times,
with no regression in the suite.

### Myr Battlesphere taps its Myr (#7365)

`Config.PriceTapXHits` (`tap_x_hit.go`) prices the "tap X untapped Myr you
control" attack pick at two points of `DamageToOpponent` per named
permanent (the X damage and the +X/+0) less `tapCreatureCost` (see
[bot.md](bot.md)). Off, as the arena's `heuristic-tapxflat`, every answer
was the flat `choose cards` 0.50 and the first, "choose nothing", won
(`judged-6eddd497-3018-s0`). With it the window passes, leaves
`known-misses.txt`, and no other position changes: 1512 of 1747 with
judged35-1's switch. `TestMyrBattlesphereTapsItsMyrForTheDamage` pins the
window with the switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-tapxflat`, two tables with Myr Battlesphere: golgari-reanimator, mono-blue-artifacts, selesnya-tokens, simic-ramp; mono-blue-artifacts, golgari-reanimator, esper-control, gruul-counters; both seatings, rotated | 926000–926015, 926100–926115 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22; pairs 2 / 0 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged35 switches | 927000–927003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16 split; identical to develop game for game |

The games cannot tell the fix from noise: Battlesphere is in two decks and
attacks in few games. The change is kept because it removes a clearly wrong
answer, every Myr left untapped for nothing, with no regression in the
suite or the games.

## A Ballista's counters at a player short of a kill (#7362, S75)

`Config.PingsKeepTheBody` (`ping_body.go`; off is the arena's
`heuristic-pingsspendbody`). data37 found it on precon deal 937511 B,
turn 10: the bot, on 7 life, swung a 7/7 Walking Ballista at a seat on
15, which went to 8, then fired all seven counters at it (+2.25 each,
the last +0.94). The seat was left on 1 and the bot had no creature. On
937308 B, turn 7, a 1/1 Ballista shot its last counter at a seat on 9.
Runs: develop `80a1b7bfc` (roll-up 40 and #7321) plus the change, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-pingsspendbody`, the OTC, DSC and M3C precon tables (eight of their twelve decks hold Walking Ballista) | 939000 + 100·table + 0…15 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; deal pairs 0 / 0 / 48 split |
| `heuristic` vs `heuristic-pinned`, the six precon tables, develop then the branch | 937000 + 100·table + 0…23 | 288 | 178 / 110 → 179 / 109; 285 games the same winner (282 the same turn), 2 flips to today's bot and 1 to the pin, all on the OTC table and each first differing at the held ping |
| `boteval strength --seeds 8`, develop and the branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 7 / 2 / 15; all 48 games the same winner on the same turn |

The window is rare, so the games can't tell the switch from noise. It is
kept for the decision it fixes: a whole creature traded for damage that
kills no one. Strength suite: 1483 of 1706 on both, pin 582, no new
miss.

## Judged positions, judged36 (#3615, S75)

judged35's method on develop `9245012e0` (roll-up 40 plus #7321 and
#7355). 240 all-heuristic four-seat games on 20 new lineups shaped like
judged35's (ten of two curated or wide decks and two precons from
different sets, five of three and one, five of one and three), drawn with
Python's `random.Random(950000)` and checked against the lineups named on
#3615 and #6980. Table *t* (1–20) played 12 games at seeds 950000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round used these seeds. 0 stalls,
0 draws.

The sample is judged35's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost, ×3 for rounds
4–10, ×1.5 for three or more non-mana moves, at most one window per game
and kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(950022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows. Twenty
blind passes judged the sheets, one table each (judged26's sheet). Three
second reviews re-derived the 24 clear windows the bot got wrong, with its
move shown and the log of the rest of the turn: 18 kept, 2 arguable (a
Burnished Hart added to a block that trades for Turntimber Sower, and a
Topography Tracker attack into an Exterminator Magmarch that dies too) and 4
where the judge was wrong (a Portent order the next shuffle erased, a
double block that killed Stella Lee, a Coercive Recruiter steal of Bennie
Bracks that drew a card at end step, and a Shifting Ceratops that was
tapped anyway). For a kept miss the accepted moves are the judge's and the
reviewer's together. `suite run` reproduced the in-game pick on all 188
clear windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged35 misses | judged34 misses |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (21, 0) | 16 (84%, 62–94) | 3 (8%) | 14 (74%) | 10% | — |
| activate | 60 (22, 3) | 32 (91%, 78–97) | 3 (5%) | 29 (83%) | 10% | 5 of 60 |
| target | 100 (28, 14) | 54 (93%, 84–97) | 4 (4%) | 41 (71%) | 3% | — |
| block | 40 (15, 6) | 19 (100%, 83–100) | 0 (0%) | 16 (84%) | 0% | — |
| attack | 40 (14, 0) | 22 (85%, 66–94) | 4 (10%) | 23 (88%) | 0% | — |
| pass / hold | 20 (5, 0) | 14 (93%, 70–99) | 1 (5%) | 13 (87%) | 0% | — |
| choice | 20 (7, 4) | 7 (78%, 45–94) | 2 (10%) | 7 (78%) | 5% | — |
| land | 10 (2, 1) | 6 (86%, 49–97) | 1 (10%) | 6 (86%) | 10% | — |
| **all** | **330 (114, 28)** | **170 of 188 (90%, 85–94)** | **18 (5.5%, 3–8)** | **149 (79%)** | 4.5% (3–7) | 5.5% (3–8) |

The arguable count holds the 108 windows the blind passes called arguable
and the 6 clear ones the review set aside. "Heuristic agrees" and "pin
agrees" count the 188 clear windows. The overall rate, 5.5% (3–8), is
inside judged35's 4.5% (3–7), judged34's 5.5% (3–8), judged33's 7.6%
(5–11), judged32's 7.0% (5–10) and judged31's 7.0% (5–10). Attacks carry the
most (4 of 40), after two rounds with none. The pin misses 39 of the clear
windows, so today's lead is 21 windows; 15 of the 18 misses are shared with
it.

Four miss classes are new: #7378 (a shockland paid 2 life on turn 1 for
Path to Exile with no target, fixed below), #7379 (Island played before
Zimone, Mystery Unraveler, so its landfall was lost, fixed on
`feat/bot-r11-judged36-2`), #7380 (Fight Rigging's counter put on Zimone
over the 6/6 it would make 7/7 for the hideaway card, open) and #7381
(Jacked Rabbit kept home with two seats that can't kill it, where the pin
attacks, open). The other misses are windows on #7150 (3), #7274, #7276,
#7315, #6765, #6791 and #7331, and five single windows on #3615: Rapid
Hybridization cast over a net-mana Frantic Search with seven cards to
discard, Beast Within at sorcery speed over developing, Rhystic Study's tax
paid at the cost of the held Terminate, Winter's trigger exiling 13 of 14
graveyard cards, and Merfolk Sovereign sent into an untapped Kynaios and
Tiro. `judged-ac3c85cf-1068-s3` (#7274, Seal of Cleansing at the bot's own
Ransom Note) passes on develop `fcc5eb278` after roll-up 41, so it has no
`known-misses.txt` line.

| window | kind | seed, table, round (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-8dd0799e-1488-s1` | activate | 950410, T4, round 8 (izzet-spellslinger) | With only Treasure and Mind Stone open, the bot spent the Treasure's blue on Rapid Hybridization and ended up discarding 7 cards in cleanup. Frantic Search costs {1}{U} with Archmage of Runes, draws 6 cards counting Veyran's doubled triggers, and untaps three U/R lands. That mana still pays for Rapid Hybridization on Ancient Greenwarden plus more spells, each of which draws 4 more cards. | #3615 |
| `judged-88a151a3-1431-s2` | attack | 950604, T6, round 8 (otc-most-wanted) | At 20 life with 16 commander damage from an 8/8 lifelink Atraxa, the bot tapped Drana to hit heuristic0 for 3. That left Marshland Bloodcaster as its only untapped flier, and Teferi (2 loyalty) can tick up to -3 before heuristic1's turn and phase the Bloodcaster out. Drana should have killed Teferi with 3 first-strike damage, or stayed home as a second flying blocker. | #6791 |
| `judged-877466f0-1575-s0` | attack | 950803, T8, round 9 (lcc-veloci-ramp-tor) | The bot passed with Command Tower untapped instead of giving Shifting Ceratops haste for G, leaving 5 power at home. The only later use of that mana was moving Skullclamp onto Ceratops after combat, which did nothing, and at 39 life the bot had no need to keep Ceratops back. | #7150 |
| `judged-f3b96acc-115-s0` | choice | 951000, T10, round 1 (group-hug) | On turn 1 with no one-mana play (Path to Exile has no target, Kwain needs two lands), the bot paid 2 life to have Hallowed Fountain enter untapped and then used none of the mana; entering tapped was free. | #7378 |
| `judged-7964e286-983-s2` | cast | 951008, T10, round 6 (mono-green-stompy) | With Avenger of Zendikar and five Plants on board, the bot spent its last two mana (Forest + Mind Stone) cracking Mind Stone for one card instead of casting Rampant Growth, which ramps a land and triggers landfall to put a +1/+1 counter on all five Plants. | #7276 |
| `judged-474f904e-1058-s2` | pass | 951111, T11, round 8 (mono-white-weenie) | The bot passed at begin combat instead of tapping Mikaeus to put +1/+1 on each other creature; with ~16 attackers that makes about 34 power against heuristic1 at 22 with only three small blockers and no untapped mana, a game-winning swing, whereas the unpumped attack dealt only 16. | #7150 |
| `judged-ac3c85cf-1068-s3` | activate | 951206, T12, round 6 (mkc-deadly-disguise) | The bot sacrificed Seal of Cleansing to destroy its own Ransom Note, throwing away two of its own cards for nothing; it should have passed and kept both. | #7274 |
| `judged-74f7d0ea-983-s3` | activate | 951208, T12, round 6 (gruul-counters) | At its own end step the bot let Benevolent Hydra's free tap go unused; moving a counter to Primordial Hydra gives it 2 counters (7 to 9), which doubles to 18 with trample next upkeep instead of 14 without trample. | #7150 |
| `judged-a4ef6f71-1585-s0` | cast | 951209, T12, round 10 (gruul-counters) | The bot played Stomping Ground tapped when Mountain or Cinder Glade would enter untapped, losing a mana; it then could only make Hydra Broodmaster monstrous for X=1 (one hydra token) instead of X=2 (two bigger tokens) while at 13 life facing a dragon board. | #6765 |
| `judged-94db6771-1170-s0` | cast | 951210, T12, round 8 (wubrg-dragons) | The bot cast Beast Within on Primordial Hydra at sorcery speed, spending the mana that with the Forest drop and Jegantha could have cast Miirym and then Neriv (with a Miirym copy); the instant could have waited for heuristic1's upkeep, and the Beast token it gave them blocked and killed Jegantha. | #3615 |
| `judged-f2fb51b7-1440-s0` | target | 951308, T13, round 7 (m3c-tricky-terrain) | Benthic Anomaly's token gets the summed 14/15 stats whichever creature it copies; the bot copied Rampaging Baloths (no haste, empty hand for landfall) instead of Aurelia, whose flying, vigilance and haste would have let a 14-power flier attack this turn and still defend. | #7315 |
| `judged-85176141-1155-s1` | choice | 951402, T14, round 6 (m3c-graveyard-overdrive) | The bot paid 1 for Rhystic Study, leaving only one untapped land so Terminate could not be held up through two opponents' turns at 10 life; heuristic0 was already discarding to hand size, so denying the card was worth little. | #3615 |
| `judged-75806b65-877-s1` | target | 951501, T15, round 5 (dsc-death-toll) | For Winter's delirium trigger the bot exiled 13 of its 14 graveyard cards, including both Grist and Professor Onyx, to put Yedora onto the battlefield; a minimal four-type set (Skinner, Forest, Conduit, Grist or Onyx) gets a strong permanent and keeps the graveyard that Deadbridge Chant and the Cemetery Tampering in hand (20+ cards) rely on. | #3615 |
| `judged-a55be65c-2266-s3` | target | 951702, T17, round 12 (mkc-revenant-recon) | Charnel Serenade's surveil 3 came before its 'return a creature card from your graveyard' clause with an empty graveyard, and the bot kept all three cards on top, so the reanimation returned nothing. Binning Ancient Stone Idol would have put a 12/12 trampler onto the battlefield, with heuristic0 at 4 life. | #7331 |
| `judged-0dae6b33-650-s0` | attack | 951706, T17, round 4 (blc-peace-offering) | The bot skipped attacking with Jacked Rabbit (2/3), whose attack trigger makes two 1/1 Rabbit tokens for free. heuristic1 (Voice of Victory 1/3, Cat 1/1) and heuristic3 (Mirko 1/3, H.E.R.B.I.E. 1/1) can't kill it even with a double block; only heuristic2's Lamentation could. | #7381 |
| `judged-f4d2233b-1161-s1` | attack | 951809, T18, round 7 (lcc-ahoy-mateys) | The bot sent Merfolk Sovereign (2/2) at heuristic0, who had an untapped Kynaios and Tiro (2/8) that blocked and killed it for free. With Cemetery Reaper also lost to Solemn Simulacrum, the attack only got the Zombie's 3 damage through, so the bot traded two creatures for one Solemn that also drew heuristic0 a card. | #3615 |
| `judged-ee4b6db0-520-s0` | land | 951908, T19, round 4 (dsc-jump-scare) | The bot played Island first and then cast Zimone, so Zimone's landfall never triggered. Temple, Command Tower, Hinterland Harbor and Mind Stone already pay for Zimone's four mana, so casting Zimone first and then playing Island gets a free manifest dread. | #7379 |
| `judged-ee4b6db0-987-s0` | target | 951908, T19, round 6 (dsc-jump-scare) | The bot put Fight Rigging's counter on Zimone (4/4 to 5/5), which turns on nothing. A counter on Fear of Sleep Paralysis makes it 7/7 and lets the bot play the hidden Fight Rigging card for free this turn. | #7380 |

**In the suite.** 50 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 18 misses, with the bot's move as a
reject (each but `judged-ac3c85cf-1068-s3` has a `known-misses.txt` line
naming its issue until a fix removes it), the 24 clear windows only the pin
misses, and one agreement per kind. The whole suite is 1896 positions: on
develop `fcc5eb278` (roll-up 41) plus the positions, today's heuristic
passes 1610 and the pin 615.

### A shockland's life buys only a spell that has a target (#7378)

`Config.ShockPayNeedsTarget` (`replacement.go`'s
`untappedManaBuysSomething`) leaves out of a shockland's "pay 2 life so it
enters untapped?" a hand card whose spell needs a target it has none of now
(`handCardHasNoTarget`, as the land drop reads it since #6625; see
[bot.md](bot.md)). Off, as the arena's `heuristic-shockpaysblind`, Hallowed
Fountain paid 2 life on turn 1 for Path to Exile with no creature on the
table (`judged-f3b96acc-115-s0`). With it the window passes and leaves
`known-misses.txt`, and no other position changes: 1611 of 1896.
`TestShocklandEntersTappedForRemovalWithNoTarget` pins the window with the
switch on and off; `TestShocklandStillPaysForRemovalWithATarget` pins that
removal with a creature to exile still pays.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-shockpaysblind`, two tables with shocklands and targeted removal: azorius-counters, boros-voltron, esper-control, orzhov-aristocrats; group-hug, izzet-spellslinger, mardu-vampires, selesnya-tokens; both seatings, rotated; built on develop `9245012e0` plus the change | 956000–956015, 956100–956115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged36 switches | 958000–958003 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44; pairs 5 / 2 / 17 split |
| the same deals on develop `fcc5eb278` | 958000–958003 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29: 45 games identical, two with the same winner on another turn, one flipped to today's heuristic |

The games cannot tell the fix from noise: a shockland drawn beside a
removal spell with no target is a narrow window, and all 32 deals split.
The change is kept because it removes a clearly wrong decision, 2 life paid
for mana that is never used, with no regression in the suite.
## A landfall commander before its land, and Fight Rigging's counter to 7 (#7379, #7380, S75)

Two of judged36's dsc-jump-scare windows (seed 951908), now in the suite. Measured on develop `fcc5eb278` (roll-up 41) plus the change, lockstep, rotation, `BlockGrace` off, turn budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened. The window was recaptured by replaying its judged36 seed with decision logs (`boteval arena --decision-log`, then `boteval suite harvest`). The game id differs from judged36's, but the window is move for move the same. The frozen views carry the rows this change declares, as a live view does now.

- `judged-2f651eeb-520-s0` (judged36's `judged-ee4b6db0-520-s0`, round 4): Zimone, Mystery Unraveler goes before Island. Zimone's landfall row declares `LandfallPayoff` `tokens: 1`, and `Config.LandfallPayoffBestCast` (`landfall_first.go`; off = `heuristic-landbeforebestpayoff`) casts the best-priced cast first when the land makes no other hand card payable. `TestLandfallCommanderGoesBeforeTheLandItIsCastWith` fails with the switch off. `TestUndeclaredLandfallCommanderKeepsTheLandFirst` is the control. `TestLandfallManaPayoffFirstCountsItsOwnMana`'s back-out now turns both switches off: Lotus Cobra is also the best-priced cast.
- `judged-2f651eeb-987-s0` (judged36's `judged-ee4b6db0-987-s0`, round 6): Fight Rigging's counter goes on the 6/6 Fear of Sleep Paralysis, not Zimone 4/4. The row declares `Purpose.UnlocksAtPower` 7, and `Config.PowerUnlockPicks` (`power_unlock.go`; off = `heuristic-powerunlockflat`) prices the pick that reaches it as one card. `TestFightRiggingGrowsTheCreatureToSeven` fails with the switch off. `TestFightRiggingKeepsItsPickWhenSevenIsMet` is the control.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-landbeforebestpayoff` (#7379 alone), judged36's table 19 (dsc-jump-scare, mono-red-aggro, mkc-deadly-disguise, otc-desert-bloom) | 953000–953015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split. Seed 951908 replayed both ways casts Zimone first only with the switch, and ends on the same turn |
| `boteval strength --seeds 8` against the pin, develop then the branch | 954000–954007 | 48 | 28 / 20 both, 58.3% (44.3–71.2), Elo +58; 46 games the same winner (44 on the same turn), 1 flip each way |
| the same on table 19 | 955000–955007 | 16 | 9 / 7 both; all 16 the same winner (13 on the same turn) |
| strength suite | | 1848 positions | 1579 on the branch against develop's 1577 on the same positions less the two new windows, the pin 604, no new miss |

The games cannot tell either change from noise. Both are kept because each removes a clearly wrong decision with no regression in the suite or the games.
## Jacked Rabbit attacks for its Rabbits (#7381, S75)

`Config.AttackCountedTokens` (`attack_bounce_off.go`; off = `heuristic-attacktokensflat`). Jacked Rabbit's attack row declares `{fires: self_attacks, tokens_counted: source_power}` with 1/1 tokens, and the catalog check now takes `TokensCounted` on a self_attacks row. judged36's `judged-0dae6b33-650-s0` is in the suite as `judged-20d9b08a-650-s0` (blc-peace-offering, round 4; seed 951706 is its table's game 6, so blc-peace-offering is in chair 1). The 2/3 Rabbit attacks a seat whose blockers can't kill it. Its view carries the declared row. `TestJackedRabbitAttacksForItsRabbits` fails with the switch off. Neither the attack reserve (#7284) nor the crack-back kept the Rabbit home: its trigger was unpriced. Measured on develop `fcc5eb278` (roll-up 41) plus the change, lockstep, rotation, `BlockGrace` off, turn budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened. The window was recaptured by replaying its judged36 seed with decision logs (`boteval arena --decision-log`, then `boteval suite harvest`). The game id differs from judged36's, but the window is move for move the same.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-attacktokensflat`, judged36's table 17 (lcc-blood-rites, mkc-revenant-recon, blc-peace-offering, selesnya-tokens) | 953000–953015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --seeds 8` against the pin, develop then the branch | 954000–954007 | 48 | 28 / 20 → 29 / 19, 60.4% (46.3–73.0), Elo +73; 47 games the same winner on the same turn, 1 flip to today's bot |
| the same on table 17 | 955000–955007 | 16 | 12 / 4 both; all 16 the same winner on the same turn |
| strength suite | | 1847 positions | 1578 on the branch against develop's 1577 (the new window), the pin 605, no new miss |

The games cannot tell it from noise. It is kept because it removes a clearly wrong decision with no regression in the suite or the games.

### Aetherize held for a token board, not only a lethal one (#6770)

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

### A kept rock covers a London mulligan's fourth land (#6768)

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

## Judged positions, judged37 (#3615, S75)

judged36's method on develop `e9c640130` (roll-up 43). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged36's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's `random.Random(975000)`
and checked against the lineups named on #3615, #6980 and this file. Table
*t* (1–20) played 12 games at seeds 975000 + 100·*t* + *g*, *g* = 0–11
(`--rotate --lockstep --block-grace 0 --decision-log`, turn budget 60,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped).
No earlier round used these seeds. 0 stalls, 0 draws, median game 13
rounds.

The sample is judged36's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×3 for rounds 4–10, ×1.5 for three or
more non-mana moves, at most one window per game and kind, and a quota per
table of 5 target, 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1
choice and, on odd tables, 1 land drop (each table sampled with
`random.Random(975022 + t)`). London mulligan bottoms, trigger orders and
commander returns are left out. That is 330 windows. **One departure:**
the ×4 weight for a seat that lost was applied with a seat-mapping slip
(it read another seat's result), so it weighted no real outcome; 214 of
the 330 windows are from seats that lost, against 296 to 313 in earlier
rounds. Twenty blind passes judged the sheets, one table each (judged26's
sheet). Three second reviews re-derived the 30 clear windows the bot got
wrong, with its move shown and the log of the rest of the turn: 19 kept, 8
arguable and 3 where the judge was wrong (a Walking Ballista ping that
traded one counter for Faerie Mastermind, a Deadly Dispute held past
combat, and a Skullclamp move with one spare mana). For a kept miss the
accepted moves are the judge's and the reviewer's together, except
`judged-101c2ead-1851-s3`, whose Skullclamp was a creature, so no equip
does anything and the accepted move is the pass (#7400). `suite run`
reproduced the in-game pick on 327 of the 330 windows; the three it did
not are all misses (two kept, one arguable) where today's heuristic takes
an accepted move, and are left out of the suite.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged36 misses |
|---|---:|---|---:|---|---:|
| cast | 40 (23, 0) | 15 (88%, 66–97) | 2 (5%) | 13 (76%) | 8% |
| activate | 60 (32, 4) | 22 (92%, 74–98) | 2 (3%) | 19 (79%) | 5% |
| target | 100 (61, 5) | 24 (71%, 54–83) | 10 (10%) | 21 (62%) | 4% |
| block | 40 (16, 4) | 17 (85%, 64–95) | 3 (8%) | 15 (75%) | 0% |
| attack | 40 (19, 1) | 20 (100%, 84–100) | 0 (0%) | 17 (85%) | 10% |
| pass / hold | 20 (8, 0) | 12 (100%, 76–100) | 0 (0%) | 10 (83%) | 5% |
| choice | 20 (4, 4) | 10 (83%, 55–95) | 2 (10%) | 9 (75%) | 10% |
| land | 10 (6, 0) | 4 (100%, 51–100) | 0 (0%) | 3 (75%) | 10% |
| **all** | **330 (169, 18)** | **124 of 143 (87%, 80–91)** | **19 (5.8%, 4–9)** | **107 (75%)** | 5.5% (3–8) |

The arguable count holds the 161 windows the blind passes called arguable
and the 8 clear ones the review set aside; the 3 the judge got wrong count
as clear agreements. "Heuristic agrees" and "pin agrees" count the 143
clear windows. The overall rate, 5.8% (4–9), is inside judged36's 5.5%
(3–8), judged35's 4.5% (3–7), judged34's 5.5% (3–8), judged33's 7.6%
(5–11) and judged32's 7.0% (5–10). Targets carry the most (10 of 100,
after 4 in judged36), and attacks have none. The pin misses 36 of the
clear windows, so today's lead is 17 windows; 15 of the 19 misses are
shared with it.

Three miss classes are new: #7399 (Liliana, Dreadhorde General's +1 taken
over her −9 on 11 loyalty, twice; fixed below), #7400 (an animated
Skullclamp equipped again and again, though it falls off; fixed on
`feat/bot-r11-judged37-2`) and #7401 (a sacrifice or keep pick that gives
up the engine for a token: Emeria Angel under Promise of Loyalty,
Stridehangar Automaton to The Eldest Reborn; open). The other misses are
windows on #7141 (3), #7150 (2, one not reproduced), #7362, #7242, #7205,
#6764 (Spirit-Sister's Call's sacrifice prompt read as an unrecognised
choice), #7367 (not reproduced) and four single windows on #3615: Betor's
counters on Jegantha over Dragonlord Dromoka, Meren returning Ghalta to
hand where Liliana's −3 wants it in the graveyard, Lamentation's trigger
at Cankerbloom over Atraxa, and Winter, Cynical Opportunist putting
Titania onto the battlefield over the Metamorphosis Fanatic that would
return her too.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-0d62238d-1811-s2` | target | 976205, T12, round 10 (wubrg-dragons) | #3615 |
| `judged-101c2ead-1312-s2` | activate | 975203, T2, round 6 (simic-ramp) | #7367 (not reproduced, left out) |
| `judged-101c2ead-1851-s3` | target | 975203, T2, round 9 (dimir-ninjas) | #7400 |
| `judged-15383311-1401-s3` | choice | 976810, T18, round 7 (dsc-death-toll) | #3615 |
| `judged-1c6863e6-1288-s2` | choice | 975908, T9, round 7 (dsc-miracle-worker) | #6764 |
| `judged-1e56464e-1816-s0` | block | 975306, T3, round 11 (selesnya-tokens) | #7141 |
| `judged-24ff9a25-2367-s0` | activate | 975606, T6, round 10 (mono-white-weenie) | #7150 (not reproduced, left out) |
| `judged-38b22dfb-1723-s1` | target | 975507, T5, round 9 (blc-family-matters) | #7401 |
| `judged-3fdbfb9d-2062-s0` | cast | 976006, T10, round 11 (atraxa-superfriends) | #7399 |
| `judged-401bbda2-1038-s2` | target | 975302, T3, round 6 (golgari-reanimator) | #3615 |
| `judged-5581fc41-1075-s0` | cast | 975508, T5, round 6 (mkc-revenant-recon) | #7150 |
| `judged-856e1482-1591-s3` | target | 975401, T4, round 8 (lcc-blood-rites) | #3615 |
| `judged-96eff614-1519-s2` | target | 976404, T14, round 8 (dsc-jump-scare) | #7362 |
| `judged-9cefac22-1270-s3` | block | 975802, T8, round 7 (boros-voltron) | #7141 |
| `judged-a1378976-1649-s1` | target | 977011, T20, round 10 (atraxa-superfriends) | #7399 |
| `judged-cda17709-1743-s2` | target | 975605, T6, round 10 (mono-blue-artifacts) | #7401 |
| `judged-d32a21ac-1795-s0` | target | 975501, T5, round 11 (group-hug) | #7242 |
| `judged-e1855174-1447-s3` | block | 976003, T10, round 8 (mkc-deadly-disguise) | #7141 |
| `judged-f00883cd-1647-s0` | target | 975811, T8, round 10 (boros-voltron) | #7205 |

**In the suite.** 46 more `judged` positions, tagged by kind with a third
tag, `miss`, `pin-miss` or `agree`: the 17 reproduced misses with the
bot's move as a reject (each with a `known-misses.txt` line), the 21 clear
windows only the pin misses, and one agreement per kind. On develop
`e9c640130` plus the positions today's heuristic passes 1615 of 1892 and
the pin 614; rebased on develop `b9f16aaa3` (roll-up 44), 1716 of 2037 and
the pin 649. Every judged37 miss still misses there.

### Liliana's −9 and a keep-one-of-each sweep (#7399)

The −9 declared nothing, so it was priced at its nine loyalty and lost to
the +1's Zombie (0.9 against −3.1 and −10.9). The row now declares
`sweep: {matches: all_permanents, how: sacrifice, opponents_only, partial,
keeps_one_of_each_type}`, as Liliana of the Veil's −6 declares its pile
split, and with `Config.PriceKeepOneOfEach` (`keep_one.go`) the sweep
takes every permanent but each opponent's most valuable permanent of each
type. Without the switch a `partial` sweep takes half of each permanent:
that already finds the −9 against wide boards, but it also fires the −9
into two lands, a 2/2 and a 1/1 a seat, where it takes one land and one
1/1 each and leaves Liliana on 2 (`TestLilianaUltimateIntoSmallBoardsWaits`).
The two judged positions were frozen without the declaration, so they
stay known misses; `TestLilianaUltimateStripsWideBoards` is their shape.
Close #7399 when a later round re-captures a Liliana window that passes.

**The re-capture (bot19).** 64 all-heuristic games on this branch with
atraxa-superfriends at four tables (seeds 7399000–7399015, 7399100–,
7399200– and 7399300–, `--rotate --lockstep --block-grace 0
--decision-log`, the same dump) offered the −9 twice, and the bot took it
both times. `judged-acdca82c-2427-s0` (seed 7399008, round 12,
atraxa-superfriends against mardu-vampires and m3c-eldrazi-incursion) is
the window #7399 describes: Liliana on 9, the bot on 45 life beside
Atraxa, heuristic1 with ten creatures (Yahenni 17/17, Edgar Markov 9/9)
and heuristic3 with two and a Thran Dynamo. The −9 is accepted (a land
drop first is harmless) and the +1, the −4 and the pass are rejected,
tagged `agree`: the pin takes the −9 too, because it reads the same
declaration. With the row's declaration removed, as develop sends it,
today's heuristic and the pin both make the +1's Zombie there. The other
offer was a game against one opponent with a lethal Tezzeret line beside
it, and is not in the suite.

**Measured.** Head to head against `heuristic-keeponeflat` on two tables
with Liliana, Dreadhorde General (atraxa-superfriends, mardu-vampires,
selesnya-tokens, m3c-eldrazi-incursion; atraxa-superfriends,
mkc-deadly-disguise, dsc-death-toll, izzet-spellslinger), both seatings,
rotated, seeds 978000–978015 and 978100–978115, 64 games: 32 / 64, 50.0%
(38.1–61.9), Elo +0, pairs 0 / 0 / 32 split. Liliana was cast in 12 of
the 64 games, and every deal went to the same deck in both seatings. Both
arms read the new declaration, so these games
measure the switch alone. Against the pin, `boteval strength --tables
precon --seeds 4`, seeds 980000–980003, with both judged37 switches
(judged37-2's build), 48 games: 25 / 48, 52.1% (38.3–65.5), Elo +14,
pairs 3 / 2 / 19; develop `e9c640130` on the same deals is identical game
for game (no precon plays Liliana). The suite is 1716 / 2037 on develop
`b9f16aaa3` plus the positions, the same as without the change (pin 649),
with no position changed. The games
cannot tell; the change is kept for the clearly wrong decision it
removes, with no regression in games or the suite.

### An Equipment that is a creature is not equipped (#7400)

An opponent's Karn, the Great Creator made the bot's Skullclamp a 1/1,
and with an empty hand the bot equipped it onto Ledger Shredder three
times that turn and again in `judged-101c2ead-1851-s3`. Each equip
resolved and the Skullclamp fell off at once: CR 301.5c says an Equipment
that's also a creature can't equip a creature unless it has reconfigure,
and the engine unattaches it as a state-based action (CR 704.5n). With
`Config.IdleEquipWhileCreature` (`equip_creature.go`) such an equip is
priced below passing, before the clamp's kill-for-draws and haste prices.
The window passes and leaves `known-misses.txt`;
`TestAnAnimatedEquipmentIsNotEquipped` is its board cut down.

**Measured.** Head to head against `heuristic-equipascreature` on judged37's
table 2 (dimir-ninjas, blc-squirreled-away, m3c-graveyard-overdrive,
simic-ramp) and a table with Karn and Skullclamp (atraxa-superfriends,
dimir-ninjas, mono-blue-artifacts, mardu-vampires), both seatings,
rotated, seeds 979000–979015 and 979100–979115, 64 games: 32 / 64, 50.0%
(38.1–61.9), Elo +0, pairs 0 / 0 / 32 split. Against the pin (seeds
980000–980003, both judged37 switches): 25 / 48, Elo +14, identical game
for game to develop. Suite 1717 / 2037 against judged37-1's 1716 (pin
649): `judged-101c2ead-1851-s3` passes, and no other position changes.
**`Config.StopTargetLoops`** (`target_loop.go`, #7392;
`heuristic-targetloops` turns it off). Found by data42: on cube deal
1042215 (tapaudit11's `ta11c-02-br`, `ta11c-06-ur`, `ta11c-15-wbg` and
`ta11c-19-urg`, built into the measuring binary only), Stolen Identity
copied an opponent's Venser, Fervent Forger. Every Venser token's enter
trigger then copied that same Venser again, and both seatings ran out the
10-minute wall: the pin's seat in seating A, today's in seating B.
Lockstep, rotation, `BlockGrace` off, turn budget 60.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-targetloops`, the same table | 1042900–1042915 | 32 | 16 / 15 / 1 stall, 51.6% (34.8–68.0), Elo +11 | 0 / 0, 16 split |
| data42's table against the pin, develop then the branch | 1042200–1042215 | 32 | 19 / 10 / 3 stalls → 19 / 11 / 2 | 31 of 32 games the same winner on the same turn |
| `boteval strength --seeds 8` against the pin, develop and the branch | 1000–1007 | 48 | 28 / 48 on both, 58.3% (44.3–71.2), Elo +58 | 7 / 3, 14 split; all 48 games the same |
| strength suite | | | 1586 / 1846 on develop and with the change (pin 604), the same results position by position | |

The head to head's one stall (1042906 A) is the switch-off seat in the
same loop. On the pin table, 1042215 B now ends on turn 16. The games
cannot tell the switch apart, because the window is rare. It is kept
because it removes a stall. `TestAVenserTokenStopsCopyingTheSameVenser`
fails with the switch off.
**`Config.FightRowsReadEnrage`** (`own_fight_row.go`, #7406;
`heuristic-enrageunread` turns it off, on `feat/bot-r11-data41-1`).
Found by data41 (#3615): #7274's `FightRowsHarmOwn` read no payoff in
Ripjaw Raptor's "Enrage: draw a card", so Wayta, Trainer Prodigy passed
every fight beside it (LCC 1041020 B, turn 4). Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Lockstep, rotation, `BlockGrace` off, turn budget 60, measured on
develop `e9c640130`.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-enrageunread`: the LCC precon table, and lcc-veloci-ramp-tor, m3c-graveyard-overdrive, mkc-blame-game, dsc-death-toll | 1042000–1042023 | 96 | 48 / 96, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| data41's LCC table against the pin, same deals | 1041000–1041031 | 64 | 33 / 64 with the change, 32 / 64 on develop; 63 games have the same winner, and 1041020 B moves to today's bot | |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | 28 / 48, 58.3% (44.3–71.2), Elo +58, on develop and with the change, game for game | 7 / 3, 14 split |
| strength suite | | | 1586 / 1846 on develop and with the change (pin 604); no new miss | |

The window is rare; the switch is kept for the clearly wrong pass it
removes. `TestWaytaFightsRipjawRaptorForItsEnrage` fails with it off.
## Judged positions, judged38 (#3615, S75)

judged36's method on develop `b9f16aaa3` (roll-up 44). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged36's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's
`random.Random(1380000)` and checked against the lineups named on #3615,
#6980 and this file. Table *t* (1–20) played 12 games at seeds 1380000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round used these seeds. Table 13
(selesnya-tokens, otc-grand-larceny, group-hug, azorius-counters) was
killed for memory during its last game (seed 1381311); its windows come
from the 11 games it finished, and the twelfth was replayed alone and not
sampled. 0 stalls, 0 draws.

The sample is judged36's, with one difference: the ×3 weight meant for
rounds 4–10 was keyed by mistake to rounds 13 and later (a decision
record's `turn` is the round), so it went to 70 late windows; 196 of the
330 windows are from rounds 4–10 anyway. The rest is as before: windows
with two or more distinct non-mana moves and no two moves sharing a
label, ×4 for a seat that lost, ×1.5 for three or more non-mana moves, at
most one window per game and kind, and a quota per table of 5 target, 3
activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd
tables, 1 land drop (each table sampled with `random.Random(1380022 +
t)`). London mulligan bottoms, trigger orders and commander returns are
left out. That is 330 windows, 280 from seats that lost. Twenty blind
passes judged the sheets, one table each (judged26's sheet, plus the mana
abilities on offer, the cards of a pending choice and, from table 11 on,
the attack and block declarations already made). Six second reviews
re-derived the 33 clear windows the bot got wrong, with its move shown and
the log of the rest of the turn: 24 kept, 7 arguable and 2 where the judge
was wrong (a pass that let Bastion's trigger resolve before the lethal
sacrifice in the same window, and a Taskmaster attack whose lethal line
the judge miscounted). For a kept miss the accepted moves are the judge's
and the reviewer's together. `suite run` reproduced the in-game pick on
174 of the 175 clear windows (`judged-507ea9df-2045-s0`, one of the two
judge-wrong windows, is the one it does not).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged36 misses | judged35 misses |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (10, 0) | 26 of 30 (87%, 70–95) | 4 (10%) | 23 (77%) | 8% | 10% |
| activate | 60 (20, 6) | 32 of 34 (94%, 81–98) | 2 (3%) | 31 (91%) | 5% | 10% |
| target | 100 (21, 30) | 38 of 49 (78%, 64–87) | 11 (11%) | 22 (45%) | 4% | 3% |
| block | 40 (15, 7) | 16 of 18 (89%, 67–97) | 2 (5%) | 17 (94%) | 0% | 0% |
| attack | 40 (20, 1) | 15 of 19 (79%, 57–91) | 4 (10%) | 13 (68%) | 10% | 0% |
| pass / hold | 20 (10, 2) | 8 of 8 (100%, 68–100) | 0 (0%) | 6 (75%) | 5% | 0% |
| choice | 20 (6, 3) | 10 of 11 (91%, 62–98) | 1 (5%) | 9 (82%) | 10% | 5% |
| land | 10 (3, 1) | 6 of 6 (100%, 61–100) | 0 (0%) | 4 (67%) | 10% | 10% |
| **all** | **330 (105, 50)** | **151 of 175 (86%, 80–91)** | **24 (7.3%, 5–11)** | **125 (71%)** | 5.5% (3–8) | 4.5% (3–7) |

The arguable count holds the 98 windows the blind passes called arguable
and the 7 clear ones the review set aside. "Heuristic agrees" and "pin
agrees" count the 175 clear windows. The overall rate, 7.3% (5–11), is
inside judged36's 5.5% (3–8), judged35's 4.5% (3–7) upper end, judged34's
5.5% (3–8), judged33's 7.6% (5–11) and judged32's 7.0% (5–10), so the
round cannot be told from them; judged37 had posted no rate when this
round was written. Target picks carry the most (11 of 100): three land
searches (#7343), three tutors or picks to hand (#7411), and five
other picks. The pin misses 50 of the 175 clear windows, 21 of the 24
misses among them, so today's lead is 26 windows.

Three classes are new: #7409 (an all-in attacker priced below passing by
its overkill, fixed below), #7410 (Portent left an opponent's best card on
top, fixed on `feat/bot-r11-judged38-2`, its shuffle half open) and #7411
(tutor picks that ignore the board, 3 windows, open). The other misses are
windows on #7343 (3), #7141, #6696, #7235, #7242, #7315 (an Aurora Shifter
copy of the legendary Satya, after #7315's fix) and #6719, and ten single
windows on #3615. The judging also found #7407: a block move's label names
an opponent's face-down attacker that the view hides, an engine leak left
to an engine lane.

| window | kind | seed, table, round (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-bf497ad6-1621-s0` | attack | 1380101, T1, round 8 (gruul-counters) | Mossborn Hydra (1535/1535, trample, menace) attacking heuristic3 at 26 life is lethal through any blocks. The bot declared Hangarback Walker and then never declared the Hydra, so the win went unused. | #7409 |
| `judged-28468979-2258-s2` | target | 1380411, T4, round 12 (m3c-eldrazi-incursion) | With 9 lands, Shrine of the Forsaken Gods taps for {C}{C} toward Angelic Aberration, Ulalek, Behemoth and the artifacts. That is one more mana this turn (enough for Beast Within beside Aberration) and every turn after. Path of Ancestry already covers the second green, so the Forest adds nothing. | #7343 |
| `judged-2b0cd995-1635-s1` | block | 1380400, T4, round 8 (jund-landfall) | Blocking Teysa with the earthbent Smoldering Marsh saves 2 life at 12. The Marsh comes back tapped, which retriggers Bristly Bill, Druid Class and Earthbender Ascension (4th quest counter). The only cost is a 2/2 land body that the triggers more than repay. | #7141 |
| `judged-ef05687d-1492-s1` | activate | 1380503, T5, round 9 (boros-voltron) | At 15 life against Korvold 9/9 (growing) plus Dromoka 6, and unable to cast spells on heuristic0's turn, Swords on Korvold was needed now. The bot passed, never used it, and died to 10+6 next turn. | #6696 |
| `judged-b07b72d9-545-s2` | target | 1380911, T9, round 4 (m3c-graveyard-overdrive) | The land goes to hand for next turn; with no Swamp or Mountain card in hand Foreboding Ruins will enter tapped, delaying the BB needed for Phyrexian Arena or Necrogoyf, while Swamp, Smoldering Marsh, Dragonskull Summit (Cinder Glade is a Mountain), Luxury Suite and Woodland Cemetery all enter untapped. | #7343 |
| `judged-152dd73e-834-s2` | target | 1380902, T9, round 5 (azorius-counters) | With Thran Dynamo, Talisman and six lands out and no mana left this turn, a 2-mana rock is the weakest target; Mana Drain (or Counterspell/Arcane Denial) gives a hard counter to protect Ojutai and the board. | #7411 |
| `judged-56b7c265-707-s3` | cast | 1380904, T9, round 5 (m3c-graveyard-overdrive) | Stuck on three lands with no land in hand and a hand of 5-7 drops, Black Market Connections gives a Treasure or card every turn; Garruk's Uprising draws nothing with no 4-power creature and does nothing for the mana problem. | #3615 |
| `judged-07d9ad78-896-s1` | target | 1381010, T10, round 6 (azorius-counters) | Both are one-mana instant removal castable with the Plains in hand, but Swords to Plowshares exiles cleanly while Rapid Hybridization hands the opponent a 3/3; Island is redundant. A strong player takes Swords nearly every time. | #7411 |
| `judged-4549bac8-1740-s3` | attack | 1381211, T12, round 10 (selesnya-tokens) | One damage to a player at 29 life gains nothing. The untapped Pest is our only potential blocker against heuristic2's infect Phyrexian Hydra while we sit at 5 poison, with Yawgmoth's proliferate on the table. Keeping it home is clearly better. | #3615 |
| `judged-6bcbd4d5-803-s1` | cast | 1381300, T13, round 5 (otc-grand-larceny) | With exactly 6 mana, Skydiver kicked for X=4 steals Thran Dynamo: a permanent +3 mana that turns on Diluvian Primordial next turn, counts toward Arvinox, and takes ramp away from an opponent. Conqueror still kills the 2-loyalty Elspeth without Skullclamp. An unkicked Skydiver plus Pilferer and an equip gives up far more than it gains. | #3615 |
| `judged-3bf153ae-665-s1` | target | 1381411, T14, round 5 (wubrg-dragons) | Boros Signet is the only source of red or white, which Miirym, Rapacious Dragon, Jegantha and The Ur-Dragon need, and it produces as much mana as the basic Forest (Tropical Island covers green). Sacrificing the Signet cuts off most of the hand. Sacrificing the Forest keeps every colour. | #3615 |
| `judged-89d511f4-598-s1` | cast | 1381403, T14, round 4 (wubrg-dragons) | Nature's Lore (adds an untapped Forest) plus Arcane Signet uses all 3 mana and ramps two. Paying 3 for Jegantha only adds a 5-drop to an already full hand, and the bot then discarded Arcane Signet to hand size, so the turn produced no development. | #3615 |
| `judged-34cf072f-1598-s2` | block | 1381402, T14, round 9 (mono-green-stompy) | Lurking Green Dragon (4/4) and Orochi Soul-Reaver (5/4) kill each other. The block stops 5 damage, a Treasure, a manifest off our library and any ninjutsu swap. The Dragon is the weakest body on our board and rarely gets to attack, so not blocking just hands heuristic3 value. | #7235 |
| `judged-ac717378-377-s2` | cast | 1381501, T15, round 3 (mkc-deadly-disguise) | With 3 mana open after combat, a face-down Hooded Hydra sets up Kaust's free flip next turn: five +1/+1 counters and a card. Passing wasted the turn's mana, and the only white source isn't enough reason to hold Swords up. | #3615 |
| `judged-584f0a2c-1918-s3` | attack | 1381504, T15, round 13 (mardu-vampires) | Edgar has haste and first strike. Its attack trigger puts a permanent +1/+1 counter on every Vampire, Malakir Bloodwitch included. Kaust can't block profitably, and Triumph (5/5) dies to a first-striking 5/5 Edgar. The bot passed and kept Edgar home, which gained nothing, and Edgar was then Swords'd at end of turn anyway. | #3615 |
| `judged-5fa5fa11-1449-s2` | target | 1381609, T16, round 7 (dsc-jump-scare) | Putting Mountain on top gives heuristic1 a dead draw. The bot left Flaming Tyrannosaurus on top and then had them shuffle, which trades a known blank for a random card from a strong deck. The order step was moot after the shuffle, but the whole Portent line threw away its value. | #7410 |
| `judged-09e6db9b-1754-s3` | attack | 1381603, T16, round 9 (lcc-veloci-ramp-tor) | heuristic1's only creature is Whiptongue Hydra, so Rampaging Ferocidon at heuristic1 deals 3 free damage. The bot is at 30 life, so one tapped 3/3 costs it almost nothing on defence. The bot declared no attacks at all. | #3615 |
| `judged-e772f1dc-2289-s3` | choice | 1381604, T16, round 14 (simic-ramp) | With about 35 creatures and 28 cards in library, Shamanic Revelation would make the bot draw itself out, so it is a dead card. Counterspell is the bot's one answer to a topdecked sweeper while it sits on a winning board and Craterhoof, so it should be kept with Birds discarded. | #7242 |
| `judged-bbfde25a-920-s3` | activate | 1381706, T17, round 5 (blc-peace-offering) | With no creatures of its own, Oversimplify gave the three opponents 5/5, 6/6 and 7/7 Fractals and the bot a dead 0/0, so its card and its whole turn were spent for little gain. Playing Island and casting Kodama (6 mana available) develops instead and keeps the wipe for a turn when it is one-sided. | #3615 |
| `judged-64c0fcbe-2989-s2` | target | 1381811, T18, round 18 (dsc-miracle-worker) | Kamber is indestructible under Darksteel Mutation and is a commander that would go to the command zone, so a coin counter on it will almost never pay off. Pitiless Plunderer is a real opposing creature that can die and come back under your control. | #3615 |
| `judged-0947c92c-565-s3` | target | 1381900, T19, round 4 (m3c-creative-energy) | Making Aurora Shifter a copy of Satya creates a second legendary Satya, and the legend rule then put one into the graveyard: the bot lost a creature and two energy for nothing. Copying Aethergeode Miner keeps the body and gives a 3/1 with an energy engine. | #7315 |
| `judged-be2a9f7d-1415-s1` | target | 1381909, T19, round 7 (dsc-death-toll) | Rendmaw goaded the Bird token, so it can't attack you, and making it 1/1 does little. Atraxa is the opposing commander, a lifelink, deathtouch, proliferating threat that has already dealt 4 commander damage, and is the right creature to shrink. | #6719 |
| `judged-2e1b3885-3335-s0` | target | 1382003, T20, round 16 (esper-control) | Both live opponents have empty boards and the hand already holds Murder, Anguished Unmaking, Mystic Confluence, Aetherize and Fierce Guardianship. With 15+ lands, Exsanguinate next turn (plus a Y'shtola trigger) kills heuristic2 at 14 and drains heuristic1 hard. Utter End adds nothing the hand lacks. | #7411 |
| `judged-69a7f8ae-611-s0` | target | 1382006, T20, round 4 (otc-desert-bloom) | Both lands enter tapped. Cactus Preserve taps for R/G/W, which this hand needs (GG Hydra, RR Finale, W), and it becomes an 8/8 reach body with Yuma. Dunes of the Dead only gives colorless mana and a 2/2 zombie when sacrificed. That is a small edge in the Yuma sacrifice plan, but Yuma isn't out yet, so it doesn't outweigh the fixing. | #7343 |

**In the suite.** 60 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 24 misses, with the bot's move as a
reject, the 28 clear windows only the pin misses, and one agreement per
kind. The miss in seed 1380101 is frozen one decision later than the
sampled window (`judged-bf497ad6-1621-s0`, the pass after the Hangarback
Walker declaration, where the Hydra is the only attacker left to
declare), and the Portent window (`judged-5fa5fa11-1449-s2`) comes with
its fix on `feat/bot-r11-judged38-2`. The other 22 misses each have a
`known-misses.txt` line naming their issue. Rebased onto roll-up 45
(`3ded33523`), the whole suite is 2164 positions on this branch: develop
plus the positions passes 1804 and the pin 674, and this branch 1805. On
roll-up 44, before the rebase, it was 1723 and 1724 of 2050 (pin 650).

### An all-in attacker's overkill never prices the kill below a pass (#7409)

`Config.PushOverkillCapped` (`push_value.go`'s `overkillCharge`) caps
#6773's per-point charge for damage past the push seat's kill at half of
`LethalBonus` (see [bot.md](bot.md)). Off, as the arena's
`heuristic-overkilluncapped`, the 1535/1535 trample, menace Mossborn Hydra
that was the one attacker able to get past four blockers to a seat on 26
priced at −42 and stayed home (`judged-bf497ad6-1621-s0`). With it the
Hydra attacks at +20.30 and the window passes; no other position changes.
`TestThePushSendsTheTramplerThatMakesTheKill` pins the window with the
switch on and off, and `TestOverkillChargeStillRanksTheSmallerKiller`
pins that the cap keeps #6773's order below it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-overkilluncapped`, two tables with big counters and tramplers: gruul-counters, mono-green-stompy, simic-ramp, jund-landfall; gruul-counters, lcc-veloci-ramp-tor, otc-desert-bloom, mkc-blame-game; both seatings, rotated | 1390000–1390015, 1390100–1390115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged38 switches (`feat/bot-r11-judged38-2`'s build) | 1392000–1392003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 10 / 4 / 10 split |
| the same deals on develop `b9f16aaa3` | 1392000–1392003 | 48 | 30 / 18, Elo +89: all 48 games the same winner on the same turn |

The games cannot tell the fix from noise: a lone killer that hits that far
past the kill is rare, and no deal in the head-to-head changed. The fix is
kept because it removes a clearly wrong decision, a lethal attack declined,
with no regression in games or the suite.

### An opponent's library top is its weakest card (#7410)

`Config.OpponentTopWorst` (`opp_library_top.go`) charges an ordered
placement on top of an opponent's library for the card it leaves on top, a
tenth of what that card is worth to its owner, a land read against that
player's own lands (see [bot.md](bot.md)). Off, as the arena's
`heuristic-opptopflat`, every order of Portent's three cards tied at zero
and "leave the order alone" left Flaming Tyrannosaurus on top of
heuristic1's library over a Mountain (`judged-5fa5fa11-1449-s2`). With it
the Mountain goes on top and the window passes; no other position changes: 1806 of 2165 on roll-up 45, against
develop's 1804 (1725 and 1723 of 2051 on roll-up 44).
`TestPortentLeavesTheOpponentsWeakestCardOnTop` pins the window with the
switch on and off, and `TestOpponentTopCostReadsTheOwnersLands` pins the
land reading. The issue stays open for its other half: Portent's "have
that player shuffle their library?" that follows declares nothing, so the
bot still takes it and the order it set is lost to the shuffle.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-opptopflat`, two tables with Portent's deck: lcc-veloci-ramp-tor, dsc-jump-scare, blc-peace-offering, simic-ramp (judged38's table 16); dsc-jump-scare, izzet-spellslinger, esper-control, gruul-counters; both seatings, rotated | 1391000–1391015, 1391100–1391115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged38 switches | 1392000–1392003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 10 / 4 / 10 split; the same as develop game for game |
| the same deals with `--current heuristic-opptopflat` | 1392000–1392003 | 48 | 31 / 17, Elo +104: 47 games the same winner on the same turn, one flipped to today's heuristic. Develop and the branch match on all 48, so the flip is #7387's run-to-run drift (the two runs shared the CPU) |

Portent is in one precon (dsc-jump-scare), so the games cannot tell the
fix from noise. It is kept because it removes a clearly wrong pick with no
regression in games or the suite.

## Judged positions, judged40 (#3615, S75)

judged29's method on develop `3ded33523` (roll-up 45), pointed at cube
decks and combat. 128 all-heuristic four-seat games on 16 new lineups
drawn with Python's `random.Random(7400500)`: 12 of four of tapaudit11's
40-card `ta11c-*` cube decks and 4 of two cube decks and two curated ones.
Table *t* (1–16) played 8 games at seeds 7400500 + 30·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened). The cube decks were built into
the measuring binary only, under the Commander format as in data33–43.
No earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged29's, with the quota moved onto combat: windows with
two or more distinct non-mana moves and no two moves sharing a label, ×4
for a seat that lost, ×3 for rounds 4–10, ×1.5 for three or more non-mana
moves, at most one window per game and kind, and a quota per table of 4
attack, 4 block, 2 target, 1 cast, 1 activate and 1 choice (each table
sampled with `random.Random(7400522 + t)`). That is 208 windows, 187 from
seats that lost. Eight blind passes judged the sheets (board with P/T,
counters and who attacks or blocks what, oracle text in view, the seat's
hand, the stack, commander damage, the last 30 log lines, the moves
without mana taps), two tables each. A second review re-derived the 4
clear windows the bot got wrong, with its move and reason shown: 3 kept, 1
arguable (Prosperous Innkeeper added to a swing at a seat with two 1-power
blockers, a trade the blind pass called a loss). `suite run` reproduced
the in-game pick on all 208 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged37 | judged36 | judged33 |
|---|---:|---|---:|---|---:|---:|---:|
| attack | 64 (49, 2) | 14 of 15 (93%, 70–99) | 1 (1.6%) | 13 (87%) | 0% | 10% | 0% |
| block | 64 (36, 8) | 27 of 28 (96%, 82–99) | 1 (1.6%) | 27 (96%) | 8% | 0% | 8% |
| target | 32 (20, 1) | 11 of 12 (92%, 65–99) | 1 (3.1%) | 10 (83%) | 10% | 4% | 13% |
| cast | 16 (7, 1) | 9 of 9 (100%, 70–100) | 0 (0.0%) | 9 (100%) | 5% | 8% | 2% |
| activate | 16 (10, 7) | 6 of 6 (100%, 61–100) | 0 (0.0%) | 6 (100%) | 3% | 5% | 8% |
| choice | 16 (7, 3) | 9 of 9 (100%, 70–100) | 0 (0.0%) | 8 (89%) | 10% | 10% | 15% |
| **all** | **208 (129, 22)** | **76 of 79 (96%, 89–99)** | **3 (1.4%, 0–4)** | **73 (92%)** | 5.8% (4–9) | 5.5% (3–8) | 7.6% (5–11) |

The arguable count holds the 128 windows the blind passes called arguable
and the one clear window the review set aside. At 62% it is higher than in
any earlier round (judged37 169 of 330, judged36 114, judged33 142):
most windows are now attacks and blocks, and the judges called most
combat windows close. So the overall
rate, 1.4% (0–4), is below judged33–37's 4.5–7.6% with intervals that
barely overlap, but it is not a like-for-like number. Counted over the
clear windows alone it is 3 of 79, 3.8% (1–11), against judged37's 19 of
143 (13%), judged36's 18 of 188 (10%) and judged33's 25 of 188 (13%). Attacks and blocks, the focus of this round, miss 2 of 128.
The pin misses 6 of the clear windows, 3 of the misses among them, so
today's lead is 3 windows.

One miss class is new: #7413 (a committed race or attrition plan keeps
every attacker outside its swing home, two windows, the first fixed
below). The other two misses are windows on #7099 (Arcbound Javelineer
tapped with no counter left to deal X = 0 damage, fixed on
`feat/bot-r11-judged40-2`) and #7141 (a block that adds Frenzied Devils
to Deathbloom Ritualist's block on Dralnu, Lich Lord, whose damage is
a sacrifice of that many permanents). Ten more windows the bot played
differently from the judge were arguable; three of them are the same
#7413 shape (a free attack at a low seat skipped: Firewing Phoenix with
no flier across, Ludevic at a seat on 5 with no creatures).

| window | kind | seed, table, round (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-3062907e-1217-s3` | attack | 7400680 + g, T6, round 7 (seat 3) | An attrition plan sent Gisa and Glamer Spinners; Phoenix of Ash, decayed and unable to block, stayed home with no untapped flier across the table. Blind pass: arguable; the review called it clear and the suite holds it as a miss. | #7413 |
| `judged-ed97f330-1181-s2` | attack | 7400860 + g, T12, round 6 (seat 2) | A race plan made only of a goaded Bird at a seat on 3 kept Rendmaw (5/5 menace) and Bolg (5/5) home against three blockers that cannot stop all of them, crack-back 6 against 33. | #7413 |
| `judged-24e92ca6-1324-s0` | target | 7400680 + g, T6, round 7 (seat 0) | Arcbound Javelineer, its modular counter gone, tapped to deal X = 0 damage to Bola Slinger attacking another seat (+2.50). | #7099 |
| `judged-fe0de35c-1867-s3` | block | 7400770 + g, T9, round 12 (seat 3) | Done blocking with Frenzied Devils free, where adding it to the block on Dralnu, Lich Lord (damage to Dralnu is a sacrifice of that many permanents) takes six of the attacker's permanents, not three. | #7141 |

**In the suite.** 13 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 4 misses above (`judged-3062907e-1217-s3`
included, on the review's call), with the bot's move as a reject (each has a
`known-misses.txt` line naming its issue until a fix removes it), the 3
clear windows only the pin misses, and one agreement per kind. The whole
suite is 2118 positions: on develop `3ded33523` plus the positions,
today's heuristic passes 1777 and the pin 669.

### A race still sends a free attacker that is no reserve (#7413)

`Config.RaceSendsFreeExtras` (`race_free_extra.go`): once a committed race
or attrition plan has declared its swing, an attacker that can't block or
has vigilance, and that no creature at the defending seat can block,
attacks too (see
[bot.md](bot.md#a-race-still-sends-a-free-attacker-that-is-no-reserve-7413-s75)).

| run | games | result |
|---|---:|---|
| head to head against `heuristic-racekeepsextras`: judged40's table 6 (ta11c-10-wub, ta11c-08-wr, ta11c-05-wb, ta11c-06-ur, the Gisa and Phoenix of Ash table) and a white cube table (ta11c-15-wbg, ta11c-00-wu, ta11c-14-wug, ta11c-13-wrg), both seatings, seeds 7402000–7402015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; deal pairs 0 / 0 / 32 split |
| against the pin, `boteval strength --tables precon --seeds 4`, seeds 7402200–7402203, with both judged40 switches (judged40-2's build) | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 5 / 3 / 16. Develop `3ded33523` on the same deals: identical game for game |

`judged-3062907e-1217-s3` passes and leaves `known-misses.txt`
(1778 / 2118); no other position changes. `TestRaceSendsAFreeAttackerThatCantBlock`
fails with the switch off; `TestRaceStillKeepsABlockableExtraHome` is the
guard (#7413's second window stays open).

### An X-damage row with no counters to pay X (#7099)

`Config.ZeroXDamageIsEmpty` (`empty_activations.go`): a row of the bot's
own that only deals X damage, with X paid by removing counters its source
holds none of, is an empty activation (see
[bot.md](bot.md#an-x-damage-row-with-no-counters-to-pay-x-7099-s75)).

| run | games | result |
|---|---:|---|
| head to head against `heuristic-zeroxdamage`: the two judged40 tables with Arcbound Javelineer's ta11c-10-wub (ta11c-11-ubr, ta11c-02-br, ta11c-17-ubg, ta11c-10-wub; ta11c-10-wub, ta11c-08-wr, ta11c-05-wb, ta11c-06-ur), both seatings, seeds 7402100–7402115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; deal pairs 0 / 0 / 32 split |
| against the pin, `boteval strength --tables precon --seeds 4`, seeds 7402200–7402203, with both judged40 switches | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 5 / 3 / 16. Develop on the same deals: identical game for game |

`judged-24e92ca6-1324-s0` passes and leaves `known-misses.txt`
(1779 / 2118, against judged40-1's 1778); no other position changes.
`TestZeroXDamageWithNoCountersPasses` fails with the switch off;
`TestZeroXDamageOnlyReadsTheCounters` is the guard.

### A tutor's pick reads the board (#7411, S75)

`Config.TutorReadsBoard` (`tutor_board.go`; off is the arena's
`heuristic-tutorflat`) corrects the price of a card named out of a library
search or look by what the board needs. It discounts removal with nothing
to hit and a mana dork or rock the bot has no use for. It charges a
removal's returned body, and credits an X drain that kills a seat. The tests
are judged38's three windows (#3615): `TestDiabolicTutorTakesTheKillOverIdleRemoval`
(seed 1382003, game `2e1b3885`, seq 3335: Exsanguinate over Utter End
against two empty boards, 15 Swamps and Y'shtola),
`TestTransmuteTakesTheAnswerOverSpareRamp` (seed 1380902, `152dd73e`,
seq 834: Mana Drain over Ornithopter of Paradise) and
`TestOjutaiTakesTheCleanRemoval` (seed 1381010, `07d9ad78`, seq 896:
Swords to Plowshares over Rapid Hybridization). Each fails with the switch
off, and each has a guard: a Grave Titan to answer keeps Utter End, and a
bot short of mana keeps the Ornithopter. The three windows' frozen views
are judged38's to capture, so they are not suite positions here.

Measured on develop `3ded33523` (roll-up 45) plus the change. Decks come
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-tutorflat` on judged38's tables 20, 9 and 10 (mkc-deep-clue-sea, esper-control, otc-desert-bloom, m3c-tricky-terrain; azorius-counters, dsc-jump-scare, golgari-reanimator, m3c-graveyard-overdrive; otc-desert-bloom, mono-black-aristocrats, blc-family-matters, azorius-counters), both seatings | 7411000–7411011, 7411100–7411111, 7411200–7411211 | 72 | 36 / 72, 50.0% (38.7–61.3), Elo +0; deal pairs 0 / 0 / 36 split, 33 of 36 on the same turn |
| `boteval strength --seeds 8` against the pin, develop and branch | 1000–1007 | 48 | 25 / 48 on both, 52.1% (38.3–65.5), Elo +14; pairs 5 / 4 / 15; all 48 games the same winner on the same turn |

The games cannot see the change: a tutor window is rare, and when it comes
the pick seldom decides the game. It is kept because it removes three
judged wrong picks with no regression. Suite: 1768 of 2105 on develop and
on the branch (pin 663), with no new miss.
