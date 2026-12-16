package assist

import (
	"testing"

	"tie/config"
	"tie/internal/ui/icons"
)

func TestRestartItemsCarryTheRestartIconWithoutTheServerName(t *testing.T) {
	items := RestartItems([]config.MenuItem{{Label: "Restart", Action: "restartServer"}})
	want := icons.Label(icons.UI().Restart, "Restart")

	if len(items) != 1 || items[0].Label != want || items[0].Action != "restartServer" {
		t.Fatalf("items %+v, want label %q", items, want)
	}
}
