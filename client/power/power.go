// Package power reports the machine's power state, so the app can stay idle
// while nobody can see the screen. Each OS has its own file; on an OS without
// one, the displays are always reported awake.
package power

// DisplaysAsleep reports whether every display is asleep: the screens were
// turned off for idleness, the lid is closed with no external display, or
// the machine is going to sleep. With no way to tell, it reports false.
func DisplaysAsleep() bool { return displaysAsleep() }
