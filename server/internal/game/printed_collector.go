package game

// printed_collector.go — the collector number of a card's printing as a
// number (S7-10, S82 gap7 f168): "protection from odd collector numbers"
// and "from even collector numbers" (Knight of the Kitchen Sink), and the
// "collector number of the chosen value" of an Ineffable Blessing.

// CollectorNumberValue is the number part of a printing's collector number:
// its leading decimal digits, so "113e" is 113 and "147b" is 147. ok is
// false for a printing with no collector number, and for one that does not
// start with a digit ("★", "A-12"): such a number is neither odd nor even.
func CollectorNumberValue(p *PrintedFacts) (n int, ok bool) {
	if p == nil {
		return 0, false
	}
	for _, r := range p.CollectorNumber {
		if r < '0' || r > '9' {
			break
		}
		n, ok = n*10+int(r-'0'), true
		if n > 1<<30 {
			return 0, false
		}
	}
	return n, ok
}

// PrintedCollectorNumber is the number part of c's printing's collector
// number (CollectorNumberValue); ok is false for a card with no printing.
func (c *Card) PrintedCollectorNumber() (int, bool) { return CollectorNumberValue(c.Facts()) }
