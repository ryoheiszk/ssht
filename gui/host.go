package gui

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// [[SPEC-6]]

var (
	field  = s.Of(s.Padding(6, 10), s.MinHeight(28), s.MinWidth(80), s.Radius(6), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorText), s.Hover(s.BorderColor(s.Palette.BorderStrong)), s.Focused(s.BorderColor(s.Palette.Accent)))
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

func (a *App) resolve(host string) (string, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return "", errors.New("ホストを選んでください")
	}
	i := slices.IndexFunc(a.known.Peek(), func(k string) bool { return strings.EqualFold(k, host) })
	if i < 0 {
		return "", fmt.Errorf("ssh config に無いホスト: %q", host)
	}
	return a.known.Peek()[i], nil
}

func (a *App) hostField(host *ui.Signal[string], label string, submit func()) {
	cb := ui.ComboboxBase(host)
	cb.Input.Placeholder("ホスト").OnSubmit(submit).OnTextKey(func(k ui.TextKey) bool {
		if v, ok := cb.Highlighted(); ok && k.Key == ui.KeyTab && k.Mods == 0 {
			cb.Input.ReplaceText(0, math.MaxInt, v)
			cb.Close()
		}
		return false
	}).Label(label).Style(field, grow)
	cb.Popup(func(panel ui.Element) {
		panel.Style(menu)
		ui.For(func() []string { return suggest(a.known.Get(), cb.Filter()) }, func(h string) string { return h }, func(h string) {
			cb.Item(h).Label(h).Style(option).Children(func() {
				ui.Text(h).Style(s.SingleLine(true))
			})
		})
	})
}
