//go:build integration_test

package general_panel

// ScrollPosition ONLY FOR INTEGRATION TEST USE
// Reads the real widget.List, for the reason given on the Layout panel's
// accessor of the same name.
func (this *GeneralPanel) ScrollPosition() (int, int) {
	return this.scroll.Position.First, this.scroll.Position.Offset
}
