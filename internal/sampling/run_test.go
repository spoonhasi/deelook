package sampling

import (
	"slices"
	"strings"
	"testing"

	"deelook/internal/focas"
)

// claim sets the channels first and clears only when that took: a refusal
// means another connection samples, and clearing would cut its data.
func TestClaim(t *testing.T) {
	refused := &focas.Error{Func: "cnc_sdtsetchnl", Code: focas.EW_REJECT}
	setting := &focas.Error{Func: "cnc_sdtsetchnl", Code: focas.EW_BUSY}
	for _, c := range []struct {
		name string
		sets []error // what each cnc_sdtsetchnl answers
		want []string
		busy bool
	}{
		{"nobody samples", []error{nil, nil}, []string{"set", "clear", "set"}, false},
		{"another connection samples", []error{refused}, []string{"set"}, true},
		{"another connection sets up", []error{setting}, []string{"set"}, true},
	} {
		var calls []string
		sets := 0
		set := func() error {
			calls = append(calls, "set")
			sets++
			return c.sets[sets-1]
		}
		clear := func() error {
			calls = append(calls, "clear")
			return nil
		}
		r := &run{}
		err := r.claim("cnc_sdtsetchnl", set, clear)
		if !slices.Equal(calls, c.want) {
			t.Errorf("%s: calls %v, want %v", c.name, calls, c.want)
		}
		if busy := err != nil && strings.Contains(err.Error(), "another connection"); busy != c.busy || (err != nil) != c.busy {
			t.Errorf("%s: err %v", c.name, err)
		}
		if got := len(r.calls); got != len(c.want) {
			t.Errorf("%s: %d calls logged for the browser, want %d", c.name, got, len(c.want))
		}
	}
}
