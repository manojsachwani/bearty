package theme

import "testing"

// Whatever paper and ink someone picks, the colours bearty works out itself
// must be readable, in light and dark.
func TestAutomaticColoursAreReadable(t *testing.T) {
	papers := []string{"#F9F9F9", "#EFDEC4", "#E4C3C3", "#B7C179", "#7FB0C8", "#5C4243", "#1E2433", "#000000", "#FFFFFF"}
	inks := []string{"#BC4C1E", "#2436CF", "#2F2F2F", "#EADFC8"}
	pairs := []struct {
		fg, bg string
		min    float64
	}{
		{"base.text secondary color", "base.background color", TextContrast},
		{"notes.subtitle color", "base.background color", TextContrast},
		{"notes.subtitle color", "notes.selection background color", TextContrast},
		{"notes.date color", "notes.selection background color", TextContrast},
		{"sidebar.text color", "sidebar.background color", TextContrast},
		{"sidebar.icon color", "sidebar.background color", IconContrast},
		{"sidebar.text secondary color", "sidebar.background secondary color", 4.2},
		{"sidebar.selected icon color", "sidebar.background secondary color", 4.2},
		{"editor.tag.text color", "editor.tag.background color", TextContrast},
		{"editor.code.text color", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.comment", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.number", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.string", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.function", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.variable", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.keyword", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.entity", "editor.code.background color", TextContrast},
		{"editor.code.syntax highlight.constant", "editor.code.background color", TextContrast},
	}
	for _, p := range papers {
		for _, i := range inks {
			for _, sel := range []string{"", "#5CD8B6", "#AB744C"} {
				o := Options{Paper: p, Ink: i, Size: 17, Sidebar: SidebarColors{Selected: sel}}
				for name, o := range map[string]Options{"light": o, "dark": o.DarkVariant(Dark{Mode: DarkAuto})} {
					v, err := Build(o).Values()
					if err != nil {
						t.Fatal(err)
					}
					for _, c := range pairs {
						fg, bg := v[c.fg].(string), v[c.bg].(string)
						if r := Contrast(fg, bg); r < c.min {
							t.Errorf("%s/%s/%s %s: %s %s on %s is %.2f:1", p, i, sel, name, c.fg, fg, bg, r)
						}
					}
				}
			}
		}
	}
}

func TestReadableKeepsGoodColours(t *testing.T) {
	if got := Readable("#1F5B41", "#F2F4E8", TextContrast); got != "#1F5B41" {
		t.Errorf("a readable colour changed to %s", got)
	}
}
