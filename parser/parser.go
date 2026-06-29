package parser

import (
	"regexp"
	"strings"
)

// Column 表示SQL表中的一个字段
type Column struct {
	Name        string
	Type        string
	Constraints string
	Comment     string
}

// Table 表示一个SQL表结构
type Table struct {
	Name    string
	Comment string
	Columns []Column
}

// Parse 解析SQL语句，提取所有CREATE TABLE语句
func Parse(sql string) []Table {
	sql = strings.ReplaceAll(sql, "\r\n", "\n")

	var tables []Table
	re := regexp.MustCompile(`(?i)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?`)
	locs := re.FindAllStringIndex(sql, -1)

	for _, loc := range locs {
		t := parseCreateTable(sql[loc[1]:])
		if t != nil {
			tables = append(tables, *t)
		}
	}
	return tables
}

func parseCreateTable(s string) *Table {
	name, rest := extractName(s)
	if name == "" {
		return nil
	}

	idx := strings.Index(rest, "(")
	if idx < 0 {
		return nil
	}

	body, after := matchParen(rest[idx+1:])
	if body == "" {
		return nil
	}

	columns := parseColumnsFromBody(body)
	comment := extractTableComment(after)

	return &Table{Name: name, Comment: comment, Columns: columns}
}

func extractName(s string) (string, string) {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return "", ""
	}

	var name string
	var end int

	switch s[0] {
	case '`':
		e := strings.Index(s[1:], "`")
		if e < 0 {
			return "", ""
		}
		name = s[1 : e+1]
		end = e + 2
	case '"':
		e := strings.Index(s[1:], `"`)
		if e < 0 {
			return "", ""
		}
		name = s[1 : e+1]
		end = e + 2
	case '[':
		e := strings.Index(s[1:], "]")
		if e < 0 {
			return "", ""
		}
		name = s[1 : e+1]
		end = e + 2
	default:
		e := strings.IndexAny(s, " \t\n(")
		if e < 0 {
			return "", ""
		}
		name = s[:e]
		end = e
	}

	rest := strings.TrimSpace(s[end:])
	// 处理 schema.table 格式
	if len(rest) > 0 && rest[0] == '.' {
		n2, r2 := extractName(rest[1:])
		if n2 != "" {
			return n2, r2
		}
	}

	return name, rest
}

func matchParen(s string) (string, string) {
	depth := 1
	inStr := false
	var strCh byte

	for i := 0; i < len(s); i++ {
		if inStr {
			if s[i] == strCh {
				inStr = false
			} else if s[i] == '\\' {
				i++
			}
			continue
		}
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[:i], s[i+1:]
			}
		case '\'', '"':
			inStr = true
			strCh = s[i]
		}
	}
	return "", ""
}

func parseColumnsFromBody(body string) []Column {
	parts := splitByComma(body)
	var cols []Column

	skip := []string{"PRIMARY", "UNIQUE", "INDEX", "KEY", "CONSTRAINT", "CHECK", "FOREIGN", "FULLTEXT", "SPATIAL"}

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		upper := strings.ToUpper(part)
		shouldSkip := false
		for _, prefix := range skip {
			if strings.HasPrefix(upper, prefix+" ") || strings.HasPrefix(upper, prefix+"(") || upper == prefix {
				shouldSkip = true
				break
			}
		}
		if shouldSkip {
			continue
		}

		col := parseColumnDef(part)
		if col != nil {
			cols = append(cols, *col)
		}
	}
	return cols
}

func splitByComma(s string) []string {
	var parts []string
	var buf strings.Builder
	depth := 0
	inStr := false
	var strCh byte

	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inStr {
			buf.WriteByte(ch)
			if ch == strCh {
				inStr = false
			} else if ch == '\\' && i+1 < len(s) {
				i++
				buf.WriteByte(s[i])
			}
			continue
		}
		switch ch {
		case '\'', '"':
			inStr = true
			strCh = ch
			buf.WriteByte(ch)
		case '(':
			depth++
			buf.WriteByte(ch)
		case ')':
			depth--
			buf.WriteByte(ch)
		case ',':
			if depth == 0 {
				parts = append(parts, buf.String())
				buf.Reset()
			} else {
				buf.WriteByte(ch)
			}
		default:
			buf.WriteByte(ch)
		}
	}
	if buf.Len() > 0 {
		parts = append(parts, buf.String())
	}
	return parts
}

