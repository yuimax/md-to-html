package main

import (
	_ "embed"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

//go:embed template.html
var htmlTemplate string

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "使い方: %s <input.md> [output.html]\n", os.Args[0])
		os.Exit(1)
	}

	inputPath := os.Args[1]
	var outputPath string
	if len(os.Args) >= 3 {
		outputPath = os.Args[2]
	} else {
		ext := filepath.Ext(inputPath)
		outputPath = strings.TrimSuffix(inputPath, ext) + ".html"
	}

	mdBytes, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "読み込みエラー: %v\n", err)
		os.Exit(1)
	}

	// HTMLの </script> タグがMarkdown内に含まれていても壊れないようにエスケープ
	safeMarkdown := strings.ReplaceAll(string(mdBytes), "</script", "<\\/script")
	safeMarkdown = strings.ReplaceAll(safeMarkdown, "</SCRIPT", "<\\/SCRIPT")

	title := html.EscapeString(strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath)))

	result := strings.Replace(htmlTemplate, "{{TITLE}}", title, 1)
	result = strings.Replace(result, "{{MARKDOWN_DATA}}", safeMarkdown, 1)

	err = os.WriteFile(outputPath, []byte(result), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "書き込みエラー: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("生成完了: %s\n", outputPath)
}
