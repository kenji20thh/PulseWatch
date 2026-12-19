package incidents

import (
	"testing"

	"github.com/pulsewatch/backend/internal/models"
)

func TestDecide(t *testing.T) {
	crit, minor := models.SeverityCritical, models.SeverityMinor
	cases := []struct {
		name    string
		active  string
		h       Health
		want    Action
		wantSev string
	}{
		{"no incident, healthy", "", OK, ActNone, ""},
		{"no incident, failing below threshold", "", Unconfirmed, ActNone, ""},
		{"no incident, slow below threshold", "", Recovering, ActNone, ""},
		{"outage opens critical", "", Down, ActOpen, crit},
		{"confirmed slowness opens minor", "", Slow, ActOpen, minor},
		{"critical + still down does nothing (deduplicated)", crit, Down, ActNone, ""},
		{"critical + unconfirmed does nothing", crit, Unconfirmed, ActNone, ""},
		{"critical + recovery resolves", crit, OK, ActResolve, ""},
		{"critical + responds slowly resolves outage", crit, Recovering, ActResolve, ""},
		{"critical + confirmed slow downgrades", crit, Slow, ActDowngrade, minor},
		{"minor + still slow does nothing", minor, Slow, ActNone, ""},
		{"minor + healthy resolves", minor, OK, ActResolve, ""},
		{"minor + down escalates", minor, Down, ActEscalate, crit},
		{"minor + unconfirmed failure does nothing", minor, Unconfirmed, ActNone, ""},
	}
	for _, c := range cases {
		act, sev := Decide(c.active, c.h)
		if act != c.want || sev != c.wantSev {
			t.Errorf("%s: got (%d,%q) want (%d,%q)", c.name, act, sev, c.want, c.wantSev)
		}
	}
}

func TestTitle(t *testing.T) {
	if got := Title("API", models.SeverityCritical); got != "API is down" {
		t.Errorf("got %q", got)
	}
	if got := Title("API", models.SeverityMinor); got != "API is responding slowly" {
		t.Errorf("got %q", got)
	}
}
