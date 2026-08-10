package main

import (
	"regexp"
	"strconv"
	"strings"
)

type dataField struct {
	Key   string
	Value string // Go expression
}

type parsedModule struct {
	Filename   string
	Name       string
	Route      string
	URI        string
	URIExpr    string // Go expression when URI is dynamic; empty means use URI literal
	Crypto     string
	CheckToken string
	Complex    bool
	DataFields []dataField
}

var (
	reCreateOption = regexp.MustCompile(`createOption\s*\(\s*query\s*(?:,\s*['"]([^'"]*)['"]\s*)?(?:,\s*['"]([^'"]*)['"]\s*)?`)
	reRequestBT    = regexp.MustCompile("(?s)request\\s*\\(\\s*`([^`]*)`")
	reRequestSQ    = regexp.MustCompile(`(?s)request\s*\(\s*'([^']*)'`)
	reRequestDQ    = regexp.MustCompile(`(?s)request\s*\(\s*"([^"]*)"`)
	reQueryField   = regexp.MustCompile(`query\.([a-zA-Z_][a-zA-Z0-9_]*)`)
	reExtraRequire = regexp.MustCompile(`require\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	reURIQueryRef  = regexp.MustCompile(`\$\{query\.([a-zA-Z_][a-zA-Z0-9_]*)\}`)
)

func parseModule(filename, content string) *parsedModule {
	pm := &parsedModule{
		Filename: filename,
		Name:     pascalCase(filename),
		Route:    routeForFile(filename),
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return nil
	}

	pm.Complex = isComplex(content)

	if m := reCreateOption.FindStringSubmatch(content); len(m) > 0 {
		if len(m) > 1 {
			pm.Crypto = m[1]
		}
		if len(m) > 2 {
			pm.CheckToken = m[2]
		}
	}

	uri := ""
	if m := reRequestBT.FindStringSubmatch(content); len(m) >= 2 {
		uri = m[1]
	} else if m := reRequestSQ.FindStringSubmatch(content); len(m) >= 2 {
		uri = m[1]
	} else if m := reRequestDQ.FindStringSubmatch(content); len(m) >= 2 {
		uri = m[1]
	}
	if uri != "" {
		pm.URI = uri
		if strings.Contains(uri, "${") {
			pm.URIExpr = uriTemplateToGo(uri)
		}
	} else if pm.Complex {
		// best-effort: any /api/... path
		rePath := regexp.MustCompile("[" + "`" + `'](/api/[^` + "`" + `'"$]+)[` + "`" + `'"]`)
		if m := rePath.FindStringSubmatch(content); len(m) >= 2 {
			uri := m[1]
			pm.URI = uri
			if strings.Contains(uri, "${") {
				pm.URIExpr = uriTemplateToGo(uri)
			}
		}
	}

	if pm.Complex {
		pm.DataFields = extractQueryFields(content)
	} else {
		pm.DataFields = parseDataObject(content)
		if len(pm.DataFields) == 0 && !hasEmptyDataRequest(content) {
			pm.DataFields = extractQueryFields(content)
		}
	}

	return pm
}

func uriTemplateToGo(uri string) string {
	parts := reURIQueryRef.Split(uri, -1)
	fields := reURIQueryRef.FindAllStringSubmatch(uri, -1)
	if len(fields) == 0 {
		return goStringLiteral(uri)
	}

	var b strings.Builder
	b.WriteString(`fmt.Sprintf("`)
	for i, part := range parts {
		escaped := strings.ReplaceAll(part, `"`, `\"`)
		escaped = strings.ReplaceAll(escaped, `%`, `%%`)
		b.WriteString(escaped)
		if i < len(fields) {
			b.WriteString(`%s`)
		}
	}
	b.WriteString(`"`)

	for _, f := range fields {
		if len(f) >= 2 {
			b.WriteString(`, q.String(`)
			b.WriteString(goStringLiteral(f[1]))
			b.WriteString(`)`)
		}
	}
	b.WriteString(`)`)
	return b.String()
}

