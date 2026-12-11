package autostart

import "testing"

func TestQuoteExecArg(t *testing.T) {
	tests := []struct{ in, want string }{
		{`/usr/bin/geowall`, `"/usr/bin/geowall"`},
		{`/home/me/my apps/geowall`, `"/home/me/my apps/geowall"`},
		{`/opt/a"b`, `"/opt/a\\"b"`},
		{`/opt/$HOME`, `"/opt/\\$HOME"`},
		{`/opt/back\slash`, `"/opt/back\\\\slash"`},
		{`/opt/100%`, `"/opt/100%%"`},
	}
	for _, tt := range tests {
		if got := quoteExecArg(tt.in); got != tt.want {
			t.Errorf("quoteExecArg(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestDesktopEntry(t *testing.T) {
	got := string(desktopEntry("geowall", "/usr/bin/geowall"))
	want := "[Desktop Entry]\nType=Application\nName=geowall\nExec=\"/usr/bin/geowall\"\nX-GNOME-Autostart-enabled=true\n"
	if got != want {
		t.Errorf("desktopEntry = %q, want %q", got, want)
	}
}
