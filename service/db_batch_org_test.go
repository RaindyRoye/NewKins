package service

import (
	"context"
	"testing"

	"github.com/gokins/gokins/model"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

// setupOrgBatchTestDB creates an in-memory SQLite database with tables for org batch operations.
func setupOrgBatchTestDB(t *testing.T) *xorm.Engine {
	t.Helper()
	eng := setupBatchTestDB(t)

	// Add TOrgPipe table
	if err := eng.Sync2(&model.TOrgPipe{}); err != nil {
		t.Fatalf("sync TOrgPipe: %v", err)
	}
	return eng
}

func TestBatchOrgPipeCounts_WithData(t *testing.T) {
	eng := setupOrgBatchTestDB(t)
	ctx := context.Background()

	// Insert org-pipe mappings
	orgPipes := []model.TOrgPipe{
		{Aid: 1, OrgId: "org1", PipeId: "p1"},
		{Aid: 2, OrgId: "org1", PipeId: "p2"},
		{Aid: 3, OrgId: "org1", PipeId: "p3"},
		{Aid: 4, OrgId: "org2", PipeId: "p4"},
		{Aid: 5, OrgId: "org2", PipeId: "p5"},
	}
	for _, op := range orgPipes {
		if _, err := eng.Insert(&op); err != nil {
			t.Fatalf("insert org pipe: %v", err)
		}
	}

	result, err := BatchOrgPipeCounts(ctx, []string{"org1", "org2", "org3"})
	if err != nil {
		t.Fatalf("BatchOrgPipeCounts failed: %v", err)
	}

	if result["org1"] != 3 {
		t.Errorf("org1 count = %d, want 3", result["org1"])
	}
	if result["org2"] != 2 {
		t.Errorf("org2 count = %d, want 2", result["org2"])
	}
	if _, exists := result["org3"]; exists {
		t.Error("org3 should not exist in result (no pipes)")
	}
}

func TestBatchOrgPipeCounts_EmptyInput(t *testing.T) {
	_ = setupBatchTestDB(t)
	ctx := context.Background()

	result, err := BatchOrgPipeCounts(ctx, nil)
	if err != nil {
		t.Fatalf("BatchOrgPipeCounts(nil) error = %v", err)
	}
	if len(result) != 0 {
		t.Errorf("BatchOrgPipeCounts(nil) should return empty map, got %v", result)
	}

	result, err = BatchOrgPipeCounts(ctx, []string{})
	if err != nil {
		t.Fatalf("BatchOrgPipeCounts([]) error = %v", err)
	}
	if len(result) != 0 {
		t.Errorf("BatchOrgPipeCounts([]) should return empty map, got %v", result)
	}
}

func TestBatchOrgUserCounts_WithData(t *testing.T) {
	eng := setupBatchTestDB(t)
	ctx := context.Background()

	// TUserOrg is already synced in setupBatchTestDB
	userOrgs := []model.TUserOrg{
		{Aid: 1, OrgId: "org1", Uid: "u1"},
		{Aid: 2, OrgId: "org1", Uid: "u2"},
		{Aid: 3, OrgId: "org1", Uid: "u3"},
		{Aid: 4, OrgId: "org2", Uid: "u4"},
	}
	for _, uo := range userOrgs {
		if _, err := eng.Insert(&uo); err != nil {
			t.Fatalf("insert user org: %v", err)
		}
	}

	result, err := BatchOrgUserCounts(ctx, []string{"org1", "org2", "org3"})
	if err != nil {
		t.Fatalf("BatchOrgUserCounts failed: %v", err)
	}

	if result["org1"] != 3 {
		t.Errorf("org1 count = %d, want 3", result["org1"])
	}
	if result["org2"] != 1 {
		t.Errorf("org2 count = %d, want 1", result["org2"])
	}
	if _, exists := result["org3"]; exists {
		t.Error("org3 should not exist in result (no users)")
	}
}

func TestBatchOrgUserCounts_EmptyInput(t *testing.T) {
	_ = setupBatchTestDB(t)
	ctx := context.Background()

	result, err := BatchOrgUserCounts(ctx, nil)
	if err != nil {
		t.Fatalf("BatchOrgUserCounts(nil) error = %v", err)
	}
	if len(result) != 0 {
		t.Errorf("BatchOrgUserCounts(nil) should return empty map, got %v", result)
	}

	result, err = BatchOrgUserCounts(ctx, []string{})
	if err != nil {
		t.Fatalf("BatchOrgUserCounts([]) error = %v", err)
	}
	if len(result) != 0 {
		t.Errorf("BatchOrgUserCounts([]) should return empty map, got %v", result)
	}
}
