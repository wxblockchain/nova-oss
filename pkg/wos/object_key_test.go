package wos

import "testing"

func boolPtr(b bool) *bool { return &b }

func TestFormatObjectKey(t *testing.T) {
	t.Log(FormatObjectKey(StorageTypePermanent, "test", "", "", boolPtr(true), DateOrder))
	t.Log(FormatObjectKey(StorageTypePermanent, "", "", "", boolPtr(true), DateOrder))
	t.Log(FormatObjectKey(StorageTypePermanent, "test", "", "", boolPtr(false), DateOrder))
	t.Log(FormatObjectKey(StorageTypePermanent, "test", "abc", "1.pdf", boolPtr(false), DateOrder))
	t.Log(FormatObjectKey(StorageTypePermanent, "", "abc", "1.pdf", boolPtr(true), DateOrder))

	t.Log(FormatObjectKey(StorageTypePermanent, "test", "abc", "1.pdf", boolPtr(true), ModuleOrder))
	t.Log(FormatObjectKey(StorageTypePermanent, "", "abc", "1.pdf", boolPtr(true), ModuleOrder))
	t.Log(FormatObjectKey(StorageTypePermanent, "test", "abc", "1.pdf", boolPtr(true), ModuleOrder))
}
