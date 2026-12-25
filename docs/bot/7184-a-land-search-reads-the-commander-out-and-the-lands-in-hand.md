# A land search reads the commander out and the lands in hand (#7184, S75)

Two judged22 searches in a Lord Windgrace deck took the wrong basic.
Rampant Growth took a Swamp (`judged-4f508dcf-739-s2`): Windgrace was on
the battlefield, so its {B}{R}{G} no longer asked for anything, and
Assassin's Trophy's {B} made a third black source beat the Mountain the
deck's one red source (Cinder Glade) left it short of. Earthbender
Ascension took a Forest (`judged-54c718ea-736-s0`) with Forest, Forest,
Swamp and Dragonskull Summit already in hand. With
`Config.SearchColorsAhead` (on, `search_colors.go`) a land search counts
the pips of the bot's commander on the battlefield as it does from the
command zone, and counts each other land in hand as one more source of
the colours it makes. Only the search reads it: the land drop and a put
from hand keep `landColorFit`. `BaselineConfig()` turns it off;
`heuristic-searchcolorsnow` seats today's heuristic without it.

With `Config.SearchNextTurnAnyEntry` (on, `search_entry.go`) the
next-turn unlock bonus also goes to a searched land that enters tapped
(by its own text, or a shockland let in tapped), but only while one more
untapped mana buys nothing this turn, when entering tapped costs nothing.
A land audit game showed why: Three Visits took a basic Forest over
Overgrown Tomb, which also casts Tyvar next turn and adds black
(`heuristic` ×4, jund-landfall, simic-ramp, wubrg-dragons,
atraxa-superfriends, seed 187000, seat 3, turn 2). While the mana does
buy something, the land that enters untapped keeps its edge, so
`judged-7d148c25-702-s1` still takes Underground Sea for Infernal Grasp.
`heuristic-searchnextuntapped` seats today's heuristic without it.
