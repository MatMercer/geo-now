package autostart

import "strings"

// desktopEntry returns an XDG autostart entry that runs exe. It is built on
// every OS so it can be tested anywhere; only autostart_xdg.go uses it.
func desktopEntry(name, exe string) []byte {
	return []byte("[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=" + escapeString(name) + "\n" +
		"Exec=" + quoteExecArg(exe) + "\n" +
		"X-GNOME-Autostart-enabled=true\n")
}

// quoteExecArg quotes one argument of a desktop entry's Exec key. The
// Desktop Entry Specification applies two rules: inside double quotes, ", `,
// $ and \ are escaped with a backslash; then the value as a whole is a
// string, where each backslash is escaped again. Literal % is written %%.
func quoteExecArg(arg string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range arg {
		switch r {
		case '"', '`', '$', '\\':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')
	return strings.ReplaceAll(escapeString(b.String()), "%", "%%")
}

// escapeString escapes a desktop entry string value.
func escapeString(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`, "\r", `\r`).Replace(s)
}
