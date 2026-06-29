# SQL2World
将 SQL 建表语句转换为 Word 文档中的三线表格式。

## 前言
论文要求三线表，但是我的项目表比较多，字段也多，一个一个处理太麻烦，故有了这个项目。  
release的可执行文件只支持amd，arm请自行编译。  

## 功能

- 解析 SQL `CREATE TABLE` 语句
- 生成 Word 文档（.docx 格式）
- 使用学术论文标准三线表格式
- 表头：字段名、类型、约束、描述
- 支持 MySQL `COMMENT` 语法提取字段描述

## 三线表格式

- **顶线**：1.5 磅粗线
- **表头线**：1 磅细线
- **底线**：1.5 磅粗线

## 使用方法

```bash
# 编译
go build -o sql2world.exe

# 运行
sql2world input.sql [output.docx]
```

### 参数说明

| 参数 | 说明 |
|------|------|
| `input.sql` | SQL 文件路径（必填） |
| `output.docx` | 输出 Word 文件路径（可选，默认与输入文件同名） |

## 示例

```bash
sql2world example/example.sql output.docx
```

将 `example/example.sql` 中的所有 `CREATE TABLE` 语句转换为三线表，输出到 `output.docx`。
