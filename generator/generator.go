package generator

import (
	"archive/zip"
	"fmt"
	"os"
	"strings"

	"sql2world/parser"
)

// Generate 根据解析的表结构生成Word文档
func Generate(tables []parser.Table, output string) error {
	f, err := os.Create(output)
	if err != nil {
		return err
	}
	defer f.Close()

	w := zip.NewWriter(f)
	defer w.Close()

	files := map[string]string{
		"[Content_Types].xml":            contentTypesXML,
		"_rels/.rels":                    relsXML,
		"word/_rels/document.xml.rels":   documentRelsXML,
		"word/document.xml":             buildDocumentXML(tables),
	}

	for name, content := range files {
		fw, err := w.Create(name)
		if err != nil {
			return fmt.Errorf("创建ZIP条目 %s 失败: %w", name, err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			return fmt.Errorf("写入ZIP条目 %s 失败: %w", name, err)
		}
	}

	return nil
}

func buildDocumentXML(tables []parser.Table) string {
	var b strings.Builder

	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<w:document xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)
	b.WriteString(`<w:body>`)

	for i, table := range tables {
		if i > 0 {
			b.WriteString(`<w:p><w:pPr><w:spacing w:after="200"/></w:pPr></w:p>`)
		}

		// 表标题
		title := escapeXML(table.Name)
		if table.Comment != "" {
			title += "（" + escapeXML(table.Comment) + "）"
		}
		b.WriteString(fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:after="100"/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="Times New Roman" w:eastAsia="宋体" w:hAnsi="Times New Roman"/><w:b/><w:sz w:val="24"/><w:szCs w:val="24"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, title))

		// 三线表
		writeTable(&b, table)
	}

	// 节属性（A4纸张，标准页边距）
	b.WriteString(`<w:sectPr>`)
	b.WriteString(`<w:pgSz w:w="11906" w:h="16838"/>`)
	b.WriteString(`<w:pgMar w:top="1440" w:right="1800" w:bottom="1440" w:left="1800" w:header="851" w:footer="992" w:gutter="0"/>`)
	b.WriteString(`</w:sectPr>`)
	b.WriteString(`</w:body>`)
	b.WriteString(`</w:document>`)

	return b.String()
}

func writeTable(b *strings.Builder, table parser.Table) {
	headers := []string{"字段名", "类型", "约束", "描述"}

	b.WriteString(`<w:tbl>`)

	// 表格属性
	b.WriteString(`<w:tblPr>`)
	b.WriteString(`<w:tblW w:w="8400" w:type="dxa"/>`)
	b.WriteString(`<w:jc w:val="center"/>`)
	b.WriteString(`<w:tblBorders>`)
	b.WriteString(`<w:top w:val="single" w:sz="12" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:left w:val="nil"/>`)
	b.WriteString(`<w:bottom w:val="single" w:sz="12" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:right w:val="nil"/>`)
	b.WriteString(`<w:insideH w:val="nil"/>`)
	b.WriteString(`<w:insideV w:val="nil"/>`)
	b.WriteString(`</w:tblBorders>`)
	b.WriteString(`<w:tblLook w:val="0000" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:noHBand="0" w:noVBand="0"/>`)
	b.WriteString(`</w:tblPr>`)

	// 表格网格（4列）
	b.WriteString(`<w:tblGrid>`)
	b.WriteString(`<w:gridCol w:w="2000"/>`)
	b.WriteString(`<w:gridCol w:w="2000"/>`)
	b.WriteString(`<w:gridCol w:w="2400"/>`)
	b.WriteString(`<w:gridCol w:w="2000"/>`)
	b.WriteString(`</w:tblGrid>`)

	// 表头行
	b.WriteString(`<w:tr>`)
	for _, h := range headers {
		writeHeaderCell(b, h)
	}
	b.WriteString(`</w:tr>`)

	// 数据行
	for i, col := range table.Columns {
		isLast := i == len(table.Columns)-1
		constraintsCN := parser.ConstraintsToChinese(col.Constraints)
		typeUpper := strings.ToUpper(col.Type)
		values := []string{col.Name, typeUpper, constraintsCN, col.Comment}

		b.WriteString(`<w:tr>`)
		for _, v := range values {
			writeDataCell(b, v, isLast)
		}
		b.WriteString(`</w:tr>`)
	}

	b.WriteString(`</w:tbl>`)
}

// writeHeaderCell 写入表头单元格（加粗，底部1磅细线）
func writeHeaderCell(b *strings.Builder, text string) {
	b.WriteString(`<w:tc>`)
	b.WriteString(`<w:tcPr>`)
	b.WriteString(`<w:tcBorders>`)
	b.WriteString(`<w:top w:val="single" w:sz="12" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:bottom w:val="single" w:sz="8" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:left w:val="nil"/>`)
	b.WriteString(`<w:right w:val="nil"/>`)
	b.WriteString(`</w:tcBorders>`)
	b.WriteString(`<w:vAlign w:val="center"/>`)
	b.WriteString(`</w:tcPr>`)
	b.WriteString(fmt.Sprintf(
		`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:line="240" w:lineRule="auto"/></w:pPr>`+
			`<w:r><w:rPr>`+
			`<w:rFonts w:ascii="Times New Roman" w:eastAsia="宋体" w:hAnsi="Times New Roman"/>`+
			`<w:b/><w:sz w:val="21"/><w:szCs w:val="21"/>`+
			`</w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
		escapeXML(text)))
	b.WriteString(`</w:tc>`)
}

// writeDataCell 写入数据单元格
func writeDataCell(b *strings.Builder, text string, isLastRow bool) {
	b.WriteString(`<w:tc>`)
	b.WriteString(`<w:tcPr>`)
	if isLastRow {
		b.WriteString(`<w:tcBorders>`)
		b.WriteString(`<w:top w:val="nil"/>`)
		b.WriteString(`<w:bottom w:val="single" w:sz="12" w:space="0" w:color="000000"/>`)
		b.WriteString(`<w:left w:val="nil"/>`)
		b.WriteString(`<w:right w:val="nil"/>`)
		b.WriteString(`</w:tcBorders>`)
	}
	b.WriteString(`<w:vAlign w:val="center"/>`)
	b.WriteString(`</w:tcPr>`)
	b.WriteString(fmt.Sprintf(
		`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:line="240" w:lineRule="auto"/></w:pPr>`+
			`<w:r><w:rPr>`+
			`<w:rFonts w:ascii="Times New Roman" w:eastAsia="宋体" w:hAnsi="Times New Roman"/>`+
			`<w:sz w:val="21"/><w:szCs w:val="21"/>`+
			`</w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
		escapeXML(text)))
	b.WriteString(`</w:tc>`)
}

func escapeXML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "'", "&apos;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}

const contentTypesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

const relsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const documentRelsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
</Relationships>`
