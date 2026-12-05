package effects

// kitchen_sink_knights.go — the six Knights of the Kitchen Sink (Unstable, S82
// gap7 f168 and f169, #6479): "First strike, protection from <a fact of the
// printing or the name>". They differ in the one word, so they share one
// Spec.

// KnightOfTheKitchenSink is the catalog row of one Knight of the Kitchen Sink
// ({W}{W}, 2/2 Artifact Creature — Cyborg Knight): first strike and the one
// protection the printing prints. The protection is a token of the closed
// grammar (game.ParseProtectionQuality), so the engine enforces it: "Nothing
// with <that> can block, target, deal damage to, or attach to this creature"
// (CR 702.16b-f).
func KnightOfTheKitchenSink(oracleID, protection string) Spec {
	return Spec{
		OracleID:        oracleID,
		Name:            "Knight of the Kitchen Sink",
		Completeness:    CompletenessFull,
		PrintedKeywords: []string{"first strike", protection},
	}
}