func isComplex(content string) bool {
	if strings.Contains(content, "async (query") || strings.Contains(content, "async(query") {
		return true
	}

	for _, m := range reExtraRequire.FindAllStringSubmatch(content, -1) {
		if len(m) < 2 {
			continue
		}
		path := m[1]
		if strings.Contains(path, "option.js") {
			continue
		}
		return true
	}

	if strings.Count(content, "request(") > 1 || strings.Count(content, "await request") > 1 {
		return true
	}

	if regexp.MustCompile(`\bif\s*\(`).MatchString(content) {
		return true
	}

	if strings.Contains(content, "songFile") || strings.Contains(content, "fileUpload") ||
		strings.Contains(content, "Promise.reject") || strings.Contains(content, "CryptoJS") {
		return true
	}

	if regexp.MustCompile(`query\.[a-zA-Z_]\w*\s*=`).MatchString(content) {
		return true
	}

	if regexp.MustCompile(`let\s+result\s*=\s*await\s+request`).MatchString(content) ||
		regexp.MustCompile(`result\s*=\s*await\s+request`).MatchString(content) {
		return true
	}

	if regexp.MustCompile(`\[[^\]]+\?\s*`).MatchString(content) {
		return true
	}

	// data object uses non-trivial expressions
	if block := extractDataBlock(content); block != "" {
		for _, line := range splitObjectLines(block) {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "//") {
				continue
			}
			if strings.Contains(line, ".split(") || strings.Contains(line, ".map(") ||
				strings.Contains(line, ".join(") || strings.Contains(line, "JSON.") ||
				strings.Contains(line, "Buffer.from") || strings.Contains(line, "+") {
				return true
			}
			if strings.HasPrefix(line, "[") {
				return true
			}
		}
	} else if !hasEmptyDataRequest(content) && !hasInlineDataRequest(content) {
		return true
	}

	return false
}

func hasEmptyDataRequest(content string) bool {
	re := regexp.MustCompile(`request\s*\(\s*[` + "`" + `'"][^` + "`" + `'"]+[` + "`" + `'"]\s*,\s*\{\s*\}`)
	return re.MatchString(content)
}

func hasInlineDataRequest(content string) bool {
	return extractDataBlock(content) != ""
}

func extractDataBlock(content string) string {
	idx := strings.Index(content, "const data = {")
	if idx < 0 {
		idx = strings.Index(content, "const data={")
	}
	if idx < 0 {
		return ""
	}
	start := strings.Index(content[idx:], "{")
	if start < 0 {
		return ""
	}
	start += idx
	depth := 0
	for i := start; i < len(content); i++ {
		switch content[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return content[start+1 : i]
			}
		}
	}
	return ""
}

func splitObjectLines(block string) []string {
	block = stripBlockComments(block)
	var lines []string
	var cur strings.Builder
	depth := 0
	inSingle, inDouble, inBack := false, false, false
	for i := 0; i < len(block); i++ {
		c := block[i]
		if !inDouble && !inBack && c == '\'' && (i == 0 || block[i-1] != '\\') {
			inSingle = !inSingle
		}
		if !inSingle && !inBack && c == '"' && (i == 0 || block[i-1] != '\\') {
			inDouble = !inDouble
		}
		if !inSingle && !inDouble && c == '`' {
			inBack = !inBack
		}
		if !inSingle && !inDouble && !inBack {
			// skip // comments
			if c == '/' && i+1 < len(block) && block[i+1] == '/' {
				for i < len(block) && block[i] != '\n' {
					i++
				}
				continue
			}
			switch c {
			case '{', '[', '(':
				depth++
			case '}', ']', ')':
				depth--
			case ',':
				if depth == 0 {
					lines = append(lines, cur.String())
					cur.Reset()
					continue
				}
			}
		}
		cur.WriteByte(c)
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		lines = append(lines, s)
	}
	return lines
}

func stripBlockComments(s string) string {
	re := regexp.MustCompile(`(?s)/\*.*?\*/`)
	return re.ReplaceAllString(s, "")
}

func parseDataObject(content string) []dataField {
	block := extractDataBlock(content)
	if block == "" {
		return nil
	}

	var fields []dataField
	for _, raw := range splitObjectLines(block) {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		line = stripLineComment(line)
		line = strings.TrimSpace(strings.TrimRight(line, ","))
		if line == "" {
			continue
		}
		key, val, ok := splitKeyValue(line)
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.ReplaceAll(key, "\n", ""))
		key = strings.TrimSpace(strings.ReplaceAll(key, "\r", ""))
		if strings.Contains(key, "//") || key == "" {
			continue
		}
		if expr, ok := jsValueToGo(val); ok {
			fields = append(fields, dataField{Key: key, Value: expr})
		}
	}
	return fields
}

