# srt2txt

用 Go 写的 SRT 字幕转纯文本小工具，零第三方依赖（仅 GBK 解码用了 `golang.org/x/text`）。

## 编译

```powershell
cd D:\GolandProjects\srt2txt
go build -o srt2txt.exe .
```

## 用法

```powershell
# 最简单：直接跟文件名，输出同名 .txt
.\srt2txt.exe 7712757369474075446.srt

# 指定输入/输出
.\srt2txt.exe -i a.srt -o a.txt

# 所有字幕合并成一整段（做文案、喂给 LLM 时好用）
.\srt2txt.exe -i a.srt -o a.txt -join

# 每条之间留空行 / 保留序号
.\srt2txt.exe a.srt -blank
.\srt2txt.exe a.srt -number

# 打印到屏幕（不写文件），可重定向
.\srt2txt.exe -stdout a.srt

# 批量转换当前目录所有 .srt
.\srt2txt.exe -all
```

也可以把 `.srt` 文件直接拖到 `srt2txt.exe` 图标上运行。

## 参数

| 参数 | 说明 | 默认 |
| --- | --- | --- |
| `-i` | 输入文件 | 位置参数第 1 个 |
| `-o` | 输出文件 | 输入名改扩展名为 `.txt` |
| `-join` | 合并为一段，不加换行 | 关 |
| `-blank` | 每条字幕间插入空行 | 关 |
| `-number` | 加 `1. ` 之类的序号前缀 | 关 |
| `-strip` | 清除 HTML 标签、`{\anX}` 定位标记 | 开（`-strip=false` 关闭） |
| `-stdout` | 输出到标准输出 | 关 |
| `-bom` | 输出 UTF-8 BOM（Windows 记事本兼容） | 开（`-bom=false` 关闭） |
| `-all` | 转换当前目录所有 `.srt` | 关 |

## 特性

- **编码自动识别**：UTF-8 / UTF-8 BOM / UTF-16LE·BE (BOM) / GBK·GB18030，统一输出 UTF-8（默认带 BOM，方便记事本直接打开不乱码）。
- **容错解析**：LF / CRLF / CR 换行、无序号、时间轴用 `,` 或 `.` 分隔毫秒、多行字幕文本，都能处理。
- **清洗**：去掉 `<i>` `<b>` `<font>` 等标签、`{\an8}` 定位标记，`<br>` 转空格，HTML 实体反转义，合并多余空白。
- 无效块（没有时间轴的）自动跳过，并在结束时报告数量。

## 测试

```powershell
go test ./...
```

## 文件结构

```
main.go          命令行入口、参数解析、批量转换
srt/srt.go       解析、清洗、渲染
srt/encoding.go  编码检测（UTF-16 / GBK）
srt/srt_test.go  单元测试
```
