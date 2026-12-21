package route

import (
	"errors"
	"fmt"
	"testing"
)

func TestSentinelErrors_AreDistinct(t *testing.T) {
	sentinels := []struct {
		name string
		err  error
	}{
		{"ErrBuildEmpty", ErrBuildEmpty},
		{"ErrStagesEmpty", ErrStagesEmpty},
		{"ErrParamMissing", ErrParamMissing},
		{"ErrNotFoundOrg", ErrNotFoundOrg},
		{"ErrNotFoundUser", ErrNotFoundUser},
		{"ErrNotFoundArtifact", ErrNotFoundArtifact},
		{"ErrNotFoundArtifactRepo", ErrNotFoundArtifactRepo},
		{"ErrNotFoundArtifactVersion", ErrNotFoundArtifactVersion},
		{"ErrNotFoundPipeline", ErrNotFoundPipeline},
		{"ErrNotFoundTrigger", ErrNotFoundTrigger},
		{"ErrNotFoundTriggerOrInactive", ErrNotFoundTriggerOrInactive},
		{"ErrPermissionDenied", ErrPermissionDenied},
		{"ErrNoAuth", ErrNoAuth},
		{"ErrConflictSelfEdit", ErrConflictSelfEdit},
		{"ErrConflictSelfRemove", ErrConflictSelfRemove},
		{"ErrConflictPipelineExists", ErrConflictPipelineExists},
	}

	for i, s := range sentinels {
		if s.err == nil {
			t.Errorf("sentinel error %s is nil", s.name)
		}
		if s.err.Error() == "" {
			t.Errorf("sentinel error %s has empty message", s.name)
		}
		// Verify each error is distinct from all others
		for j, s2 := range sentinels {
			if i != j && errors.Is(s.err, s2.err) {
				t.Errorf("sentinel errors %s and %s should be distinct but errors.Is returns true", s.name, s2.name)
			}
		}
	}
}

func TestSentinelErrors_ErrorsIs(t *testing.T) {
	tests := []struct {
		name    string
		wrapped error
		target  error
	}{
		{"wrap BuildEmpty", fmt.Errorf("build is empty: %w", ErrBuildEmpty), ErrBuildEmpty},
		{"wrap ParamMissing", fmt.Errorf("validation: %w", ErrParamMissing), ErrParamMissing},
		{"wrap NotFoundOrg", fmt.Errorf("query: %w", ErrNotFoundOrg), ErrNotFoundOrg},
		{"wrap PermissionDenied", fmt.Errorf("auth: %w", ErrPermissionDenied), ErrPermissionDenied},
		{"wrap NotFoundTrigger", fmt.Errorf("trigger: %w", ErrNotFoundTrigger), ErrNotFoundTrigger},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.wrapped, tt.target) {
				t.Errorf("errors.Is(%v, %v) = false, want true", tt.wrapped, tt.target)
			}
		})
	}
}

func TestSentinelErrors_ErrorMessages(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{ErrBuildEmpty, "build is empty"},
		{ErrStagesEmpty, "stages is empty"},
		{ErrParamMissing, "param err"},
		{ErrNotFoundOrg, "not found org"},
		{ErrNotFoundUser, "not found user"},
		{ErrNotFoundArtifact, "not found art"},
		{ErrNotFoundArtifactRepo, "Not Found repo"},
		{ErrNotFoundArtifactVersion, "Not Found"},
		{ErrNotFoundPipeline, "流水线不存在"},
		{ErrNotFoundTrigger, "触发器不存在"},
		{ErrNotFoundTriggerOrInactive, "触发器不存在或者未激活"},
		{ErrPermissionDenied, "no permission"},
		{ErrNoAuth, "No Auth"},
		{ErrConflictSelfEdit, "can't edit yourself"},
		{ErrConflictSelfRemove, "can't remove yourself"},
		{ErrConflictPipelineExists, "pipeline exist"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("error message = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSentinelErrors_BackwardCompatibility(t *testing.T) {
	// Verify that error messages match what existing tests expect
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{"param err", ErrParamMissing, "param err"},
		{"not found org", ErrNotFoundOrg, "not found org"},
		{"no permission", ErrPermissionDenied, "no permission"},
		{"pipeline exist", ErrConflictPipelineExists, "pipeline exist"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.expected {
				t.Errorf("backward compatibility broken: got %q, want %q", tt.err.Error(), tt.expected)
			}
		})
	}
}
