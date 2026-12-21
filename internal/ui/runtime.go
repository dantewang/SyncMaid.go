package ui

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"syncmaid/internal/appcore"
	"syncmaid/internal/filefilter"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/taskstore"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"
	"syncmaid/internal/ui/views"
	"syncmaid/internal/winutil"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"golang.org/x/sys/windows"
)

// Controller owns the application runtime, single-instance lock, window, tray,
// serial sync worker, and Watch/Cron schedulers.
type Controller struct {
	assets  Assets
	install winutil.Installation
	catalog *Catalog

	win           *mygo.Window
	tray          *mygo.Tray
	activation    *winutil.ActivationServer
	settingsStore *winutil.CommonSettingsStore
	historyStore  *appcore.RunHistoryStore

	st *state.AppState

	runMu     sync.Mutex
	runActive bool
	runCancel context.CancelFunc
	runQueue  []queuedRun

	schedMu     sync.Mutex
	schedCancel context.CancelFunc

	dryRunCancel context.CancelFunc
}

type queuedRun struct {
	TaskID    taskconfig.ID
	Automatic bool
	Origin    appcore.TriggerOrigin
}

func runApp(assets Assets) int {
	return winutil.RunStartup(func() error {
		install, err := winutil.CurrentInstallation()
		if err != nil {
			return err
		}
		if err := winutil.PrepareDataDirectory(install.Data); err != nil {
			return err
		}
		owner, err := winutil.AcquireOwnership(install)
		if err != nil {
			if errors.Is(err, winutil.ErrOccupied) {
				if notifyErr := winutil.NotifyInstallation(install); notifyErr == nil {
					return nil
				}
			}
			return err
		}
		defer owner.Close()

		cat, err := LoadCatalog(assets.Locales, install.Data, mygo.App.Locale())
		if err != nil {
			return err
		}

		ctrl := &Controller{
			assets:  assets,
			install: install,
			catalog: cat,
			st:      state.NewAppState(winutil.PathLabel(install.Data), resolveAppVersion(assets.MygoJSON)),
		}
		ctrl.st.LocaleTag = cat.Tag()
		ctrl.loadInitialState()
		defer ctrl.closeHistoryStore()

		act, err := winutil.StartActivation(owner.DataDirectory().Key, func() {
			ctrl.dispatch(func() {
				if ctrl.win != nil {
					ctrl.win.Show()
					ctrl.win.Focus()
				}
			})
		})
		if err == nil {
			ctrl.activation = act
			defer act.Close()
		}

		mygo.App.WhenReady(func() {
			ctrl.setupWindowAndTray()
			ctrl.rebuildSchedulers()
		})
		return mygo.App.Run()
	}, func(notice winutil.StartupNotice) error {
		titlePtr, err := windows.UTF16PtrFromString(notice.Title)
		if err != nil {
			return err
		}
		msgPtr, err := windows.UTF16PtrFromString(notice.Message)
		if err != nil {
			return err
		}
		_, err = windows.MessageBox(0, msgPtr, titlePtr, windows.MB_OK|windows.MB_ICONERROR)
		return err
	})
}

func (ctrl *Controller) loadInitialState() {
	ctrl.settingsStore = winutil.LoadCommonSettings(ctrl.install.Data)
	ctrl.st.Settings = ctrl.settingsStore.Value
	ctrl.st.SettingsErr = ctrl.settingsStore.Err
	ctrl.st.ThemeDark = ctrl.st.Settings.ThemeDark
	ctrl.st.GeometryModern = ctrl.st.Settings.GeometryModern

	if entry, err := winutil.CurrentStartupEntry(ctrl.install); err == nil {
		if st, err := entry.Status(); err == nil {
			ctrl.st.StartupStatus = st
		}
	}

	ctrl.closeHistoryStore()
	ctrl.historyStore = appcore.LoadRunHistory(ctrl.install.Data)
	ctrl.st.History = ctrl.historyStore.Snapshot()

	lib, err := appcore.LoadSavedTasks(ctrl.install.Data)
	if err != nil {
		var le *taskstore.LoadError
		if errors.As(err, &le) {
			ctrl.st.LoadErr = le
		} else {
			ctrl.setToast(err.Error(), true, false)
		}
		return
	}
	ctrl.st.Library = lib
	ctrl.st.LoadErr = nil
	if len(lib.Tasks) > 0 {
		ctrl.st.ForceSelectTask(lib.Tasks[0].ID)
	}
}

