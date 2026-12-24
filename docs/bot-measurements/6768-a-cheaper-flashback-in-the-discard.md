# A cheaper flashback in the discard, and #6768's windows today (#6768, S75)

`Config.DiscardSeesCheapFlashback` (`discard_graveyard.go`; off =
`heuristic-without:DiscardSeesCheapFlashback`). `flashback_life` has been on
the wire since #7242, and `judged-403ae8ad-1380-s2` still missed with it: the
discard credited every flashback the same share of its card, so Deep Analysis
kept 1.80 against Rapid Hybridization's 1.00. A flashback cheaper than the
hand cast is now credited the mana it saves, less the life it pays. The
frozen view has neither flashback field, so the position stays a known miss;
`TestDeepAnalysisGoesBeforeRemovalOnItsWindow` stamps them on and passes, and
fails with the switch off.

| run | table | seeds | games | result |
|---|---|---|---:|---|
| head to head against the switch off, both seatings | izzet-spellslinger, orzhov-aristocrats, esper-control, izzet-spellslinger | 676800–676807 | 16 | 8 / 8, every pair split, the same winning turn in both seatings |

The games show nothing for or against it: no pair differed, though
izzet-spellslinger, which holds Deep Analysis, sat in two chairs. The suite
is 2168 / 2635 with the switch on, no new miss and no stale line. The change
is kept for the discard it fixes.

## The lost-game windows, replayed

The issue's games were replayed on `98c3df32e` (the three curated tables, both
seatings, the 41,729-card dump). Every window came back at its own sequence
number, and today's heuristic was then asked each frozen view. The keep price
is in brackets. A frozen view lacks wire fields added since.

| game | then | today | why |
|---|---|---|---|
| B 11038, seq 585 | Doom Blade | Flooded Strand (0.30) | fixed: `LandFloorCountsHand` (#6816) |
| A 11022, seq 761 | An Offer You Can't Refuse | Shattered Sanctum (0.30) | fixed: `LandFloorCountsHand` (#6816) |
| B 11008, seq 613 | Swords to Plowshares | Lightning Greaves (0.85) | fixed: `IdleEquipmentKeep` (#7063) |
| C 11021, seq 1380 (`403ae8ad`; the issue's table says 11034) | Island, Mountain, Rapid Hybridization | the same on the frozen view; Deep Analysis with its flashback fields | fixed here |
| B 11009, seq 395 (`42eb26f1`) | Path to Exile (0.60) | the same | Jegantha in a full hand: `CompanionWaits` (#7570) |
| B 11022, seq 920 | Lightning Bolt (1.00) | the same | level with Swords, Path and Fellwar Stone (1.00 each) |
| B 11023, seq 637 | Path to Exile (0.60) | the same | no white source on two lands; Loxodon Warhammer 0.75 |
| B 11037, seq 300 | Path to Exile (1.00) | the same | level with Boros Signet (1.00) on two lands |
| A 11013, seq 1153 | Pongify (1.00) | the same | Rhystic Study 2.10, the rest 3.00 and up |
| A 11037, seq 743 | Pongify (1.00) | the same | level with Rapid Hybridization; Rampaging Baloths 1.33 on two lands |

The last five share one cause, a one-mana answer priced at one mana. Two
floors for removal in the discard were tried and dropped (45.8% and 48.6%),
and none of the five was judged blind. Each is looked at again in
[6768-no-tie-break-for-removal-in-the-discard.md](6768-no-tie-break-for-removal-in-the-discard.md).

## Seed 123160's bottom

Replayed from the deck and the seed on this build: the six-card keep is
Command Tower, Sunpetal Grove, Ranging Raptors, Raging Regisaur, Wrath of
God, Path to Exile and Amulet of Vigor, and Path (1.00) still goes to the
bottom, under Wrath (1.44) and Amulet (1.80). Amulet is priced as any
artifact with a triggered row. Its row says only "Untap it", so nothing on
the wire tells the bot that the trigger does little in this hand. Not
changed: what is left is another removal floor, or a declared fact about what
the trigger needs.
