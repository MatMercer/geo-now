//go:build !darwin

package power

func displaysAsleep() bool { return false }
