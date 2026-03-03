package generate

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dirtydriver/templateer-core/pkg/templateer"
)

func Generate(g *templateer.Generator, input templateer.GeneratorInput) ([]templateer.GeneratedFile, error) {
	fileList, err := g.Source.ListFiles(input.TemplateDir)
	if err != nil {
		return nil, err
	}
	var out []templateer.GeneratedFile

	for _, file := range fileList {
		// Compute the relative path from the template directory.
		relPath, err := filepath.Rel(input.TemplateDir, file)
		if err != nil {
			return nil, fmt.Errorf("failed to determine relative path for %s: %w", file, err)
		}
		targetPath := filepath.Join(input.OutputDir, relPath)

		if g.Renderer.IsTemplate(file) {
			// Render the template with the provided parameters.
			raw, err := g.Source.ReadFile(file)
			if err != nil {
				return nil, err
			}
			rendered, err := g.Renderer.Render(file, raw, input.ParamsMap)
			if err != nil {
				return nil, err
			}

			// Remove the .tmpl extension from the target path.
			targetPath = strings.TrimSuffix(targetPath, ".tmpl")
			out = append(out, templateer.GeneratedFile{Path: targetPath, Content: rendered})

		} else {
			// For non-template files, ensure the directory exists.
			raw, err := g.Source.ReadFile(file)
			if err != nil {
				return nil, err
			}
			out = append(out, templateer.GeneratedFile{Path: targetPath, Content: raw})
		}

	}
	return out, nil
}
