package autostart

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestLaunchAgentPlistEscapes(t *testing.T) {
	plist := launchAgentPlist("net.matbm.geowall", "/Users/me/R&D <tools>/geowall")
	if err := xml.Unmarshal(plist, new(struct{})); err != nil {
		t.Fatalf("plist is not valid XML: %v", err)
	}
	if !strings.Contains(string(plist), "<string>/Users/me/R&amp;D &lt;tools&gt;/geowall</string>") {
		t.Errorf("path not escaped:\n%s", plist)
	}
}
