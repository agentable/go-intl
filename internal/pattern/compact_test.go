package pattern

import (
	"errors"
	"testing"
)

func TestCompactSubpatterns(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"0K;", "¤0K;", "¤0K;-0K", "0K;¤-0K", "¤0K;'¤'-0K", "'¤'0K;-0K", "¤0K;¤¤-0K", "¤0K;¤-0K;¤0K"} {
		if _, err := ParseCompact(3, raw); !errors.Is(err, ErrInvalid) {
			t.Errorf("ParseCompact(%q) error = %v, want ErrInvalid", raw, err)
		}
	}
	for _, raw := range []string{"¤0K;(¤0K)", "¤0';'K;¤'-;0'0K", "0K;'-'0K", "¤0K;0K-¤"} {
		if _, err := ParseCompact(3, raw); err != nil {
			t.Errorf("ParseCompact(%q) error = %v", raw, err)
		}
	}
}
