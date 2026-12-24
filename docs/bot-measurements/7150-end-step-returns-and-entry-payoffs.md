# A sacrifice the end step brings back, and entry payoffs of a return (#7150, S75)

#7150 lists judged windows where the bot passed over free value on its own
turn. Two causes are fixed, each behind a switch that is on in
`DefaultConfig` and off in `BaselineConfig`.

- `SacrificesRecur` (`recurred_sacrifice.go`): a free sacrifice outlet is
  priced by what is left once Meren's or Mirko's end-step trigger has
  returned the creature. `judged-eef5bd52-1491-s2` (Viscera Seer, Elvish
  Mystic) goes from -2.00 to +0.90 and `judged-f083c10b-1035-s2` (Umbral
  Collar Zealot, Reassembling Skeleton) from -1.47 to +1.75.
- `ReturnsPayEnters` (`graveyard_return.go`): a creature returned by a
  graveyard row pays the bot's creature-enter payoffs.
  `judged-bc998c43-1873-s3` (Molten Gatekeeper's unearth with Purphoros and
  Impact Tremors) goes from 0.00 to +0.90.

`judged-66e3d3e4-1514-s3` has the first cause too, but stays a known miss:
its frozen view doesn't say that Meteor Golem's enters trigger removes a
permanent, so the Golem is priced as a body alone (-2.35).

Measured on develop `639a9ca084` plus the change, lockstep, rotation, turn
budget 60, Wilson 95% intervals. The head to head is two chairs with both
switches on against two with both off, every deal in both seatings.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:SacrificesRecur+ReturnsPayEnters`: golgari-reanimator, mkc-revenant-recon, mono-red-aggro, lcc-blood-rites | 7150000-7150015 | 32 | 16 / 32, 50.0% (33.6-66.4), Elo 0 |
| the same: golgari-reanimator, mono-red-aggro, mkc-revenant-recon, selesnya-tokens | 7150000-7150015 | 32 | 16 / 32, 50.0% (33.6-66.4), Elo 0 |
| both tables | | 64 | 32 / 64, 50.0% (38.1-61.9), Elo 0; pairs 0 / 0 / 32 split |
| `boteval strength --seeds 8` against the pin | 1000-1007 | 48 | 31 / 48, 64.6% (50.4-76.6), Elo +104; pairs 10 / 3 / 11 split |
| the same on develop | 1000-1007 | 48 | 31 / 48; all 48 games the same winner on the same turn |

Strength suite: 2161 of 2635 on develop, 2164 on the branch, the pin 787.
The three positions above are the only ones that changed.

The games show no strength difference either way, and cannot: the plays are
rare. In 16 logged games of the first table (seeds 7151000-7151015, an
earlier build) the bot made six such sacrifices. Five creatures came back,
four to the battlefield and one to hand. In the sixth, made during combat,
an attacker then died and Mirko returned that one instead, so the price now
also refuses while a creature the trigger could take may still die attacking.
With that rule
in, the head to head, the pin run and the suite gave the same results. The
final build also lets a Mirko who isn't the commander be the returner while he
could attack; only the suite and the unit tests were run again after that.
No unearth was logged in those games.

Not covered: the price assumes the returner itself lives to the end step.
