package service

import (
	"context"
	"testing"

	"github.com/gokins/gokins/comm"
)

// TestPipelineNilGuards verifies that pipeline service functions handle nil comm.Db gracefully
// without panicking, returning ErrDbNotReady errors.

func TestRun_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, _, err := Run(context.Background(), "user1", "pipe1", "sha", "push")
	if err != ErrDbNotReady {
		t.Errorf("Run should return ErrDbNotReady, got %v", err)
	}
}

func TestReBuild_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, _, err := ReBuild(context.Background(), "user1", nil)
	if err != ErrDbNotReady {
		t.Errorf("ReBuild should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchBuildCounts_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchBuildCounts(context.Background(), []string{"pipe1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchBuildCounts should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchLatestBuilds_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchLatestBuilds(context.Background(), []string{"pipe1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchLatestBuilds should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchLatestBuildsForVersions_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchLatestBuildsForVersions(context.Background(), []string{"ver1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchLatestBuildsForVersions should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchGetUsers_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchGetUsers(context.Background(), []string{"user1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchGetUsers should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchCountArtifactPackages_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchCountArtifactPackages(context.Background(), []string{"repo1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchCountArtifactPackages should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchCountArtifactVersions_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchCountArtifactVersions(context.Background(), []string{"pkg1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchCountArtifactVersions should return ErrDbNotReady, got %v", err)
	}
}
