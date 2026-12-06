package ui

import (
	"context"
	"testing"

	"syncmaid/internal/appcore"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"

	"github.com/egoist/mygo/ui"
)

func TestTopologyLayoutDetectsCascade(t *testing.T) {
	destMedia := taskconfig.Destination{
		ID:       "d-media",
		Name:     "MediaStage",
		Strategy: taskconfig.Move,
		Target:   taskconfig.Target{Kind: "folder", Path: `D:\Staging\Media`},
		Filters:  syncengine.AllFileRules(),
	}
	destArchive := taskconfig.Destination{
		ID:       "d-archive",
		Name:     "ArchiveCopy",
		Strategy: taskconfig.Move,
		Target:   taskconfig.Target{Kind: "folder", Path: `D:\Archive`},
		Filters:  syncengine.AllFileRules(),
	}
	taskA := taskconfig.Task{
		ID:           "task-a",
		Name:         "Ingest",
		Kind:         taskconfig.Moving,
		SourcePath:   `D:\Inbox`,
		Destinations: []taskconfig.Destination{destMedia, destArchive},
	}
	taskB := taskconfig.Task{
		ID:         "task-b",
		Name:       "BackupMedia",
		Kind:       taskconfig.Sync,
		SourcePath: `d:/staging/media/`,
		Destinations: []taskconfig.Destination{
			{
				ID:       "d-nas",
				Name:     "NAS",
				Strategy: taskconfig.Mirror,
				Target:   taskconfig.Target{Kind: "folder", Path: `\\nas\Media`},
				Filters:  syncengine.AllFileRules(),
			},
		},
	}

	layout := buildTopologyLayout([]taskconfig.Task{taskA, taskB})
	foundCascadeNode := false
	for _, n := range layout.Nodes {
		if n.TaskID == taskB.ID && n.IsCascade {
			foundCascadeNode = true
			break
		}
	}
	if !foundCascadeNode {
		t.Fatalf("expected cascade node for task %s, got %+v", taskB.ID, layout.Nodes)
	}
	foundCascadeEdge := false
	for _, e := range layout.Edges {
		if e.CascadeLabel == taskB.Name {
			foundCascadeEdge = true
			break
		}
	}
	if !foundCascadeEdge {
		t.Fatalf("expected cascade edge labeled %q, got %+v", taskB.Name, layout.Edges)
	}

	a := application{
		locale: "zh-Hans",
		tasks:  &appcore.SavedTaskLibrary{Tasks: []taskconfig.Task{taskA, taskB}},
	}
	parent, ok := a.findCascadeParent(taskB)
	if !ok || parent.ID != taskA.ID {
		t.Fatalf("expected cascade parent %s, got ok=%v parent=%s", taskA.ID, ok, parent.ID)
	}
	children := a.findCascadeChildren(taskA, destMedia)
	if len(children) != 1 || children[0].ID != taskB.ID {
		t.Fatalf("expected cascade child [%s], got %+v", taskB.ID, children)
	}
	if nonCascade := a.findCascadeChildren(taskA, destArchive); len(nonCascade) != 0 {
		t.Fatalf("expected no cascade child for ArchiveCopy, got %+v", nonCascade)
	}
}

