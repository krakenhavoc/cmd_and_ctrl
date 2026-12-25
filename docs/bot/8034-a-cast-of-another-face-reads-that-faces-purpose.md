# A cast of another face reads that face's purpose (#8034, S75)

`castFaceOf` builds the face a cast names and drops the card's purpose,
rows and abilities, which are the front face's. Nothing took their place,
so every second face (an aftermath half, an MDFC back, an adventure) was
priced at the flat cast rate. The view now stamps a castable face's own
declared purpose on that face (`CardFaceView.purpose`, read off the face's
catalog key, [protocol.md](../protocol.md)), and with
`Config.FaceCastReadsPurpose` (`face_purpose.go`) a cast of that face is
priced by it. In #3615 judged68 (`judged-506f1cd3-1633-s3`) the bot was on
2 life, heads-up against Hideous Taskmaster 7/2 and Eldrazi Displacer 3/3,
neither flying. Earth for X=3 from its graveyard was +3.00 "cast spell",
Genesis Hydra (+3.70) was cast, and the bot died to the board Earth wipes.
`BaselineConfig()` turns it off, `heuristic-without:FaceCastReadsPurpose`
in the arena.
