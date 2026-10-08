package pdfutil

import (
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/kordar/pdfkit"
)

// Column 列定义（适配 pdfkit.Table）
type Column struct {
	Header string
	Key    string
	Ignore bool
	Value  func(map[string]any) any
	Order  int
	Index  int // 1-based 展示位置，0 表示按 Order/声明顺序
}

var (
	parseColumnsCache  sync.Map
	defaultFontFamily  string
	defaultFontRegular string
	defaultFontBold    string
	defaultFontSize    float64 = 11
)

// SetDefaultFont 设置 pdfutil 导出时使用的 UTF-8 字体（中文必需）
func SetDefaultFont(family, regularTTF, boldTTF string, size float64) {
	defaultFontFamily = family
	defaultFontRegular = regularTTF
	defaultFontBold = boldTTF
	if size > 0 {
		defaultFontSize = size
	}
}

// ParseColumns 从 struct 解析列：json 作为 key，pdf tag 优先作表头，否则回退 excel tag / 字段名
func ParseColumns[T any]() []Column {
	var t T
	typ := reflect.TypeOf(t)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return nil
	}

	cacheKey := typ.String()
	if cached, ok := parseColumnsCache.Load(cacheKey); ok {
		cols := cached.([]Column)
		res := make([]Column, len(cols))
		copy(res, cols)
		return res
	}

	var cols []Column
	colIndex := 0
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}

		jsonTag := f.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}
		jsonKey := jsonTag
		if idx := strings.IndexByte(jsonTag, ','); idx != -1 {
			jsonKey = jsonTag[:idx]
		}
		if jsonKey == "" {
			continue
		}

		pdfTag := f.Tag.Get("pdf")
		excelTag := f.Tag.Get("excel")
		ignore := pdfTag == "-" || excelTag == "-"

		header := pdfTag
		if header == "" || header == "-" {
			header = excelTag
		}
		if header == "" || header == "-" {
			header = f.Name
		}

		idx := 0
		if !ignore {
			colIndex++
			idx = colIndex
		}

		k := jsonKey
		cols = append(cols, Column{
			Header: header,
			Key:    k,
			Ignore: ignore,
			Index:  idx,
			Value: func(m map[string]any) any {
				return GetNestedValue(m, k)
			},
		})
	}

	parseColumnsCache.Store(cacheKey, cols)
	res := make([]Column, len(cols))
	copy(res, cols)
	return res
}

// ColumnBuilder 流式构建 Column
type ColumnBuilder struct {
	col Column
}

func Col(key string) *ColumnBuilder {
	return &ColumnBuilder{col: Column{Key: key}}
}

func (b *ColumnBuilder) Header(header string) *ColumnBuilder {
	b.col.Header = header
	return b
}

func (b *ColumnBuilder) Format(fn func(map[string]any) any) *ColumnBuilder {
	b.col.Value = fn
	return b
}

func (b *ColumnBuilder) Ignore(ignore bool) *ColumnBuilder {
	b.col.Ignore = ignore
	return b
}

func (b *ColumnBuilder) Order(order int) *ColumnBuilder {
	b.col.Order = order
	return b
}

func (b *ColumnBuilder) Index(idx int) *ColumnBuilder {
	b.col.Index = idx
	return b
}

func (b *ColumnBuilder) Build() Column { return b.col }

// GetNestedValue 支持 "a.b.c" 点路径
func GetNestedValue(m map[string]any, path string) any {
	if path == "" {
		return nil
	}
	if !strings.Contains(path, ".") {
		return m[path]
	}
	parts := strings.Split(path, ".")
	var current any = m
	for _, part := range parts {
		if current == nil {
			return nil
		}
		mv, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = mv[part]
	}
	return current
}

func MergeColumns(defaultCols, customCols []Column) []Column {
	m := make(map[string]Column)
	for _, col := range defaultCols {
		m[col.Key] = col
	}
	for _, col := range customCols {
		if existing, ok := m[col.Key]; ok {
			if col.Index > 0 {
				existing.Index = col.Index
			}
			if col.Header != "" {
				existing.Header = col.Header
			}
			if col.Value != nil {
				existing.Value = col.Value
			}
			if col.Order != 0 {
				existing.Order = col.Order
			}
			existing.Ignore = col.Ignore
			m[col.Key] = existing
		} else {
			m[col.Key] = col
		}
	}

	var result []Column
	used := make(map[string]bool)
	for _, col := range defaultCols {
		if c, ok := m[col.Key]; ok {
			result = append(result, c)
			used[col.Key] = true
		}
	}
	for _, col := range customCols {
		if !used[col.Key] {
			result = append(result, col)
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Order < result[j].Order
	})
	return result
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
	rows, ok := toMapSlice(data)
	if !ok {
		return fmt.Errorf("pdfutil: data must be a slice of map[string]any")
	}

	cols := MergeColumns(ParseColumns[T](), customCols)
	sort.SliceStable(cols, func(i, j int) bool {
		ai, aj := cols[i].Index, cols[j].Index
		if ai == 0 && aj == 0 {
			return false
		}
		if ai == 0 {
			return false
		}
		if aj == 0 {
			return true
		}
		return ai < aj
	})

	headers := make([]string, 0, len(cols))
	active := make([]Column, 0, len(cols))
	for _, c := range cols {
		if c.Ignore || (c.Key == "" && c.Value == nil) {
			continue
		}
		headers = append(headers, c.Header)
		active = append(active, c)
	}

	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		line := make([]string, len(active))
		for i, c := range active {
			valFn := c.Value
			if valFn == nil {
				key := c.Key
				valFn = func(m map[string]any) any { return GetNestedValue(m, key) }
			}
			line[i] = fmt.Sprint(valFn(row))
			if line[i] == "<nil>" {
				line[i] = ""
			}
		}
		tableRows = append(tableRows, line)
	}

	doc := pdfkit.NewA4().PageNumberFooter()
	applyDefaultFont(doc)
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

func applyDefaultFont(doc *pdfkit.Document) {
	if defaultFontFamily == "" || defaultFontRegular == "" {
		return
	}
	doc.RegisterFont(defaultFontFamily, "", defaultFontRegular)
	if defaultFontBold != "" {
		doc.RegisterFont(defaultFontFamily, "B", defaultFontBold)
	} else {
		doc.RegisterFont(defaultFontFamily, "B", defaultFontRegular)
	}
	doc.SetFont(defaultFontFamily, "", defaultFontSize)
}

func toMapSlice(data any) ([]map[string]any, bool) {
	if data == nil {
		return nil, false
	}
	if v, ok := data.([]map[string]any); ok {
		return v, true
	}
	rv := reflect.ValueOf(data)
	if rv.Kind() != reflect.Slice {
		return nil, false
	}
	out := make([]map[string]any, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		mv := rv.Index(i)
		if mv.Kind() == reflect.Interface {
			mv = mv.Elem()
		}
		if m, ok := mv.Interface().(map[string]any); ok {
			out = append(out, m)
			continue
		}
		return nil, false
	}
	return out, true
}
