package game

import "testing"

func TestZZAuditMaxGeneric(t *testing.T) {
	g, p, _ := costedTable(t, "zz-plains", "zz-plains", "zz-swamp", "zz-orzhov")
	s2 := AuditRead(g, p.ID, p.ID)
	AuditHeld(g, p.ID, &s2)
	t.Logf("maxgeneric=%d", s2.MaxGeneric)
	g2, p2, _ := costedTable(t, "zz-plains", "zz-orzhov", "zz-izzet", "zz-plains")
	s3 := AuditRead(g2, p2.ID, p2.ID)
	AuditHeld(g2, p2.ID, &s3)
	t.Logf("two signets maxgeneric=%d", s3.MaxGeneric)
}
