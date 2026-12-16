package ff

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/Shougo/goda-fi.vim/fi"
	"github.com/Shougo/goda.vim/sdk"
)

// host keeps the last render.
type host struct {
	r     *render
	calls []string
}

func (h *host) Meta() sdk.Meta { return sdk.Meta{} }
func (h *host) Call(_ context.Context, fn string, _ ...any) (any, error) {
	h.calls = append(h.calls, fn)
	return nil, nil
}
func (h *host) Notify(_ context.Context, fn string, args ...any) error {
	if fn == "goda_fi#ui#ff#_redraw" {
		r := args[1].(render)
		h.r = &r
	}
	return nil
}
func (h *host) Eval(context.Context, string) (any, error) { return nil, nil }
func (h *host) Cmd(context.Context, string) error         { return nil }

func view(params fi.Params, items ...fi.Item) *fi.View {
	return &fi.View{
		Version:  1,
		Context:  fi.Context{Name: "t", Done: true, MaxItems: len(items)},
		UIParams: params,
		Items:    items,
		Selected: map[uint64]bool{},
	}
}

func TestRender(t *testing.T) {
	u := New(Params{})
	h := &host{}
	items := []fi.Item{
		{Word: "a", Highlights: []fi.Highlight{{HlGroup: "Search", Col: 1, Width: 1}}},
		{Word: "b\nc", Info: []fi.Info{{Text: "info", HlGroup: "Comment"}}},
	}
	v := view(fi.Params{"reversed": true, "maxDisplayItems": 5}, items...)
	v.Open, v.InitCursor = true, true
	if err := u.Redraw(context.Background(), h, v); err != nil {
		t.Fatal(err)
	}
	r := h.r
	if !reflect.DeepEqual(r.Lines, []string{"b c", "a"}) || !r.Open || r.Cursor != 2 || !r.Initial {
		t.Errorf("render %+v", r)
	}
	if len(r.Highlights) != 1 || r.Highlights[0] != (hl{2, 1, 1, "Search", itemPriority}) {
		t.Errorf("highlights %v", r.Highlights)
	}
	if len(r.Info) != 1 || r.Info[0].Row != 1 {
		t.Errorf("info %+v", r.Info)
	}
	if r.Status != [2]string{"[goda-fi-t]", ""} {
		t.Errorf("status %q", r.Status)
	}

	// Not opened again; the input changed; a cursor asked for.
	v = view(fi.Params{"maxDisplayItems": 1}, items...)
	v.Version, v.Input, v.Context.Input, v.Context.Done = 2, "x", "x", false
	v.Selected = map[uint64]bool{items[0].ID(): true}
	if err := u.Redraw(context.Background(), h, v); err != nil {
		t.Fatal(err)
	}
	r = h.r
	if r.Open || !r.Reset || len(r.Lines) != 1 || r.Initial {
		t.Errorf("second render %+v", r)
	}
	if r.Status != [2]string{"[goda-fi-t] 1/2", " x [async]"} {
		t.Errorf("status %q", r.Status)
	}
	sel := r.Highlights[len(r.Highlights)-1]
	if sel != (hl{1, 1, 0, "Statement", selectedPriority}) {
		t.Errorf("selected %v", sel)
	}
}

func TestIgnoreEmpty(t *testing.T) {
	u := New(Params{})
	h := &host{}
	v := view(fi.Params{"ignoreEmpty": true})
	v.Open = true
	if err := u.Redraw(context.Background(), h, v); !errors.Is(err, fi.ErrNotDrawn) || h.r != nil {
		t.Fatalf("drawn: %v %+v", err, h.r)
	}
	v = view(fi.Params{"ignoreEmpty": true}, fi.Item{Word: "a"})
	if err := u.Redraw(context.Background(), h, v); err != nil || h.r == nil || !h.r.Open {
		t.Fatalf("not opened: %v %+v", err, h.r)
	}
}

func TestBadParams(t *testing.T) {
	if err := New(Params{}).Redraw(context.Background(), &host{}, view(fi.Params{"nope": 1})); err == nil {
		t.Error("unknown params must be an error")
	}
}

