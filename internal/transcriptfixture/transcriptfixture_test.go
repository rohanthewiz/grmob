package transcriptfixture

import (
	"encoding/json"
	"testing"
)

// A transcript the harnesses could pass vacuously is worse than none: an empty
// step list replays to the initial tree, and if Final were the initial tree
// too, a host that applied nothing would match. So the recording itself is held
// to having moved: steps, every one a patch list, ending somewhere other than
// where it began.
func TestTheTranscriptMovesTheTree(t *testing.T) {
	tr, err := Record()
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Steps) < 5 {
		t.Fatalf("only %d patch batches were recorded; the replay drives nine events", len(tr.Steps))
	}
	for i, s := range tr.Steps {
		var patches []map[string]any
		if err := json.Unmarshal([]byte(s), &patches); err != nil {
			t.Fatalf("step %d is not a patch list: %v\n%s", i, err, s)
		}
		if len(patches) == 0 {
			t.Errorf("step %d is an empty batch, which the recorder should have dropped", i)
		}
	}
	if tr.Initial == tr.Final {
		t.Error("the final tree is the initial tree, so a host that applied nothing would match it")
	}
	for name, tree := range map[string]string{"initial": tr.Initial, "final": tr.Final} {
		var n map[string]any
		if err := json.Unmarshal([]byte(tree), &n); err != nil {
			t.Errorf("the %s tree is not a JSON object: %v", name, err)
		}
	}
}

// Structural exists for the patches Record never produces, so it is held to
// producing every one a rendered tree can: a shape change it stopped emitting
// would leave the host appliers' structural arms unreplayed again, silently.
func TestStructuralCoversEveryShapeChange(t *testing.T) {
	tr, err := Structural()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	rootReplaced := false
	for i, s := range tr.Steps {
		var patches []struct {
			Type     string
			TargetID string
			Changes  any
		}
		if err := json.Unmarshal([]byte(s), &patches); err != nil {
			t.Fatalf("step %d is not a patch list: %v", i, err)
		}
		for _, p := range patches {
			seen[p.Type] = true
			if p.Type == "replace" && p.TargetID == "root" {
				rootReplaced = true
			}
			if p.Type == "update-style" {
				if m, ok := p.Changes.(map[string]any); ok && len(m) == 0 {
					seen["update-style {}"] = true
				}
			}
			// A move's two kinds of slot are two code paths in every
			// host: a number keeps a child, an object builds one.
			if p.Type == "move-children" {
				slots, _ := p.Changes.([]any)
				for _, s := range slots {
					switch s.(type) {
					case float64:
						seen["move-children keep"] = true
					case map[string]any:
						seen["move-children build"] = true
					}
				}
			}
		}
	}
	for _, want := range []string{
		"add-child", "remove-child", "replace", "update-props", "update-style", "update-style {}",
		"move-children keep", "move-children build",
	} {
		if !seen[want] {
			t.Errorf("no step produces %s", want)
		}
	}
	if !rootReplaced {
		t.Error("no step replaces the root, which is the patch a resync's answer is")
	}
}
