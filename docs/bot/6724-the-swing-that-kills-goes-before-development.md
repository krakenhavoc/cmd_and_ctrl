# The swing that kills goes before development (#6724, S75)

In A 5022 sw (#3615 round 9) Craterhoof had resolved and 30-power
tramplers faced a seat on 12, and the bot cast Dryad of the Ilysian
Grove, Oracle of Mul Daya and Circuitous Route first; the game ended
before combat. With `Config.DevelopAfterKill` (on,
`develop_after_kill.go`), in the first main phase, when the swing kills
a seat and the bot's pick is a cast that does nothing for this combat,
the bot plays its best land drop or goes to combat, and casts it in the
second main phase. "Does nothing for this combat" is the kill search's
own test, `killPieceOf` nil (no burn, drain, cast-payoff fodder, pump,
haste body, can't-block, blocker removal or amplifier), and also: no
sweep (that is `SweepAfterKill`), no Aura, no pick of a creature or an
opponent's permanent, no triggered or activated row and no static row
that reads as a pump, a keyword grant or a rule on attacks, blocks,
damage or life (`onlyDevelops`), and, for a permanent, cast from the
hand (the view shows no rows on a card in the command zone or the
graveyard: The Ur-Dragon with Miirym out is cast first). A first
version that deferred every cast lost six judged positions (Olivia's
Wrath, Malakir Bloodwitch, Viscera Seer); this one loses none. With a
death payoff and a sacrifice outlet on the board, or a drain or ping
line in reach, the swing is not the turn's only kill, so nothing is
deferred (`do-not-sacrifice-the-commander`: Night's Whisper before
Viscera Seer drains the seat at 3). `judged-1e740b5f-1581-s0` (Alexios
into a seat at 1, Faithless Looting's flashback first) passes with it.

**A kill piece on offer still goes first (#7576).** `developAfterKill`
judges only the window's own pick, so once that cast was deferred every
other cast waited with it: on seed 7740207 Disrupt Decorum was deferred,
and Thundermaw Hellkite (haste) was cast after combat with a second seat
on 12 open to its 5 flying damage. With `Config.DeferCastsKillPiece` (on,
`kill_piece_first.go`), the bot makes the best other cast on offer above
the bar that `killPieceOf` reads as a piece of a kill line (a haste body,
burn, a pump, blocker removal), when the deferred card can still be paid
for after it; otherwise it plays the land or goes to combat as before.
With `Config.KillCountsEnterTokens` (on), a cast's creature tokens count
the bot's creature-enter damage payoffs in the kill search, one trigger
per token as a creature cast's body counts one, and such a cast is a
kill piece: Krenko's Command under Purphoros is 4 damage to each
opponent, not development (seed 7740607). `heuristic-without:DeferCastsKillPiece`
and `heuristic-without:KillCountsEnterTokens` turn them off.

**Nor does a spend that leaves the attack tax unpaid (#7210).** In seed
211001 otc-most-wanted went four turns heads-up against group hug behind
Sphere of Safety with 24 to 60 power and no attack: every first main
phase spent the mana on Sunhome's double strike, Olivia's counters and
new creatures, and combat came with nothing left for the {2} a creature.
With `Config.HoldTaxedKillMana` (on, `taxed_kill_hold.go`; needs
`KillPaysAttackTax`), in the first main phase, when the swing the
untapped mana pays for kills a seat that charges an attack tax (#7121's
count) and the pick is a cast or an activation whose mana would leave
too little for that swing to kill it, the bot plays its best land drop
or goes to combat instead. A kill line's own cast is the kill search's
to order, a board with a drain or ping kill in reach is left alone as
`DevelopAfterKill` leaves it, and a spend the swing can spare is made.
`BaselineConfig()` turns it off; `heuristic-spendsbeforetax` seats
today's heuristic without it.

**Heads-up, a taxed attack that does not kill is weighed against the
spend (#7210).** The owner's decision of 2026-12-23 is that this applies
only when the taxed seat is the last opponent. With
`Config.HoldTaxedSwingMana` (on, `taxed_swing_hold.go`; needs
`KillPaysAttackTax`) the bot compares two turns in its first main phase.
Spending first is the plan (or the one move) at its price, plus the attack
the mana left pays for. Attacking first is the attack all the untapped
mana pays for. Each side then adds the best casts, or the best activation,
its leftover mana still pays for after the tax. The attack is the one
`decideAttack` would declare (`dryRunAttack`), each attacker at its usual
price without the tax penalty, since the mana is counted itself, and
without the lethal bonus. When attacking first is worth more by
`PassThreshold`, the bot plays its best land drop or goes to combat, and
casts what it still can in the second main phase. A spend that fits beside
the tax changes no attack, so it is made. So is a spend that helps the
swing in a way its price does not show: a pump, an anthem, an Aura, a
removed blocker, a sweep, a pick of the opponent's permanent (the tax
itself), or a permanent that untaps lands. A hasty creature is counted in
the spend-first attack. `BaselineConfig()` turns it off;
`heuristic-spendsbeforeswing` seats today's heuristic without it.

`Config.LandBeforeKill` (on, same file) plays the turn's untapped land
drop before a kill line's cast. The kill search makes its line's first
move before any land-drop rule runs, so in `judged-3472ab9b-1034-s0` the
bot cast Craterhoof Behemoth from five Forests and a mana creature with
a Forest in hand; with the Forest first, six Forests pay for it, and
Llanowar Elves and Boreal Druid can attack under the +8/+8. (The judge's line,
Birds and Arbor Elf before Hoof for X=10, taps both creatures for the
mana and swings with six attackers instead of eight: 93 trample damage
against 101.) `judged-d76071dc-1665-s3` passes too, on its accepted land
drop. `BaselineConfig()` turns both off; `heuristic-nokillorder` seats
today's heuristic without either.
