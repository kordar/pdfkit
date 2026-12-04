package pdfkit

// RegisterFont 注册 UTF-8 TrueType 字体（中文必需）。
// style: "" | "B" | "I" | "BI"；ttfPath 为 .ttf 文件路径。
func (d *Document) RegisterFont(family, style, ttfPath string) *Document {
	d.pdf.AddUTF8Font(family, style, ttfPath)
	if err := d.pdf.Error(); err != nil {
		d.setErr(err)
	}
	return d
}

// RegisterFontBytes 从内存字节注册 UTF-8 TrueType（适合 embed）。
func (d *Document) RegisterFontBytes(family, style string, ttf []byte) *Document {
	if len(ttf) == 0 {
		return d
	}
	d.pdf.AddUTF8FontFromBytes(family, style, ttf)
	if err := d.pdf.Error(); err != nil {
		d.setErr(err)
	}
	return d
}

// SetFont 设置当前默认字体
func (d *Document) SetFont(family, style string, size float64) *Document {
	if family != "" {
		d.fontFamily = family
	}
	d.fontStyle = style
	if size > 0 {
		d.fontSize = size
	}
	d.pdf.SetFont(d.fontFamily, d.fontStyle, d.fontSize)
	return d
}

// FontFamily 当前字体族
func (d *Document) FontFamily() string { return d.fontFamily }

// FontSize 当前字号
func (d *Document) FontSize() float64 { return d.fontSize }
