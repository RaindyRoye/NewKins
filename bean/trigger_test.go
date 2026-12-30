package bean

import (
	"errors"
	"testing"
)

func TestTriggerParamCheckSentinelErrors(t *testing.T) {
	tests := []struct {
		name    string
		param   TriggerParam
		wantErr error
	}{
		{
			name:    "valid trigger",
			param:   TriggerParam{PipelineId: "p1", Types: "webhook", Name: "t1", Params: `{"key":"val"}`},
			wantErr: nil,
		},
		{
			name:    "missing pipeline ID",
			param:   TriggerParam{PipelineId: "", Types: "webhook", Name: "t1", Params: `{"key":"val"}`},
			wantErr: ErrPipelineIDRequired,
		},
		{
			name:    "missing type",
			param:   TriggerParam{PipelineId: "p1", Types: "", Name: "t1", Params: `{"key":"val"}`},
			wantErr: ErrTriggerTypeRequired,
		},
		{
			name:    "missing name",
			param:   TriggerParam{PipelineId: "p1", Types: "webhook", Name: "", Params: `{"key":"val"}`},
			wantErr: ErrTriggerNameRequired,
		},
		{
			name:    "missing params",
			param:   TriggerParam{PipelineId: "p1", Types: "webhook", Name: "t1", Params: ""},
			wantErr: ErrTriggerParamsRequired,
		},
		{
			name:    "all empty returns first error",
			param:   TriggerParam{},
			wantErr: ErrPipelineIDRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.param.Check()
			if tt.wantErr == nil {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %v, got nil", tt.wantErr)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
			// Verify error message is preserved
			if err.Error() != tt.wantErr.Error() {
				t.Errorf("error message = %q, want %q", err.Error(), tt.wantErr.Error())
			}
		})
	}
}

func TestTriggerParamCheckErrorMessageStability(t *testing.T) {
	// Test that error messages are stable for API consumers
	tests := []struct {
		param   TriggerParam
		wantMsg string
	}{
		{TriggerParam{}, "pipeline ID is required"},
		{TriggerParam{PipelineId: "p1"}, "trigger type is required"},
		{TriggerParam{PipelineId: "p1", Types: "webhook"}, "trigger name is required"},
		{TriggerParam{PipelineId: "p1", Types: "webhook", Name: "t1"}, "trigger params is required"},
	}

	for _, tt := range tests {
		err := tt.param.Check()
		if err == nil {
			t.Fatalf("expected error for param %+v", tt.param)
		}
		if err.Error() != tt.wantMsg {
			t.Errorf("error message = %q, want %q", err.Error(), tt.wantMsg)
		}
	}
}

func TestTriggerParamCheckErrorsIs(t *testing.T) {
	// Verify errors.Is works correctly through the error chain
	param := TriggerParam{PipelineId: "", Types: "webhook", Name: "t1", Params: "{}"}
	err := param.Check()

	if !errors.Is(err, ErrPipelineIDRequired) {
		t.Error("errors.Is should match ErrPipelineIDRequired")
	}
	if errors.Is(err, ErrTriggerTypeRequired) {
		t.Error("errors.Is should not match ErrTriggerTypeRequired")
	}
	if errors.Is(err, ErrTriggerNameRequired) {
		t.Error("errors.Is should not match ErrTriggerNameRequired")
	}
	if errors.Is(err, ErrTriggerParamsRequired) {
		t.Error("errors.Is should not match ErrTriggerParamsRequired")
	}
}

func TestTriggerParamCheckNilReceiver(t *testing.T) {
	// Test behavior with nil receiver (should panic, but let's verify)
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil receiver")
		}
	}()
	var param *TriggerParam
	_ = param.Check()
}