func stripLineComment(line string) string {
	inSingle, inDouble, inBack := false, false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if !inDouble && !inBack && c == '\'' && (i == 0 || line[i-1] != '\\') {
			inSingle = !inSingle
		}
		if !inSingle && !inBack && c == '"' && (i == 0 || line[i-1] != '\\') {
			inDouble = !inDouble
		}
		if !inSingle && !inDouble && c == '`' {
			inBack = !inBack
		}
		if !inSingle && !inDouble && !inBack && c == '/' && i+1 < len(line) && line[i+1] == '/' {
			return strings.TrimSpace(line[:i])
		}
	}
	return line
}

func splitKeyValue(line string) (key, val string, ok bool) {
	// computed key
	if strings.HasPrefix(strings.TrimSpace(line), "[") {
		return "", "", false
	}

	colon := -1
	inSingle, inDouble, inBack := false, false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if !inDouble && !inBack && c == '\'' && (i == 0 || line[i-1] != '\\') {
			inSingle = !inSingle
		}
		if !inSingle && !inBack && c == '"' && (i == 0 || line[i-1] != '\\') {
			inDouble = !inDouble
		}
		if !inSingle && !inDouble && c == '`' {
			inBack = !inBack
		}
		if !inSingle && !inDouble && !inBack && c == ':' {
			colon = i
			break
		}
	}
	if colon < 0 {
		return "", "", false
	}

	rawKey := strings.TrimSpace(line[:colon])
	val = strings.TrimSpace(line[colon+1:])
	// strip trailing comments
	if idx := strings.Index(val, "//"); idx >= 0 {
		val = strings.TrimSpace(val[:idx])
	}

	rawKey = strings.Trim(rawKey, `"'`)
	if rawKey == "" {
		return "", "", false
	}
	return rawKey, val, true
}

func jsValueToGo(val string) (string, bool) {
	val = strings.TrimSpace(val)
	if val == "" {
		return "", false
	}

	// query.x || default
	reOr := regexp.MustCompile(`^query\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\|\|\s*(.+)$`)
	if m := reOr.FindStringSubmatch(val); len(m) == 3 {
		field := m[1]
		def := strings.TrimSpace(m[2])
		def = strings.Trim(def, `"'`)
		if n, err := strconv.Atoi(def); err == nil {
			return `q.Int(` + goStringLiteral(field) + `, ` + strconv.Itoa(n) + `)`, true
		}
		if def == "true" || def == "false" {
			return `q.Bool(` + goStringLiteral(field) + `, ` + def + `)`, true
		}
		return `q.String(` + goStringLiteral(field) + `, ` + goStringLiteral(def) + `)`, true
	}

	// query.x
	reQ := regexp.MustCompile(`^query\.([a-zA-Z_][a-zA-Z0-9_]*)$`)
	if m := reQ.FindStringSubmatch(val); len(m) == 2 {
		return `q.String(` + goStringLiteral(m[1]) + `)`, true
	}

	// string literal
	if (strings.HasPrefix(val, `'`) && strings.HasSuffix(val, `'`)) ||
		(strings.HasPrefix(val, `"`) && strings.HasSuffix(val, `"`)) {
		s, err := strconv.Unquote(strings.ReplaceAll(val, `'`, `"`))
		if err == nil {
			return goStringLiteral(s), true
		}
		inner := val[1 : len(val)-1]
		return goStringLiteral(inner), true
	}

	// bool
	if val == "true" || val == "false" {
		return val, true
	}

	// number
	if n, err := strconv.Atoi(val); err == nil {
		return strconv.Itoa(n), true
	}
	if f, err := strconv.ParseFloat(val, 64); err == nil {
		return strconv.FormatFloat(f, 'f', -1, 64), true
	}

	return "", false
}

func extractQueryFields(content string) []dataField {
	seen := map[string]bool{}
	var fields []dataField
	for _, m := range reQueryField.FindAllStringSubmatch(content, -1) {
		if len(m) < 2 {
			continue
		}
		field := m[1]
		if seen[field] {
			continue
		}
		seen[field] = true
		fields = append(fields, dataField{
			Key:   field,
			Value: `q.String(` + goStringLiteral(field) + `)`,
		})
	}
	return fields
}
