package pdfkit

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
)

// Bytes 生成 PDF 二进制
func (d *Document) Bytes() ([]byte, error) {
	if err := d.Err(); err != nil {
		return nil, err
	}
	d.ensurePage()
	var buf bytes.Buffer
	if err := d.pdf.Output(&buf); err != nil {
		return nil, err
	}
	if err := d.pdf.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Write 将 PDF 写入 io.Writer
func (d *Document) Write(w io.Writer) error {
	if err := d.Err(); err != nil {
		return err
	}
	d.ensurePage()
	if err := d.pdf.Output(w); err != nil {
		return err
	}
	return d.pdf.Error()
}

// Save 保存到文件
func (d *Document) Save(filename string) error {
	if err := d.Err(); err != nil {
		return err
	}
	d.ensurePage()
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := d.pdf.Output(f); err != nil {
		return err
	}
	return d.pdf.Error()
}

// Download 写入 HTTP 响应并设置 PDF 下载头（对齐 excelkit.Download）
func (d *Document) Download(w http.ResponseWriter, filename string, headers ...http.Header) error {
	w.Header().Set("Content-Type", "application/pdf")

	encoded := url.PathEscape(filename)
	w.Header().Set("Content-Disposition",
		"attachment; filename=\""+filename+"\"; filename*=UTF-8''"+encoded)
	w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")

	for _, h := range headers {
		for k, v := range h {
			for _, vv := range v {
				w.Header().Add(k, vv)
			}
		}
	}

	return d.Write(w)
}