func TestSourcePrefix(t *testing.T) {
	for _, c := range []struct {
		sources []string
		want    map[string]string
	}{
		{[]string{"file", "fileold", "filerec", "file"}, map[string]string{"file": "f", "fileold": "fold", "filerec": "frec"}},
		{[]string{"fileold", "filegit", "file"}, map[string]string{"fileold": "fold", "filegit": "fgit", "file": "f"}},
		{[]string{"filerec", "buffer"}, map[string]string{"filerec": "f", "buffer": "b"}},
		{[]string{"rg", "register"}, map[string]string{"rg": "rg", "register": "re"}},
		{[]string{"rg", "register", "line"}, map[string]string{"rg": "rg", "register": "re", "line": "l"}},
		{[]string{"buffer", "bufferlist"}, map[string]string{"buffer": "b", "bufferlist": "blist"}},
		{[]string{"line"}, map[string]string{"line": "l"}},
		{[]string{"ファイル", "ファイル古"}, map[string]string{"ファイル": "フ", "ファイル古": "フ古"}},
	} {
		got := shortNames(c.sources)
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%v: got %v, want %v", c.sources, got, c.want)
		}
	}
	if got := sourcePrefixes("long", []string{"file"})["file"]; got != "[file] " {
		t.Errorf("long %q", got)
	}
	if got := sourcePrefixes("no", []string{"file"})["file"]; got != "" {
		t.Errorf("no %q", got)
	}
}

func TestImagePath(t *testing.T) {
	item := func(action any) fi.Item { return fi.Item{Action: action} }
	for _, c := range []struct {
		item fi.Item
		exts []string
		want string
	}{
		{item(map[string]any{"path": "/a/b.PNG"}), []string{".png"}, "/a/b.PNG"},
		{item(map[string]any{"path": "/a/b.jpg"}), []string{"JPG", ".png"}, "/a/b.jpg"},
		{item(struct {
			Path string `json:"path"`
		}{"x.png"}), []string{".png"}, "x.png"},
		{item(map[string]any{"path": "/a/b.txt"}), []string{".png"}, ""},
		{item(map[string]any{"path": "/a/b.png"}), nil, ""},
		{item(map[string]any{"word": "b.png"}), []string{".png"}, ""},
		{item(nil), []string{".png"}, ""},
	} {
		if got := imagePath(c.item, c.exts); got != c.want {
			t.Errorf("imagePath(%v, %q) = %q, want %q", c.item.Action, c.exts, got, c.want)
		}
	}
}

// The params reach Vim with their whole numbers as Numbers: goda.vim sends a
// float64 as a Float, which popup_create() refuses (E805).
func TestVimParamsNumbers(t *testing.T) {
	p := DefaultParams()
	p.PreviewWidth = 40
	p.AutoAction = AutoAction{Name: "preview"}
	m := vimParams(p, map[string]any{"maxSize": 10})
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case float64, float32:
			t.Errorf("%s: %v is a float", path, x)
		case map[string]any:
			for k, e := range x {
				walk(path+"."+k, e)
			}
		case []any:
			for i, e := range x {
				walk(fmt.Sprintf("%s[%d]", path, i), e)
			}
		}
	}
	walk("params", m)
	if n, ok := sdk.Int(m["previewWidth"]); !ok || n != 40 {
		t.Errorf("previewWidth: %#v", m["previewWidth"])
	}
	if aa, _ := m["autoAction"].(map[string]any); aa["delay"] != 100 {
		t.Errorf("autoAction: %#v", m["autoAction"])
	}
}

func TestNewParams(t *testing.T) {
	u := New(Params{
		WinWidth:            100,
		OverwriteStatusline: new(false),
		Highlights:          map[string]string{"selected": "Search"},
	})
	p, err := u.params(view(fi.Params{"highlights": map[string]any{"filterText": "Comment"}}))
	if err != nil {
		t.Fatal(err)
	}
	// The zero fields are the defaults.
	if fmt.Sprint(p.WinWidth) != "100" || *p.OverwriteStatusline || p.Split != "horizontal" || p.MaxDisplayItems != 1000 ||
		!reflect.DeepEqual(p.Highlights, map[string]string{"selected": "Search", "filterText": "Comment"}) {
		t.Errorf("params %+v", p)
	}
	// The uiParams of a session do not change those of New.
	if p, err := u.params(view(nil)); err != nil || len(p.Highlights) != 1 {
		t.Errorf("params of another session %+v %v", p.Highlights, err)
	}
}

func TestFill(t *testing.T) {
	type Inner struct{ A, B string }
	type outer struct {
		Inner
		C *bool
		D any
	}
	got := Fill(outer{Inner: Inner{A: "a"}, D: 0}, outer{Inner: Inner{"x", "y"}, C: new(true), D: 5})
	if got.A != "a" || got.B != "y" || got.C == nil || !*got.C || got.D != 0 {
		t.Errorf("%+v", got)
	}
}
