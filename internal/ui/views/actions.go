package views

import (
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/state"
)

// Actions decouples pure view builders from side effects (disk I/O, OS dialogs, background workers).
type Actions struct {
	T      func(string) string
	Lookup func(string) string

	// Window chrome & style toggles
	OnMinimize       func()
	OnMaximize       func()
	OnClose          func()
	OnToggleTheme    func()
	OnToggleGeometry func()

	// Navigation & task selection
	OnNavigate        func(nav state.NavSection)
	OnSelectTask      func(id taskconfig.ID)
	OnNewTask         func()
	OnToggleEditTask  func()
	OnToggleEditDest  func(destID taskconfig.ID)
	OnSaveDraft       func()
	OnDiscardDraft    func()
	OnRequestDelete   func(kind state.DeleteTargetKind, id taskconfig.ID, idx int, name string)
	OnBrowseSource    func()
	OnBrowseDest      func(destIdx int)
	OnDraftChanged    func()
	OnOpenRegexReview func(taskID, destID taskconfig.ID)

	// Execution & Dry-Run
	OnRunTask           func(id taskconfig.ID)
	OnRunAll            func()
	OnStopRun           func()
	OnToggleAutoTrigger func(paused bool)
	OnOpenDryRun        func()
	OnCloseDryRun       func()
	OnRescanDryRun      func()
	OnToggleExtChip     func(ext string)

	// History & Diagnostics
	OnRefreshHistory   func()
	OnOpenHistoryFile  func()
	OnJumpToHistory    func(taskID, destID taskconfig.ID)
	OnJumpToHistoryRun func(taskID, runID taskconfig.ID)

	// Settings & Legacy Migration
	OnSaveSettings        func()
	OnSetLocale           func(tag string)
	OnToggleAutostart     func(enable bool)
	OnOpenDataDir         func()
	OnReloadTasks         func()
	OnReloadSettings      func()
	OnImportLegacyTasks   func()
	OnImportLegacySetting func()
	OnOpenLegacyLog       func()

	// Modals
	OnConfirmMirror  func()
	OnDeclineMirror  func()
	OnPreviewRegex   func()
	OnConfirmRegex   func()
	OnRecoverBackup  func()
	OnConfirmImport  func()
	OnConfirmDelete  func()
	OnUnsavedResolve func(saveFirst bool) // true=save&continue, false=discard&continue
	OnDismissModal   func()
	OnDismissToast   func()
}

func (a Actions) tr(k string) string {
	if a.T != nil {
		return a.T(k)
	}
	return k
}
