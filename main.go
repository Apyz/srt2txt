// Command srt2txt converts SubRip (.srt) subtitle files into plain text.
//
// Usage:
//
//	srt2txt [flags] <input.srt> [output.txt]
//	srt2txt -i input.srt -o output.txt -join
//
// If no output is given, the input name is reused with a .txt extension.
// With -all, every .srt in the current directory is converted.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"srt2txt/srt"
)

type options struct {
	in, out  string
	join     bool
	blank    bool
	numbered bool
	strip    bool
	stdout   bool
	bom      bool
	all      bool
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

func run(argv []string) error {
	o, positional := parseFlags(argv)
	if o.all {
		return convertAll(o)
	}

	in := o.in
	if in == "" && len(positional) > 0 {
		in = positional[0]
	}
	if in == "" {
		return fmt.Errorf("没有指定输入文件\n\n%s", usage())
	}

	data, err := os.ReadFile(in)
	if err != nil {
		return fmt.Errorf("读取 %q 失败: %w", in, err)
	}
	content, count, skipped, err := convert(data, o)
	if err != nil {
		return err
	}

	if o.stdout {
		_, err = os.Stdout.Write(content)
		return err
	}
	out := o.out
	if out == "" && len(positional) > 1 {
		out = positional[1]
	}
	if out == "" {
		out = defaultOutput(in)
	}
	if err := os.WriteFile(out, content, 0o644); err != nil {
		return fmt.Errorf("写入 %q 失败: %w", out, err)
	}
	fmt.Printf("完成: %s -> %s  (%d 条字幕", in, out, count)
	if skipped > 0 {
		fmt.Printf(", 跳过 %d 个无效块", skipped)
	}
	fmt.Println(")")
	return nil
}

func parseFlags(argv []string) (options, []string) {
	var o options
	fs := flag.NewFlagSet("srt2txt", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&o.in, "i", "", "输入 .srt 文件")
	fs.StringVar(&o.out, "o", "", "输出 .txt 文件（默认与输入同名，扩展名改为 .txt）")
	fs.BoolVar(&o.join, "join", false, "把所有字幕合并为一整段（中文场景常用）")
	fs.BoolVar(&o.blank, "blank", false, "每条字幕之间插入空行")
	fs.BoolVar(&o.numbered, "number", false, "输出时保留/补上序号前缀，如 \"1. \"")
	fs.BoolVar(&o.strip, "strip", true, "清除 HTML 标签、{\\anX} 定位标记，并转义 HTML 实体")
	fs.BoolVar(&o.stdout, "stdout", false, "把结果打印到标准输出而不写文件")
	fs.BoolVar(&o.bom, "bom", true, "输出带 UTF-8 BOM（Windows 记事本兼容；-stdout 时自动关闭）")
	fs.BoolVar(&o.all, "all", false, "转换当前目录下所有 .srt 文件")
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage()) }
	if err := fs.Parse(argv); err != nil {
		os.Exit(2)
	}
	return o, fs.Args()
}

func usage() string {
	return `srt2txt — 将 SRT 字幕转为纯文本

用法:
  srt2txt [-i 输入.srt] [-o 输出.txt] [选项]
  srt2txt 输入.srt [输出.txt]        （直接把文件拖到 exe 上也可）
  srt2txt -all                       （转换当前目录所有 .srt）

选项:
  -join      所有字幕合并成一整段（无换行）
  -blank     每条字幕之间加空行
  -number    保留序号前缀
  -strip     清除样式标签（默认开启，用 -strip=false 关闭）
  -stdout    输出到屏幕而不是文件
  -bom       输出 UTF-8 BOM（默认开启，用 -bom=false 关闭）
  -all       批量转换当前目录

示例:
  srt2txt 7712757369474075446.srt
  srt2txt -i a.srt -o a.txt -join
  srt2txt -all -join`
}

func defaultOutput(in string) string {
	return strings.TrimSuffix(in, filepath.Ext(in)) + ".txt"
}

func convert(data []byte, o options) ([]byte, int, int, error) {
	cues, skipped, err := srt.Parse(bytes.NewReader(data), o.strip)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("解析字幕失败: %w", err)
	}
	if len(cues) == 0 {
		return nil, 0, skipped, fmt.Errorf("未在文件中找到有效的字幕块（可能不是 SRT 格式）")
	}
	mode := "line"
	switch {
	case o.join:
		mode = "join"
	case o.blank:
		mode = "blank"
	}
	text := srt.EncodeCues(cues, mode, o.numbered)

	// Never put a BOM in the middle of a redirect-able stdout stream.
	if o.bom && !o.stdout {
		return srt.WithBOM(text), len(cues), skipped, nil
	}
	return []byte(text), len(cues), skipped, nil
}

func convertAll(o options) error {
	entries, err := os.ReadDir(".")
	if err != nil {
		return err
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".srt") {
			continue
		}
		name := e.Name()
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		content, count, skipped, err := convert(data, o)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		out := o.out
		if out == "" {
			out = defaultOutput(name)
		}
		if err := os.WriteFile(out, content, 0o644); err != nil {
			return err
		}
		fmt.Printf("完成: %s -> %s  (%d 条字幕", name, out, count)
		if skipped > 0 {
			fmt.Printf(", 跳过 %d 个无效块", skipped)
		}
		fmt.Println(")")
		n++
	}
	if n == 0 {
		return fmt.Errorf("当前目录下没有找到 .srt 文件")
	}
	return nil
}
