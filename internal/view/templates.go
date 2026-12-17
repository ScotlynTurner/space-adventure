package view

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/ScotlynTurner/space-adventure/internal/storyurl"
)

//go:embed templates/*.tmpl
var templateFiles embed.FS

const storyComponentsPath = "templates/components.tmpl"

var (
	templateCache     map[string]*template.Template
	templateCacheOnce sync.Once
	templateCacheErr  error
	storyItalics      = regexp.MustCompile(`\*[^\s*](?:[^*\r\n]*[^\s*])?\*`)
	storyComponent    = regexp.MustCompile(`\{\{[ \t]*template[ \t]+"([A-Za-z0-9_-]+)"([ \t]+[^}]*)?[ \t]*\}\}`)
	storyLineBreaks   = strings.NewReplacer("\r\n", "\n", "\r", "\n", `\r\n`, "\n", `\n`, "\n")
)

type storyTextPart struct {
	Text      string
	Italic    bool
	Component template.HTML
}

func formatStoryItalics(text string) []storyTextPart {
	var parts []storyTextPart
	last := 0
	for _, match := range storyItalics.FindAllStringIndex(text, -1) {
		start, end := match[0], match[1]
		// Runs of two or more asterisks are literal text.
		if (start > 0 && text[start-1] == '*') || (end < len(text) && text[end] == '*') {
			continue
		}
		parts = append(parts, storyTextPart{Text: text[last:start]}, storyTextPart{Text: text[start+1 : end-1], Italic: true})
		last = end
	}
	return append(parts, storyTextPart{Text: text[last:]})
}

func formatStoryText(text string, components *template.Template) ([]storyTextPart, error) {
	text = storyLineBreaks.Replace(text)
	var formatted []storyTextPart
	for _, part := range formatStoryItalics(text) {
		last := 0
		for _, match := range storyComponent.FindAllStringSubmatchIndex(part.Text, -1) {
			name := part.Text[match[2]:match[3]]
			if components.Lookup(name) == nil {
				continue
			}
			var component bytes.Buffer
			var data any
			if match[4] >= 0 { // optional argument capture
				value, err := strconv.Atoi(strings.TrimSpace(part.Text[match[4]:match[5]]))
				if err != nil {
					return nil, fmt.Errorf("parse argument for story component %q: %w", name, err)
				}
				data = value
			}
			if err := components.ExecuteTemplate(&component, name, data); err != nil {
				return nil, fmt.Errorf("render story component %q: %w", name, err)
			}
			formatted = append(formatted, storyTextPart{Text: part.Text[last:match[0]], Italic: part.Italic})
			// Only the output of repo-defined templates is marked as HTML.
			formatted = append(formatted, storyTextPart{Component: template.HTML(strings.TrimSpace(component.String())), Italic: part.Italic})
			last = match[1]
		}
		formatted = append(formatted, storyTextPart{Text: part.Text[last:], Italic: part.Italic})
	}
	return formatted, nil
}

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
	components, err := template.ParseFS(templateFiles, storyComponentsPath)
	if err != nil {
		templateCacheErr = fmt.Errorf("parse story components: %w", err)
		return
	}
	funcs := template.FuncMap{
		"formatStoryText": func(text string) ([]storyTextPart, error) {
			return formatStoryText(text, components)
		},
		"storyTextLines": func(text string) []string { return strings.Split(text, "\n") },
		"storyReference": storyurl.Reference,
	}
	files, err := fs.Glob(templateFiles, "templates/*.tmpl")
	if err != nil {
		templateCacheErr = fmt.Errorf("list page templates: %w", err)
		return
	}

	for _, file := range files {
		page := path.Base(file)
		if page == "layout.tmpl" || file == storyComponentsPath {
			continue
		}

		tmpl, err := template.New("layout.tmpl").Funcs(funcs).
			ParseFS(templateFiles, "templates/layout.tmpl", file)
		if err != nil {
			templateCacheErr = fmt.Errorf("parse page template %q: %w", page, err)
			return
		}
		templateCache[page] = tmpl
	}
}