func (ctrl *Controller) setupWindowAndTray() {
	ctrl.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             "SyncMaid",
		Width:             1180,
		Height:            760,
		MinWidth:          960,
		MinHeight:         620,
		Hidden:            ctrl.st.Settings.StartMinimized,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		Content: ui.View(func(c *ui.Context) {
			views.RenderApp(c, ctrl.activeThemeSpec(), ctrl.st, ctrl.actions())
		}),
	})
	_ = ctrl.win.SetIcon(ctrl.assets.AppIcon)

	ctrl.win.OnClose(func(e *mygo.CloseEvent) {
		ctrl.st.Modal.DeclineMirror()
		if ctrl.st.Settings.CloseToTray {
			e.PreventDefault()
			ctrl.win.Hide()
			return
		}
		ctrl.shutdownWorkers()
	})

	ctrl.win.OnClosed(func() {
		ctrl.shutdownWorkers()
		if ctrl.tray != nil {
			ctrl.tray.Destroy()
		}
		mygo.App.Quit()
	})

	menu := mygo.NewMenu([]*mygo.MenuItem{
		{
			ID:    "show",
			Label: ctrl.t("Show main window"),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				ctrl.win.Show()
				ctrl.win.Focus()
			},
		},
		mygo.Separator(),
		{
			ID:    "exit",
			Label: ctrl.t("Exit"),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				ctrl.st.Settings.CloseToTray = false
				ctrl.st.Modal.DeclineMirror()
				ctrl.shutdownWorkers()
				ctrl.win.Close()
			},
		},
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "syncmaid",
		Icon:    ctrl.assets.AppIcon,
		ToolTip: "SyncMaid",
		Menu:    menu,
	})
	if err == nil {
		ctrl.tray = tray
		tray.OnClick(func() {
			ctrl.dispatch(func() {
				if ctrl.win != nil {
					ctrl.win.Show()
					ctrl.win.Focus()
				}
			})
		})
	}
}

func (ctrl *Controller) activeThemeSpec() *theme.Spec {
	pal := theme.SwissLight()
	if ctrl.st.ThemeDark {
		pal = theme.SwissDark()
	}
	geom := theme.SwissSharpGeometry()
	if ctrl.st.GeometryModern {
		geom = theme.ModernSoftGeometry()
	}
	return theme.NewSpec(ctrl.st.ThemeDark, pal, geom)
}

func (ctrl *Controller) t(key string) string {
	if ctrl.catalog != nil {
		return ctrl.catalog.Lookup(key)
	}
	return key
}

func (ctrl *Controller) dispatch(fn func()) {
	if ctrl.win != nil {
		ctrl.win.Update(fn)
	} else {
		fn()
	}
}

// toastTTL is how long non-error toasts stay up; errors stay until replaced
// or until the next run starts.
const toastTTL = 5 * time.Second

// showRunEnd shows a job's result without letting a later success in the same
// batch hide an earlier failure (a new batch clears the toast in enqueueRun).
func (ctrl *Controller) showRunEnd(msg string, isErr, isWarn bool) {
	if !isErr && ctrl.st.Toast != nil && ctrl.st.Toast.IsError {
		return
	}
	ctrl.setToast(msg, isErr, isWarn)
}

// failedDestinations lists, in task order, destinations that ended unfinished.
func failedDestinations(q syncengine.ManualTaskRequest, results syncengine.MultipleResult) []string {
	var names []string
	for _, d := range q.Destinations {
		switch results[d.ID].State {
		case syncengine.DestinationFailed, syncengine.DestinationIncomplete, syncengine.DestinationInterrupted:
			names = append(names, results[d.ID].Name)
		}
	}
	return names
}

func (ctrl *Controller) setToast(msg string, isErr bool, isWarn bool) {
	toast := &state.ToastState{Message: msg, IsError: isErr, IsWarn: isWarn}
	ctrl.st.Toast = toast
	if !isErr && ctrl.win != nil {
		time.AfterFunc(toastTTL, func() {
			ctrl.dispatch(func() {
				if ctrl.st.Toast == toast {
					ctrl.st.Toast = nil
				}
			})
		})
	}
}

// runEndToast describes how a run ended in user terms instead of raw Go errors.
// failedDests names the destinations that did not finish, for multi-destination tasks.
func runEndToast(taskName string, failedDests []string, runErr error, t func(string) string) (msg string, isErr, isWarn bool) {
	switch {
	case runErr == nil:
		return taskName + ": " + t("完成"), false, false
	case errors.Is(runErr, syncengine.ErrMirrorDeclined):
		return taskName + ": " + t(syncengine.ErrMirrorDeclined.Error()), false, true
	case errors.Is(runErr, context.Canceled):
		return taskName + ": " + t("已停止"), false, true
	default:
		summary, _ := appcore.ClassifySyncError(runErr.Error())
		msg = taskName + ": " + t("失败")
		if len(failedDests) > 0 {
			msg += " (" + strings.Join(failedDests, ", ") + ")"
		}
		return msg + " · " + t(summary), true, false
	}
}

