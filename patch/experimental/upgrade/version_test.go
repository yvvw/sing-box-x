package upgrade

import (
	"strings"
	"testing"
)

func TestParseVersion(t *testing.T) {
	valid := []struct {
		raw    string
		major  int
		minor  int
		patch  int
		preLen int
	}{
		{raw: "1.14.1", major: 1, minor: 14, patch: 1},
		{raw: "v1.14.1", major: 1, minor: 14, patch: 1},
		{raw: "1.14.1-6afeff4", major: 1, minor: 14, patch: 1},
		{raw: "1.14.1-SNAPSHOT-6afeff4", major: 1, minor: 14, patch: 1},
		{raw: "1.14.1-snapshot-abcdef1234567890", major: 1, minor: 14, patch: 1},
		{raw: "1.14.1+build.1", major: 1, minor: 14, patch: 1},
		{raw: "1.15.0-alpha.11", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-alpha.11-SNAPSHOT-6afeff4", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-alpha.11-6afeff4", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-beta.2", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-beta.2-SNAPSHOT-6afeff4", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-rc.1", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-rc.1-6afeff4", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-preview.1", major: 1, minor: 15, patch: 0, preLen: 2},
		{raw: "1.15.0-abcdefg", major: 1, minor: 15, patch: 0, preLen: 1},
		{raw: "  v1.14.1-6afeff4+meta  ", major: 1, minor: 14, patch: 1},
	}

	for _, tc := range valid {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := parseVersion(tc.raw)
			if err != nil {
				t.Fatalf("parseVersion(%q) unexpected error: %v", tc.raw, err)
			}
			if got.major != tc.major || got.minor != tc.minor || got.patch != tc.patch {
				t.Fatalf("parseVersion(%q) core = %d.%d.%d, want %d.%d.%d", tc.raw, got.major, got.minor, got.patch, tc.major, tc.minor, tc.patch)
			}
			if len(got.prerelease) != tc.preLen {
				t.Fatalf("parseVersion(%q) prerelease len = %d, want %d (%+v)", tc.raw, len(got.prerelease), tc.preLen, got.prerelease)
			}
		})
	}

	invalid := []string{
		"",
		"   ",
		"0",
		"unknown",
		"1.2",
		"1.2.3.4",
		"1.2.3-",
		"abc",
		"1.2.-3",
		"-1.2.3",
		"1.2.3-alpha..1",
		"1.2.3-alpha_1",
	}

	for _, raw := range invalid {
		t.Run("invalid_"+raw, func(t *testing.T) {
			if got, err := parseVersion(raw); err == nil {
				t.Fatalf("parseVersion(%q) expected error, got %+v", raw, got)
			}
		})
	}
}

