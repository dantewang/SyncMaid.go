package views

import (
	"testing"

	"syncmaid/internal/appcore"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// Engine-provided labels (destination state, stage) must pass through T.
func TestLiveRunPanelTranslatesEngineLabels(t *testing.T) {
	spec := theme.NewSpec(false, theme.SwissLight(), theme.SwissSharpGeometry())
	st := state.NewAppState(`D:\Data`, "test")
	st.LiveRun = &appcore.LiveRunSnapshot{
		Active:     true,
		TaskName:   "Photos",
		TotalDests: 1,
		Stage:      "扫描源文件夹",
		Destinations: []appcore.LiveDestSnapshot{
			{ID: "d1", Name: "Destination 1", Result: syncengine.DestinationResult{State: syncengine.DestinationIncomplete}},
		},
	}
	act := Actions{T: func(s string) string { return "<" + s + ">" }}
	tester := ui.NewTester(func(c *ui.Context) { renderLiveRunPanel(c, spec, st, act) }, 1200, 400)
	tester.Frame()
	for _, want := range []string{"<部分完成>", "<扫描源文件夹>"} {
		if !tester.HasText(want) {
			t.Errorf("label %q not translated", want)
		}
	}
}
