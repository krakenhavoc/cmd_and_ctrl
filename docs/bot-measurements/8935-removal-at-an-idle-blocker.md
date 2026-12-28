# Removal at a blocker that saves nothing goes at the best pick (#8935, judged110)

judged110 (round 11, section A) judged bot decisions in 12 all-heuristic
four-seat precon games and 4 Emperor games on develop `f4e4bc1b9`
(`boteval arena --rotate --lockstep --block-grace 0 --oracle-text`, turn
budget 40, decks from the `work/s82-cards` dump with its `reversible_card`
printings flattened). It looked at removal targets, tutor and search picks,
trigger order and teammate fire. There were 0 stalls.

| table | seeds | games | decks |
|---|---|---:|---|
| four seats, M3C | 11000100–105 | 6 | m3c-graveyard-overdrive, m3c-tricky-terrain, m3c-eldrazi-incursion, m3c-creative-energy |
| four seats, mixed | 11000200–205 | 6 | lcc-veloci-ramp-tor, lcc-ahoy-mateys, selesnya-tokens, golgari-reanimator |
| Emperor | 11000300–303 | 4 | lcc-explorers-of-the-deep, m3c-graveyard-overdrive, mkc-blame-game / otc-desert-bloom, lcc-veloci-ramp-tor, m3c-tricky-terrain |

## The miss

Seed 11000200, round 7, heuristic3 (golgari-reanimator) in its own declare
blockers step. Meren of Clan Nel Toth (3/4) attacked heuristic2, and three
2/2 Warrior tokens blocked it. The bot cast its free Deadly Rollick at one
Warrior (+3.30). The other two dealt Meren 4, and it died. The card's best
pick, Lamentation (+5.82), was held.

`bestPickOf` (held_pick.go, #6767) moves a cast to the card's best held
pick. A pick in combat with the bot is moved only when the best pick is
worth `InCombatPickRatio` (2×) the pick's price plus what its removal saves
(judged16's `BestPickBlockers`). The ratio is there for combat value the
price doesn't count. Here `blockerSaved` found that removing the Warrior
saved nothing: Meren died either way, and it doesn't trample, so it stays
blocked (CR 509.1h). Still, 5.82 is under 2 × 3.30, so the cast stayed at
the Warrior.

`Config.BestPickIdleBlocker` drops the ratio when `blockerSaved` is 0. The
card then goes at its best held pick whenever that pick is `HeldPickMargin`
better, as it would out of combat.

## Tests

`held_pick_idle_blocker_test.go`:
- Three 2/2 tokens on a 3/4, with a 2/2 at home as the best pick: the cast
  moves to the 2/2 at home, and with the switch off it stays at the token.
- Two tokens on a 3/4, or one on a 2/2: removing the token saves the
  attacker, and the cast stays at the token.

judged16's `TestRemovalAtAHarmlessBlockerGoesAtTheBestPick` and its
siblings pass unchanged.

Replays from the decision log:
- The seed 11000200 window now casts Deadly Rollick at Lamentation
  ("at the card's best pick (+5.82)").
- Seed 11000202, round 10: Malcolm and Merfolk Sovereign (2/2 each) blocked
  Meren, and removing one saves it. That window still casts at Malcolm.

Replaying seed 11000200 on the branch, the cast goes at Lamentation. The
same seat wins in the same round, on 21 life, where it ended on 13 before.

## Measurement

Head to head: `heuristic` against `heuristic-without:BestPickIdleBlocker`,
two chairs each. Each deal was played in both seatings (`on,off,on,off`
and `off,on,off,on`), lockstep, with no rotation, so each deck keeps its
chair.

| table | deals | games | switch on wins | share (Wilson 95%) | deals won by on in both / off in both / split |
|---|---:|---:|---:|---|---|
| M3C, seeds 89351000–011 | 12 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| mixed, seeds 89352000–011 | 12 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **total** | 24 | 48 | 24 | **50.0% (36.4–63.6%)** | **0 / 0 / 24** |

Every deal was won by the same chair in both seatings, with 0 stalls. The
window is rare, so the switch shows in decisions, not in results.

`boteval strength --tables curated --seeds 4 --parallel 1` against the pin
`7f9090ce8b6f`:

| build | wins | share (95% CI) | Elo |
|---|---:|---|---|
| develop `f4e4bc1b9` | 14 / 24 | 58.3% (38.8–75.5%) | +58 (−79 to +196) |
| branch | 14 / 24 | 58.3% (38.8–75.5%) | +58 (−79 to +196) |

The 24 games have the same winners and end on the same turns on both builds.

Suite (`boteval strength --no-games`): 2764 / 2958 on both, judged
2358 / 2552, 0 new misses.

## Filed, not fixed

- **#8951**: Gluttonous Hellkite's "each player sacrifices X creatures" cast
  trigger declares only `answers: remove`. So the heuristic prices it as a
  bare 3/3 flier (+5.95) at any X, and sees no opponent losses, no own or
  teammate losses and no counters. At Emperor seed 11000301 the emperor cast
  it twice for X=2. Its teammates sacrificed 5 creatures, a general's
  commander (Nelly Borca) among them. Those are all 5 of the round's
  "removals at a teammate".

## Judged and left alone

- **Removal targets.** There were 77 targeted casts across the 12 four-seat
  games, and about 10 went below the best-priced pick. I read the board for
  the combat ones and for the widest gaps. Swords to Plowshares at the
  attacking Benthic Anomaly over a summoning-sick 12/12 (11000103 round 12)
  is defensible: the 12/12 died to Stroke of Midnight next turn. Resculpt
  at Eldrazi Monument over Sai (11000100 round 8) is right. Anguished
  Unmaking at Omo (11000102 round 11) was a lethal line. Rollick at Malcolm
  (11000202 round 10) saves Meren. The rest were within about 0.5 of the
  best pick, or were picks between different cards. The one clear miss is
  the one above.
- **Tutor and search picks.** Finale of Devastation fetched Mondrak in the
  tokens deck. Hour of Promise took the Urza lands. The basic-land fetches
  were for the colours the hand lacked. None looked wrong.
- **Trigger order.** There were 94 order prompts, all given the declared
  order. None changed the board in a way I could see.
- **Emperor.** 11000302's teammate losses were a Wrath of God cast at 4
  life, priced "it stops the attack that kills me next" (+42.41), which I
  agree with. 11000303's teammate damage is symmetric damage.

## Games

The round played 12 + 4 judged games, 3 Emperor replays with decision logs
(the same games under `--lockstep`), 48 head-to-head games, 1 branch replay
and 2 × 24 strength games: 116 in all. Every run used `--no-tally`, so no
games-tally line is added.
