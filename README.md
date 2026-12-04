# PDFKit

PDFKit 是一个基于 [gofpdf](https://github.com/phpdave11/gofpdf)（`jung-kurt/gofpdf` 的活跃 fork）的 Go 语言 PDF 生成工具库。它提供接近 OpenPDF 的程序化文档 API（Title / Paragraph / Table），输出方式对齐 [excelkit](https://github.com/kordar/excelkit)（`Save` / `Write` / `Download`），业务层无需直接操作 Cell 坐标。

## 特性

- **Document DSL**：`Title` / `Paragraph` / `Text` / `Table` / `Image`
- **中文 UTF-8 字体**：`RegisterFont` + `SetFont`
- **表格**：自动均分列宽、自动分页、跨页重复表头、预置表头/表体样式
- **页眉页脚**：回调注册 + 内置页码页脚
- **HTTP 下载**：`Download(http.ResponseWriter, filename)` → 前端 Blob
- **pdfutil**：struct tag + `[]map[string]any` 快捷导出（对齐 excelutil）

## 安装

```bash
go get github.com/kordar/pdfkit
```

## 中文字体

gofpdf 默认字体不支持中文，导出中文前请注册 TTF，例如 [Noto Sans SC](https://fonts.google.com/noto/specimen/Noto+Sans+SC)：

```go
doc := pdfkit.NewA4().
    RegisterFont("NotoSansSC", "", "./fonts/NotoSansSC-Regular.ttf").
    RegisterFont("NotoSansSC", "B", "./fonts/NotoSansSC-Bold.ttf").
    SetFont("NotoSansSC", "", 12)
```

本仓库不内置字体文件。测试可通过环境变量启用中文用例：

```bash
PDFKIT_FONT_REGULAR=./fonts/NotoSansSC-Regular.ttf \
PDFKIT_FONT_BOLD=./fonts/NotoSansSC-Bold.ttf \
go test ./...
```

## 快速开始

```go
package main

import (
    "github.com/kordar/pdfkit"
)

func main() {
    doc := pdfkit.NewA4().
        PageNumberFooter().
        Title("数据治理规则整改报告").
        Paragraph("本报告用于展示本月数据治理规则整改情况。").
        Table(pdfkit.TableOptions{
            Headers: []string{"规则编号", "规则名称", "规则类型", "整改状态"},
            Rows: [][]string{
                {"RULE_001", "财政区划代码校验", "编码规则", "正常"},
                {"RULE_002", "金额区间校验", "数值规则", "待整改"},
            },
            HeaderStyle: pdfkit.TableHeaderBlueStyle(),
            BodyStyle:   pdfkit.TableBodyBlueStyle(),
        })

    if err := doc.Save("report.pdf"); err != nil {
        panic(err)
    }
}
```

> 上例若含中文，请先 `RegisterFont` / `SetFont`。

## Web 导出（Blob 下载）

```go
func ExportPDF(w http.ResponseWriter, r *http.Request) {
    doc := pdfkit.NewA4().
        Title("Report").
        Paragraph("exported from pdfkit").
        Table(pdfkit.TableOptions{
            Headers: []string{"Code", "Name"},
            Rows:    [][]string{{"A1", "Item"}},
        })

    if err := doc.Download(w, "report.pdf"); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}
```

前端：

```ts
const response = await axios.get(`/api/report/${id}/pdf`, { responseType: 'blob' })
const blob = new Blob([response.data], { type: 'application/pdf' })
const url = URL.createObjectURL(blob)
const a = document.createElement('a')
a.href = url
a.download = 'report.pdf'
a.click()
URL.revokeObjectURL(url)
```

## pdfutil

用结构体 tag 描述列（`json` 作 key，`pdf` 优先作表头，否则回退 `excel`），数据源为 `[]map[string]any`。列解析逻辑与 excelutil 共享 [`kitutil`](../kitutil)，对外 API 不变：

```go
type RuleRow struct {
    Code   string `json:"code" pdf:"规则编号"`
    Name   string `json:"name" pdf:"规则名称"`
    Status string `json:"status" pdf:"状态"`
}

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
    // 中文场景先设置默认字体
    pdfutil.SetDefaultFont("NotoSansSC",
        "./fonts/NotoSansSC-Regular.ttf",
        "./fonts/NotoSansSC-Bold.ttf",
        11,
    )

    rows := []map[string]any{
        {"code": "R1", "name": "Check A", "status": "OK"},
    }
    _ = pdfutil.OutputMapDataForStruct[RuleRow](rows, "规则报告", "rules.pdf", w)

    // 或单次导出指定字体（优先于 SetDefaultFont）
    // _ = pdfutil.OutputMapDataForStructWithStylesAndFont[RuleRow](
    //     rows, "规则报告", "rules.pdf", w,
    //     pdfkit.TableHeaderBlueStyle(), pdfkit.TableBodyBlueStyle(),
    //     &pdfutil.FontConfig{Family: "NotoSansSC", RegularTTF: "...", BoldTTF: "...", Size: 11},
    // )
}
```

## 核心 API

| 方法 | 说明 |
| --- | --- |
| `NewA4()` / `New(orientation, unit, size)` | 创建文档 |
| `RegisterFont` / `RegisterFontBytes` / `SetFont` | UTF-8 字体（路径或 embed 字节） |
| `Title` / `Paragraph` / `Text` | 标题与段落 |
| `Table(TableOptions)` | 表格（可用 `MaxRows` 截断） |
| `Image` / `ImageBytes` | 图片 |
| `Header` / `Footer` / `PageNumberFooter` | 页眉页脚 |
| `Bytes` / `Save` / `Write` / `Download` | 输出（中文文件名走 `filename*`） |

### 能力边界

| 场景 | 说明 |
| --- | --- |
| 超大表 | PDF 需全量布局，用 `TableOptions.MaxRows` 限行；更大导出请用 excelkit |
| 中文 | 必须 `RegisterFont` / `RegisterFontBytes`，或 pdfutil `FontConfig` / `SetDefaultFont` |
| 流式 | PDF 无行级流式写入；大数据优先 Excel |

## 与 excelkit / OpenPDF

| Java OpenPDF | excelkit | pdfkit |
| --- | --- | --- |
| `Document` | `ExportBuilder` | `Document` |
| `Paragraph` | Sheet Title/Subtitle | `Title` / `Paragraph` |
| `PdfPTable` | `Column` + rows | `Table` |
| `PdfWriter` | `Save` / `Write` | `Save` / `Write` / `Bytes` |
| Servlet 下载 | `Download` | `Download` |

底层引擎为 `phpdave11/gofpdf`；业务只依赖 pdfkit API，便于日后替换实现。

## License

MIT
