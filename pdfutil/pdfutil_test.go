package pdfutil

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/kordar/kitutil"
)

type RuleRow struct {
	Code     string `json:"code" pdf:"规则编号" excel:"规则编号"`
	Name     string `json:"name" pdf:"规则名称"`
	Status   string `json:"status" pdf:"状态"`
	Password string `json:"password" pdf:"-"`
}

func TestParseColumns(t *testing.T) {
	cols := ParseColumns[RuleRow]()
	if len(cols) != 4 {
		t.Fatalf("expected 4 columns, got %d", len(cols))
	}
	if !cols[3].Ignore {
		t.Fatalf("expected password ignored")
	}
	if cols[0].Header != "规则编号" {
		t.Fatalf("header=%q", cols[0].Header)
	}
}

func TestMergeColumnsOrder(t *testing.T) {
	defaults := ParseColumns[RuleRow]()
	merged := MergeColumns(defaults, []Column{
		Col("_index").Header("序号").Order(-1).Index(1).Build(),
		Col("name").Header("名称(改)").Build(),
	})
	if merged[0].Key != "_index" {
		t.Fatalf("expected _index first by Order, got %s", merged[0].Key)
	}
	found := false
	for _, c := range merged {
		if c.Key == "name" && c.Header == "名称(改)" {
			found = true
		}
	}
	if !found {
		t.Fatalf("name header not overridden")
	}
}

func TestGetNestedValue(t *testing.T) {
	m := map[string]any{
		"user": map[string]any{"profile": map[string]any{"name": "Alice"}},
		"id":   1,
	}
	if v := GetNestedValue(m, "id"); v != 1 {
		t.Fatalf("id=%v", v)
	}
	if v := GetNestedValue(m, "user.profile.name"); v != "Alice" {
		t.Fatalf("nested=%v", v)
	}
}

func TestOutputMapDataForStruct(t *testing.T) {
	rows := []map[string]any{
		{"code": "R1", "name": "A", "status": "OK"},
		{"code": "R2", "name": "B", "status": "Pending"},
	}
	rec := httptest.NewRecorder()
	if err := OutputMapDataForStruct[RuleRow](rows, "Rule Report", "rules.pdf", rec); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("invalid pdf body")
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("Content-Type=%q", ct)
	}
}

func TestToMapSliceReflect(t *testing.T) {
	var data any = []map[string]any{{"a": 1}}
	rows, ok := kitutil.ToMapSlice(data)
	if !ok || len(rows) != 1 || rows[0]["a"] != 1 {
		t.Fatalf("toMapSlice failed: ok=%v rows=%v", ok, rows)
	}
}
