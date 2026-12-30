package bean

import (
	"errors"
	"fmt"
)

// Sentinel errors for trigger validation.
// Use with errors.Is() to check for specific validation failures.
var (
	// ErrPipelineIDRequired is returned when a trigger is missing its pipeline ID.
	ErrPipelineIDRequired = errors.New("pipeline ID is required")
	// ErrTriggerTypeRequired is returned when a trigger type is not specified.
	ErrTriggerTypeRequired = errors.New("trigger type is required")
	// ErrTriggerNameRequired is returned when a trigger name is missing.
	ErrTriggerNameRequired = errors.New("trigger name is required")
	// ErrTriggerParamsRequired is returned when trigger parameters are empty.
	ErrTriggerParamsRequired = errors.New("trigger params is required")
)

type TriggerParam struct {
	Id         string `json:"id"`
	PipelineId string `json:"pipelineId"`
	Types      string `json:"types"`
	Name       string `json:"name"`
	Desc       string `json:"desc"`
	Params     string `json:"params"`
	Enabled    bool   ` json:"enabled"`
}

func (c *TriggerParam) Check() error {
	if c.PipelineId == "" {
		return fmt.Errorf("%w", ErrPipelineIDRequired)
	}
	if c.Types == "" {
		return fmt.Errorf("%w", ErrTriggerTypeRequired)
	}
	if c.Name == "" {
		return fmt.Errorf("%w", ErrTriggerNameRequired)
	}
	if c.Params == "" {
		return fmt.Errorf("%w", ErrTriggerParamsRequired)
	}
	return nil
}
