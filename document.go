package pdfkit

import (
	"github.com/phpdave11/gofpdf"
)

// PageFunc 页眉/页脚回调。绘制时请自行定位绝对坐标，勿依赖当前 Y。
type PageFunc func(doc *Document)

// Document 高层 PDF 文档（封装 gofpdf，业务不直接碰 Cell 坐标）
type Document struct {
	pdf *gofpdf.Fpdf

	fontFamily string
	fontStyle  string
	fontSize   float64

	marginL float64
	marginT float64
	marginR float64
	marginB float64

	pageStarted bool
	headerFn    PageFunc
	footerFn    PageFunc

	err error
}

// New 创建文档。orientation: "P"|"L"；unit: "mm"；size: "A4" 等。
func New(orientation, unit, size string) *Document {
	if orientation == "" {
		orientation = "P"
	}
	if unit == "" {
		unit = "mm"
	}
	if size == "" {
		size = "A4"
	}
	pdf := gofpdf.New(orientation, unit, size, "")
	d := &Document{
		pdf:        pdf,
		fontFamily: "Arial",
		fontStyle:  "",
		fontSize:   12,
		marginL:    15,
		marginT:    15,
		marginR:    15,
		marginB:    15,
	}
	pdf.SetMargins(d.marginL, d.marginT, d.marginR)
	pdf.SetAutoPageBreak(true, d.marginB)
	pdf.SetFont(d.fontFamily, d.fontStyle, d.fontSize)
	return d
}

// NewA4 纵向 A4，页边距 15mm
func NewA4() *Document {
	return New("P", "mm", "A4")
}

// PDF 返回底层 gofpdf 实例（高级定制用）
func (d *Document) PDF() *gofpdf.Fpdf {
	return d.pdf
}

// SetMargins 设置页边距
func (d *Document) SetMargins(left, top, right, bottom float64) *Document {
	d.marginL, d.marginT, d.marginR, d.marginB = left, top, right, bottom
	d.pdf.SetMargins(left, top, right)
	d.pdf.SetAutoPageBreak(true, bottom)
	return d
}

// ContentWidth 可用内容宽度
func (d *Document) ContentWidth() float64 {
	w, _ := d.pdf.GetPageSize()
	return w - d.marginL - d.marginR
}

// ensurePage 确保至少有一页
func (d *Document) ensurePage() {
	if d.pageStarted {
		return
	}
	d.pageStarted = true
	d.pdf.AddPage()
}

// setErr 记录首个错误
func (d *Document) setErr(err error) {
	if err != nil && d.err == nil {
		d.err = err
	}
}

// Err 返回构建过程中的错误
func (d *Document) Err() error {
	if d.err != nil {
		return d.err
	}
	return d.pdf.Error()
}

// applyStyle 应用样式到当前 PDF 状态
func (d *Document) applyStyle(s *Style) (lineH float64, align string) {
	family := d.fontFamily
	style := d.fontStyle
	size := d.fontSize
	align = string(AlignLeft)
	d.pdf.SetTextColor(0, 0, 0)

	if s != nil {
		if s.Family != "" {
			family = s.Family
		}
		// Style 字段表示字重/斜体；空字符串表示 Regular
		style = s.Style
		if s.Size > 0 {
			size = s.Size
		}
		d.pdf.SetTextColor(s.ColorR, s.ColorG, s.ColorB)
		if s.Fill {
			d.pdf.SetFillColor(s.FillR, s.FillG, s.FillB)
		}
		align = s.align()
	}
	d.pdf.SetFont(family, style, size)
	lineH = size * 1.4
	if s != nil {
		if h := s.lineHeight(); h > 0 {
			lineH = h
		}
	}
	return lineH, align
}

// spaceBefore / spaceAfter
func (d *Document) space(v float64) {
	if v > 0 {
		d.pdf.Ln(v)
	}
}
