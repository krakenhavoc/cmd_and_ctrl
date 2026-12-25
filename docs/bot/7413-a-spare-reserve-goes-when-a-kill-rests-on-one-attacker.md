# A spare reserve goes when a kill rests on one attacker (#7413, S75)

A committed race keeps everything outside its swing at home as the
reserve its crack-back check counted on, and of two swings that end the
game as soon it sends the one that hands the defender fewer free kills,
then the smaller one. In judged40's `judged-ed97f330-1181-s2` that was a
goaded 2/2 flying Bird alone at a seat on 3. The defender's three
blockers (Dockside Extortionist, Vorinclex, an unkicked Faerie Squadron)
couldn't touch it, so the kill next turn was the Bird's alone, and
Rendmaw, Creaking Nest (5/5 menace) and Bolg of the North (5/5) stayed
home at 33 life against a crack-back of 6. One removal spell on the Bird
would have ended the race.

With `Config.RaceSpendsSpareReserve` (on, `race_spare_reserve.go`) the
race reads four more things:

- **The reserve is spare** when every opponent swinging every creature it
  has at a board with nothing of the bot's home (`spareCrack`, the race's
  crack-back with no blockers) still leaves the bot alive.
- **A fragile kill.** While the reserve is spare, a two-turn swing whose
  NEXT stops covering the defender's life once any one of the bot's
  survivors is gone (`fragileNext`) ranks behind one that doesn't
  (`swingKey.fragile`, after the turns and before the free kills). A
  swing that makes the kill robust is not refused for a free kill
  (`RaceRefusesFreeKills`): Bolg's death to Vorinclex is what keeps
  Vorinclex off Rendmaw.
- **No attack-count trigger.** A swing that brings the bot's attackers to
  an opponent's attack-count trigger (Aurelia, the Law Above's three or
  five) counts as fragile whatever its NEXT (`swingPunished`):
  `attackPunisherGate` would keep the attacker that sets it off home, and
  the race would go out half declared (curated seed 2020204, seating B).
- **Menace needs two blockers** in the race's defender model
  (`blockToSurvive`, CR 702.111b). It used to let one creature chump a
  menace attacker, so Dockside alone "stopped" Rendmaw and the defender
  kept two blockers it would have had to spend.

Every swing still has to pass the race's own crack-back check, so this
only chooses among swings the race would already send. In the window the
bot now adds Rendmaw after the Bird ("2 now + 3 next turn"), and the
strength position passes. `BaselineConfig()` turns it off;
`heuristic-raceholdsreserve` seats today's heuristic with it off.
