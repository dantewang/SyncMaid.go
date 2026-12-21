package ui

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"syncmaid/internal/syncengine"
)

func TestRunEndToastHidesRawErrors(t *testing.T) {
	tr := func(s string) string { return "<" + s + ">" }
	cases := []struct {
		err           error
		want          string
		isErr, isWarn bool
	}{
		{nil, "Photos: <完成>", false, false},
		{fmt.Errorf("Destination 1: %w", context.Canceled), "Photos: <已停止>", false, true},
		{fmt.Errorf("d: %w", syncengine.ErrMirrorDeclined), "Photos: <" + syncengine.ErrMirrorDeclined.Error() + ">", false, true},
		{errors.New(`open F:\Photos\a.jpg: Access is denied.`), "Photos: <失败> · <权限不足>", true, false},
	}
	for _, c := range cases {
		msg, isErr, isWarn := runEndToast("Photos", c.err, tr)
		if msg != c.want || isErr != c.isErr || isWarn != c.isWarn {
			t.Errorf("runEndToast(%v) = %q,%v,%v; want %q,%v,%v", c.err, msg, isErr, isWarn, c.want, c.isErr, c.isWarn)
		}
	}
}
