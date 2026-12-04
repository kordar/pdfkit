package pdfkit_test

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/kordar/pdfkit"
	"github.com/kordar/pdfkit/pdfutil"
)

func TestBasicPDF(t *testing.T) {
	doc := pdfkit.NewA4().
		PageNumberFooter().
		Title("Data Governance Report").
		Paragraph("This report summarizes monthly rule remediation status.").
		Table(pdfkit.TableOptions{
			Headers: []string{"Code", "Name", "Type", "Status"},
			Rows: [][]string{
				{"RULE_001", "District code check", "Encoding", "OK"},
				{"RULE_002", "Amount range check", "Numeric", "Pending"},
			},
			HeaderStyle: pdfkit.TableHeaderBlueStyle(),
			BodyStyle:   pdfkit.TableBodyBlueStyle(),
		})

	data, err := doc.Bytes()
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	if len(data) < 100 || !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("invalid pdf: len=%d prefix=%q", len(data), string(data[:min(8, len(data))]))
	}
}

func TestDownloadHeaders(t *testing.T) {
	doc := pdfkit.NewA4().Title("Report").Paragraph("hello")
	rec := httptest.NewRecorder()
	if err := doc.Download(rec, "report.pdf"); err != nil {
		t.Fatalf("Download: %v", err)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("Content-Type=%q", ct)
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "report.pdf") {
		t.Fatalf("Content-Disposition=%q", rec.Header().Get("Content-Disposition"))
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("body is not pdf")
	}
}

func TestChineseWithFont(t *testing.T) {
	regular := os.Getenv("PDFKIT_FONT_REGULAR")
	bold := os.Getenv("PDFKIT_FONT_BOLD")
	if regular == "" {
		for _, p := range []string{
			"./fonts/NotoSansSC-Regular.ttf",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansSC-Regular.otf",
		} {
			if _, err := os.Stat(p); err == nil {
				regular = p
				break
			}
		}
	}
	if regular == "" {
		t.Skip("no Chinese font; set PDFKIT_FONT_REGULAR to enable")
	}
	if bold == "" {
		bold = regular
	}

	doc := pdfkit.NewA4().
		RegisterFont("NotoSansSC", "", regular).
		RegisterFont("NotoSansSC", "B", bold).
		SetFont("NotoSansSC", "", 12).
		PageNumberFooter().
		Title("数据治理规则整改报告").
		Paragraph("项目名称：甘肃省预算管理一体化系统").
		Table(pdfkit.TableOptions{
			Headers: []string{"规则编号", "规则名称", "规则类型", "整改状态"},
			Rows: [][]string{
				{"RULE_001", "财政区划代码校验", "编码规则", "正常"},
			},
		})

	data, err := doc.Bytes()
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("invalid pdf")
	}
}

func TestTableMaxRows(t *testing.T) {
	rows := make([][]string, 0, 20)
	for i := 0; i < 20; i++ {
		rows = append(rows, []string{fmt.Sprintf("R%d", i)})
	}
	doc := pdfkit.NewA4().Table(pdfkit.TableOptions{
		Headers: []string{"Code"},
		Rows:    rows,
		MaxRows: 3,
	})
	data, err := doc.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatal("invalid pdf")
	}
}

func TestPdfutilExport(t *testing.T) {
	type RuleRow struct {
		Code   string `json:"code" pdf:"规则编号" excel:"规则编号"`
		Name   string `json:"name" pdf:"规则名称"`
		Status string `json:"status" pdf:"状态"`
	}

	rows := []map[string]any{
		{"code": "R1", "name": "Check A", "status": "OK"},
		{"code": "R2", "name": "Check B", "status": "Pending"},
	}

	rec := httptest.NewRecorder()
	err := pdfutil.OutputMapDataForStruct[RuleRow](rows, "Rule Report", "rules.pdf", rec)
	if err != nil {
		t.Fatalf("OutputMapDataForStruct: %v", err)
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("invalid pdf body")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
