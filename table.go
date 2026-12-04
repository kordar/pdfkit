package pdfkit

// TableOptions 表格选项
type TableOptions struct {
	Headers          []string
	Rows             [][]string
	ColWidths        []float64 // 可选；空则均分可用宽度
	HeaderStyle      *Style
	BodyStyle        *Style
	SkipRepeatHeader bool // 为 true 时跨页不重复表头；默认 false（即重复）
	MaxRows          int  // >0 时只渲染前 N 行数据（防止超大表撑爆内存）
}

// Table 绘制表格（自动分页，默认跨页重复表头）
func (d *Document) Table(opts TableOptions) *Document {
	d.ensurePage()

	headers := opts.Headers
	cols := len(headers)
	if cols == 0 && len(opts.Rows) > 0 {
		cols = len(opts.Rows[0])
	}
	if cols == 0 {
		return d
	}

	widths := opts.ColWidths
	if len(widths) != cols {
		widths = equalWidths(d.ContentWidth(), cols)
	}

	headerStyle := opts.HeaderStyle
	if headerStyle == nil {
		headerStyle = TableHeaderBlueStyle()
	}
	bodyStyle := opts.BodyStyle
	if bodyStyle == nil {
		bodyStyle = TableBodyBlueStyle()
	}

	repeat := !opts.SkipRepeatHeader
	rows := opts.Rows
	if opts.MaxRows > 0 && len(rows) > opts.MaxRows {
		rows = rows[:opts.MaxRows]
	}

	if len(headers) > 0 {
		d.drawTableRow(headers, widths, headerStyle)
	}

	_, pageH := d.pdf.GetPageSize()
	bottomLimit := pageH - d.marginB

	for _, row := range rows {
		cells := normalizeRow(row, cols)
		lineH, _ := d.applyStyle(bodyStyle)
		rowH := d.measureRowHeight(cells, widths, lineH)
		if d.pdf.GetY()+rowH > bottomLimit {
			d.pdf.AddPage()
			if repeat && len(headers) > 0 {
				d.drawTableRow(headers, widths, headerStyle)
			}
		}
		d.drawTableRow(cells, widths, bodyStyle)
	}
	d.pdf.Ln(2)
	return d
}

func equalWidths(total float64, n int) []float64 {
	if n <= 0 {
		return nil
	}
	w := total / float64(n)
	out := make([]float64, n)
	for i := range out {
		out[i] = w
	}
	return out
}

func normalizeRow(row []string, cols int) []string {
	out := make([]string, cols)
	for i := 0; i < cols; i++ {
		if i < len(row) {
			out[i] = row[i]
		}
	}
	return out
}

func (d *Document) measureRowHeight(cells []string, widths []float64, lineH float64) float64 {
	if lineH <= 0 {
		lineH = 7
	}
	maxLines := 1
	for i, cell := range cells {
		w := widths[i]
		lines := d.pdf.SplitLines([]byte(cell), w-1)
		if n := len(lines); n > maxLines {
			maxLines = n
		}
	}
	if maxLines < 1 {
		maxLines = 1
	}
	return float64(maxLines) * lineH
}

func (d *Document) drawTableRow(cells []string, widths []float64, style *Style) {
	lineH, align := d.applyStyle(style)
	if lineH <= 0 {
		lineH = 7
	}
	rowH := d.measureRowHeight(cells, widths, lineH)
	x0 := d.marginL
	y0 := d.pdf.GetY()

	border := style != nil && style.Border
	fill := style != nil && style.Fill

	x := x0
	for i, cell := range cells {
		w := widths[i]
		d.pdf.Rect(x, y0, w, rowH, rectStyle(border, fill))
		d.pdf.SetXY(x, y0)
		d.pdf.MultiCell(w, lineH, cell, "", align, false)
		x += w
	}
	d.pdf.SetXY(d.marginL, y0+rowH)
}

func rectStyle(border, fill bool) string {
	switch {
	case border && fill:
		return "DF"
	case fill:
		return "F"
	case border:
		return "D"
	default:
		return ""
	}
}
