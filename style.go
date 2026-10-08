package pdfkit

// Align 文本对齐方式
type Align string

const (
	AlignLeft    Align = "L"
	AlignCenter  Align = "C"
	AlignRight   Align = "R"
	AlignJustify Align = "J"
)

// Style 描述文字/单元格样式（与 excelkit.Style 概念对齐）
type Style struct {
	Family      string  // 字体族，空则沿用 Document 当前字体
	Style       string  // "" | "B" | "I" | "BI"
	Size        float64 // 字号，0 表示沿用当前
	ColorR      int     // 文字颜色 0-255
	ColorG      int
	ColorB      int
	FillR       int // 填充色；Fill 为 true 时生效
	FillG       int
	FillB       int
	Fill        bool
	Align       Align
	LineH       float64 // 行高，0 表示 Size * 1.4
	SpaceBefore float64
	SpaceAfter  float64
	Border      bool // 单元格是否画边框
}

func (s *Style) lineHeight() float64 {
	if s == nil {
		return 0
	}
	if s.LineH > 0 {
		return s.LineH
	}
	if s.Size > 0 {
		return s.Size * 1.4
	}
	return 0
}

func (s *Style) align() string {
	if s == nil || s.Align == "" {
		return string(AlignLeft)
	}
	return string(s.Align)
}

// TitleStyle 默认标题样式
func TitleStyle() *Style {
	return &Style{
		Style:      "B",
		Size:       18,
		Align:      AlignCenter,
		SpaceAfter: 8,
		LineH:      12,
	}
}

// ParagraphStyle 默认段落样式
func ParagraphStyle() *Style {
	return &Style{
		Size:       11,
		Align:      AlignLeft,
		SpaceAfter: 4,
		LineH:      6,
	}
}

// TableHeaderBlueStyle 蓝色表头（对齐 excelkit 命名）
func TableHeaderBlueStyle() *Style {
	return &Style{
		Style:  "B",
		Size:   10,
		ColorR: 255, ColorG: 255, ColorB: 255,
		Fill:  true,
		FillR: 0x1F, FillG: 0x4E, FillB: 0x79,
		Align:  AlignCenter,
		LineH:  7,
		Border: true,
	}
}

// TableBodyBlueStyle 蓝色主题表体
func TableBodyBlueStyle() *Style {
	return &Style{
		Size:   10,
		ColorR: 0x1F, ColorG: 0x1F, ColorB: 0x1F,
		Fill:  true,
		FillR: 255, FillG: 255, FillB: 255,
		Align:  AlignLeft,
		LineH:  7,
		Border: true,
	}
}

// TableHeaderDarkStyle 深色表头
func TableHeaderDarkStyle() *Style {
	return &Style{
		Style:  "B",
		Size:   10,
		ColorR: 255, ColorG: 255, ColorB: 255,
		Fill:  true,
		FillR: 0x33, FillG: 0x33, FillB: 0x33,
		Align:  AlignCenter,
		LineH:  7,
		Border: true,
	}
}

// TableBodyDarkStyle 深色主题表体
func TableBodyDarkStyle() *Style {
	return &Style{
		Size:   10,
		ColorR: 0x1F, ColorG: 0x1F, ColorB: 0x1F,
		Fill:  true,
		FillR: 255, FillG: 255, FillB: 255,
		Align:  AlignLeft,
		LineH:  7,
		Border: true,
	}
}

// TableHeaderLightStyle 浅色表头
func TableHeaderLightStyle() *Style {
	return &Style{
		Style:  "B",
		Size:   10,
		ColorR: 0x1F, ColorG: 0x1F, ColorB: 0x1F,
		Fill:  true,
		FillR: 0xF2, FillG: 0xF2, FillB: 0xF2,
		Align:  AlignCenter,
		LineH:  7,
		Border: true,
	}
}

// TableBodyLightStyle 浅色主题表体
func TableBodyLightStyle() *Style {
	return &Style{
		Size:   10,
		ColorR: 0x1F, ColorG: 0x1F, ColorB: 0x1F,
		Fill:  true,
		FillR: 255, FillG: 255, FillB: 255,
		Align:  AlignLeft,
		LineH:  7,
		Border: true,
	}
}

// TableHeaderGreenStyle 绿色表头
func TableHeaderGreenStyle() *Style {
	return &Style{
		Style:  "B",
		Size:   10,
		ColorR: 255, ColorG: 255, ColorB: 255,
		Fill:  true,
		FillR: 0x2E, FillG: 0x7D, FillB: 0x32,
		Align:  AlignCenter,
		LineH:  7,
		Border: true,
	}
}

// TableBodyGreenStyle 绿色主题表体
func TableBodyGreenStyle() *Style {
	return &Style{
		Size:   10,
		ColorR: 0x1F, ColorG: 0x1F, ColorB: 0x1F,
		Fill:  true,
		FillR: 255, FillG: 255, FillB: 255,
		Align:  AlignLeft,
		LineH:  7,
		Border: true,
	}
}
