package catalog

import (
	"fmt"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

func TestZZDumpCatalog(t *testing.T) {
	out := os.Getenv("CATDUMP")
	if out == "" {
		t.Skip()
	}
	f, _ := os.Create(out)
	defer f.Close()
	for s := range effects.Each() {
		k, _ := splitCatalogKey(s.OracleID)
		fmt.Fprintf(f, "%s\t%v\n", k, s.Completeness)
	}
}
