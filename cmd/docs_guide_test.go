package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestDocsEmbeddedGuide(t *testing.T) {
	catalog, skills := testCatalog(t), testSkills(t)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"pmock-rpa-scripting", "catalog"}, "硬约束"},
		{[]string{"pmock-rpa-scripting", "flow-protocol", "catalog"}, "Isolated module replay"},
		{[]string{"pmock-rpa-scripting", "flow-protocol", "page-1"}, "流程协议速查"},
		{[]string{"pmock-rpa-scripting", "page-0"}, ""},
		{[]string{"pmock-rpa-scripting", "flow-protocol", "page-9999"}, ""},
		{[]string{"pmock-rpa-scripting"}, "repairPreview"},
		{[]string{"pmock-rpa-scripting", "flow-protocol"}, "params.ops"},
		{[]string{"--markdown", "pmock-rpa-scripting flow-protocol"}, "params.ops"},
		{[]string{"pmock-rpa-scripting", "no-such-topic"}, ""},
		{[]string{"pmock-rpa-scripting", "flow-protocol", "extra"}, ""},
		{[]string{"pmock-rpa-scripting/references", "flow-protocol"}, ""},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			cmd := newDocsCmd(catalog, skills)
			cmd.SilenceErrors, cmd.SilenceUsage = true, true
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetArgs(tc.args)
			err := cmd.Execute()
			if tc.want == "" {
				if err == nil || out.Len() != 0 {
					t.Fatal("invalid guide must not return a page")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), tc.want) {
				t.Errorf("missing %q", tc.want)
			}
		})
	}
}

func TestRPASectionRanges(t *testing.T) {
	// The first section ends exactly at a page boundary. A fenced example
	// inside the second section must not cut off its final instruction.
	first := "## First\n"
	first += strings.Repeat("文", 2400-len([]rune(first))-1) + "\n"
	source := first + "## Safety\n~~~md\n## Example\n~~~\n" + strings.Repeat("界", 2400) + "STOP\n## Last\nend"
	got, ok := rpaGuidePage(source, "catalog")
	if !ok || !strings.Contains(got, "page-1 First\npage-2..page-3 Safety\npage-3 Last\n") || strings.Contains(got, "Example") {
		t.Fatalf("incorrect ranges: %s", got)
	}
}

func TestMandatoryGuideIntegrity(t *testing.T) {
	const safety = "## 稳定性与安全\nSTOP\n"
	const prefix = "## 连接与调用\nconnect\n## 硬约束\n~~~md\n## 稳定性与安全\n~~~\n## 工作顺序\nplan\n"
	const recovery = "## 回放中断后先核实动作结果\nverify"
	for _, middle := range []string{"", "## 稳定性与安全\n  \n", safety + safety, safety + "## 稳定性与安全  \nadditional rule\n"} {
		if _, ok := rpaGuidePage(prefix+middle+recovery, "core-1"); ok {
			t.Errorf("accepted ambiguous or missing instructions: %q", middle)
		}
	}
	guide := strings.ReplaceAll(prefix+safety+recovery, "\n", "\r\n")
	if page, ok := rpaGuidePage(guide, "core-1"); !ok || page != "Core 1/1\n"+guide {
		t.Fatal("incorrect handling of fenced examples or CRLF")
	}
	for _, selector := range []string{"core-0", "core-01", "core-2", "core-9999999999999999999999"} {
		if _, ok := rpaGuidePage(guide, selector); ok {
			t.Errorf("accepted invalid selector %s", selector)
		}
	}
}
