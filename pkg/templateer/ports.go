package templateer

type Renderer interface {
	IsTemplate(path string) bool
	Render(templatePath string, content []byte, params map[string]any) ([]byte, error)
	TargetPath(templatePath string) string
}

type TemplateSource interface {
	ListFiles(root string) ([]string, error)
	ReadFile(path string) ([]byte, error)
}
