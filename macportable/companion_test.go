package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMacPhoneSample(t *testing.T) {
	m := macStats(M{"focus": "private", "gpu": 12, "memory": 33, "total": 100, "down": 250000.0, "extra": M{"battery": M{"level": 55}, "cpuTemp": 41}})
	if m["mac"] != true || m["load"] != 12 || m["ram"] != 33 || m["memory"] != 100 || m["down"] != 2.0 || m["batterylevel"] != 55 || m["ct"] != 41 || m["focus"] != nil || m["fps"] != nil {
		t.Fatal(m)
	}
	if macStats(M{})["batterylevel"] != nil {
		t.Fatal("missing battery")
	}
}
func TestFolderGrant(t *testing.T) {
	var f sharedFolder
	root := t.TempDir()
	if err := os.Mkdir(root+"/nested", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root+"/nested/x.txt", []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	f.grant(root, "a")
	call := func(op, owner, name string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		f.serve(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"Drive":"`+name+`"}`)), op, owner)
		return w
	}
	if call("scan", "b", "Shared folder").Code != 400 || call("scan", "a", "../").Code != 400 || call("scan", "a", "Shared folder").Code != 202 {
		t.Fatal("grant")
	}
	for i := 0; i < 100; i++ {
		b := call("storage", "a", "").Body.String()
		var r storageReport
		if json.Unmarshal([]byte(b), &r) != nil || strings.Contains(b, root) {
			t.Fatal(b)
		}
		if !r.Running {
			if r.Bytes != 5 || call("storage", "b", "").Body.String() != "null" {
				t.Fatal(b)
			}
			f.grant("", "")
			if call("storage", "a", "").Body.String() != "null" {
				t.Fatal("revoked")
			}
			return
		}
		time.Sleep(time.Millisecond * 10)
	}
	t.Fatal("scan timed out")
}
