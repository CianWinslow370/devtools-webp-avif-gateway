package convert

import "testing"

func TestOutputFormatControlsReleaseArtifact(t *testing.T) {
	tests := []struct{ input, want string }{{"webp", "webp"}, {"AVIF", "avif"}}
	for _, tt := range tests {
		got, err := OutputFormat(tt.input)
		if err != nil || got != tt.want {
			t.Fatalf("OutputFormat(%q) = %q, %v; want %q", tt.input, got, err, tt.want)
		}
	}
	if _, err := OutputFormat("png"); err == nil {
		t.Fatal("unsupported output format was accepted")
	}
}
