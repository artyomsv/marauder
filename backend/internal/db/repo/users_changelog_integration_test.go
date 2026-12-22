//go:build integration

package repo

import (
	"context"
	"testing"
)

// Issue artyomsv/marauder#300: the marker starts empty, moves only forward,
// and compares version parts as numbers. A text comparison would put 1.10.0
// before 1.9.0 and show the same news on every page load.
func TestUsersChangelogSeen_OnlyMovesForward(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	r := NewUsers(pool)
	id, other := seedUser(t, pool), seedUser(t, pool)

	for _, step := range []struct{ mark, want string }{
		{"", ""},
		{"1.9.0", "1.9.0"},
		{"1.10.0", "1.10.0"},
		{"1.9.9", "1.10.0"},
		{"1.10.0", "1.10.0"},
		{"2.0.0", "2.0.0"},
	} {
		if step.mark != "" {
			if err := r.MarkChangelogSeen(ctx, id, step.mark); err != nil {
				t.Fatalf("mark %s: %v", step.mark, err)
			}
		}
		got, err := r.ChangelogSeen(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got != step.want {
			t.Errorf("after marking %q: seen = %q, want %q", step.mark, got, step.want)
		}
	}

	if got, err := r.ChangelogSeen(ctx, other); err != nil || got != "" {
		t.Errorf("other user: seen = %q, err = %v; want empty", got, err)
	}
	if err := r.MarkChangelogSeen(ctx, other, "1.0"); err == nil {
		t.Error("the CHECK constraint accepted a version that is not X.Y.Z")
	}
}
