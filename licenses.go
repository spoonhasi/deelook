package main

import (
	"bytes"
	_ "embed"
	"io"
	"net/http"
	"strings"
)

// sdt-lab's own license and the notices of the open-source software built
// into it (THIRD_PARTY_NOTICES.md, made by notices.sh), shown at /licenses:
// the executable carries them wherever it is copied.
var (
	//go:embed LICENSE
	licenseText string
	//go:embed THIRD_PARTY_NOTICES.md
	noticesText string
)

// licensesMarkdown is the /licenses page as Markdown.
func licensesMarkdown() string {
	return "# 라이선스\n\n" +
		"sdt-lab은 MIT 라이선스입니다. 소스: <https://github.com/spoonhasi/sdt-lab>\n\n" +
		"````text\n" + strings.TrimRight(licenseText, "\n") + "\n````\n\n" +
		// the notices' own title becomes a section of this page, and their
		// link to the LICENSE file points at the text above
		strings.Replace(strings.Replace(noticesText, "# ", "## ", 1), "[LICENSE](LICENSE)", "이 페이지 맨 위", 1)
}

// licenses serves /licenses: a page for browsers, Markdown for anything
// else (and always at /licenses.md), as the manual does.
func licenses(w http.ResponseWriter, r *http.Request) {
	md := licensesMarkdown()
	w.Header().Set("Vary", "Accept")
	if r.URL.Path == "/licenses.md" || !strings.Contains(r.Header.Get("Accept"), "text/html") {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = io.WriteString(w, md)
		return
	}
	var body bytes.Buffer
	if err := markdown.Convert([]byte(md), &body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	head := strings.Replace(helpHead, "<title>sdt-lab 도움말</title>", "<title>sdt-lab 라이선스</title>", 1)
	head = strings.Replace(head, `href="/help.md"`, `href="/licenses.md"`, 1)
	_, _ = io.WriteString(w, head)
	_, _ = body.WriteTo(w)
	_, _ = io.WriteString(w, helpFoot)
}
