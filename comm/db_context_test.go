package comm

import (
	"context"
	"testing"

	"github.com/gokins/gokins/bean"
	_ "github.com/mattn/go-sqlite3"
)

// setupContextTestDB creates an in-memory SQLite database for context tests.
func setupContextTestDB(t *testing.T) {
	t.Helper()
	eng := setupTestDB(t)
	Db = eng
}

func TestFindPageCtx_BasicPagination(t *testing.T) {
	setupContextTestDB(t)
	ctx := context.Background()

	var items []testItem
	ses := Db.NewSession()
	defer ses.Close()

	page, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}

	if page.Page != 1 {
		t.Errorf("expected page 1, got %d", page.Page)
	}
	if page.Size != 10 {
		t.Errorf("expected size 10, got %d", page.Size)
	}
	if page.Total != 25 {
		t.Errorf("expected total 25, got %d", page.Total)
	}
	if len(items) != 10 {
		t.Errorf("expected 10 items, got %d", len(items))
	}
}

func TestFindPageCtx_SecondPage(t *testing.T) {
	setupContextTestDB(t)
	ctx := context.Background()

	var items []testItem
	ses := Db.NewSession()
	defer ses.Close()

	page, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 2, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}

	if page.Page != 2 {
		t.Errorf("expected page 2, got %d", page.Page)
	}
	if len(items) != 10 {
		t.Errorf("expected 10 items, got %d", len(items))
	}
}

func TestFindPageCtx_CanceledContext(t *testing.T) {
	setupContextTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	var items []testItem
	ses := Db.NewSession()
	defer ses.Close()

	_, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 1, 10)
	// SQLite in-memory may not respect context cancellation, but should not panic
	if err != nil {
		t.Logf("FindPageCtx with canceled context returned error (expected): %v", err)
	}
}

func TestFindCountCtx_NilData(t *testing.T) {
	setupContextTestDB(t)
	ctx := context.Background()

	_, err := findCountCtx(ctx, Db.NewSession().Conds(), nil)
	if err == nil {
		t.Error("expected error for nil data, got nil")
	}
}

func TestFindCountCtx_ValidSlice(t *testing.T) {
	setupContextTestDB(t)
	ctx := context.Background()

	var items []testItem
	ses := Db.NewSession()
	defer ses.Close()

	count, err := findCountCtx(ctx, ses.Conds(), &items)
	if err != nil {
		t.Fatalf("findCountCtx failed: %v", err)
	}

	if count != 25 {
		t.Errorf("expected count 25, got %d", count)
	}
}

func TestFindPagesCtx_WithRealDB(t *testing.T) {
	setupContextTestDB(t)
	ResetCtx()
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM test_item\nORDER BY id",
		FindCols: "*",
	}

	var items []testItem
	page, err := FindPagesCtx(ctx, gen, &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}

	if page.Total != 25 {
		t.Errorf("expected total 25, got %d", page.Total)
	}
	if len(items) != 10 {
		t.Errorf("expected 10 items, got %d", len(items))
	}
}

func TestFindPagesCtx_SecondPage(t *testing.T) {
	setupContextTestDB(t)
	ResetCtx()
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM test_item\nORDER BY id",
		FindCols: "*",
	}

	var items []testItem
	page, err := FindPagesCtx(ctx, gen, &items, 2, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}

	if page.Page != 2 {
		t.Errorf("expected page 2, got %d", page.Page)
	}
	if len(items) != 10 {
		t.Errorf("expected 10 items, got %d", len(items))
	}
}

func TestFindPagesCtx_CustomSize(t *testing.T) {
	setupContextTestDB(t)
	ResetCtx()
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM test_item\nORDER BY id",
		FindCols: "*",
	}

	var items []testItem
	page, err := FindPagesCtx(ctx, gen, &items, 1, 5)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}

	if page.Size != 5 {
		t.Errorf("expected size 5, got %d", page.Size)
	}
	if page.Pages != 5 {
		t.Errorf("expected 5 pages, got %d", page.Pages)
	}
	if len(items) != 5 {
		t.Errorf("expected 5 items, got %d", len(items))
	}
}

func TestFindPagesCtx_EmptyResult(t *testing.T) {
	setupContextTestDB(t)
	ResetCtx()
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM test_item WHERE value > 100\nORDER BY id",
		FindCols: "*",
	}

	var items []testItem
	page, err := FindPagesCtx(ctx, gen, &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}

	if page.Total != 0 {
		t.Errorf("expected total 0, got %d", page.Total)
	}
	if page.Pages != 0 {
		t.Errorf("expected 0 pages, got %d", page.Pages)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items, got %d", len(items))
	}
}
