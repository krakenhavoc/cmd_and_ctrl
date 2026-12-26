# The ninjutsu hold keeps its mana from other casts (#8272, S75)

`NinjutsuKeepsMana` (#8146) holds a precombat cast that would leave too
little for a held Ninja's ninjutsu, because the second main phase offers it
again with the same mana. `NinjaHoldKeepsActivations` (#8190) kept that mana
from activations. Nothing kept it from the other casts. A cast that left the
ninjutsu cost payable was still made, alone or as the turn plan's first
member, and it could spend the held cast's mana. In bot129's seed 12901000
(game `15519579`, round 10), dimir-ninjas was at 14 life under Avenger of
Zendikar and twelve Plants. It held Kindred Dominance (+65.77) for a
ninjutsu and cast its plan, Silver-Fur Master → Ledger Shredder (+6.56). It
didn't attack, had 2 mana in its second main phase, and died to the Plants
the next turn.

With `Config.NinjaHoldKeepsCasts` (on, `ninja_hold_casts.go`), in the window
where `holdsNinja` held a cast, a cast waits when what it leaves no longer
pays the window's best held cast and that cast is worth more than it. This
is #8190's rule for activations. It applies to the window's take, to the
turn plan's first member (weighed at the plan's total), and to `holdUp`'s
line. Each window asks again, so a plan whose later member would spend the
mana waits there. In the second main phase nothing is held, and the cast is
offered with the mana that is left. `BaselineConfig()` and
`heuristic-without:NinjaHoldKeepsCasts` turn the switch off.