func TestVersionCompare(t *testing.T) {
	tests := []struct {
		a    string
		b    string
		want int
	}{
		{"1.14.0", "1.14.1", -1},
		{"1.14.1", "1.15.0", -1},
		{"1.15.0", "2.0.0", -1},
		{"1.14.1", "1.14.1", 0},
		{"v1.14.1", "1.14.1", 0},
		{"1.14.1-aaa1111", "1.14.1-bbb2222", 0},
		{"1.14.1-SNAPSHOT-aaa1111", "1.14.1", 0},
		{"1.15.0-alpha.2", "1.15.0-alpha.11", -1},
		{"1.15.0-alpha.11-SNAPSHOT-aaa1111", "1.15.0-alpha.11-bbb2222", 0},
		{"1.15.0-alpha.1", "1.15.0-beta.1", -1},
		{"1.15.0-beta.1", "1.15.0-rc.1", -1},
		{"1.15.0-rc.1", "1.15.0", -1},
		{"1.14.0-beta.1", "1.15.0-alpha.1", -1},
		{"1.15.0-1", "1.15.0-alpha", -1},
		{"1.15.0-alpha", "1.15.0-alpha.1", -1},
		{"1.15.0", "1.15.0-rc.1", 1},
		{"1.15.0-beta.2", "1.15.0-alpha.99", 1},
	}

	for _, tc := range tests {
		a, err := parseVersion(tc.a)
		if err != nil {
			t.Fatalf("parseVersion(%q): %v", tc.a, err)
		}
		b, err := parseVersion(tc.b)
		if err != nil {
			t.Fatalf("parseVersion(%q): %v", tc.b, err)
		}
		if got := a.Compare(b); got != tc.want {
			t.Errorf("%q.Compare(%q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
		if rev := b.Compare(a); rev != -tc.want {
			t.Errorf("%q.Compare(%q) = %d, want %d", tc.b, tc.a, rev, -tc.want)
		}
	}
}

func TestEvaluateUpgrade(t *testing.T) {
	tests := []struct {
		name        string
		local       string
		remote      string
		opts        Options
		wantUpgrade bool
		wantErr     bool
		wantMsgSub  string
	}{
		// Same version / snapshot commit equivalence
		{name: "same stable", local: "1.14.1", remote: "1.14.1", wantUpgrade: false, wantMsgSub: "already up to date"},
		{name: "same stable diff commit", local: "1.14.1-aaa1111", remote: "1.14.1-bbb2222", wantUpgrade: false, wantMsgSub: "already up to date"},
		{name: "same version forced", local: "1.14.1", remote: "1.14.1", opts: Options{Force: true}, wantUpgrade: true},

		// Downgrade
		{name: "downgrade blocked", local: "1.15.0", remote: "1.14.1", wantUpgrade: false, wantMsgSub: "older than current"},
		{name: "downgrade forced", local: "1.15.0", remote: "1.14.1", opts: Options{Force: true}, wantUpgrade: true},

		{name: "explicit downgrade", local: "1.15.0", remote: "1.14.1", opts: Options{Version: "1.14.1"}, wantUpgrade: true},
		{name: "alpha to beta", local: "1.15.0-alpha.1", remote: "1.15.0-beta.1", wantUpgrade: true},
		{name: "stable to alpha", local: "1.14.1", remote: "1.15.0-alpha.1", wantUpgrade: true},
		// Unparseable local / remote versions
		{name: "empty local error", local: "", remote: "1.15.0", wantErr: true, wantMsgSub: "--force"},
		{name: "zero local error", local: "0", remote: "1.15.0", wantErr: true, wantMsgSub: "--force"},
		{name: "unknown local error", local: "unknown", remote: "1.15.0", wantErr: true, wantMsgSub: "--force"},
		{name: "invalid remote error", local: "1.14.0", remote: "nightly", wantErr: true, wantMsgSub: "--force"},
		{name: "empty local forced", local: "", remote: "1.15.0", opts: Options{Force: true}, wantUpgrade: true},
		{name: "zero local forced", local: "0", remote: "1.15.0", opts: Options{Force: true}, wantUpgrade: true},
		{name: "unknown local forced", local: "unknown", remote: "1.15.0", opts: Options{Force: true}, wantUpgrade: true},
		{name: "invalid remote forced", local: "1.14.0", remote: "nightly", opts: Options{Force: true}, wantUpgrade: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotUpgrade, gotMsg, err := evaluateUpgrade(tc.local, tc.remote, tc.opts)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (upgrade=%v, msg=%q)", gotUpgrade, gotMsg)
				}
				if tc.wantMsgSub != "" && !strings.Contains(err.Error(), tc.wantMsgSub) {
					t.Fatalf("error %q missing substring %q", err.Error(), tc.wantMsgSub)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotUpgrade != tc.wantUpgrade {
				t.Fatalf("shouldUpgrade = %v, want %v (msg=%q)", gotUpgrade, tc.wantUpgrade, gotMsg)
			}
			if tc.wantMsgSub != "" && !strings.Contains(gotMsg, tc.wantMsgSub) {
				t.Fatalf("message %q missing substring %q", gotMsg, tc.wantMsgSub)
			}
		})
	}
}
