# Removal skips a permanent its own trigger sacrifices (#7963, S75)

`Config.StackSelfSacrifice` (`self_sacrifice_doom.go`, one check in
`stackHarmTo`; off = `heuristic-without:StackSelfSacrifice`). judged63, round 11.

`stackHarmTo` read only the items another seat controls that target a
permanent. A permanent's own upkeep trigger that sacrifices it when its
controller can't pay targets nothing, so removal at it was priced as if it
stayed. In judged63 (`judged-d133e5f0-309-s2`, seed 6300001, table
`atraxa-superfriends, jund-landfall, m3c-creative-energy, dsc-jump-scare`,
round 3) the bot cast Assassin's Trophy at an Eldrazi Monument in its
controller's upkeep, with the Monument's "sacrifice a creature. If you can't,
sacrifice this artifact" on the stack and no creature on that side. That cost
a card and two mana, and handed over a basic land, for a permanent that was
leaving anyway.

With the switch on, such a pick counts as removed, like the pick of an
opponent's removal on the stack. Two triggers are read, neither by its text
(#7519's ratchet):

- Eldrazi Monument now declares `Purpose.UpkeepSacrificesSelfWithoutCreature`
  (an additive `PurposeView` field, `upkeep_sacrifices_self_without_creature`,
  cleared in `Priced`, so the Monument's cast keeps its price). Its pick
  counts when its controller controls no creature but it.
- Fading's upkeep trigger is matched by its catalog label, which is never
  renamed, on a source with no fade counter left.

`TestNoRemovalAtAPermanentItsOwnTriggerSacrifices` fails with the switch off.
`TestRemovalStillAnswersAPermanentWhoseTriggerCanBePaid` (the controller has a
creature to sacrifice) and `TestSelfSacrificedReadsItsPayment` cover the rest.
The suite position's frozen view has the Monument's new Purpose flag set, as a
live view now carries it (the help-opp re-capture precedent,
[3615-judged-positions.md](3615-judged-positions.md)).

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-without:StackSelfSacrifice` on judged63's T0 (the Eldrazi Monument deck, `m3c-creative-energy`), both seatings, rotated, lockstep, turn budget 40, seeds 7963000–7963015 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0, deal pairs 0 / 0 / 16 split, 0 stalls: an exact mirror, so the window didn't come up |
| `boteval strength --tables precon --seeds 4 --seed 7964000 --parallel 3`, develop `46bba1a8b`, then this branch | 48 | 32 / 48 on both, 66.7% (52.5–78.3), Elo +120, pairs 9 / 1 / 14; all 48 games had the same winner on the same turn |
| suite | 2762 | 2495 against develop's 2494 (pin 828 on both): only the new `judged-d133e5f0-309-s2`, which develop and the pin miss. No other position changes. |

The games can't measure this: the window is rare. The change is kept because
it removes a clearly wrong decision, with no regression in the games or the
suite.

## judged63's sample

24 all-heuristic four-seat games on develop `46bba1a8b`, `--rotate --lockstep
--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log `all`, 0
stalls, 0 draws. Decks came from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. There were three tables of 8 games:
`atraxa-superfriends, jund-landfall, m3c-creative-energy, dsc-jump-scare`
(seeds 6300000–007), `golgari-reanimator, otc-quick-draw, mkc-revenant-recon,
blc-peace-offering` (6300100–107) and `lcc-blood-rites, m3c-tricky-terrain,
dsc-death-toll, mkc-deadly-disguise` (6300200–207). Two draws with
`boteval suite harvest --tag` (`--seed 6300999+t`, then `6301999+t`, one window drawn twice counted once) gave 59
windows. I judged them blind, with the bot's pick hidden.

| | windows | trivial or forced | arguable | clear | heuristic agrees | misses |
|---|---:|---:|---:|---:|---|---:|
| all | 59 | 9 | 27 | 23 | 21 (91.3%, 73.2–97.6) | 2 |

- `judged-d133e5f0-309-s2`: #7963, fixed here.
- `8a23b91c-s2-seq1213` (seed 6300105): a copy of Rootcast Apprenticeship
  moved its two +1/+1 counters onto an opponent's Professional Face-Breaker,
  three times. Added as evidence to #7854, which is claimed and has the same
  cause.

Five agreements joined the suite in the area `judged`: one attack, one block,
one cast and two choices.
