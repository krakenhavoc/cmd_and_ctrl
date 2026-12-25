# The all-in push: priced by the kill, and kills by commander damage or poison (#6726, #6728, S75)

When `lethalPush` says the whole swing kills a seat, each attacker at
that seat got `LethalBonus` on top of its ordinary `attackValue`. That
price still charged what a block saves the defender, the attacker's
power at `MarginalLife(def.Life)`, and near zero life that is more than
the bonus. With eleven 6/6s against a seat on 2 with two blockers, every
attack priced about −2 and the bot passed. Under an attack tax, the
bigger the attacker the worse it priced, so the bot paid for a 1/1 and a
3/3 over a 49/47 trampler. With `Config.PushByKill` (on,
`push_value.go`), an attack at a seat in the push is worth
`LethalBonus` plus what it adds past the seat's best blocks to the
attackers already declared there (`lethalCombat` with and without it),
less the attack tax.

The trim keeps the seat that needs the least so that the rest can make a
second kill, but that price credited each attacker with all the damage
it adds, and the focus bonus grows with power, so the biggest attacker
went first: Yahenni (15) alone at a seat on 2, while one 2/2 killed it
and the other 25 power killed an open seat on 24. With
`Config.PushLeastPower` (on, `push_least.go`, #6773), an attacker at
the push seat is credited only with the damage the seat still needs,
less `PushOverkill` (0.05) per point past it, and gets no focus bonus,
so the attacker that just makes the kill goes and `lethalPush` finds
the second kill in what is left. A kill by commander damage or poison
keeps the old price. `heuristic-pushbiggest` seats today's heuristic
without it.

That charge had no ceiling, so a huge attacker that was the only one
able to make the kill was priced below passing. In judged38's seed
1380101 (#3615) a 1535/1535 trample, menace Mossborn Hydra was the one
attacker that got past a seat's four untapped blockers to its 26 life:
charged 1509 × 0.05, it came to −42, and the bot sent three attackers
without trample into the blockers and kept the Hydra home.
`Config.PushOverkillCapped` (on, `push_value.go`'s `overkillCharge`)
caps the charge at half of `LethalBonus`, so the smallest attacker that
makes the kill still goes first and any attacker that makes it is priced
well above a pass. `heuristic-overkilluncapped` seats today's heuristic
without the cap.

`lethalPush`, the trim and the winning swing counted only life. With
`Config.KillTracksNow` (on, `kill_tracks.go`), a seat also dies to the
swing when one of the bot's commanders gets enough damage past all of
the seat's blockers to reach the commander-damage limit (CR 704.6c,
903.10a), or when its infect and toxic attackers put enough poison past
them (CR 704.5c). A seat whose life can't make it lose can still die
this way. `BaselineConfig()` turns both off. In the arena,
`heuristic-nopushbykill`, `heuristic-nokilltracks` and
`heuristic-nopushfixes` (both off) seat today's heuristic without them.
The measurement is in
[the measurement](../bot-measurements/6726-the-all-in-push-priced-by-the-kill-and-kills-by-commander.md).
