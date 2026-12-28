# An attack weighs the pump a defender could cast on its blocker (#9451, S75)

`Config.AttackTrickRisk` (`heuristic/attack_trick.go`), a look-ahead piece
(#8362, ADR 0247 §3). **It ships off**, because it made no difference in games.
`heuristic-with:AttackTrickRisk` seats it.

## The change

The block side has priced a pump on the attacker since #6797 (`trickRisk`,
`block_trade.go`). The attack side read every blocker at its printed stats, so
a Centaur Courser 3/3 swung into Grizzly Bears 2/2 as "blockers can't profit",
even with the defender holding three cards and a Forest open.

With the switch on, `attackValueOf` (`combat.go`) also finds the defender's
best block with a pump on the blocker. A blocker that falls `AttackTrickPump`
(2) points of damage or fewer short of killing the attacker is priced again at
+2/+2: it kills the attacker, and it may now live. The attack is then charged
the printed best block plus `AttackTrickShare` (0.25, `BlockTrickShare`'s twin)
of what the best pumped block adds over it. A defender that holds the pump
blocks; one that doesn't blocks as printed, or not at all. That applies only
when the defender:

- has a card in hand (the public hand count);
- has mana open (`openManaOf`);
- has an open source of a pump colour (green, white, red or black) that its
  commanders allow (`openSourcesOf`, `mayCastColor`).

It reads only public information: the hand count, the battlefield and the
command zone. It reads no card in a hand, seen or not (seen cards are #9262),
and no library card.

An opened attack (`cantBlockGain`: what removing, tapping or barring a blocker
adds to the swing) is priced without the guess (`state.noTrick`). Without that
rule, the first build missed `judged-72a61490-1086-s1`. It cast Chaos Warp at
Jolrael 1/2 in the main phase to open Scrawling Crawler 3/2's attack, where
the judge casts Lightning Greaves and holds the removal.

| test (`attack_trick_internal_test.go`) | result |
|---|---|
| `TestAttackPricesAPumpOnTheBlocker` | Courser into Bears: priced down with a Forest open and three cards, and with a green commander. Unchanged with an empty hand, the Forest tapped, only an Island open, or a mono-blue commander. |
| `TestAttackTrickWindow` | A 1/1 blocker (+2 kills a 3/3) is the window. A 3/2 that already kills, a 0/4 that deals nothing, and a 1/1 against a 4/4 (past +2) are not. |
| `TestAttackTrickReadsNoHiddenCard` | A Giant Growth named in the defender's hand and in its library leaves the price unchanged. |
| `TestAGuessedTrickOpensNoAttack` | `judged-72a61490-1086-s1`: Lightning Greaves with the switch on and with it off. |

## Head to head

`boteval strength --current heuristic --baseline
heuristic-without:AttackTrickRisk --seeds 48 --seed 1000`, the three curated
tables, 48 deals × 2 seatings, on develop `a08e31ccb` (the switch on in this
build):

| pump | games | on | off | draws | share | 95% CI | Elo | same policy won both seatings (on / off) | split |
|---|---:|---:|---:|---:|---:|---|---:|---|---:|
| +2/+2 | 288 | 139 | 147 | 2 | 48.6% | 42.9–54.4 | −10 (−50 to +30) | 2 / 6 | 135 |
| +1/+1 (the block side's window) | 288 | 140 | 146 | 2 | 49.0% | 43.2–54.7 | −7 (−47 to +33) | 1 / 4 | 138 |

By table (+2/+2): mono-red-aggro / simic-ramp / esper-control /
mono-black-aristocrats 47–49; mono-green-stompy / mono-white-weenie /
boros-voltron / wubrg-dragons 49–47; mono-blue-artifacts / izzet-spellslinger
/ orzhov-aristocrats / gruul-counters 43–51, with 2 draws.

**How often the window comes up.** An instrumented build (not committed)
logged every attack price the pump raised, over 48 curated games (seeds
1000–1007): 2,572 reads. Unlike the seen-hand reads (#9257), the window is
common, because most tables leave a card in hand and a land open. It changes
decisions: only 135 of 144 deals split, against 143 of 144 for #9257. But on
these decks it doesn't change them for the better. The games can't show which
of the moved attacks cost the 8 deals that one policy won both ways.

## Against the pin and the suite

The strength suite is 2775 of 2964 both on and off, with 0 new misses once the
opened-attack rule is in. Against the pin (`--seeds 4`, the switch off as
shipped): the same 24 games as develop `a08e31ccb`, each with the same winner on the same turn (14 of 24, 58.3%, 95% CI 38.8–75.5, on both).

## Verdict

**Off.** Neither window beats noise, and both point estimates lean a few Elo
the wrong way. The code, tests and switch stay, so a deck pool richer in combat
tricks, or a future read of the tricks a seat has actually cast (as
`counter_wary.go` counts counterspells), can turn it on with a measurement.
What's left is #9545: ground the chance in the tricks a seat has cast, and measure on the wide and precon tables.
