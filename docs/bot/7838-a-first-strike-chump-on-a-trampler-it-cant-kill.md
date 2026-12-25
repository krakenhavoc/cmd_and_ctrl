# A first-strike chump on a trampler it can't kill (#7838, #3615 bot62, S75)

`connects` (`gang.go`) credits a first-strike blocker, in front of a
trampler without first strike, with the trampler's whole power. That is
the attacker's optimistic half (`trample.go`; #6729 fixed its bound with
`FirstStrikeTeam`), but the block scorer read it too, where it errs toward
safety the bot doesn't have. In seed 6262101, turn 22, boros-voltron was
on 26 facing 24, nearly all of it from tramplers. It read Thalia (2/1,
first strike) on Rampaging Baloths (7/7) as holding 7, chumped it, and
held 1. Thalia on Courser of Kruphix (2/4) holds 2.

`Config.BlockFirstStrikeTramples` (on, `block_first_strike_trample.go`):
in `blockConnects` (the desperate test, the life a block saves) and in
`BlockSetSurvives`' search, a blocked trampler without first strike is
held in full only when its first-strike blockers destroy it first
(`diesFirst`). Otherwise each blocker absorbs its toughness, or 1 from a
deathtouch trampler (CR 702.19b, 510.1c-d).
`heuristic-without:BlockFirstStrikeTramples` turns it off;
`BaselineConfig()` leaves it off.
