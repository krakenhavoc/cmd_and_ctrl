# The last outlet keeps itself (#8526, S75)

`Config.KeepLastOutlet` (`last_outlet.go`), read in `sacrifice.go`'s
`sacrificeCost`. Off: `heuristic-without:KeepLastOutlet`.

**What was wrong.** `sacrificeCost` charges a sacrificed permanent its board
value less the death payoffs its death fires. For a sacrifice outlet, that is
the whole loss only when another outlet stays. With no other outlet, every
creature the bot keeps loses its way to die on the bot's timing: in response to
removal, after a chump block, or in a drain kill. In bot192's seed 19201000
(turn 8), `mono-black-aristocrats` cast Viscera Seer in its own main phase,
with an empty stack, beside Syr Konrad, Falkenrath Noble and Sanguine Bond. An
opponent's Kinjalli's Sunwing had made the Seer enter tapped, so it was priced
as a tapped, summoning-sick 1/1 (1.42), less 2 × 0.60 for Konrad and Noble:
0.22. The bot then scried off the Seer to itself (+0.28). The Bloodghast
sacrifice was priced higher (+0.42), but `waitsOffTurn` held it back because it
would cost an untapped blocker.

**What it does now.** Sacrificing a permanent with a sacrifice-outlet row,
while no other permanent of the bot's has one, also costs `Config.DeathPayoff`
for each death payoff that stays, for each creature that stays, up to
`outletFodderCap` (3). This is `outletCastValue`'s price of an outlet, counted
over every creature rather than tokens alone. `sacrificeCost` scales it by the
chance that the bot keeps the outlet, so an outlet that is dying anyway (under
a wipe, removal, or a block it loses) costs nothing more, and #7853's
`outletLast` still sends it last. In the Seer window the bot passes.

**Unchanged.** It adds nothing when another outlet stays, when no death payoff
or no other creature stays, or when the sacrifice isn't of an outlet. The
drain-kill search (`drain_win.go`) chooses its own order.

**Edicts too (#9261).** `Config.EdictKeepsLastOutlet` (`edictOutletKeep` in
`last_outlet.go`; off: `heuristic-without:EdictKeepsLastOutlet`) charges the
same price in an edict's pick. Both `choices.go` paths read it: the
`sacrifice_choice` kind and the `choose_cards` prompt whose destination is a
sacrifice. Those paths price the creature given up by `sacrificeLoss`, not
`sacrificeCost`, so before this an edict saw the outlet as only its body. The
prompt's options carry no ability rows, so the pick is read off the
battlefield. In judged114, seed 11410106 round 5, `mono-black-aristocrats`
gave Viscera Seer, its only outlet beside Syr Konrad, to its own Accursed
Marauder's edict over the spent Marauder (−1.75 against −2.35). At seed
11410100 round 13, it did the same beside Falkenrath Noble and Konrad. With
the switch it gives up the Marauder in both
(`judged-09f6d6b1-778-s2`, `judged-e3f7eafe-2422-s0`). The measurement is in
[3615-judged-positions-judged114.md](../bot-measurements/3615-judged-positions-judged114.md).
