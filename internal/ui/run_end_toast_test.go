package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"syncmaid/internal/syncengine"
	"syncmaid/internal/ui/state"
)

func TestRunEndToastHidesRawErrors(t *testing.T) {
	tr := func(s string) string { return "<" + s + ">" }
	cases := []struct {
		err           error
		failed        []string
		want          string
		isErr, isWarn bool
	}{
		{nil, nil, "Photos: <完成>", false, false},
		{fmt.Errorf("Destination 1: %w", context.Canceled), nil, "Photos: <已停止>", false, true},
		{fmt.Errorf("d: %w", syncengine.ErrMirrorDeclined), nil, "Photos: <" + syncengine.ErrMirrorDeclined.Error() + ">", false, true},
		{errors.New(`open F:\Photos\a.jpg: Access is denied.`), nil, "Photos: <失败> · <权限不足>", true, false},
		{errors.New(`Access is denied.`), []string{"NAS", "USB"}, "Photos: <失败> (NAS, USB) · <权限不足>", true, false},
	}
	for _, c := range cases {
		msg, isErr, isWarn := runEndToast("Photos", c.failed, c.err, tr)
		if msg != c.want || isErr != c.isErr || isWarn != c.isWarn {
			t.Errorf("runEndToast(%v) = %q,%v,%v; want %q,%v,%v", c.err, msg, isErr, isWarn, c.want, c.isErr, c.isWarn)
		}
	}
}

func TestFailedDestinationsInTaskOrder(t *testing.T) {
	q := syncengine.ManualTaskRequest{Destinations: []syncengine.ManualDestination{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}, {ID: "c", Name: "C"}}}
	res := syncengine.MultipleResult{
		"a": {Name: "A", State: syncengine.DestinationSucceeded},
		"b": {Name: "B", State: syncengine.DestinationFailed},
		"c": {Name: "C", State: syncengine.DestinationIncomplete},
	}
	if got := strings.Join(failedDestinations(q, res), ","); got != "B,C" {
		t.Fatalf("failedDestinations = %q, want B,C", got)
	}
}

// Job 1 of a batch failed; queueing job 2 into the same batch must not wipe
// the error toast. Only a new batch clears it.
func TestQueuedRunKeepsPreviousJobErrorToast(t *testing.T) {
	ctrl := &Controller{st: state.NewAppState(`D:\Data`, "test")}
	ctrl.runActive = true // worker busy with the batch
	ctrl.setToast("Photos: failed", true, false)
	ctrl.enqueueRun("job2", true, "")
	if ctrl.st.Toast == nil || ctrl.st.Toast.Message != "Photos: failed" {
		t.Fatalf("error toast cleared while batch still running: %+v", ctrl.st.Toast)
	}
	// Job 2 then succeeds: its result must not replace job 1's failure.
	ctrl.showRunEnd("Docs: done", false, false)
	if ctrl.st.Toast == nil || !ctrl.st.Toast.IsError {
		t.Fatalf("later success hid earlier failure: %+v", ctrl.st.Toast)
	}
	// A later failure still replaces it.
	ctrl.showRunEnd("Docs: failed", true, false)
	if ctrl.st.Toast.Message != "Docs: failed" {
		t.Fatalf("later failure not shown: %+v", ctrl.st.Toast)
	}
}
