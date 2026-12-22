package gui

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// [[SPEC-6]]

var (
	menu   = s.Of(s.Padding(4), s.Radius(8), s.MinWidth(160), s.MaxHeight(280), s.Overflow(s.Scroll), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.16)}))
	option = s.Of(s.Padding(4, 8), s.Radius(5), s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

func suggest(all []string, typed string) []string {
	q := strings.ToLower(strings.TrimSpace(typed))
	if q == "" {
		return nil
	}
	var starts, contains []string
	for _, o := range all {
		switch l := strings.ToLower(o); {
		case l == q:
			return nil
		case strings.HasPrefix(l, q):
			starts = append(starts, o)
		case strings.Contains(l, q):
			contains = append(contains, o)
		}
	}
	return append(starts, contains...)
}

func (a *App) hostField() {
	cb := ui.ComboboxBase(a.host)
	cb.Input.Placeholder("ホスト").OnSubmit(a.add).OnTextKey(func(k ui.TextKey) bool {
		if v, ok := cb.Highlighted(); ok && k.Key == ui.KeyTab && k.Mods == 0 {
			cb.Input.ReplaceText(0, math.MaxInt, v)
			cb.Close()
		}
		return false
	}).Label("ホスト").Style(grow)
	cb.Popup(func(panel ui.Element) {
		panel.Style(menu)
		ui.For(func() []string { return suggest(a.known.Get(), cb.Filter()) }, func(h string) string { return h }, func(h string) {
			cb.Item(h).Label(h).Style(option).Children(func() {
				ui.Text(h).Style(s.SingleLine(true))
			})
		})
	})
}
