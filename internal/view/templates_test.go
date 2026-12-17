package view

import (
	"strings"
	"testing"

	"github.com/ScotlynTurner/space-adventure/internal/store"
)

func TestRenderNarrativePages(t *testing.T) {
	data := struct {
		Title    string
		LoggedIn bool
		IsAdmin  bool
		Story    store.StoryNode
		Options  []store.Option
		Ending   store.EndingNode
	}{
		Story:   store.StoryNode{ID: 1, Description: "A *signal*\ncomes through."},
		Options: []store.Option{{ID: 1, Opt: "Check the *console*."}},
		Ending:  store.EndingNode{Description: "The *rescue* is complete."},
	}

	for _, page := range []struct {
		name string
		want []string
	}{
		{"story.tmpl", []string{"A <i>signal</i><br>comes through.", "Check the <i>console</i>."}},
		{"ending.tmpl", []string{"The <i>rescue</i> is complete."}},
	} {
		t.Run(page.name, func(t *testing.T) {
			var output strings.Builder
			if err := RenderTemplate(&output, page.name, data); err != nil {
				t.Fatal(err)
			}
			for _, want := range page.want {
				if !strings.Contains(output.String(), want) {
					t.Errorf("rendered page is missing %q", want)
				}
			}
		})
	}
}
