package templateer

import "github.com/dirtydriver/templateer-core/internal/application/generate"

// Generate creates a new project from a template directory using the provided parameters.
// It copies all files from the template, rendering any .tmpl files with the given parameters.

func (g *Generator) Execute(input GeneratorInput) ([]GeneratedFile, error) {
	out, err := generate.Generate(g, input)
	if err != nil {
		return nil, err
	}

	return out, nil
}
