package views

import (
	"testing"

	"syncmaid/internal/appcore"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// Live destination counters show "done / planned" once the plan is known.
func TestLiveRunTableShowsDoneOfPlanned(t *testing.T) {
	spec := theme.NewSpec(false, theme.SwissLight(), theme.SwissSharpGeometry())
	st := state.NewAppState(`D:\Data`, "test")
	st.LiveRun = &appcore.LiveRunSnapshot{
		Active:     true,
		TaskName:   "Photos",
		TotalDests: 1,
		Destinations: []appcore.LiveDestSnapshot{{ID: "d1", Name: "Destination 1", Result: syncengine.DestinationResult{
			State: syncengine.DestinationRunning,
			Progress: syncengine.TransferProgress{
				Copied: 302, PlannedCopyFiles: 18791,
				Removed: 40, RemovedDirs: 2, PlannedRemoveFiles: 1850, PlannedRemoveDirs: 2,
			},
		}}},
	}
	tester := ui.NewTester(func(c *ui.Context) { renderLiveRunPanel(c, spec, st, Actions{}) }, 1200, 400)
	tester.Frame()
	for _, want := range []string{"302 / 18791", "42 / 1852"} {
		if !tester.HasText(want) {
			t.Errorf("missing %q", want)
		}
	}
}
