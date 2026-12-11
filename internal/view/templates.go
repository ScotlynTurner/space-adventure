package view

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path"
	"sync"
)

//go:embed templates/*.tmpl
var templateFiles embed.FS

var (
	templateCache     map[string]*template.Template
	templateCacheOnce sync.Once
	templateCacheErr  error
)

// RenderTemplate executes a cached page template inside the shared layout.
// Templates are parsed the first time this function is called.
func RenderTemplate(w io.Writer, page string, data any) error {
	templateCacheOnce.Do(loadTemplateCache)
	if templateCacheErr != nil {
		return templateCacheErr
	}

	tmpl, ok := templateCache[page]
	if !ok {
		return fmt.Errorf("template %q is not cached", page)
	}
	return tmpl.ExecuteTemplate(w, "layout.tmpl", data)
}

func loadTemplateCache() {
	templateCache = make(map[string]*template.Template)
	files, err := fs.Glob(templateFiles, "templates/*.tmpl")
	if err != nil {
		templateCacheErr = fmt.Errorf("list page templates: %w", err)
		return
	}

	for _, file := range files {
		page := path.Base(file)
		if page == "layout.tmpl" {
			continue
		}

		tmpl, err := template.ParseFS(templateFiles, "templates/layout.tmpl", file)
		if err != nil {
			templateCacheErr = fmt.Errorf("parse page template %q: %w", page, err)
			return
		}
		templateCache[page] = tmpl
	}
}
