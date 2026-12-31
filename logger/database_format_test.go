package logger

import (
	"bytes"
	"context"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormlogger "gorm.io/gorm/logger"
)

func newTestDatabaseLogger(t *testing.T) (gormlogger.Interface, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	log, err := New("testapp", Options{
		Format:   TerminalLogFormat,
		LogLevel: int(logrus.DebugLevel),
	})
	require.NoError(t, err)
	l := log.(*Logger)

	var out, errOut bytes.Buffer
	l.UpdateLogOutput(&out)
	l.UpdateErrorLogOutput(&errOut)
	return l.DatabaseLogger(), &out, &errOut
}

func TestDatabase_FormatsMessages(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		log        func(db gormlogger.Interface)
		wantOut    string
		wantErrOut string
	}{
		{
			name:    "info with arguments",
			log:     func(db gormlogger.Interface) { db.Info(ctx, "opened %s in %d ms", "meshery.db", 12) },
			wantOut: "opened meshery.db in 12 ms\n",
		},
		{
			name:    "info without arguments",
			log:     func(db gormlogger.Interface) { db.Info(ctx, "plain message") },
			wantOut: "plain message\n",
		},
		{
			name:    "info without arguments keeps a literal percent sign",
			log:     func(db gormlogger.Interface) { db.Info(ctx, "100% done") },
			wantOut: "100% done\n",
		},
		{
			name: "warn with arguments",
			log: func(db gormlogger.Interface) {
				db.Warn(ctx, "failed to parse value %#v, got error %v", 42, "boom")
			},
			wantOut: "failed to parse value 42, got error boom\n",
		},
		{
			name:       "error with arguments goes to the error output",
			log:        func(db gormlogger.Interface) { db.Error(ctx, "record not found for id %s", "abc") },
			wantErrOut: "record not found for id abc\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, out, errOut := newTestDatabaseLogger(t)
			tt.log(db)
			assert.Equal(t, tt.wantOut, out.String())
			assert.Equal(t, tt.wantErrOut, errOut.String())
		})
	}
}

func TestDatabase_LogModeGatesByLevel(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name      string
		level     gormlogger.LogLevel
		wantInfo  bool
		wantWarn  bool
		wantError bool
	}{
		{name: "silent", level: gormlogger.Silent},
		{name: "error", level: gormlogger.Error, wantError: true},
		{name: "warn", level: gormlogger.Warn, wantWarn: true, wantError: true},
		{name: "info", level: gormlogger.Info, wantInfo: true, wantWarn: true, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, out, errOut := newTestDatabaseLogger(t)
			db := base.LogMode(tt.level)

			db.Info(ctx, "info message")
			db.Warn(ctx, "warn message")
			db.Error(ctx, "error message")

			assert.Equal(t, tt.wantInfo, bytes.Contains(out.Bytes(), []byte("info message")), "info")
			assert.Equal(t, tt.wantWarn, bytes.Contains(out.Bytes(), []byte("warn message")), "warn")
			assert.Equal(t, tt.wantError, bytes.Contains(errOut.Bytes(), []byte("error message")), "error")
		})
	}
}

func TestDatabase_LogModeReturnsCopy(t *testing.T) {
	ctx := context.Background()
	base, out, _ := newTestDatabaseLogger(t)

	silent := base.LogMode(gormlogger.Silent)
	assert.NotSame(t, base, silent)

	silent.Info(ctx, "from silent")
	base.Info(ctx, "from base")

	assert.NotContains(t, out.String(), "from silent")
	assert.Contains(t, out.String(), "from base")
}
