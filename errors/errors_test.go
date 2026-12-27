package errors

import (
	stderrors "errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGettersSupportErrorV2(t *testing.T) {
	err := NewV2(
		"meshkit-99999",
		Alert,
		[]string{"short"},
		[]string{"long"},
		[]string{"cause"},
		[]string{"remedy"},
		map[string]string{"field": "value"},
	)

	assert.Equal(t, "meshkit-99999", GetCode(err))
	assert.Equal(t, Severity(Alert), GetSeverity(err))
	assert.Equal(t, "short", GetSDescription(err))
	assert.Equal(t, "long", GetLDescription(err))
	assert.Equal(t, "cause", GetCause(err))
	assert.Equal(t, "remedy", GetRemedy(err))
}

func TestGettersSupportWrappedErrorV2(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", NewV2(
		"meshkit-99998",
		Critical,
		[]string{"wrapped short"},
		[]string{"wrapped long"},
		[]string{"wrapped cause"},
		[]string{"wrapped remedy"},
		nil,
	))

	var errV2 *ErrorV2
	assert.True(t, stderrors.As(err, &errV2))
	assert.Equal(t, "meshkit-99998", GetCode(err))
	assert.Equal(t, Severity(Critical), GetSeverity(err))
	assert.Equal(t, "wrapped short", GetSDescription(err))
	assert.Equal(t, "wrapped long", GetLDescription(err))
	assert.Equal(t, "wrapped cause", GetCause(err))
	assert.Equal(t, "wrapped remedy", GetRemedy(err))
}

type wrappedErrorV2 struct {
	v1 *Error
	v2 *ErrorV2
}

func (e wrappedErrorV2) Error() string {
	return "wrapped error"
}

func (e wrappedErrorV2) As(target any) bool {
	switch t := target.(type) {
	case **ErrorV2:
		*t = e.v2
		return true
	case **Error:
		*t = e.v1
		return true
	default:
		return false
	}
}

func TestGettersPreferErrorV2WhenBothMatch(t *testing.T) {
	err := wrappedErrorV2{
		v1: New(
			"meshkit-00001",
			Alert,
			[]string{"v1 short"},
			[]string{"v1 long"},
			[]string{"v1 cause"},
			[]string{"v1 remedy"},
		),
		v2: NewV2(
			"meshkit-00002",
			Critical,
			[]string{"v2 short"},
			[]string{"v2 long"},
			[]string{"v2 cause"},
			[]string{"v2 remedy"},
			map[string]string{"field": "value"},
		),
	}

	assert.Equal(t, "meshkit-00002", GetCode(err))
	assert.Equal(t, Severity(Critical), GetSeverity(err))
	assert.Equal(t, "v2 short", GetSDescription(err))
	assert.Equal(t, "v2 long", GetLDescription(err))
	assert.Equal(t, "v2 cause", GetCause(err))
	assert.Equal(t, "v2 remedy", GetRemedy(err))
}

func TestNilReceiversDoNotPanic(t *testing.T) {
	var nilErr *Error
	var nilErrV2 *ErrorV2

	assert.Equal(t, "Unknown error", nilErr.Error())
	assert.Equal(t, "Unknown error", nilErrV2.Error())

	var asErr error = nilErr
	var asErrV2 error = nilErrV2
	assert.Equal(t, "Unknown error", asErr.Error())
	assert.Equal(t, "Unknown error", asErrV2.Error())

	v2 := nilErr.ErrorV2(map[string]string{"key": "val"})
	assert.Equal(t, ErrorV2{AdditionalInfo: map[string]string{"key": "val"}}, v2)
}

func TestIsRejectsTypedNilError(t *testing.T) {
	got, ok := Is(nil)
	assert.False(t, ok)
	assert.Nil(t, got)

	var typedNil *Error
	got, ok = Is(typedNil)
	assert.False(t, ok)
	assert.Nil(t, got)

	got, ok = Is(stderrors.New("plain error"))
	assert.False(t, ok)
	assert.Nil(t, got)

	valid := New("meshkit-00003", Alert, []string{"short"}, []string{"long"}, []string{"cause"}, []string{"remedy"})
	got, ok = Is(valid)
	assert.True(t, ok)
	assert.Equal(t, valid, got)
}

func TestLookupSeverity(t *testing.T) {
	none := New("meshkit-1", None, []string{"routine"}, nil, nil, nil)

	tests := []struct {
		name   string
		err    error
		want   Severity
		wantOK bool
	}{
		{"New None", none, None, true},
		{"wrapped None", fmt.Errorf("ctx: %w", none), None, true},
		{"NewV2 Alert", NewV2("meshkit-2", Alert, []string{"a"}, nil, nil, nil, nil), Alert, true},
		{"NewV3 Critical", NewV3("meshkit-3", Critical, []string{"c"}, nil, nil), Critical, true},
		{"unset severity", &Error{Code: "meshkit-4"}, Emergency, true},
		{"plain error", stderrors.New("plain"), None, false},
		{"nil", nil, None, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := LookupSeverity(tt.err)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
			// GetSeverity keeps its existing behaviour, None for a non-MeshKit error.
			assert.Equal(t, tt.want, GetSeverity(tt.err))
		})
	}
}