func (ctrl *Controller) saveCommonSettings() {
	ctrl.st.Settings.ThemeDark = ctrl.st.ThemeDark
	ctrl.st.Settings.GeometryModern = ctrl.st.GeometryModern
	if ctrl.settingsStore == nil {
		return
	}
	if err := ctrl.settingsStore.Save(ctrl.st.Settings); err != nil {
		ctrl.st.SettingsErr = err
		ctrl.setToast(err.Error(), true, false)
		return
	}
	ctrl.st.Settings = ctrl.settingsStore.Value
	ctrl.st.SettingsErr = nil
}

func (ctrl *Controller) actions() views.Actions {
	return views.Actions{
		T:      ctrl.t,
		Lookup: ctrl.t,
		OnMinimize: func() {
			if ctrl.win != nil {
				ctrl.win.Minimize()
			}
		},
		OnMaximize: func() {
			if ctrl.win != nil {
				ctrl.win.ToggleMaximize()
			}
		},
		OnClose: func() {
			if ctrl.win != nil {
				ctrl.win.Close()
			}
		},
		OnToggleTheme: func() {
			ctrl.st.ThemeDark = !ctrl.st.ThemeDark
			ctrl.saveCommonSettings()
		},
		OnToggleGeometry: func() {
			ctrl.st.GeometryModern = !ctrl.st.GeometryModern
			ctrl.saveCommonSettings()
		},
		OnNavigate: func(nav state.NavSection) {
			ctrl.st.DryRun.Active = false
			ctrl.st.ActiveNav = nav
		},
		OnSelectTask: func(id taskconfig.ID) {
			ctrl.st.DryRun.Active = false
			ctrl.st.SelectTask(id)
			ctrl.rebuildSchedulers()
		},
		OnNewTask: func() {
			if ctrl.st.IsLiveRunning() {
				ctrl.setToast(ctrl.t("任务运行中，已锁定任务与目标编辑及保存。"), false, true)
				return
			}
			ctrl.st.DryRun.Active = false
			ctrl.st.StartNewTaskDraft()
		},
		OnToggleEditTask: func() {
			if ctrl.st.IsLiveRunning() {
				return
			}
			ctrl.st.EditingTaskInfo = !ctrl.st.EditingTaskInfo
		},
		OnToggleEditDest: func(destID taskconfig.ID) {
			if ctrl.st.IsLiveRunning() {
				return
			}
			if ctrl.st.EditingDestID == destID {
				ctrl.st.EditingDestID = ""
			} else {
				ctrl.st.EditingDestID = destID
			}
		},
		OnSaveDraft:    func() { ctrl.saveDraft() },
		OnDiscardDraft: func() { ctrl.st.ForceSelectTask(ctrl.st.SelectedTaskID); ctrl.rebuildSchedulers() },
		OnRequestDelete: func(kind state.DeleteTargetKind, id taskconfig.ID, idx int, name string) {
			ctrl.st.Modal = state.ModalState{
				Kind:       state.ModalConfirmDelete,
				DeleteKind: kind,
				DeleteID:   id,
				DeleteIdx:  idx,
				DeleteName: name,
			}
			ctrl.rebuildSchedulers()
		},
		OnBrowseSource: func() { ctrl.browseDir(func(p string) { ctrl.st.Draft.SourcePath = p; ctrl.st.Draft.Dirty = true }) },
		OnBrowseDest: func(idx int) {
			ctrl.browseDir(func(p string) {
				if ctrl.st.Draft != nil && idx >= 0 && idx < len(ctrl.st.Draft.Destinations) {
					ctrl.st.Draft.Destinations[idx].TargetPath = p
					ctrl.st.Draft.Dirty = true
				}
			})
		},
		OnDraftChanged:    func() { ctrl.reevaluateDryRun() },
		OnOpenRegexReview: func(taskID, destID taskconfig.ID) { ctrl.openRegexReview(taskID, destID) },
		OnRunTask:         func(id taskconfig.ID) { ctrl.requestRunTask(id) },
		OnRunAll:          func() { ctrl.requestRunAll() },
		OnStopRun:         func() { ctrl.stopActiveRun() },
		OnToggleAutoTrigger: func(paused bool) {
			if paused {
				ctrl.st.AutoTriggers = state.AutoPaused
			} else {
				ctrl.st.AutoTriggers = state.AutoServing
			}
			ctrl.rebuildSchedulers()
		},
		OnOpenDryRun:    func() { ctrl.openDryRun() },
		OnCloseDryRun:   func() { ctrl.st.DryRun.Active = false },
		OnRescanDryRun:  func() { ctrl.openDryRun() },
		OnToggleExtChip: func(ext string) { ctrl.toggleExtChip(ext) },
		OnRefreshHistory: func() {
			if ctrl.historyStore != nil {
				ctrl.st.History = ctrl.historyStore.Reload()
			} else {
				ctrl.historyStore = appcore.LoadRunHistory(ctrl.install.Data)
				ctrl.st.History = ctrl.historyStore.Snapshot()
			}
		},
		OnOpenHistoryFile: func() {
			_ = mygo.Shell.OpenPath(filepath.Join(ctrl.install.Data, appcore.RunHistoryFile))
		},
		OnJumpToHistory: func(taskID, destID taskconfig.ID) {
			ctrl.st.HistoryFilter.TaskID = taskID
			ctrl.st.HistoryFilter.HighlightDest = destID
			ctrl.st.ActiveNav = state.NavHistory
		},
		OnJumpToHistoryRun: func(taskID, runID taskconfig.ID) {
			ctrl.st.HistoryFilter.TaskID = taskID
			ctrl.st.HistoryFilter.HighlightDest = ""
			ctrl.st.HistoryFilter.SelectedRunID = runID
			ctrl.st.ActiveNav = state.NavHistory
		},
		OnSaveSettings: func() {
			ctrl.saveCommonSettings()
		},
		OnSetLocale: func(tag string) {
			if err := ctrl.catalog.SetLocale(tag, mygo.App.Locale()); err != nil {
				ctrl.setToast(err.Error(), true, false)
				return
			}
			ctrl.st.LocaleTag = ctrl.catalog.Tag()
			mygo.App.SetLocale(ctrl.catalog.Resolved())
		},
		OnToggleAutostart: func(enable bool) {
			if entry, err := winutil.CurrentStartupEntry(ctrl.install); err == nil {
				if err := entry.Set(enable); err != nil {
					ctrl.setToast(err.Error(), true, false)
					return
				}
				if st, err := entry.Status(); err == nil {
					ctrl.st.StartupStatus = st
				}
			}
		},
		OnOpenDataDir: func() { _ = mygo.Shell.OpenPath(ctrl.install.Data) },
		OnReloadTasks: func() {
			ctrl.loadInitialState()
			ctrl.rebuildSchedulers()
		},
		OnReloadSettings: func() {
			ctrl.settingsStore = winutil.LoadCommonSettings(ctrl.install.Data)
			ctrl.st.Settings = ctrl.settingsStore.Value
			ctrl.st.SettingsErr = ctrl.settingsStore.Err
			ctrl.st.ThemeDark = ctrl.st.Settings.ThemeDark
			ctrl.st.GeometryModern = ctrl.st.Settings.GeometryModern
		},
		OnImportLegacyTasks:   func() { ctrl.pickAndPreviewLegacyTasks() },
		OnImportLegacySetting: func() { ctrl.importLegacySettings() },
		OnOpenLegacyLog:       func() { ctrl.openLegacyLog() },
		OnConfirmMirror:       func() { ctrl.st.Modal.ConfirmMirror() },
		OnDeclineMirror:       func() { ctrl.st.Modal.DeclineMirror() },
		OnPreviewRegex:        func() { ctrl.previewRegex() },
		OnConfirmRegex:        func() { ctrl.confirmRegex() },
		OnRecoverBackup:       func() { ctrl.recoverBackup() },
		OnConfirmImport:       func() { ctrl.confirmLegacyImport() },
		OnConfirmDelete:       func() { ctrl.confirmDelete() },
		OnUnsavedResolve:      func(saveFirst bool) { ctrl.resolveUnsavedGuard(saveFirst) },
		OnDismissModal:        func() { ctrl.st.Modal = state.ModalState{}; ctrl.rebuildSchedulers() },
		OnDismissToast:        func() { ctrl.st.Toast = nil },
	}
}

