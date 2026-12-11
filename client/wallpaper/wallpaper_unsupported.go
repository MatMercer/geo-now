//go:build !darwin

package wallpaper

func displays() ([]Display, error) {
	return nil, ErrUnsupported
}

func setFor(Display, string) error {
	return ErrUnsupported
}
