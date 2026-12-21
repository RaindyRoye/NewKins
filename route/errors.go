package route

import "errors"

// ErrBuildEmpty is returned when a build request has a nil body.
var ErrBuildEmpty = errors.New("build is empty")

// ErrStagesEmpty is returned when a build has no stages defined.
var ErrStagesEmpty = errors.New("stages is empty")

// Sentinel errors for route handlers.
//
// These sentinel errors provide consistent, machine-checkable error messages
// across all HTTP route handlers. They enable callers and tests to use
// errors.Is() for programmatic error checking instead of comparing raw
// strings.
//
// Convention:
//   - ErrParamXxx for invalid/missing request parameters
//   - ErrNotFoundXxx for resources that don't exist or are deleted
//   - ErrPermissionXxx for authorization failures
//   - ErrConflictXxx for resource state conflicts
//
// Usage in handlers:
//
//	c.String(http.StatusBadRequest, ErrParamMissing.Error())
//	c.String(http.StatusNotFound, ErrNotFoundPipeline.Error())
//
// Usage in tests:
//
//	if w.Body.String() != ErrParamMissing.Error() { ... }
var (
	// ErrParamMissing indicates a required parameter is missing or empty.
	ErrParamMissing = errors.New("param err")

	// ErrNotFoundOrg indicates the organization was not found or has been deleted.
	ErrNotFoundOrg = errors.New("not found org")

	// ErrNotFoundUser indicates the user was not found.
	ErrNotFoundUser = errors.New("not found user")

	// ErrNotFoundArtifact indicates the artifactory repository was not found.
	ErrNotFoundArtifact = errors.New("not found art")

	// ErrNotFoundArtifactRepo indicates the artifact repository was not found or has been deleted.
	ErrNotFoundArtifactRepo = errors.New("Not Found repo")

	// ErrNotFoundArtifactVersion indicates the artifact version was not found.
	ErrNotFoundArtifactVersion = errors.New("Not Found")

	// ErrNotFoundPipeline indicates the pipeline was not found.
	ErrNotFoundPipeline = errors.New("流水线不存在")

	// ErrNotFoundTrigger indicates the trigger was not found or is not enabled.
	ErrNotFoundTrigger = errors.New("触发器不存在")

	// ErrNotFoundTriggerOrInactive indicates the trigger was not found or is not activated.
	ErrNotFoundTriggerOrInactive = errors.New("触发器不存在或者未激活")

	// ErrPermissionDenied indicates the user lacks the required permissions.
	ErrPermissionDenied = errors.New("no permission")

	// ErrNoAuth indicates the user is not authorized for the operation.
	ErrNoAuth = errors.New("No Auth")

	// ErrConflictSelfEdit indicates a user cannot edit or remove their own membership.
	ErrConflictSelfEdit = errors.New("can't edit yourself")

	// ErrConflictSelfRemove indicates a user cannot remove their own membership.
	ErrConflictSelfRemove = errors.New("can't remove yourself")

	// ErrConflictPipelineExists indicates the pipeline is already associated with the org.
	ErrConflictPipelineExists = errors.New("pipeline exist")
)
