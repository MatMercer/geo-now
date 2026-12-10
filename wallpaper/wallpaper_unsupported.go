//go:build !darwin

package wallpaper

func set(string) error {
	return ErrUnsupported
}
