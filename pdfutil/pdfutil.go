package pdfutil

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/kordar/kitutil"
	"github.com/kordar/pdfkit"
)

// 对外类型与 kitutil 对齐，保持 pdfutil.Column / Col 等原有 API。
type (
	Column        = kitutil.Column
	ColumnBuilder = kitutil.ColumnBuilder
)

func Col(key string) *ColumnBuilder                 { return kitutil.Col(key) }
func GetNestedValue(m map[string]any, path string) any { return kitutil.GetNestedValue(m, path) }
func MergeColumns(defaultCols, customCols []Column) []Column {
	return kitutil.MergeColumns(defaultCols, customCols)
}

// FontConfig 单次导出字体配置（优先于 SetDefaultFont）。
// 路径与 Bytes 二选一；同时存在时优先 Bytes（便于 go:embed）。
type FontConfig struct {
	Family       string
	RegularTTF   string
	BoldTTF      string
	RegularBytes []byte
	BoldBytes    []byte
	Size         float64
}

var (
	defaultFontMu      sync.RWMutex
	defaultFontFamily  string
	defaultFontRegular string
	defaultFontBold    string
	defaultFontSize    float64 = 11
)

// SetDefaultFont 设置 pdfutil 导出时使用的 UTF-8 字体（中文必需）。
// 进程级默认值；并发安全。单次导出请优先传 FontConfig。
func SetDefaultFont(family, regularTTF, boldTTF string, size float64) {
	defaultFontMu.Lock()
	defer defaultFontMu.Unlock()
	defaultFontFamily = family
	defaultFontRegular = regularTTF
	defaultFontBold = boldTTF
	if size > 0 {
		defaultFontSize = size
	}
}

// ParseColumns 从 struct 解析列：json 作 key，pdf tag 优先作表头，否则回退 excel / 字段名。
func ParseColumns[T any]() []Column {
	return kitutil.ParseColumns[T]("pdf", "excel")
}

// OutputMapDataForStruct 用 struct tag 描述列，将 []map[string]any 导出为 PDF 下载
func OutputMapDataForStruct[T any](data any, title string, filename string, w http.ResponseWriter, customCols ...Column) error {
	return OutputMapDataForStructWithStyles[T](
		data, title, filename, w,
		pdfkit.TableHeaderBlueStyle(),
		pdfkit.TableBodyBlueStyle(),
		customCols...,
	)
}

// OutputMapDataForStructWithStyles 可自定义表头/表体样式
func OutputMapDataForStructWithStyles[T any](
	data any,
	title string,
	filename string,
	w http.ResponseWriter,
	headerStyle *pdfkit.Style,
	bodyStyle *pdfkit.Style,
	customCols ...Column,
) error {
	return OutputMapDataForStructWithStylesAndFont[T](data, title, filename, w, headerStyle, bodyStyle, nil, customCols...)
}

// OutputMapDataForStructWithStylesAndFont 可同时指定本次导出字体
func OutputMapDataForStructWithStylesAndFont[T any](
	data any,
	title string,
	filename string,
	w http.ResponseWriter,
	headerStyle *pdfkit.Style,
	bodyStyle *pdfkit.Style,
	font *FontConfig,
	customCols ...Column,
) error {
	rows, ok := kitutil.ToMapSlice(data)
	if !ok {
		return fmt.Errorf("pdfutil: data must be a slice of map[string]any")
	}

	cols := kitutil.SortByIndex(kitutil.ActiveColumns(kitutil.MergeColumns(ParseColumns[T](), customCols)))

	headers := make([]string, 0, len(cols))
	active := make([]Column, 0, len(cols))
	for _, c := range cols {
		headers = append(headers, c.Header)
		active = append(active, c)
	}

	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		line := make([]string, len(active))
		for i, c := range active {
			line[i] = kitutil.FormatCell(kitutil.ResolveValue(c, row))
		}
		tableRows = append(tableRows, line)
	}

	doc := pdfkit.NewA4().PageNumberFooter()
	applyFont(doc, font)
	if title != "" {
		doc.Title(title)
	}
	doc.Table(pdfkit.TableOptions{
		Headers:     headers,
		Rows:        tableRows,
		HeaderStyle: headerStyle,
		BodyStyle:   bodyStyle,
	})
	return doc.Download(w, filename)
}

func applyFont(doc *pdfkit.Document, font *FontConfig) {
	family, regular, bold := "", "", ""
	var regularBytes, boldBytes []byte
	size := 0.0
	if font != nil {
		family = font.Family
		regular, bold = font.RegularTTF, font.BoldTTF
		regularBytes, boldBytes = font.RegularBytes, font.BoldBytes
		size = font.Size
	}
	if family == "" || (regular == "" && len(regularBytes) == 0) {
		defaultFontMu.RLock()
		family = defaultFontFamily
		regular = defaultFontRegular
		bold = defaultFontBold
		size = defaultFontSize
		defaultFontMu.RUnlock()
	}
	if family == "" || (regular == "" && len(regularBytes) == 0) {
		return
	}
	if size <= 0 {
		size = 11
	}
	if len(regularBytes) > 0 {
		doc.RegisterFontBytes(family, "", regularBytes)
		if len(boldBytes) > 0 {
			doc.RegisterFontBytes(family, "B", boldBytes)
		} else {
			doc.RegisterFontBytes(family, "B", regularBytes)
		}
	} else {
		doc.RegisterFont(family, "", regular)
		if bold != "" {
			doc.RegisterFont(family, "B", bold)
		} else {
			doc.RegisterFont(family, "B", regular)
		}
	}
	doc.SetFont(family, "", size)
}
