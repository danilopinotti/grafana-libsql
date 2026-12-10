package plugin

import "testing"

func TestOpenDBRejectsLocalFiles(t *testing.T) {
	if _, err := openDB("file:/tmp/libsql.db", ""); err == nil {
		t.Fatal("expected local file targets to be rejected")
	}
}
