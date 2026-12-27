package logger

import (
	"bytes"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"testing"

	"github.com/meshery/meshkit/errors"
	"github.com/sirupsen/logrus"
)

// TestLoggerErrorLevelFollowsSeverity covers issue #1083: Error logs a MeshKit
// error graded errors.None at WarnLevel, so it can no longer be mistaken for a
// fault, while every other error, including a plain Go error (for which
// errors.GetSeverity also reports None), keeps ErrorLevel.
func TestLoggerErrorLevelFollowsSeverity(t *testing.T) {
	none := errors.New("T-1", errors.None, []string{"routine"}, nil, nil, nil)

	tests := []struct {
		name      string
		err       error
		wantLevel string
		onError   bool // whether the entry goes to ErrorOutput rather than Output
	}{
		{"New None logs at warn", none, "warning", false},
		{"wrapped None logs at warn", fmt.Errorf("ctx: %w", none), "warning", false},
		{"NewV2 None logs at warn", errors.NewV2("T-2", errors.None, []string{"routine"}, nil, nil, nil, nil), "warning", false},
		{"NewV3 None logs at warn", errors.NewV3("T-3", errors.None, []string{"routine"}, nil, nil), "warning", false},
		{"Alert stays error", errors.New("T-4", errors.Alert, []string{"a"}, nil, nil, nil), "error", true},
		{"Critical stays error", errors.New("T-5", errors.Critical, []string{"c"}, nil, nil, nil), "error", true},
		{"Fatal severity stays error without exiting", errors.New("T-6", errors.Fatal, []string{"f"}, nil, nil, nil), "error", true},
		{"Emergency stays error", errors.New("T-7", errors.Emergency, []string{"e"}, nil, nil, nil), "error", true},
		{"unset severity stays error", &errors.Error{Code: "T-8"}, "error", true},
		{"plain error stays error", stderrors.New("plain"), "error", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			h, err := New("test", Options{
				Format:      JsonLogFormat,
				LogLevel:    int(logrus.DebugLevel),
				Output:      &out,
				ErrorOutput: &errOut,
			})
			if err != nil {
				t.Fatal(err)
			}

			h.Error(tt.err)

			got, other := &out, &errOut
			if tt.onError {
				got, other = &errOut, &out
			}
			if other.Len() != 0 {
				t.Fatalf("unexpected entry on the other output: %q", other.String())
			}
			var entry map[string]any
			if err := json.Unmarshal(got.Bytes(), &entry); err != nil {
				t.Fatalf("no JSON entry on the expected output: %v (out=%q errOut=%q)", err, out.String(), errOut.String())
			}
			if entry["level"] != tt.wantLevel {
				t.Fatalf("level = %v, want %s", entry["level"], tt.wantLevel)
			}
			if entry["severity"] != float64(errors.GetSeverity(tt.err)) {
				t.Fatalf("severity field = %v, want %d", entry["severity"], errors.GetSeverity(tt.err))
			}
		})
	}
}
