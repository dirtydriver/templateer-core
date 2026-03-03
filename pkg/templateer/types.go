package templateer

type GeneratedFile struct {
	Path     string
	Content  []byte
	IsBinary bool
	Mode     uint32
}

type Generator struct {
	Source   TemplateSource
	Renderer Renderer
}

type GeneratorInput struct {
	TemplateDir string
	OutputDir   string
	ParamsMap   map[string]any
}
