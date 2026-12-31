# Judged positions, judged162 (#3615, S75)

I played 24 all-heuristic **four-seat** Commander games on develop
`698163f38` (roll-up 202). Every table ran `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. I flattened the
dump's 35 `reversible_card` printings to their front face, dropped its
2,411 art-series rows, and cut its doubled `X // X` names to one. I dealt
the six tables from the 32 precon and wide decks with a seeded shuffle
(seed 162). No earlier round used seeds 1621xxxx–1626xxxx. All 24 games
ended `last_standing`, with 0 stalls, 0 rejected moves and 0 fallbacks
across 55,543 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 16210000–003 | mkc-blame-game, blc-animated-army, mkc-deep-clue-sea, m3c-tricky-terrain | one each | 10–15 |
| F2 | 16220000–003 | mkc-revenant-recon, otc-quick-draw, golgari-reanimator, blc-peace-offering | golgari-reanimator 3, blc-peace-offering 1 | 12–21 |
| F3 | 16230000–003 | m3c-creative-energy, dsc-death-toll, azorius-counters, dsc-endless-punishment | dsc-endless-punishment 2, dsc-death-toll 2 | 9–17 |
| F4 | 16240000–003 | dsc-miracle-worker, lcc-veloci-ramp-tor, group-hug, mkc-deadly-disguise | mkc-deadly-disguise 3, group-hug 1 | 11–12 |
| F5 | 16250000–003 | selesnya-tokens, blc-squirreled-away, atraxa-superfriends, otc-most-wanted | atraxa-superfriends 3, selesnya-tokens 1 | 10–24 |
| F6 | 16260000–003 | lcc-ahoy-mateys, dsc-jump-scare, m3c-eldrazi-incursion, lcc-blood-rites | m3c-eldrazi-incursion 2, dsc-jump-scare 1, lcc-blood-rites 1 | 10–14 |

## Method: decisive turns

As in judged157–161, the decisive turns are each losing seat's last two
rounds and the winner's last round. I scanned them, and a wider ring (the
losers' last eight rounds and the winner's last four), with two scans:

1. a pass while a real move was priced above +4, with no hold, wait, plan,
   keep or kill as the reason;
2. a pick more than 4 below the window's top price, with the same
   exemptions.

A third scan took every block window where the unblocked attackers' power
was at least the defender's life and the pick was No blocks or Done
blocking. Together they flagged 29 windows in the wide ring (15 in the
narrow one), and I read every one of them in full: the board, the deciding
seat's hand and command zone, every seat's life, the top prices and the
turn's log. Beside them, I read all 72 seat deaths from their last
decision. That covers the seat's life, hand and untapped mana, and what
killed it. For each death with an instant in hand or mana up, I read the
seat's last two rounds in full. `boteval redecide` replayed each window
below, and each replay matched its log.

## The misses

| issue | position | outcome |
|---|---|---|
| **#10396** (new, tier 2): the all-in kill on 1 life sends the Demons, and Demonic Covenant's own attack trigger kills the bot | Seed 16240000 (F4, game 1), round 11, seq 1910. dsc-miracle-worker was heads-up on 1 life against 19, and every opposing creature was tapped or stunned. It attacked with all ten creatures, five of them Demons. Demonic Covenant's "Whenever one or more Demons you control attack a player, you draw a card and lose 1 life" took it to 0 before damage. The five non-Demons (25 power, with Gisela doubling) were a sure kill without them. This **turned a won game into a loss** | filed: the attack row declares nothing, so it needs a catalog declaration (`you_attack_player`, `ControllerLosesLife`) and an attack-side veto, and the switch goes in a `config_*` file, which bot390 holds |
| **#10397** (new, tier 2): Cayth activated on 2 life under an opponent's Harsh Mentor | Seed 16230000 (F3, game 1), round 10, seq 1836 and 1847. m3c-creative-energy activated Emry on 5 life in its upkeep, and Harsh Mentor's 2 plus Persistent Constrictor's 1 left it on 2. In its main phase it activated Cayth (+9.42) and died to its own activation, with 30 power untapped | filed: "whenever an opponent activates" rows declare no cost to the activator, the way `DrawerLosesLife` and `EntererLosesLife` do |
| **#10400** (new, tier 2): a third Zimone cast on 6 life over a held Beast Within that breaks the lethal attack | `judged-14212d59-1605-s0`. Seed 16260003 (F6, game 4), round 9, seq 1605. dsc-jump-scare was on 6 life with no creature, facing Kinjalli's Sunwing (2, flying) and Wakening Sun's Avatar (4), and the Sunwing makes its creatures enter tapped. It cast Zimone from the command zone for all eight lands, "landfall payoff before the land drop" (+5.59), over keeping Beast Within up (+5.38 at the Avatar). The Avatar and the Sunwing killed it that round | **fixed**, `judged162-1` |
| #10268 (open, commented): held instants under an opponent's Teferi, Time Raveler | Seed 16250003 (F5, game 4), round 19, seq 3892 and 3900. otc-most-wanted on 1 life held Abrade and Path to Exile (+28.38 at Atraxa) through its own main phase "for an opponent's turn", with Teferi already on the battlefield. Every later window offered nothing. It was doomed either way | evidence added: the same missing declared field, for a permanent on the battlefield rather than a stack item |