func parseColumnDef(def string) *Column {
	def = strings.TrimSpace(def)

	name, rest := extractName(def)
	if name == "" {
		return nil
	}

	rest = strings.TrimSpace(rest)

	typ, rest := extractType(rest)
	comment := extractColumnComment(rest)
	constraints := extractConstraints(rest)

	return &Column{
		Name:        name,
		Type:        typ,
		Constraints: constraints,
		Comment:     comment,
	}
}

func extractType(s string) (string, string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}

	end := strings.IndexAny(s, " \t\n(")
	if end < 0 {
		return s, ""
	}

	typeName := s[:end]
	rest := s[end:]

	rest = strings.TrimSpace(rest)
	if len(rest) > 0 && rest[0] == '(' {
		inner, after := matchParen(rest[1:])
		if inner != "" {
			typeName += "(" + inner + ")"
			rest = strings.TrimSpace(after)
		}
	}

	// 处理 UNSIGNED/SIGNED/ZEROFILL 修饰符
	upper := strings.ToUpper(rest)
	for _, suffix := range []string{"UNSIGNED", "SIGNED", "ZEROFILL"} {
		if strings.HasPrefix(upper, suffix) {
			nextIdx := len(suffix)
			if nextIdx >= len(rest) || rest[nextIdx] == ' ' || rest[nextIdx] == '\t' || rest[nextIdx] == '\n' {
				typeName += " " + rest[:len(suffix)]
				rest = strings.TrimSpace(rest[len(suffix):])
				upper = strings.ToUpper(rest)
			}
		}
	}

	return typeName, rest
}

func extractColumnComment(s string) string {
	re := regexp.MustCompile(`(?i)COMMENT\s+'((?:[^'\\]|\\.)*)'`)
	m := re.FindStringSubmatch(s)
	if len(m) > 1 {
		return m[1]
	}
	re2 := regexp.MustCompile(`(?i)COMMENT\s+"((?:[^"\\]|\\.)*)"`)
	m2 := re2.FindStringSubmatch(s)
	if len(m2) > 1 {
		return m2[1]
	}
	return ""
}

func extractConstraints(s string) string {
	s = strings.TrimSpace(s)
	re := regexp.MustCompile(`(?i)\s*COMMENT\s+['"](?:[^'"\\]|\\.)*['"]`)
	s = re.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

func extractTableComment(s string) string {
	re := regexp.MustCompile(`(?i)COMMENT\s*=?\s*'((?:[^'\\]|\\.)*)'`)
	m := re.FindStringSubmatch(s)
	if len(m) > 1 {
		return m[1]
	}
	re2 := regexp.MustCompile(`(?i)COMMENT\s*=?\s*"((?:[^"\\]|\\.)*)"`)
	m2 := re2.FindStringSubmatch(s)
	if len(m2) > 1 {
		return m2[1]
	}
	return ""
}

// ConstraintsToChinese 将约束转换为中文描述
func ConstraintsToChinese(constraints string) string {
	if constraints == "" {
		return ""
	}

	constraints = strings.TrimSpace(constraints)
	upper := strings.ToUpper(constraints)

	var parts []string

	// NOT NULL
	if strings.Contains(upper, "NOT NULL") {
		parts = append(parts, "非空")
	}

	// AUTO_INCREMENT
	if strings.Contains(upper, "AUTO_INCREMENT") {
		parts = append(parts, "自增")
	}

	// UNSIGNED
	if strings.Contains(upper, "UNSIGNED") {
		parts = append(parts, "无符号")
	}

	// PRIMARY KEY
	if strings.Contains(upper, "PRIMARY KEY") {
		parts = append(parts, "主键")
	}

	// UNIQUE
	if strings.Contains(upper, "UNIQUE") {
		parts = append(parts, "唯一")
	}

	// DEFAULT (排除 CURRENT_TIMESTAMP)
	if strings.Contains(upper, "DEFAULT") {
		if !strings.Contains(upper, "CURRENT_TIMESTAMP") {
			re := regexp.MustCompile(`(?i)DEFAULT\s+([^\s]+)`)
			m := re.FindStringSubmatch(constraints)
			if len(m) > 1 {
				defaultVal := strings.Trim(m[1], "'\"")
				parts = append(parts, "默认值:"+defaultVal)
			}
		}
	}

	if len(parts) == 0 {
		return ""
	}

	return strings.Join(parts, "，")
}
