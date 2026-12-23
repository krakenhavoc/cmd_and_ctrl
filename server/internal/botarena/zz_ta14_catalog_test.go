package botarena_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards"
)

func TestTA14Catalog(t *testing.T) {
	p := os.Getenv("TA14_CATALOG")
	if p == "" {
		t.Skip("probe")
	}
	f, _ := os.Create(p)
	defer f.Close()
	for _, s := range effects.All() {
		fmt.Fprintf(f, "%s\t%s\t%v\n", s.OracleID, s.Name, s.Completeness)
	}
}
