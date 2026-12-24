# A granted row pays for the card it sacrifices (#7079, S75)

`Config.ChargeGrantedSacrifice` (`granted_sacrifice.go`);
`heuristic-freegrantedsacrifice` turns it off. Found by #3615's fourth
precon sweep: 228 all-heuristic four-seat games on develop `4d39eb5f7`
(roll-up 14), the six precon set tables (seeds 50000 + 100·t + g,
g = 0–9) and 24 mixed tables, one per precon beside an aggro, a combo and
a control curated deck (seeds 51000 + 100·i + g, g = 0–6). Gourmand's
Talent makes the bot's artifacts Foods on its turn. The granted row,
"{2}, {T}, Sacrifice this artifact: You gain 3 life.", declares only
`value` and has no target, so it kept the flat `ActivateBase` with its
source free: Sol Ring at 41 life (50000 T12), Swiftfoot Boots (50006 T8),
Helm of the Host, Lightning Greaves and a 7-mana Rolling Hamsphere
(50007 T8, T9, T11) and Arcane Signet (51206 T16) went for 3 life each.
A granted row on a nontoken source now pays `selfSacrificeCost`, as a
priced row does; a token keeps the proxy.

Replaying the 228 deals with the change: no nontoken artifact sacrificed
for life (Food and Treasure tokens still are), 224 games the same winner
and turn, 1 changed winner (50006).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
2026-12-21 UTC. The mixed tables M1–M8 are #3615 round 12's, as explicit
