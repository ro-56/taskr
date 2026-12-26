package main

import "testing"

func TestResolveVersion(t *testing.T) {
	tests := []struct {
		name, linked, module, want string
	}{
		{"link-time version wins", "1.1.0", "v1.0.0", "1.1.0"},
		{"go install uses the module version", "dev", "v1.1.0", "1.1.0"},
		{"local build without a version", "dev", "(devel)", "dev"},
		{"no build info", "dev", "", "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.linked, tt.module); got != tt.want {
				t.Errorf("resolveVersion(%q, %q) = %q, want %q", tt.linked, tt.module, got, tt.want)
			}
		})
	}
}
