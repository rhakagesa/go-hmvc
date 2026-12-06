package render

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Renderer menyusun layout + partials + halaman, lalu mengeksekusinya.
// Halaman didefinisikan dengan {{define "content"}}; layout default: backend.
type Renderer struct {
	dir       string
	noCache   bool
	mu        sync.RWMutex
	cache     map[string]*template.Template
	extraFunc template.FuncMap
}

// New membuat Renderer. dir adalah folder templates (mis. web/templates).
func New(dir string, noCache bool) *Renderer {
	return &Renderer{
		dir:     dir,
		noCache: noCache,
		cache:   map[string]*template.Template{},
		extraFunc: template.FuncMap{
			"rp": func(v any) string {
				n := toInt64(v)
				return "Rp " + numberFormat(n)
			},
			"date": func(v any) string {
				switch t := v.(type) {
				case time.Time:
					return t.Format("02/01/2006 15:04")
				case *time.Time:
					if t != nil {
						return t.Format("02/01/2006 15:04")
					}
				}
				return fmt.Sprintf("%v", v)
			},
			"dateOnly": func(v any) string {
				if t, ok := v.(time.Time); ok {
					return t.Format("02/01/2006")
				}
				return fmt.Sprintf("%v", v)
			},
			"toJSON": func(v any) template.JS {
				b, _ := json.Marshal(v)
				return template.JS(b)
			},
			"upper": strings.ToUpper,
			"lower": strings.ToLower,
		},
	}
}

func (r *Renderer) layoutFor(page string) string {
	if strings.HasPrefix(page, "auth/") {
		return "auth.html"
	}
	return "backend.html"
}

func (r *Renderer) get(page string) (*template.Template, error) {
	layout := r.layoutFor(page)

	if !r.noCache {
		r.mu.RLock()
		if t, ok := r.cache[page]; ok {
			r.mu.RUnlock()
			return t, nil
		}
		r.mu.RUnlock()
	}

	files := []string{filepath.Join(r.dir, "layouts", layout)}
	if p, _ := filepath.Glob(filepath.Join(r.dir, "partials", "*.html")); len(p) > 0 {
		files = append(files, p...)
	}
	files = append(files, filepath.Join(r.dir, "pages", page))

	t := template.New(layout).Funcs(r.extraFunc)
	t, err := t.ParseFiles(files...)
	if err != nil {
		return nil, err
	}

	if !r.noCache {
		r.mu.Lock()
		r.cache[page] = t
		r.mu.Unlock()
	}
	return t, nil
}

// Render merender halaman ke writer.
func (r *Renderer) Render(w io.Writer, page string, data map[string]any) error {
	t, err := r.get(page)
	if err != nil {
		return err
	}
	return t.ExecuteTemplate(w, r.layoutFor(page), data)
}

func toInt64(v any) int64 {
	switch t := v.(type) {
	case int:
		return int64(t)
	case int32:
		return int64(t)
	case int64:
		return t
	case uint64:
		return int64(t)
	case float64:
		return int64(t)
	case string:
		var n int64
		fmt.Sscanf(t, "%d", &n)
		return n
	}
	return 0
}

func numberFormat(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	c := 0
	for i := len(s) - 1; i >= 0; i-- {
		out = append([]byte{s[i]}, out...)
		c++
		if c%3 == 0 && i != 0 {
			out = append([]byte{'.'}, out...)
		}
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}
