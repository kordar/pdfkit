package pdfkit

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jung-kurt/gofpdf"
)

// ImageOptions 图片选项
type ImageOptions struct {
	Width  float64 // 显示宽度（mm），0 且 Height 也为 0 时使用内容区宽度
	Height float64 // 显示高度（mm），0 表示按比例计算
	Center bool    // 水平居中
}

// Image 从文件路径插入图片
func (d *Document) Image(path string, opts ImageOptions) *Document {
	d.ensurePage()
	imgOpt := gofpdf.ImageOptions{ImageType: imageTypeFromName(path), ReadDpi: true}
	info := d.pdf.RegisterImageOptions(path, imgOpt)
	if err := d.pdf.Error(); err != nil {
		d.setErr(err)
		return d
	}
	if info == nil {
		d.setErr(fmt.Errorf("pdfkit: failed to register image %q", path))
		return d
	}
	d.placeImage(path, opts, imgOpt)
	return d
}

// ImageBytes 从内存字节插入图片（name 需带扩展名，如 "logo.png"）
func (d *Document) ImageBytes(name string, data []byte, opts ImageOptions) *Document {
	d.ensurePage()
	if name == "" {
		name = "image.png"
	}
	imgOpt := gofpdf.ImageOptions{ImageType: imageTypeFromName(name), ReadDpi: true}
	info := d.pdf.RegisterImageOptionsReader(name, imgOpt, bytes.NewReader(data))
	if err := d.pdf.Error(); err != nil {
		d.setErr(err)
		return d
	}
	if info == nil {
		d.setErr(fmt.Errorf("pdfkit: failed to register image %q", name))
		return d
	}
	d.placeImage(name, opts, imgOpt)
	return d
}

func (d *Document) placeImage(name string, opts ImageOptions, imgOpt gofpdf.ImageOptions) {
	info := d.pdf.GetImageInfo(name)
	if info == nil {
		d.setErr(fmt.Errorf("pdfkit: image %q not registered", name))
		return
	}

	w := opts.Width
	h := opts.Height
	iw, ih := info.Extent()
	if w <= 0 && h <= 0 {
		w = d.ContentWidth()
	}
	if w > 0 && h <= 0 && iw > 0 {
		h = ih * w / iw
	} else if h > 0 && w <= 0 && ih > 0 {
		w = iw * h / ih
	}

	x := d.marginL
	if opts.Center {
		x = d.marginL + (d.ContentWidth()-w)/2
	}
	y := d.pdf.GetY()

	d.pdf.ImageOptions(name, x, y, w, h, false, imgOpt, 0, "")
	d.pdf.SetY(y + h + 2)
}

func imageTypeFromName(name string) string {
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(name), "."))
	switch ext {
	case "JPG":
		return "JPEG"
	case "JPEG", "PNG", "GIF":
		return ext
	default:
		return "PNG"
	}
}
