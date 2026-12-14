package assist

import (
	"testing"

	"tie/config"
)

func TestRestartItemsNameTheServer(t *testing.T) {
	items := RestartItems([]config.MenuItem{{Label: "Restart", Action: "restartServer"}}, "gopls")
	want := "Restart gopls"

	if len(items) != 1 || items[0].Label != want || items[0].Action != "restartServer" {
		t.Fatalf("items %+v, want label %q", items, want)
	}
}
