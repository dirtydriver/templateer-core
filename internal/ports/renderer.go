package ports

type Renderer interface {
	IsTemplate(path string) bool
	Render(templatePath string, content []byte, params map[string]any) ([]byte, error)
	TargetPath(templatePath string) string // pl. .tmpl levágás
}
