package comm

import (
	"context"
	"testing"

	"github.com/gokins/gokins/bean"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/builder"
	"xorm.io/xorm"
)

func setupCtxTestDB(t *testing.T) *xorm.Engine {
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

	for i := 1; i <= 25; i++ {
		_, err = eng.Exec("INSERT INTO ctx_test_item (name, value) VALUES (?, ?)", "item", i)
		if err != nil {
			t.Fatalf("failed to insert test data: %v", err)
		}
	}

	return eng
}

type ctxTestItem struct {
	Id    int64 `xorm:"pk autoincr"`
	Name  string
	Value int
}

func TestFindCountCtx_WithData(t *testing.T) {
	_ = setupCtxTestDB(t)
	ctx := context.Background()

	var items []ctxTestItem
	count, err := findCountCtx(ctx, builder.NewCond(), &items)
	if err != nil {
		t.Fatalf("findCountCtx failed: %v", err)
	}
	if count != 25 {
		t.Errorf("count = %d, want 25", count)
	}
}

func TestFindCountCtx_WithCondition(t *testing.T) {
	_ = setupCtxTestDB(t)
	ctx := context.Background()

	var items []ctxTestItem
	count, err := findCountCtx(ctx, builder.Eq{"value": 10}, &items)
	if err != nil {
		t.Fatalf("findCountCtx failed: %v", err)
	}
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestFindCountCtx_NilData(t *testing.T) {
	_ = setupCtxTestDB(t)
	ctx := context.Background()

	_, err := findCountCtx(ctx, builder.NewCond(), nil)
	if err == nil {
		t.Fatal("expected error for nil data, got nil")
	}
}

func TestFindPageCtx_BasicPagination(t *testing.T) {
	eng := setupCtxTestDB(t)
	ctx := context.Background()

	ses := eng.NewSession()
	defer func() { _ = ses.Close() }()

	var items []ctxTestItem
	page, err := FindPageCtx(ctx, ses.OrderBy("id"), &items, 1, 10)
	if err != nil {
		t.Fatalf("FindPageCtx failed: %v", err)
	}

	if page.Page != 1 {
		t.Errorf("page.Page = %d, want 1", page.Page)
	}
	if page.Size != 10 {
		t.Errorf("page.Size = %d, want 10", page.Size)
	}
	if page.Total != 25 {
		t.Errorf("page.Total = %d, want 25", page.Total)
	}
	if page.Pages != 3 {
		t.Errorf("page.Pages = %d, want 3", page.Pages)
	}
	if len(items) != 10 {
		t.Errorf("len(items) = %d, want 10", len(items))
	}
}

func TestFindPageCtx_SecondPage(t *testing.T) {
	eng := setupCtxTestDB(t)
	ctx := context.Background()

	ses := eng.NewSession()
	defer func() { _ = ses.Close() }()

	var items []ctxTestItem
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

func TestFindPagesCtx_WithRealDB(t *testing.T) {
	_ = setupCtxTestDB(t)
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

	if page.Total != 25 {
		t.Errorf("page.Total = %d, want 25", page.Total)
	}
	if len(items) != 10 {
		t.Errorf("len(items) = %d, want 10", len(items))
	}
}
