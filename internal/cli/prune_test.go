package cli

import "testing"

func TestRunPruneSkipsDockerWhenNotConfirmed(t *testing.T) {
	oldDryRun, oldNoInteraction, oldConfirm := dryRun, noInteraction, confirmFunc
	defer func() { dryRun, noInteraction, confirmFunc = oldDryRun, oldNoInteraction, oldConfirm }()

	// cfg is nil here, so reaching docker.NewExecutor(cfg.Runtime.Sudo) would panic.
	tests := []struct {
		name    string
		dryRun  bool
		confirm bool
	}{
		{"dry run", true, true},
		{"declined", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dryRun, noInteraction = tt.dryRun, false
			asked := false
			confirmFunc = func(string, bool) (bool, error) { asked = true; return tt.confirm, nil }

			if err := runPrune(nil, nil); err != nil {
				t.Fatalf("runPrune() = %v, want nil", err)
			}
			if tt.dryRun && asked {
				t.Error("dry run must not prompt")
			}
		})
	}
}

func TestDeletedContainers(t *testing.T) {
	out := "Deleted Containers:\n" +
		"2151e22f748f263a2b56d53a53da30bc10d6a3a6ce16379af8fbc92e43445744\n" +
		"f06f7eb623ff697d1ff32dea832a9164ad13387926dc144b336281478ef74f53\n\n" +
		"Total reclaimed space: 0B\n"
	if n := deletedContainers(out); n != 2 {
		t.Errorf("deletedContainers = %d, want 2", n)
	}
	if n := deletedContainers("Total reclaimed space: 0B"); n != 0 {
		t.Errorf("deletedContainers on an empty prune = %d, want 0", n)
	}
}
