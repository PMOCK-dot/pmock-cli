package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const guidePageSize = 2400

var guideHeading = regexp.MustCompile("^ {0,3}#{1,6}[\\t ]+(.+)$")
var guideFence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")

// Slice the same trimmed Markdown returned by the full guide. Never trim a
// single page: whitespace on either side can be significant inside examples.
func rpaGuidePage(text, selector string) (string, bool) {
	points := []rune(text)
	count := (len(points) + guidePageSize - 1) / guidePageSize
	if strings.HasPrefix(selector, "core-") {
		var core strings.Builder
		required := []string{"连接与调用", "硬约束", "工作顺序", "稳定性与安全", "回放中断后先核实动作结果"}
		// Reject an ambiguous guide instead of silently dropping later safety rules.
		matched := 0
		valid := true
		walkGuide(text, func(title string, start, end int) {
			if !valid {
				return
			}
			for i, name := range required {
				if strings.TrimSpace(title) != name {
					continue
				}
				section := string(points[start:end])
				_, body, ok := strings.Cut(section, "\n")
				if i != matched || !ok || strings.TrimSpace(body) == "" {
					valid = false
					return
				}
				core.WriteString(section)
				matched++
				return
			}
		})
		if !valid || matched != len(required) {
			return "", false
		}
		n, err := strconv.Atoi(strings.TrimPrefix(selector, "core-"))
		const size = guidePageSize - 32
		data := []rune(core.String())
		total := (len(data) + size - 1) / size
		if err != nil || n < 1 || n > total || selector != "core-"+strconv.Itoa(n) {
			return "", false
		}
		return fmt.Sprintf("Core %d/%d\n%s", n, total, string(data[(n-1)*size:min(n*size, len(data))])), true
	}
	if selector != "catalog" {
		n, err := strconv.Atoi(strings.TrimPrefix(selector, "page-"))
		if err != nil || n < 1 || n > count || selector != "page-"+strconv.Itoa(n) {
			return "", false
		}
		return string(points[(n-1)*guidePageSize : min(n*guidePageSize, len(points))]), true
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Pages: %d\nReplace catalog with page-N; read every page in each listed range / 将 catalog 换成 page-N，连续读取所列范围内的每一页。\n", count)
	walkGuide(text, func(title string, start, end int) {
		first, last := start/guidePageSize+1, (end-1)/guidePageSize+1
		fmt.Fprintf(&out, "page-%d", first)
		if last > first {
			fmt.Fprintf(&out, "..page-%d", last)
		}
		fmt.Fprintf(&out, " %s\n", title)
	})
	return out.String(), true
}

// Use the same Unicode offsets and fenced-example rules for the catalog and mandatory pages.
func walkGuide(text string, visit func(string, int, int)) {
	offset, start := 0, 0
	title := "Introduction"
	flush := func(end int) {
		if end > start {
			visit(title, start, end)
		}
	}

	var fence string
	for _, line := range strings.SplitAfter(text, "\n") {
		lineStart := offset
		offset += len([]rune(line))
		line = strings.TrimRight(line, "\r\n")
		marker := guideFence.FindStringSubmatch(line)
		if fence != "" {
			if marker != nil && strings.HasPrefix(marker[1], fence) && strings.TrimSpace(line) == marker[1] {
				fence = ""
			}
			continue
		}
		if marker != nil {
			fence = marker[1]
			continue
		}
		if match := guideHeading.FindStringSubmatch(line); match != nil {
			flush(lineStart)
			start, title = lineStart, match[1]
		}
	}
	flush(offset)
}
