package config

import "testing"

func TestValidateConfigBandwidthLimit(t *testing.T) {
	for limit, ok := range map[string]bool{"": true, "-1": true, "1000": true, "10MB": false, "1.5": false, "-50": false, "3000000000": false} {
		err := validateConfig(&PolicyConfig{Name: "p", BandWidthLimit: limit})
		if (err == nil) != ok {
			t.Errorf("bandwidth_limit %q: valid=%v, got error %v", limit, ok, err)
		}
	}
}