func (ctrl *Controller) saveDraft() bool {
	if ctrl.st.IsLiveRunning() {
		ctrl.setToast(ctrl.t("任务运行中，已锁定任务与目标编辑及保存。"), false, true)
		return false
	}
	if ctrl.st.Draft == nil || ctrl.st.Library == nil {
		return false
	}
	d := ctrl.st.Draft
	if err := d.Validate(ctrl.st.Library); err != nil {
		d.ValidationErr = err.Error()
		return false
	}
	q, err := d.ToManualRequest()
	if err != nil {
		d.ValidationErr = err.Error()
		return false
	}
	saveID := d.ID
	if d.IsNew {
		saveID = ""
	}
	tasks, savedID, err := ctrl.st.Library.PrepareMultiple(saveID, strings.TrimSpace(d.Name), q)
	if err != nil {
		d.ValidationErr = err.Error()
		return false
	}
	snap, err := ctrl.st.Library.Snapshot.Save(tasks)
	if err != nil {
		d.ValidationErr = err.Error()
		return false
	}
	nextLib, err := appcore.SavedLibrary(snap)
	if err != nil {
		d.ValidationErr = err.Error()
		return false
	}
	ctrl.st.Library = nextLib
	ctrl.st.ForceSelectTask(savedID)
	ctrl.rebuildSchedulers()
	ctrl.setToast(ctrl.t("已保存任务配置"), false, false)
	return true
}

