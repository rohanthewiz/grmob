package verify

import (
	"strings"
	"testing"
)

// A labelled container is a traversal group on Compose (N-176).
//
// Compose orders a screen's focusable nodes for TalkBack by their top-left
// corners, and a labelled group whose first member starts at its own corner
// is a tie. Lesson 4.15's interactive comps.Rating read "1 of 5", then the
// group's "0 of 5, Your rating", then the other stars, on the emulator with
// TalkBack's next-item key: uiautomator put the group and star 1 both at
// (123, 406). As a traversal group the group is read first and its members
// after it, in their own order. Heard after the change: "0 of 5, Your rating",
// then "1 of 5" … "5 of 5"; the same walks of lessons 4.13 and 4.17 were
// unchanged, and 4.37's grid read as before.
func TestALabelledContainerIsATraversalGroupOnCompose(t *testing.T) {
	src := codeIn(t, kotlinStyle)
	if !strings.Contains(src, "if (accessibilityLabel.isNotEmpty()) isTraversalGroup = true") {
		t.Errorf("%s: boxModifier no longer makes a labelled container a traversal group; a group "+
			"whose first member shares its corner is read after that member", kotlinStyle)
	}
}
