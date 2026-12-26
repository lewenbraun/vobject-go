package timezone

import "testing"

func TestEveryAliasTargetLoads(t *testing.T) {
	t.Parallel()

	for alias, target := range aliasTable {
		if load(target) == nil {
			t.Errorf("alias %q points to unknown zone %q", alias, target)
		}
	}
}
