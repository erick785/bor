package eth

import (
	"math/big"
	"testing"
)

func TestParsePeerScenario(t *testing.T) {
	const victim = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	tests := []struct {
		name    string
		enabled string
		network string
		victims string
		offset  string
		wantErr bool
	}{
		{name: "disabled", enabled: "0"},
		{name: "enabled", enabled: "1", network: "1714", victims: victim, offset: "10000000"},
		{name: "missing network", enabled: "1", victims: victim, offset: "10000000", wantErr: true},
		{name: "missing victim", enabled: "1", network: "1714", offset: "10000000", wantErr: true},
		{name: "malformed victim", enabled: "1", network: "1714", victims: "not-a-node-id", offset: "10000000", wantErr: true},
		{name: "oversized offset", enabled: "1", network: "1714", victims: victim, offset: "1267650600228229401496703205376", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := parsePeerScenario(test.enabled, test.network, test.victims, test.offset)
			if (err != nil) != test.wantErr {
				t.Fatalf("parsePeerScenario() error = %v, wantErr %v", err, test.wantErr)
			}
			if test.name == "enabled" && (cfg.networkID != 1714 || cfg.tdOffset.Cmp(big.NewInt(10000000)) != 0 || len(cfg.victims) != 1) {
				t.Fatalf("unexpected scenario config: %#v", cfg)
			}
		})
	}
}
