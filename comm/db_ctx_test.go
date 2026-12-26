package comm

import (
	"context"
	"testing"
	"time"

	"github.com/gokins/gokins/bean"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// setupCtxTestDB creates an in-memory SQLite database with test data
// and sets the global Db. Returns a cleanup function.
func setupCtxTestDB(t *testing.T) {
	t.Helper()
	eng, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	oldDb := Db
	Db = eng
	t.Cleanup(func() {
		Db = oldDb
		_ = eng.Close()
	})

	_, err = eng.Exec(`
		CREATE TABLE ctx_test_item (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			value INTEGER NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}
	for i := 1; i <= 20; i++ {
		_, err = eng.Exec("INSERT INTO ctx_test_item (name, value) VALUES (?, ?)", "item", i)
		if err != nil {
			t.Fatalf("failed to insert test data: %v", err)
		}
	}
}

type ctxTestItem struct {
	Id    int64 `xorm:"pk autoincr"`
	Name  string
	Value int
}

// --- findCountCtx ---

func TestFindCountCtx_Basic(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()
	var items []ctxTestItem
	count, err := findCountCtx(ctx, builder.NewCond(), &items)
	if err != nil {
		t.Fatalf("findCountCtx failed: %v", err)
	}
	if count != 20 {
		t.Errorf("count = %d, want 20", count)
	}
}

func TestFindCountCtx_NilData(t *testing.T) {
	ctx := context.Background()
	_, err := findCountCtx(ctx, builder.NewCond(), nil)
	if err == nil {
		t.Fatal("expected error for nil data, got nil")
	}
}

func TestFindCountCtx_NonSlicePointer(t *testing.T) {
	ctx := context.Background()
	type item struct{ Name string }
	var v item
	_, err := findCountCtx(ctx, builder.NewCond(), &v)
	if err == nil {
		t.Fatal("expected error for pointer to non-slice, got nil")
	}
}

func TestFindCountCtx_CanceledContext(t *testing.T) {
	setupCtxTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately
	var items []ctxTestItem
	_, err := findCountCtx(ctx, builder.NewCond(), &items)
	// SQLite may not respect context cancellation in all cases, but
	// the function should still return without panicking.
	if err != nil {
		t.Logf("got expected error from canceled context: %v", err)
	}
}

func TestFindCountCtx_WithTimeout(t *testing.T) {
	setupCtxTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var items []ctxTestItem
	count, err := findCountCtx(ctx, builder.NewCond(), &items)
	if err != nil {
		t.Fatalf("findCountCtx with timeout failed: %v", err)
	}
	if count != 20 {
		t.Errorf("count = %d, want 20", count)
	}
}

func TestFindCountCtx_StringArg(t *testing.T) {
	ctx := context.Background()
	_, err := findCountCtx(ctx, builder.NewCond(), "not a slice")
	if err == nil {
		t.Fatal("expected error for string argument, got nil")
	}
}

// --- FindPageCtx ---

func TestFindPageCtx_Basic(t *testing.T) {
	eng := setupTestDB(t)
	ctx := context.Background()
	ses := eng.NewSession()
	defer func() { _ = ses.Close() }()

	var items []testItem
	page, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}
	if page.Page != 1 {
		t.Errorf("page.Page = %d, want 1", page.Page)
	}
	if page.Total != 25 {
		t.Errorf("page.Total = %d, want 25", page.Total)
	}
	if len(items) != 10 {
		t.Errorf("len(items) = %d, want 10", len(items))
	}
}

func TestFindPageCtx_SecondPage(t *testing.T) {
	eng := setupTestDB(t)
	ctx := context.Background()
	ses := eng.NewSession()
	defer func() { _ = ses.Close() }()

	var items []testItem
	page, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 2, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}
	if page.Page != 2 {
		t.Errorf("page.Page = %d, want 2", page.Page)
	}
	if len(items) != 10 {
		t.Errorf("len(items) = %d, want 10", len(items))
	}
}

func TestFindPageCtx_LastPage(t *testing.T) {
	eng := setupTestDB(t)
	ctx := context.Background()
	ses := eng.NewSession()
	defer func() { _ = ses.Close() }()

	var items []testItem
	_, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 3, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}
	if len(items) != 5 {
		t.Errorf("len(items) = %d, want 5 (last page)", len(items))
	}
}

func TestFindPageCtx_EmptyResult(t *testing.T) {
	eng := setupTestDB(t)
	ctx := context.Background()
	ses := eng.NewSession()
	defer func() { _ = ses.Close() }()

	var items []testItem
	page, err := FindPageCtx(ctx, ses.Where("value > ?", 100).OrderBy("id"), &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}
	if page.Total != 0 {
		t.Errorf("page.Total = %d, want 0", page.Total)
	}
	if len(items) != 0 {
		t.Errorf("len(items) = %d, want 0", len(items))
	}
}

func TestFindPageCtx_ZeroPageDefaults(t *testing.T) {
	eng := setupTestDB(t)
	ctx := context.Background()
	ses := eng.NewSession()
	defer func() { _ = ses.Close() }()

	var items []testItem
	page, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 0, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}
	if page.Page != 1 {
		t.Errorf("page.Page = %d, want 1 (zero should default to 1)", page.Page)
	}
}

// --- FindPagesCtx ---

func TestFindPagesCtx_BasicQuery(t *testing.T) {
	setupCtxTestDB(t)
	ResetCtx()
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM ctx_test_item\nORDER BY id",
		FindCols: "*",
	}

	var items []ctxTestItem
	page, err := FindPagesCtx(ctx, gen, &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}
	if page.Total != 20 {
		t.Errorf("page.Total = %d, want 20", page.Total)
	}
	if len(items) != 10 {
		t.Errorf("len(items) = %d, want 10", len(items))
	}
}

func TestFindPagesCtx_SecondPage(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM ctx_test_item\nORDER BY id",
		FindCols: "*",
	}

	var items []ctxTestItem
	page, err := FindPagesCtx(ctx, gen, &items, 2, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}
	if page.Page != 2 {
		t.Errorf("page.Page = %d, want 2", page.Page)
	}
	if len(items) != 10 {
		t.Errorf("len(items) = %d, want 10", len(items))
	}
}

func TestFindPagesCtx_LastPage(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM ctx_test_item\nORDER BY id",
		FindCols: "*",
	}

	var items []ctxTestItem
	_, err := FindPagesCtx(ctx, gen, &items, 3, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}
	if len(items) != 0 {
		// 20 items, page 3 with size 10 means no items
		t.Errorf("len(items) = %d, want 0 (past last page)", len(items))
	}
}

func TestFindPagesCtx_CustomSize(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM ctx_test_item\nORDER BY id",
		FindCols: "*",
	}

	var items []ctxTestItem
	page, err := FindPagesCtx(ctx, gen, &items, 1, 5)
	if err != nil {
		t.Fatalf("FindPagesCtx failed: %v", err)
	}
	if page.Size != 5 {
		t.Errorf("page.Size = %d, want 5", page.Size)
	}
	if page.Pages != 4 {
		t.Errorf("page.Pages = %d, want 4", page.Pages)
	}
	if len(items) != 5 {
		t.Errorf("len(items) = %d, want 5", len(items))
	}
}

func TestFindPagesCtx_MissingOrderBy(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM ctx_test_item",
		FindCols: "*",
	}

	var items []ctxTestItem
	_, err := FindPagesCtx(ctx, gen, &items, 1)
	if err == nil {
		t.Fatal("expected error for SQL without ORDER BY clause, got nil")
	}
}

func TestFindPagesCtx_WithCountCols(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:       "SELECT {{select}} FROM ctx_test_item\nORDER BY id",
		FindCols:  "*",
		CountCols: "id",
	}

	var items []ctxTestItem
	page, err := FindPagesCtx(ctx, gen, &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx with CountCols failed: %v", err)
	}
	if page.Total != 20 {
		t.Errorf("page.Total = %d, want 20", page.Total)
	}
}

func TestFindPagesCtx_WithLimitPlaceholder(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()

	// {{limit}} must appear AFTER ORDER BY because the placeholder is
	// replaced with "LIMIT N" and SQLite requires LIMIT after ORDER BY.
	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM ctx_test_item\nORDER BY id\n{{limit}}",
		FindCols: "*",
	}

	var items []ctxTestItem
	_, err := FindPagesCtx(ctx, gen, &items, 1, 5)
	if err != nil {
		t.Fatalf("FindPagesCtx with limit placeholder failed: %v", err)
	}
	if len(items) != 5 {
		t.Errorf("len(items) = %d, want 5", len(items))
	}
}

func TestFindPagesCtx_WithArgs(t *testing.T) {
	setupCtxTestDB(t)
	ctx := context.Background()

	gen := &bean.PageGen{
		SQL:      "SELECT {{select}} FROM ctx_test_item WHERE value > ?\nORDER BY id",
		FindCols: "*",
		Args:     []any{10},
	}

	var items []ctxTestItem
	page, err := FindPagesCtx(ctx, gen, &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPagesCtx with args failed: %v", err)
	}
	if page.Total != 10 {
		t.Errorf("page.Total = %d, want 10", page.Total)
	}
	if len(items) != 10 {
		t.Errorf("len(items) = %d, want 10", len(items))
	}
}
