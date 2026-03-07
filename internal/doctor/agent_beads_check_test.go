package doctor

import (
	"testing"

	"github.com/steveyegge/gastown/internal/beads"
)

func TestHasIssueMetadata(t *testing.T) {
	tests := []struct {
		name  string
		issue *beads.Issue
		want  bool
	}{
		{
			name:  "nil issue",
			issue: nil,
			want:  false,
		},
		{
			name:  "wisp fallback with no metadata",
			issue: &beads.Issue{ID: "hq-mayor"},
			want:  false,
		},
		{
			name:  "issue with type metadata",
			issue: &beads.Issue{ID: "hq-mayor", Type: "agent"},
			want:  true,
		},
		{
			name:  "issue with label metadata",
			issue: &beads.Issue{ID: "hq-mayor", Labels: []string{"gt:agent"}},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasIssueMetadata(tt.issue)
			if got != tt.want {
				t.Fatalf("hasIssueMetadata() = %v, want %v", got, tt.want)
			}
		})
	}
}
