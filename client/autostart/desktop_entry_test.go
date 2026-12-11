package autostart

import "testing"

func TestQuoteExecArg(t *testing.T) {
	tests := []struct{ in, want string }{
		{`/usr/bin/geo-wall`, `"/usr/bin/geo-wall"`},
		{`/home/me/my apps/geo-wall`, `"/home/me/my apps/geo-wall"`},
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
	got := string(desktopEntry("geo-wall", "/usr/bin/geo-wall"))
	want := "[Desktop Entry]\nType=Application\nName=geo-wall\nExec=\"/usr/bin/geo-wall\"\nX-GNOME-Autostart-enabled=true\n"
	if got != want {
		t.Errorf("desktopEntry = %q, want %q", got, want)
	}
}
