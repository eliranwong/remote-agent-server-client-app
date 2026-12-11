package update

import "testing"

func TestArchiveForPlatforms(t *testing.T) {
	cases := []struct {
		goos   string
		goarch string
		want   string
		ok     bool
	}{
		{"darwin", "arm64", "build/bin/macOS/RemoteAgentClient.zip", true},
		{"darwin", "amd64", "build/bin/macOS/RemoteAgentClient.zip", true},
		{"windows", "amd64", "build/bin/Windows/RemoteAgentClient.exe.zip", true},
		{"windows", "arm64", "build/bin/Windows-arm/RemoteAgentClient.exe.zip", true},
		{"linux", "amd64", "build/bin/Linux/RemoteAgentClient.zip", true},
		{"linux", "arm64", "build/bin/Linux-arm/RemoteAgentClient.zip", true},
		{"plan9", "amd64", "", false},
	}
	for _, tc := range cases {
		got, ok := ArchiveFor(tc.goos, tc.goarch)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ArchiveFor(%s, %s) = (%q, %v), want (%q, %v)", tc.goos, tc.goarch, got, ok, tc.want, tc.ok)
		}
	}
}

func TestCompareStates(t *testing.T) {
	if got := Compare("abc", ""); got != "offline" {
		t.Fatalf("expected offline, got %q", got)
	}
	if got := Compare("", "abc"); got != "recorded" {
		t.Fatalf("expected recorded, got %q", got)
	}
	if got := Compare("abc", "abc"); got != "current" {
		t.Fatalf("expected current, got %q", got)
	}
	if got := Compare("abc", "def"); got != "available" {
		t.Fatalf("expected available, got %q", got)
	}
}

func TestSafeZipPathRejectsTraversal(t *testing.T) {
	if _, err := safeZipPath("../evil"); err == nil {
		t.Fatal("expected error for ../evil")
	}
	if got, err := safeZipPath("RemoteAgentClient.app/Contents/Info.plist"); err != nil || got != "RemoteAgentClient.app/Contents/Info.plist" {
		t.Fatalf("unexpected valid path result: %q err=%v", got, err)
	}
}