func (ctrl *Controller) confirmDelete() {
	m := ctrl.st.Modal
	ctrl.st.Modal = state.ModalState{}
	if m.DeleteKind == state.DeleteDestination {
		if ctrl.st.Draft != nil {
			ctrl.st.Draft.RemoveDestination(m.DeleteIdx)
		}
		ctrl.rebuildSchedulers()
		return
	}
	if ctrl.st.Library == nil {
		return
	}
	nextLib, err := ctrl.st.Library.Remove(m.DeleteID)
	if err != nil {
		ctrl.setToast(err.Error(), true, false)
		return
	}
	ctrl.st.Library = nextLib
	if len(nextLib.Tasks) > 0 {
		ctrl.st.ForceSelectTask(nextLib.Tasks[0].ID)
	} else {
		ctrl.st.ForceSelectTask("")
	}
	ctrl.rebuildSchedulers()
}

func (ctrl *Controller) resolveUnsavedGuard(saveFirst bool) {
	pending := ctrl.st.Modal.Pending
	ctrl.st.Modal = state.ModalState{}
	if saveFirst {
		if !ctrl.saveDraft() {
			return
		}
	} else {
		ctrl.st.ForceSelectTask(ctrl.st.SelectedTaskID)
	}
	switch pending.Kind {
	case state.PendingSelectTask:
		ctrl.st.ForceSelectTask(pending.TaskID)
	case state.PendingNewTask:
		ctrl.st.StartNewTaskDraft()
	case state.PendingRunTask:
		ctrl.enqueueRun(pending.TaskID, false, appcore.OriginManual)
	case state.PendingRunAll:
		ctrl.requestRunAll()
	case state.PendingImportLegacy:
		ctrl.pickAndPreviewLegacyTasks()
	}
}

func (ctrl *Controller) browseDir(apply func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    ctrl.win,
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		ctrl.dispatch(func() { apply(paths[0]) })
	}()
}