That's **4 wrong windows from 4 causes in 24 games (0.17 a game)**, all
in four-seat games. That's a little above judged151–161, because the
deaths scan turned up two seats that killed themselves. One of the four
changed who won (#10396).

**Looked at, not filed:**
- **Seed 16220002 (F2), rounds 13–14.** mkc-revenant-recon held Pile On
  for Lumra, Bellow of the Woods (+24.74 rising to +36.08) while Lumra
  attacked another seat. A Riot Control fogged that attack, and
  Oversimplify then made Lumra's controller a 23/23 Fractal. The bot
  priced Pile On at the Lumra that Oversimplify was about to exile at
  +1.20, and cast it at the Fractal in the end step. Holding instant
  removal for the biggest threat while it attacks someone else is
  defensible at a four-seat table.
- **Seed 16240002 (F4), round 10.** group-hug on 1 life flashed in Faerie
  Mastermind during declare attackers, and the opponent's Kinjalli's
  Sunwing made it enter tapped. Its other untapped creature couldn't
  block the attacking flier, so no block line lived.
- **Seed 16210002 (F1), round 11, and seed 16240002 (F4), round 12.**
  The pick-below-top scan flagged winners spending mana on Mastery of
  the Unseen, Clues and a Showdown beside a held Unexplained Absence or
  Abrade. They kept the instant's mana, or won that turn.
- **Seed 16220001 (F2), round 12.** Pongify at Boss's Chauffeur, which
  survives the lethal combat on 12 life, over Pongify at Exemplar of Light
  on 2 (#10022's rule). That's right.
- The other flagged windows were land drops before a bigger cast later
  in the same turn, Deadly Tempest's mana kept for after combat, and
  instants held for an opponent's turn (Withering Torment, Stroke of
  Midnight, Beast Within, Path to Exile).
- Of the 72 deaths, the ones with an instant in hand or mana up were
  doomed whatever they held: Heroic Intervention or counterspells against
  combat damage, or Arcane Denial with no spell to answer.

## The fix

**#10400, `feat/bot-r11-judged162-1`**, under the existing
`Config.HoldUpMana` and `Config.HoldRemovalMana`. No new Config field:
the pricing files (`config_*`) are bot390's this round (#9917).

1. `holdup_removal_lethal.go`, `heldRemovalLethalSave`: when the bot is
   in a held lethal reach (`heldLethalReach`), a held removal whose pick
   takes every opponent's reach below the bot's life adds the shield's
   lethal term (`holdLethalChance × shieldLethalSave`, as
   `shieldHoldValue` gives Teferi's Protection) to its hold card. The
   reach is `attackReachWith`'s, less the pick's power, plus what the
   removal hands back (`returnedBodies`: Beast Within's 3/3).
2. `landfall_first.go`: `landfallPayoffFirst` runs after HoldUpMana has
   weighed the land drop, which is never held. So it no longer moves a
   payoff ahead of the land when that cast leaves less mana than such a
   hold costs (`castStrandsLethalAnswer`). The land goes first, and the
   next window's HoldUpMana weighs the payoff. In the window, develop's
   next window already holds ("hold up: 3 mana for Beast Within …
   Deathmist Raptor first").

In `judged-14212d59-1605-s0` the branch plays the Forest. In the replay
of seed 16260003 it then casts Deathmist Raptor with "hold up: 3 mana for
Beast Within (+10.69)", and Beast Within takes the Avatar before seat 2's
attack. The seat lives through that attack on 1 and dies later in the
round to another seat. One thing for later: Beast Within went off in
seat 1's main phase, not at seat 2's attack, so seat 2's new Beast token
could attack.

## Measurements

**Same-seed replays** of the round's 24 four-seat games, with the same
flags: **23 of 24 end the same** (rounds, winner and every seat's final
life). The one that differs is seed 16260003 itself. It has the same
winner and the same 13 rounds, and dsc-jump-scare lives through seat 2's
attack, then dies to seat 3 that round. The branch's 24 games had 0
stalls, 0 rejected moves and 0 fallbacks.

**`boteval strength --tables curated --seeds 4`** against pin
`7f9090ce8b6f`, with the suite including this branch's position:

| | `judged162-1` | develop `698163f38` |
|---|---|---|
| games | 17 / 24, 70.8% (50.8%–85.1%), Elo +154, pairs 5 / 0 / 7, 0 stalls | 16 / 24, 66.7% (46.7%–82.0%), Elo +120, pairs 4 / 0 / 8, 0 stalls |
| suite | **2899 / 3084, 0 new misses** | 2898 / 3084, 1 new miss (`judged-14212d59-1605-s0`) |

There are 185 known misses in both. The games' one-game difference is
inside the interval.

There is no head to head. The change has no switch of its own, because
the `config_*` pricing files are bot390's this round (#9917). It runs
under the existing `Config.HoldUpMana` and `Config.HoldRemovalMana`.

**Tests.** `holdup_removal_lethal_test.go` has three fixed tables. On 6
life facing 6, Infernal Grasp's mana is kept over a draw-four enchantment.
That test fails on develop, which casts the enchantment at +6.10 over half
the Grasp's +10.00. On 30 life the enchantment is cast. On 6 life facing
10 power, where the Grasp breaks nothing, it is cast too. All three pass
with `-count=20`.
