package pdfkit

import "fmt"

// Header 注册页眉回调（每页 AddPage 时绘制）
func (d *Document) Header(fn PageFunc) *Document {
	d.headerFn = fn
	d.pdf.SetHeaderFunc(func() {
		if d.headerFn != nil {
			d.headerFn(d)
		}
	})
	return d
}

// Footer 注册页脚回调
func (d *Document) Footer(fn PageFunc) *Document {
	d.footerFn = fn
	d.pdf.SetFooterFunc(func() {
		if d.footerFn != nil {
			d.footerFn(d)
		}
	})
	return d
}

// PageNumberFooter 内置页脚：居中「第 n 页」
func (d *Document) PageNumberFooter() *Document {
	return d.Footer(func(doc *Document) {
		pdf := doc.pdf
		_, h := pdf.GetPageSize()
		pdf.SetY(h - doc.marginB + 2)
		family := doc.fontFamily
		size := doc.fontSize
		if size <= 0 {
			size = 9
		}
		pdf.SetFont(family, "", 9)
		pdf.SetTextColor(100, 100, 100)
		pdf.CellFormat(0, 5, fmt.Sprintf("第 %d 页", pdf.PageNo()), "", 0, "C", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
		pdf.SetFont(family, doc.fontStyle, size)
	})
}

// AddPage 手动分页
func (d *Document) AddPage() *Document {
	d.pageStarted = true
	d.pdf.AddPage()
	return d
}

// PageNo 当前页码
func (d *Document) PageNo() int {
	return d.pdf.PageNo()
}