func (ctrl *Controller) openDryRun() {
	if ctrl.st.Draft == nil {
		return
	}
	q, err := ctrl.st.Draft.ToManualRequest()
	if err != nil {
		ctrl.st.Draft.ValidationErr = err.Error()
		return
	}
	if ctrl.dryRunCancel != nil {
		ctrl.dryRunCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	ctrl.dryRunCancel = cancel

	ctrl.st.DryRun = state.DryRunState{
		Active:      true,
		Scanning:    true,
		TaskID:      ctrl.st.Draft.ID,
		TaskName:    ctrl.st.Draft.Name,
		SearchLimit: 50,
	}
	go func() {
		prev, scanErr := appcore.ScanSourcePreview(ctx, q)
		ctrl.dispatch(func() {
			ctrl.st.DryRun.Scanning = false
			if scanErr != nil {
				ctrl.st.DryRun.Error = scanErr.Error()
				return
			}
			ctrl.st.DryRun.Preview = prev
		})
	}()
}

func (ctrl *Controller) toggleExtChip(ext string) {
	if ctrl.st.DryRun.SelectedExt == ext {
		ctrl.st.DryRun.SelectedExt = ""
	} else {
		ctrl.st.DryRun.SelectedExt = ext
	}
	if ctrl.st.Draft != nil && !ctrl.st.IsLiveRunning() && !ctrl.st.Draft.HasUnknownFields {
		var target *state.DestDraft
		for i := range ctrl.st.Draft.Destinations {
			dd := &ctrl.st.Draft.Destinations[i]
			if dd.ID == ctrl.st.EditingDestID && dd.Strategy != taskconfig.Mirror && !dd.HasUnknownFields && dd.Filter.Mode != appcore.FilterReadOnly {
				target = dd
				break
			}
		}
		if target != nil {
			if target.Filter.Mode != appcore.FilterGrouped {
				target.Filter.Mode = appcore.FilterGrouped
				target.Filter.Groups = []appcore.FilterDraftGroup{{All: false}}
			}
			if len(target.Filter.Groups) == 0 {
				target.Filter.Groups = []appcore.FilterDraftGroup{{All: false}}
			}
			g := &target.Filter.Groups[0]
			found := -1
			for i, r := range g.Rows {
				if r.Kind == "extension" && r.Extension != nil && strings.EqualFold(*r.Extension, ext) {
					found = i
					break
				}
			}
			if found >= 0 {
				g.Rows = append(g.Rows[:found], g.Rows[found+1:]...)
			} else {
				g.Rows = append(g.Rows, taskconfig.ExtensionFilter(ext))
			}
			ctrl.st.Draft.Dirty = true
			ctrl.reevaluateDryRun()
		}
	}
}

func (ctrl *Controller) reevaluateDryRun() {
	dr := &ctrl.st.DryRun
	if !dr.Active || dr.Preview == nil || dr.Preview.Snapshot == nil || ctrl.st.Draft == nil {
		return
	}
	q, err := ctrl.st.Draft.ToManualRequest()
	if err != nil {
		dr.Error = err.Error()
		return
	}
	prev, err := appcore.EvaluateSourceSnapshot(context.Background(), dr.Preview.Snapshot, q)
	if err != nil {
		dr.Error = err.Error()
		return
	}
	dr.Error = ""
	dr.Preview = prev
}

func (ctrl *Controller) openRegexReview(taskID, destID taskconfig.ID) {
	if ctrl.st.Library == nil {
		return
	}
	t, err := ctrl.st.Library.Find(taskID)
	if err != nil {
		return
	}
	specs, err := filefilter.Proposals(t, destID)
	if err != nil || len(specs) == 0 {
		return
	}
	ctrl.st.Modal = state.ModalState{
		Kind:         state.ModalRegexReview,
		RegexTaskID:  taskID,
		RegexDestID:  destID,
		RegexSpecs:   specs,
		RegexPattern: specs[0].Pattern,
		RegexSamples: `invoices\2026\Q4.pdf`,
	}
}

func (ctrl *Controller) previewRegex() {
	m := &ctrl.st.Modal
	if len(m.RegexSpecs) == 0 {
		return
	}
	spec := m.RegexSpecs[m.RegexIdx]
	spec.Pattern = m.RegexPattern
	var samples []string
	for _, line := range strings.Split(m.RegexSamples, "\n") {
		if s := strings.TrimSpace(line); s != "" {
			samples = append(samples, s)
		}
	}
	if len(samples) == 0 {
		samples = []string{"sample.txt"}
	}
	prev, err := filefilter.PrepareRegexPreview(spec, samples)
	if err != nil {
		m.RegexErr = err.Error()
		m.RegexPreview = nil
		return
	}
	m.RegexErr = ""
	m.RegexPreview = prev
}

func (ctrl *Controller) confirmRegex() {
	m := &ctrl.st.Modal
	if m.RegexPreview == nil || ctrl.st.Library == nil {
		return
	}
	rev, err := m.RegexPreview.Confirm()
	if err != nil {
		m.RegexErr = err.Error()
		return
	}
	nextLib, err := ctrl.st.Library.SaveRegexConfirmation(rev)
	if err != nil {
		m.RegexErr = err.Error()
		return
	}
	taskID := m.RegexTaskID
	ctrl.st.Library = nextLib
	ctrl.st.Modal = state.ModalState{}
	ctrl.st.ForceSelectTask(taskID)
	ctrl.setToast(ctrl.t("已保存正则确认"), false, false)
}

func (ctrl *Controller) recoverBackup() {
	if ctrl.st.LoadErr == nil {
		return
	}
	if !ctrl.st.Modal.Open() {
		ctrl.st.Modal = state.ModalState{Kind: state.ModalBackupRecovery, LoadErr: ctrl.st.LoadErr}
		return
	}
	rec, err := ctrl.st.LoadErr.Recover()
	if err != nil {
		ctrl.setToast(err.Error(), true, false)
		return
	}
	lib, err := appcore.SavedLibrary(rec.Snapshot)
	if err != nil {
		ctrl.setToast(err.Error(), true, false)
		return
	}
	ctrl.st.Library = lib
	ctrl.st.LoadErr = nil
	ctrl.st.Modal = state.ModalState{}
	if len(lib.Tasks) > 0 {
		ctrl.st.ForceSelectTask(lib.Tasks[0].ID)
	}
	ctrl.rebuildSchedulers()
	ctrl.setToast(ctrl.t("已从 .bak 备份恢复配置"), false, false)
}

func (ctrl *Controller) requestRunTask(id taskconfig.ID) {
	if ctrl.st.Draft != nil && ctrl.st.Draft.Dirty {
		ctrl.st.Modal = state.ModalState{
			Kind:    state.ModalUnsavedGuard,
			Pending: state.PendingAction{Kind: state.PendingRunTask, TaskID: id},
		}
		return
	}
	ctrl.enqueueRun(id, false, appcore.OriginManual)
}

func (ctrl *Controller) requestRunAll() {
	if ctrl.st.Library == nil || len(ctrl.st.Library.Tasks) == 0 {
		return
	}
	if ctrl.st.Draft != nil && ctrl.st.Draft.Dirty {
		ctrl.st.Modal = state.ModalState{
			Kind:    state.ModalUnsavedGuard,
			Pending: state.PendingAction{Kind: state.PendingRunAll},
		}
		return
	}
	for _, t := range ctrl.st.Library.Tasks {
		if !t.HasUnknownFields() && len(t.Destinations) > 0 {
			ctrl.enqueueRun(t.ID, false, appcore.OriginManual)
		}
	}
}

func (ctrl *Controller) enqueueRun(id taskconfig.ID, automatic bool, origin appcore.TriggerOrigin) {
	ctrl.runMu.Lock()
	for _, q := range ctrl.runQueue {
		if q.TaskID == id {
			ctrl.runMu.Unlock()
			return
		}
	}
	ctrl.runQueue = append(ctrl.runQueue, queuedRun{TaskID: id, Automatic: automatic, Origin: origin})
	busy := ctrl.runActive
	ctrl.runActive = true
	ctrl.runMu.Unlock()
	if !busy {
		// New batch: drop the previous batch's result. Not per job, so an error
		// from an earlier job in the same batch stays visible.
		ctrl.dispatch(func() { ctrl.st.Toast = nil })
		go ctrl.runWorkerLoop()
	}
}

func (ctrl *Controller) stopActiveRun() {
	ctrl.runMu.Lock()
	cancel := ctrl.runCancel
	ctrl.runQueue = nil
	ctrl.runMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (ctrl *Controller) runWorkerLoop() {
	for {
		ctrl.runMu.Lock()
		if len(ctrl.runQueue) == 0 {
			ctrl.runCancel = nil
			ctrl.runActive = false
			ctrl.runMu.Unlock()
			return
		}
		job := ctrl.runQueue[0]
		ctrl.runQueue = ctrl.runQueue[1:]
		batchTotal := len(ctrl.runQueue) + 1
		ctx, cancel := context.WithCancel(context.Background())
		ctrl.runCancel = cancel
		ctrl.runMu.Unlock()

		ctrl.executeOneRun(ctx, job, 1, batchTotal)
		cancel()
	}
}

func (ctrl *Controller) executeOneRun(ctx context.Context, job queuedRun, batchIdx, batchTotal int) {
	var lib *appcore.SavedTaskLibrary
	var histStore *appcore.RunHistoryStore
	doneSnap := make(chan struct{})
	ctrl.dispatch(func() {
		lib = ctrl.st.Library
		histStore = ctrl.historyStore
		close(doneSnap)
	})
	<-doneSnap

	if lib == nil {
		return
	}
	t, err := lib.Find(job.TaskID)
	if err != nil {
		return
	}
	q, reqErr := lib.Request(t)
	if len(q.Destinations) == 0 && reqErr == nil {
		return // zero-destination no-op
	}

	now := time.Now()
	tracker := appcore.NewLiveRunTracker(t.ID, t.Name, q, job.Automatic, batchIdx, batchTotal, now)
	startRec, startErr := appcore.NewRunRecord(t.ID, t.Name, q, job.Automatic, now)

	lastPush := time.Time{}
	pushLive := func(force bool) {
		n := time.Now()
		if !force && n.Sub(lastPush) < 60*time.Millisecond {
			return
		}
		lastPush = n
		snap := tracker.Snapshot(n)
		ctrl.dispatch(func() {
			ctrl.st.ExitEditMode()
			ctrl.st.LiveRun = &snap
		})
	}
	pushLive(true)

	var activeIDs []taskconfig.ID
	for _, task := range lib.Tasks {
		activeIDs = append(activeIDs, task.ID)
	}

	recycleFn := syncengine.RecycleWithShell(func(p string) error {
		return mygo.Shell.TrashItem(p)
	})

	confirmFn := func(cctx context.Context, preview syncengine.MirrorPreview) error {
		reply := make(chan error, 1)
		tracker.SetPaused(true, time.Now())
		pushLive(true)
		ctrl.dispatch(func() {
			ctrl.st.Modal = state.ModalState{
				Kind:          state.ModalMirrorConfirm,
				MirrorPreview: preview,
				MirrorReply:   reply,
			}
		})
		select {
		case err := <-reply:
			tracker.SetPaused(false, time.Now())
			pushLive(true)
			return err
		case <-cctx.Done():
			ctrl.dispatch(func() {
				if ctrl.st.Modal.Kind == state.ModalMirrorConfirm {
					ctrl.st.Modal = state.ModalState{}
				}
			})
			tracker.SetPaused(false, time.Now())
			return cctx.Err()
		}
	}

	notify := func(res syncengine.DestinationResult) {
		milestone := tracker.UpdateDestination(res)
		pushLive(milestone)
	}

	histData, _, results, runErr, _ := appcore.ExecuteRecordedRun(histStore, startRec, startErr, activeIDs, func() (syncengine.MultipleResult, error) {
		if reqErr != nil {
			return nil, reqErr
		}
		if q.Kind == taskconfig.Moving {
			return syncengine.RunMove(ctx, q, notify)
		}
		return syncengine.RunMultipleConfirmed(ctx, q, notify, confirmFn, recycleFn)
	})

	outcome := appcore.OutcomeSucceeded
	if errors.Is(runErr, context.Canceled) || errors.Is(runErr, syncengine.ErrMirrorDeclined) {
		outcome = appcore.OutcomeStopped
	} else if runErr != nil {
		outcome = appcore.OutcomeFailed
	}
	tracker.Finish(results, runErr, outcome, time.Now())
	ctrl.dispatch(func() {
		ctrl.st.History = histData
		ctrl.st.LiveRun = nil
		ctrl.showRunEnd(runEndToast(t.Name, failedDestinations(q, results), runErr, ctrl.t))
	})
}

func (ctrl *Controller) rebuildSchedulers() {
	ctrl.schedMu.Lock()
	if ctrl.schedCancel != nil {
		ctrl.schedCancel()
		ctrl.schedCancel = nil
	}
	if ctrl.st.AutoTriggers != state.AutoServing || ctrl.st.Library == nil || ctrl.st.LoadErr != nil {
		ctrl.schedMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	ctrl.schedCancel = cancel
	tasks := ctrl.st.Library.Tasks
	suppressedID := taskconfig.ID("")
	if ctrl.st.Draft != nil && ctrl.st.Draft.Dirty {
		suppressedID = ctrl.st.Draft.ID
	} else if ctrl.st.Modal.Kind == state.ModalConfirmDelete && ctrl.st.Modal.DeleteKind == state.DeleteTask {
		suppressedID = ctrl.st.Modal.DeleteID
	}
	ctrl.schedMu.Unlock()

	for _, t := range tasks {
		if t.ID == suppressedID || t.HasUnknownFields() || len(t.Destinations) == 0 {
			continue
		}
		switch t.Trigger.Kind {
		case "watch":
			task := t
			sec := int32(10)
			if task.Trigger.SettleSeconds != nil && *task.Trigger.SettleSeconds > 0 {
				sec = *task.Trigger.SettleSeconds
			}
			go ctrl.serveWatchTask(ctx, task, time.Duration(sec)*time.Second)
		case "scheduled":
			if t.Trigger.CronExpression != nil {
				task := t
				expr := *t.Trigger.CronExpression
				go ctrl.serveScheduledTask(ctx, task, expr)
			}
		}
	}
}

func (ctrl *Controller) serveWatchTask(ctx context.Context, t taskconfig.Task, settle time.Duration) {
	triggerCh := make(chan struct{}, 1)
	go appcore.ServeSourceWatch(ctx, t.SourcePath, func(error) {}, func() {
		select {
		case triggerCh <- struct{}{}:
		default:
		}
	}, func(wctx context.Context, path string, status func(error), changed func()) {
		fw, err := mygo.WatchFiles(wctx, path, mygo.FileWatchOptions{Recursive: true, HintsOnly: true})
		if err != nil {
			status(err)
			return
		}
		defer fw.Close()
		status(nil)
		for {
			evs, err := fw.Next(wctx)
			if err != nil {
				if !errors.Is(err, io.EOF) && wctx.Err() == nil {
					status(err)
				}
				return
			}
			if len(evs) > 0 {
				changed()
			}
		}
	})

	var timer *time.Timer
	var timerCh <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return
		case <-triggerCh:
			if timer == nil {
				timer = time.NewTimer(settle)
				timerCh = timer.C
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(settle)
			}
		case <-timerCh:
			timerCh = nil
			timer = nil
			ctrl.enqueueRun(t.ID, true, appcore.OriginWatch)
		}
	}
}

func (ctrl *Controller) serveScheduledTask(ctx context.Context, t taskconfig.Task, expr string) {
	for {
		_, next, err := appcore.ParseScheduled(expr, time.Now())
		if err != nil {
			return
		}
		wait := time.Until(next)
		if wait < 0 {
			wait = 0
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case now := <-timer.C:
			if appcore.ScheduledOnTime(now, next) {
				ctrl.enqueueRun(t.ID, true, appcore.OriginScheduled)
			}
			// Advance slightly past next to avoid double fire on the same minute
			select {
			case <-ctx.Done():
				return
			case <-time.After(1100 * time.Millisecond):
			}
		}
	}
}

func (ctrl *Controller) shutdownWorkers() {
	ctrl.schedMu.Lock()
	if ctrl.schedCancel != nil {
		ctrl.schedCancel()
		ctrl.schedCancel = nil
	}
	ctrl.schedMu.Unlock()
	ctrl.stopActiveRun()
	if ctrl.dryRunCancel != nil {
		ctrl.dryRunCancel()
	}
	ctrl.closeHistoryStore()
}

func (ctrl *Controller) closeHistoryStore() {
	if ctrl.historyStore != nil {
		_ = ctrl.historyStore.Close()
	}
}
