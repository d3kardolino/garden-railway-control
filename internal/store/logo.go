package store

// SettingsKeyConnection is the settings row holding the connection
// configuration. It names a serial port of one particular machine, which is
// why a restore leaves it alone unless asked to.
const SettingsKeyConnection = "connection"

// SettingsKeyLogo holds the app symbol the operator uploaded, as a square
// PNG. Without it the built-in symbol is used.
const SettingsKeyLogo = "appLogo"

// Logo returns the uploaded app symbol. ok is false while none is set.
func (s *Store) Logo() (png []byte, ok bool, err error) {
	ok, err = s.GetJSON(SettingsKeyLogo, &png)
	return png, ok && len(png) > 0, err
}

// SetLogo stores a new app symbol.
func (s *Store) SetLogo(png []byte) error {
	return s.SetJSON(SettingsKeyLogo, png)
}

// DeleteLogo goes back to the built-in symbol.
func (s *Store) DeleteLogo() error {
	_, err := s.DB.Exec(`DELETE FROM settings WHERE key = ?`, SettingsKeyLogo)
	return err
}