func TestGroupMirrorPathsByDirectory(t *testing.T) {
	paths := []string{
		"root1.txt",
		`OldB\a.txt`,
		"OldA/sub/1.txt",
		"OldA/sub/2.txt",
		"OldA/sub/3.txt",
		"OldB/b.txt",
		"Alpha/z.txt",
	}
	got := groupMirrorPaths(paths)
	want := []mirrorDirGroup{
		{Dir: "OldA/sub/", Count: 3},
		{Dir: "OldB/", Count: 2},
		{Dir: "(root)", Count: 1},
		{Dir: "Alpha/", Count: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("group count mismatch: got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("group[%d] = %+v, want %+v (full=%+v)", i, got[i], want[i], got)
		}
	}
}

func TestSourcePreviewTaskPanelProfileAndBuckets(t *testing.T) {
	snap := &appcore.SourceSnapshot{
		Source:      `D:\BigSource`,
		FolderCount: 4,
		TotalBytes:  1024 * 1024 * 120,
		Files: []appcore.PreviewFile{
			{Path: "Media/photo1.jpg", Size: 60 * 1024 * 1024},
			{Path: "Docs/readme.txt", Size: 40 * 1024 * 1024},
			{Path: "notes.md", Size: 20 * 1024 * 1024},
		},
		TopDirs: []appcore.PreviewDirectory{
			{Prefix: "Media/", Files: 1, Bytes: 60 * 1024 * 1024},
			{Prefix: "Docs/", Files: 1, Bytes: 40 * 1024 * 1024},
			{Prefix: "(root)", Files: 1, Bytes: 20 * 1024 * 1024},
		},
		Extensions: []appcore.PreviewExtension{
			{Text: "jpg", Count: 1},
			{Text: "txt", Count: 1},
		},
	}

	destAll := syncengine.ManualDestination{
		ID:      "d-all",
		Name:    "MirrorNAS",
		Filters: syncengine.AllFileRules(),
	}
	a := application{
		locale: "zh-Hans",
		manual: manualSession{
			kind:    taskconfig.Sync,
			source:  `D:\BigSource`,
			targets: []syncengine.ManualDestination{destAll},
		},
		sourcePreview: sourcePreviewSession{
			phase:          previewReady,
			cachedSnapshot: snap,
			result: &appcore.RoutePreview{
				SourceFiles: 3,
				FolderCount: 4,
				TotalBytes:  snap.TotalBytes,
				TopDirs:     snap.TopDirs,
				Extensions:  snap.Extensions,
				Snapshot:    snap,
				Targets: map[taskconfig.ID]appcore.PreviewSelection{
					"d-all": {Count: 3, Samples: []string{"Media/photo1.jpg", "Docs/readme.txt", "notes.md"}},
				},
			},
		},
	}

	// 1. All-files target renders Profile view with TopDirs and Extensions.
	panel := ui.NewTester(a.sourcePreviewTaskPanel, 320, 640)
	if !panel.HasText(a.tr("顶层目录分布")) || !panel.HasText(a.tr("高频扩展名")) {
		t.Fatalf("expected Profile view sections, got %v", panel.Texts())
	}
	if !panel.HasText("Media/") {
		t.Fatalf("expected Media/ directory bar in Profile view, got %v", panel.Texts())
	}

	// 2. Setting a search query switches to instant search hits.
	a.sourcePreview.searchQuery = "photo1"
	panel = ui.NewTester(a.sourcePreviewTaskPanel, 320, 640)
	if !panel.HasText(a.tr("命中 %d 项", 1)) || !panel.HasText("Media/photo1.jpg") {
		t.Fatalf("expected search hit in panel, got %v", panel.Texts())
	}
	a.sourcePreview.searchQuery = ""

	// 3. Adding a filtered target switches away from Profile to Sampled Buckets.
	extTxt := "txt"
	destFiltered := syncengine.ManualDestination{
		ID:   "d-txt",
		Name: "OnlyDocs",
		Filters: []taskconfig.Rule{
			{Kind: "extension", Extension: &extTxt},
		},
	}
	a.manual.targets = []syncengine.ManualDestination{destFiltered, destAll}
	a.sourcePreview.result.Targets = map[taskconfig.ID]appcore.PreviewSelection{
		"d-txt": {Count: 1, Samples: []string{"Docs/readme.txt"}},
		"d-all": {Count: 3, Samples: []string{"Media/photo1.jpg", "Docs/readme.txt", "notes.md"}},
	}
	panel = ui.NewTester(a.sourcePreviewTaskPanel, 320, 640)
	if panel.HasText(a.tr("顶层目录分布")) {
		t.Fatalf("expected Profile view to yield to Sampled Buckets when filtered, got %v", panel.Texts())
	}
	if !panel.HasText("OnlyDocs") || !panel.HasText("MirrorNAS") {
		t.Fatalf("expected bucket headings in Sampled Buckets view, got %v", panel.Texts())
	}
}

func TestPorcelainScrollDynamicGutter(t *testing.T) {
	var state ui.ScrollState
	contentHeight := float32(80)
	view := func(c *ui.Context) {
		porcelainScroll(c, &state, func() {
			ui.Box(c).FillWidth().Height(contentHeight).Label("inner-content")
		}).Size(300, 160)
	}

	tt := ui.NewTester(view, 300, 160)
	tt.Frame()
	if state.MaxY != 0 {
		t.Fatalf("expected no overflow for short content, got MaxY=%v", state.MaxY)
	}
	rc, ok := tt.Find("inner-content")
	if !ok || rc.W != 300 {
		t.Fatalf("expected full width 300 without scrollbar gutter, got ok=%v rect=%+v", ok, rc)
	}

	contentHeight = 320
	tt.Frame()
	if state.MaxY <= 0 {
		t.Fatalf("expected overflow MaxY > 0 after content grew, got %v", state.MaxY)
	}
	tt.Frame()
	rc, ok = tt.Find("inner-content")
	if !ok || rc.W != 300-scrollbarGutterWidth {
		t.Fatalf("expected width %v when scrollbar gutter active, got ok=%v rect=%+v", 300-scrollbarGutterWidth, ok, rc)
	}
}

func TestEmbeddedDestinationWorkspaceAndPreviewLinkage(t *testing.T) {
	taskID := taskconfig.NewID()
	destID := taskconfig.NewID()
	extPng := "png"
	task := taskconfig.Task{
		ID:         taskID,
		Name:       "Eagle",
		Kind:       taskconfig.Sync,
		Trigger:    taskconfig.Trigger{Kind: "manual"},
		SourcePath: `D:\BigSource`,
		Destinations: []taskconfig.Destination{{
			ID:       destID,
			Name:     "ImagesOnly",
			Strategy: taskconfig.AddOnly,
			Target:   taskconfig.Target{Kind: "local", Path: `D:\Target\Images`},
			Filters:  []taskconfig.Rule{{Kind: "extension", Extension: &extPng}},
		}},
	}
	snap := &appcore.SourceSnapshot{
		Source:      `D:\BigSource`,
		FolderCount: 2,
		TotalBytes:  3072,
		Files: []appcore.PreviewFile{
			{Path: "Media/a.png", Size: 1024},
			{Path: "Media/b.jpg", Size: 1024},
			{Path: "Docs/readme.txt", Size: 1024},
		},
		Extensions: []appcore.PreviewExtension{
			{Text: "png", Count: 1},
			{Text: "jpg", Count: 1},
			{Text: "txt", Count: 1},
		},
	}

	a := &application{
		locale: "zh-Hans",
		tasks:  &appcore.SavedTaskLibrary{Tasks: []taskconfig.Task{task}},
	}
	a.manual.onEdit = a.manualEdited
	a.editCard(taskID, destID)
	if !a.cards.editor || !a.cards.destinations || !a.sourcePreview.open {
		t.Fatalf("expected embedded workspace and source preview to open: editor=%t dest=%t preview=%t", a.cards.editor, a.cards.destinations, a.sourcePreview.open)
	}

	a.sourcePreview.phase = previewReady
	a.sourcePreview.cachedSnapshot = snap
	q, err := a.previewDraft()
	if err != nil {
		t.Fatal(err)
	}
	res, err := appcore.EvaluateSourceSnapshot(context.Background(), snap, q)
	if err != nil {
		t.Fatal(err)
	}
	a.sourcePreview.result = res

	renderDetail := func(c *ui.Context) {
		c.SetTheme(&porcelain)
		ui.Column(c).Fill().Children(func() {
			a.selectedTaskDetailView(c, task, 1040)
		})
	}

	tt := ui.NewTester(renderDetail, 1040, 640)
	for _, want := range []string{
		"← " + a.tr("返回目标列表"),
		a.tr("源预览"),
		a.tr("正在编辑：%s", "ImagesOnly"),
		a.tr("+ 点击直接加入规则"),
		"1 (33.3%)",
	} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in workspace+preview view: %v", want, tt.Texts())
		}
	}

	// Clicking .jpg in the Source Preview sidebar toggles it in the active destination's filter rules.
	tt.Click(".jpg")
	if len(a.manual.filterEditor.Groups[0].Rows) != 2 {
		t.Fatalf("expected 2 filter rules after clicking .jpg, got %d", len(a.manual.filterEditor.Groups[0].Rows))
	}
	tt = ui.NewTester(renderDetail, 1040, 640)
	if !tt.HasText("2 (66.7%)") {
		t.Fatalf("expected live match count 2 (66.7%%), got %v", tt.Texts())
	}

	// Clicking .jpg again removes it.
	tt.Click(".jpg")
	if len(a.manual.filterEditor.Groups[0].Rows) != 1 {
		t.Fatalf("expected 1 filter rule after toggling .jpg off, got %d", len(a.manual.filterEditor.Groups[0].Rows))
	}

	// Searching in Source Preview while editing shows per-file match/miss badges.
	a.sourcePreview.searchQuery = "."
	tt = ui.NewTester(renderDetail, 1040, 640)
	if !tt.HasText(a.tr("✓ 命中")) || !tt.HasText(a.tr("✕ 未命中")) {
		t.Fatalf("expected live match/miss badges during search, got %v", tt.Texts())
	}
	a.sourcePreview.searchQuery = ""

	// Clicking back returns to destination list and discards unsaved edits.
	tt = ui.NewTester(renderDetail, 1040, 640)
	tt.Click("← " + a.tr("返回目标列表"))
	if a.cards.editor || a.manual.dirty {
		t.Fatalf("expected back button to close workspace and discard edits: editor=%t dirty=%t", a.cards.editor, a.manual.dirty)
	}
}

func rectsOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func TestTaskHeroNotchCardDoesNotOverlapWhenSourcePreviewOpen(t *testing.T) {
	cron := "1 * * * *"
	taskID := taskconfig.ID("task-eagle")
	destID := taskconfig.ID("dest-nas")
	task := taskconfig.Task{
		ID:         taskID,
		Name:       "Eagle",
		Kind:       taskconfig.Sync,
		SourcePath: `G:\EagleRes\`,
		Trigger:    taskconfig.Trigger{Kind: "scheduled", CronExpression: &cron},
		Destinations: []taskconfig.Destination{{
			ID:       destID,
			Name:     "NAS",
			Strategy: taskconfig.AddOnly,
			Target:   taskconfig.Target{Kind: "folder", Path: `D:\Target\Eagle`},
			Filters:  syncengine.AllFileRules(),
		}},
	}

	assertHeroNoOverlap := func(name string, w, h int, editDest bool) {
		t.Helper()
		a := &application{
			locale: "zh-Hans",
			tasks:  &appcore.SavedTaskLibrary{Tasks: []taskconfig.Task{task}},
		}
		a.manual.onEdit = a.manualEdited
		if editDest {
			a.editCard(taskID, destID)
		} else {
			a.selectManual(taskID)
			a.sourcePreview.open = true
		}

		tt := ui.NewTester(a.manualView, w, h)
		ctaRect, ok := tt.Find("▶ " + a.tr("运行"))
		if !ok {
			t.Fatalf("%s: CTA button not found", name)
		}

		leftLabels := []string{
			a.tr("编辑任务"),
			a.tr("源预览"),
			"+ " + a.tr("添加目标"),
		}
		leftRects := make([]ui.Rect, 0, len(leftLabels))
		for _, label := range leftLabels {
			r, found := tt.Find(label)
			if !found {
				t.Fatalf("%s: left-footer button %q not found", name, label)
			}
			if r.X+r.W > ctaRect.X+0.5 {
				t.Fatalf("%s: %q (%+v) overflows CTA (%+v)", name, label, r, ctaRect)
			}
			leftRects = append(leftRects, r)
		}
		for i := 0; i < len(leftRects); i++ {
			for j := i + 1; j < len(leftRects); j++ {
				if rectsOverlap(leftRects[i], leftRects[j]) {
					t.Fatalf("%s: left-footer buttons %q (%+v) and %q (%+v) overlap", name, leftLabels[i], leftRects[i], leftLabels[j], leftRects[j])
				}
			}
		}
	}

	assertHeroNoOverlap("narrow-960-preview", 960, 720, false)
	assertHeroNoOverlap("narrow-960-preview-edit", 960, 720, true)
	assertHeroNoOverlap("wide-1280-preview", 1280, 720, false)
}

func TestDisabledButtonsDoNotReactToHover(t *testing.T) {
	taskID := taskconfig.ID("task-eagle")
	destID := taskconfig.ID("dest-nas")
	task := taskconfig.Task{
		ID:         taskID,
		Name:       "Eagle",
		Kind:       taskconfig.Sync,
		SourcePath: `G:\EagleRes\`,
		Destinations: []taskconfig.Destination{{
			ID:       destID,
			Name:     "NAS",
			Strategy: taskconfig.AddOnly,
			Target:   taskconfig.Target{Kind: "folder", Path: `D:\Target\Eagle`},
			Filters:  syncengine.AllFileRules(),
		}},
	}

	a := &application{
		locale: "zh-Hans",
		tasks:  &appcore.SavedTaskLibrary{Tasks: []taskconfig.Task{task}},
	}
	a.manual.onEdit = a.manualEdited
	a.editCard(taskID, destID)

	tt := ui.NewTester(a.manualView, 1280, 720)
	tt.Move(0, 0)
	beforeImg := tt.Image()
	beforePix := append([]byte(nil), beforeImg.Pix...)
	stride := beforeImg.Stride

	disabledLabels := []string{
		a.tr("编辑任务"),
		"+ " + a.tr("新建任务"),
		"▶ " + a.tr("运行"),
	}
	for _, label := range disabledLabels {
		r, found := tt.Find(label)
		if !found {
			t.Fatalf("disabled button %q not found", label)
		}
		info, ok := tt.Access(label)
		if !ok || !info.Disabled {
			t.Fatalf("expected button %q to be disabled in access tree: ok=%t info=%+v", label, ok, info)
		}

		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		afterImg := tt.Image()

		x0, y0 := int(r.X), int(r.Y)
		x1, y1 := int(r.X+r.W), int(r.Y+r.H)
		diffs := 0
		for y := y0; y < y1; y++ {
			rowOff := y * stride
			for x := x0; x < x1; x++ {
				off := rowOff + x*4
				if afterImg.Pix[off] != beforePix[off] ||
					afterImg.Pix[off+1] != beforePix[off+1] ||
					afterImg.Pix[off+2] != beforePix[off+2] ||
					afterImg.Pix[off+3] != beforePix[off+3] {
					diffs++
				}
			}
		}
		if diffs > 0 {
			t.Fatalf("disabled button %q changed %d pixels inside rect %+v on hover", label, diffs, r)
		}
		tt.Move(0, 0)
	}
}
