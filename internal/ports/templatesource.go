package ports

type TemplateSource interface {
	ListFiles(root string) ([]string, error) // abs path-ok vagy “root-relative”
	ReadFile(path string) ([]byte, error)
}
