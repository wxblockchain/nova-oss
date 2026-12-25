package wos

import (
	"fmt"
	"testing"
)

func TestExtractFileName(t *testing.T) {
	t.Log(ExtractFileName("b/c/test.pdf"))
	t.Log(ExtractFileName("example/files/report.pdf"))
}

func TestHmac(t *testing.T) {
	t.Log(Hmac(fmt.Sprintf("%s%d%d%v", "example/files/report.pdf", 1767065400, 120, true), "example-only"))
}

func TestIsHmacMatch(t *testing.T) {
	t.Log(IsHmacMatch(fmt.Sprintf("%s%s%s%s", "example/files/report.pdf", "1767065400", "120", "true"), "example-only", Hmac("example/files/report.pdf1767065400120true", "example-only")))
}
