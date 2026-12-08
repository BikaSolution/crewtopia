package seed

import "testing"

func TestBackTo(t *testing.T) {
	tests := []struct {
		name    string
		referer string
		want    string
	}{
		{name: "same-site page keeps its path", referer: "https://crew.example.com/shifts?x=1", want: "/shifts"},
		{name: "other site keeps only the path", referer: "https://evil.example.com/staff", want: "/staff"},
		{name: "no referer", referer: "", want: "/staff"},
		{name: "protocol-relative path", referer: "https://crew.example.com//evil.example.com", want: "/staff"},
		{name: "backslash path", referer: "https://crew.example.com/\\evil.example.com", want: "/staff"},
		{name: "relative path", referer: "staff", want: "/staff"},
		{name: "unparseable", referer: "http://[::1", want: "/staff"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := backTo(tt.referer); got != tt.want {
				t.Errorf("backTo(%q) = %q, want %q", tt.referer, got, tt.want)
			}
		})
	}
}
