package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sql2world/generator"
	"sql2world/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: sql2world <input.sql> [output.docx]")
		fmt.Println("  input.sql   - SQL文件路径")
		fmt.Println("  output.docx - 输出Word文件路径（可选，默认与输入文件同名）")
		os.Exit(1)
	}

	inputPath := os.Args[1]

	data, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取文件失败: %v\n", err)
		os.Exit(1)
	}

	tables := parser.Parse(string(data))
	if len(tables) == 0 {
		fmt.Fprintln(os.Stderr, "未找到CREATE TABLE语句")
		os.Exit(1)
	}

	outputPath := ""
	if len(os.Args) >= 3 {
		outputPath = os.Args[2]
	} else {
		base := filepath.Base(inputPath)
		ext := filepath.Ext(base)
		name := strings.TrimSuffix(base, ext)
		outputPath = name + ".docx"
	}

	err = generator.Generate(tables, outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "生成文档失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("成功生成 %s，包含 %d 个表格\n", outputPath, len(tables))
}
