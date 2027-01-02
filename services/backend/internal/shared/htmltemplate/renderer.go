package htmltemplate

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
)

//go:embed templates/*.html
var templateFS embed.FS

var parsedTemplates = template.Must(template.ParseFS(templateFS, "templates/*.html"))

// Render executes a named embedded HTML template with automatic context-aware escaping.
func Render(name string, data any) (string, error) {
	var buf bytes.Buffer
	if err := parsedTemplates.ExecuteTemplate(&buf, name, data); err != nil {
		return "", fmt.Errorf("render html template %q: %w", name, err)
	}
	return buf.String(), nil
}
