package migration

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
)

var migrationName = regexp.MustCompile(`^(\d{6})_[a-z0-9_]+\.sql$`)

func LoadMigrations(source fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(source, ".")
	if err != nil {
		return nil, err
	}
	var result []Migration
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		parts := migrationName.FindStringSubmatch(entry.Name())
		if parts == nil || seen[parts[1]] {
			return nil, fmt.Errorf("invalid or duplicate migration: %s", entry.Name())
		}
		seen[parts[1]] = true
		content, err := fs.ReadFile(source, entry.Name())
		if err != nil {
			return nil, err
		}
		// 统一换行，确保 Windows 和 Linux 构建得到相同校验值。
		content = []byte(strings.ReplaceAll(string(content), "\r\n", "\n"))
		statements, err := SplitSQL(string(content))
		if err != nil || len(statements) == 0 {
			return nil, fmt.Errorf("invalid migration %s: %v", entry.Name(), err)
		}
		result = append(result, Migration{parts[1], entry.Name(), fmt.Sprintf("%x", sha256.Sum256(content)), statements})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Version < result[j].Version })
	if len(result) == 0 {
		return nil, fmt.Errorf("no migrations found")
	}
	return result, nil
}

// SplitSQL 按分号拆分普通 MySQL 语句，并识别引号内的分号及注释。
// 不支持存储过程和客户端 DELIMITER 指令。
func SplitSQL(input string) ([]string, error) {
	var result []string
	var out strings.Builder
	var quote byte
	for i := 0; i < len(input); i++ {
		c := input[i]
		if quote != 0 {
			out.WriteByte(c)
			if c == '\\' && i+1 < len(input) {
				i++
				out.WriteByte(input[i])
				continue
			}
			if c == quote {
				if i+1 < len(input) && input[i+1] == quote {
					i++
					out.WriteByte(input[i])
				} else {
					quote = 0
				}
			}
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
			out.WriteByte(c)
			continue
		}
		if c == '#' || (c == '-' && i+2 < len(input) && input[i+1] == '-' && input[i+2] <= ' ') {
			for i < len(input) && input[i] != '\n' {
				i++
			}
			out.WriteByte('\n')
			continue
		}
		if c == '/' && i+1 < len(input) && input[i+1] == '*' {
			if i+2 < len(input) && input[i+2] == '!' {
				return nil, fmt.Errorf("executable comments are unsupported")
			}
			end := strings.Index(input[i+2:], "*/")
			if end < 0 {
				return nil, fmt.Errorf("unclosed SQL comment")
			}
			i += end + 3
			out.WriteByte(' ')
			continue
		}
		if c == ';' {
			if stmt := strings.TrimSpace(out.String()); stmt != "" {
				result = append(result, stmt)
			}
			out.Reset()
		} else {
			out.WriteByte(c)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("unclosed SQL quote")
	}
	if stmt := strings.TrimSpace(out.String()); stmt != "" {
		result = append(result, stmt)
	}
	for _, stmt := range result {
		if strings.HasPrefix(strings.ToUpper(stmt), "DELIMITER") {
			return nil, fmt.Errorf("DELIMITER is unsupported")
		}
	}
	return result, nil
}
