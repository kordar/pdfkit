package pdfkit

// Title 居中加粗标题
func (d *Document) Title(text string) *Document {
	return d.TitleWithStyle(text, TitleStyle())
}

// TitleWithStyle 自定义样式标题
func (d *Document) TitleWithStyle(text string, style *Style) *Document {
	if style == nil {
		style = TitleStyle()
	}
	return d.writeBlock(text, style)
}

// Paragraph 段落（自动换行）
func (d *Document) Paragraph(text string) *Document {
	return d.ParagraphWithStyle(text, ParagraphStyle())
}

// ParagraphWithStyle 自定义样式段落
func (d *Document) ParagraphWithStyle(text string, style *Style) *Document {
	if style == nil {
		style = ParagraphStyle()
	}
	return d.writeBlock(text, style)
}

// Text 按当前字体输出一行/一段文字
func (d *Document) Text(text string) *Document {
	return d.TextWithStyle(text, nil)
}

// TextWithStyle 带样式文本
func (d *Document) TextWithStyle(text string, style *Style) *Document {
	return d.writeBlock(text, style)
}

func (d *Document) writeBlock(text string, style *Style) *Document {
	d.ensurePage()
	if style != nil {
		d.space(style.SpaceBefore)
	}
	lineH, align := d.applyStyle(style)
	if lineH <= 0 {
		lineH = d.fontSize * 1.4
	}
	d.pdf.MultiCell(0, lineH, text, "", align, style != nil && style.Fill)
	if style != nil {
		d.space(style.SpaceAfter)
	} else {
		d.pdf.Ln(2)
	}
	return d
}

// Ln 换行（推进 Y）
func (d *Document) Ln(h float64) *Document {
	d.ensurePage()
	d.pdf.Ln(h)
	return d
}
