# A taxed kill keeps its mana (#7210, S75)

**`Config.HoldTaxedKillMana`** (`taxed_kill_hold.go`;
`heuristic-spendsbeforetax` turns it off). In seed 211001 (#3615's
`endgame1` audit) otc-most-wanted went four turns heads-up against group
hug behind Sphere of Safety with 24 to 60 power and no attack: each first
main phase spent the mana the {2}-a-creature tax needed. With the switch,
in the bot's precombat main phase, when the swing the untapped mana pays
for kills a seat that charges an attack tax (#7121's count) and the pick
is a cast or activation whose mana would leave too little for that swing
to kill, the bot plays its land drop or goes to combat instead. A kill
line's own cast, and a board with a drain or ping kill in reach, are left
as they were. `TestTheBotKeepsTheManaATaxedKillNeeds` (a {4} activation
before a Propaganda kill: held with eight Forests, made with twelve) and
`TestATaxedKillHoldsACastDevelopAfterKillLetsThrough` fail with it off.
A taxed attack that does not kill this turn is weighed only at the last
opponent ("Heads-up, a taxed attack is weighed against the spend", below).

Measured on develop `38a03a4e0` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-spendsbeforetax`, four tables with Propaganda, Ghostly Prison or Sphere of Safety decks, both seatings | 260000–260315 | 125 | 63 / 125, 50.4% (41.8–59.0), Elo +3 | 0 / 0, 61 split |
| `boteval strength --seeds 8` against the pin, curated tables | 320000–320007 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29 | |
| the same deals with `--current heuristic-spendsbeforetax` (the switch off) | 320000–320007 | 48 | 26 / 48: all 48 the same winner on the same turn | |
| strength suite | | 1,308 positions | 1140 on and off (pin 501), no new miss; after the rebase onto develop `6d270a474`, 1248 / 1449 as develop, no new miss | |

The head to head's tables were group-hug with simic-ramp, otc-most-wanted
and mono-blue-artifacts; blc-peace-offering, dimir-ninjas, mono-red-aggro
and gruul-counters; dsc-miracle-worker, blc-family-matters, boros-voltron
and mono-green-stompy; and group-hug with lcc-explorers-of-the-deep,
simic-ramp and otc-most-wanted (three games of the first table's first
half were lost to the machine running out of memory, so 125 of 128). In 16
all-heuristic games on the two group-hug tables (seeds 310000–310107) the
hold fired 8 times (Olivia, Opulent Outlaw's {12} counters, Mulldrifter,
Bladegriff Prototype). The games cannot tell the switch apart; it is kept
for the clearly wrong spends it removes.
