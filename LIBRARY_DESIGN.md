# Templateer-Core Library Design & Implementation Guide

## Table of Contents
1. [Go Package Architecture Explained](#go-package-architecture-explained)
2. [Architecture Overview](#architecture-overview)
3. [Current State](#current-state)
4. [Proposed Structure](#proposed-structure)
5. [Implementation Roadmap](#implementation-roadmap)
6. [Go Learning Path](#go-learning-path)
7. [Usage Examples](#usage-examples)

---

## Go Package Architecture Explained

### Understanding Go Module Structure

In Go, a **module** is a collection of related packages. Your `templateer-core` is a module defined by `go.mod`:

```go
module github.com/dirtydriver/templateer-core

go 1.25.5
```

This line tells Go:
- The module's import path is `github.com/dirtydriver/templateer-core`
- Any package inside this module can be imported using this prefix
- Other projects can import your packages using this path

### The `pkg/` vs `internal/` Pattern

#### `pkg/` - Public API (Exportable)
```
pkg/
└── templateer/
    ├── generator.go      # Public API
    ├── types.go          # Public types
    ├── ports.go          # Public interfaces
    └── renderer/
        └── renderer.go   # Public implementation
```

**Purpose**: Code that OTHER projects can import and use

**Import from external projects**:
```go
// In templateer-cli project
import "github.com/dirtydriver/templateer-core/pkg/templateer"
import "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"

func main() {
    gen := &templateer.Generator{
        Renderer: renderer.NewGoTemplateRenderer(),
    }
}
```

**Key Rules**:
- ✅ Can be imported by ANY Go project
- ✅ This is your PUBLIC API
- ✅ Breaking changes here affect all users
- ✅ Must be well-documented and stable

#### `internal/` - Private Implementation (Not Exportable)
```
internal/
└── application/
    └── generate/
        └── generator.go  # Private application logic
```

**Purpose**: Code that ONLY your module can use (Go enforces this!)

**Import within templateer-core**:
```go
// In pkg/templateer/generator.go (same module)
import "github.com/dirtydriver/templateer-core/internal/application/generate"

func (g *Generator) Execute(input GeneratorInput) ([]GeneratedFile, error) {
    return generate.Generate(g, input)  // ✅ Works - same module
}
```

**Attempting to import from external project**:
```go
// In templateer-cli project
import "github.com/dirtydriver/templateer-core/internal/application/generate"
// ❌ COMPILE ERROR: use of internal package not allowed
```

**Key Rules**:
- ✅ Can ONLY be imported by packages in the same module
- ✅ Go compiler enforces this restriction
- ✅ Perfect for implementation details
- ✅ Can refactor freely without breaking external users

### Import Paths Within Same Repository

#### Scenario 1: Importing from `pkg/` to `pkg/`
```go
// File: pkg/templateer/renderer/renderer.go
package renderer

// Import sibling package
import "github.com/dirtydriver/templateer-core/pkg/templateer"

type GoTemplateRenderer struct {
    TemplateExtension string
}

// Implement the interface from parent package
func (r *GoTemplateRenderer) Render(path string, content []byte, params map[string]any) ([]byte, error) {
    // Implementation
}
```

**Pattern**: Use full import path, even within same module

#### Scenario 2: Importing from `internal/` to `pkg/`
```go
// File: internal/application/generate/generator.go
package generate

// Import public types and interfaces
import "github.com/dirtydriver/templateer-core/pkg/templateer"

func Generate(g *templateer.Generator, input templateer.GeneratorInput) ([]templateer.GeneratedFile, error) {
    // Use public types from pkg/
    files, err := g.Source.ListFiles(input.TemplateDir)
    // ...
}
```

**Pattern**: Internal can import from pkg/ (but not vice versa!)

#### Scenario 3: Importing from `pkg/` to `internal/`
```go
// File: pkg/templateer/generator.go
package templateer

// Import internal application logic
import "github.com/dirtydriver/templateer-core/internal/application/generate"

func (g *Generator) Execute(input GeneratorInput) ([]GeneratedFile, error) {
    // Delegate to internal implementation
    return generate.Generate(g, input)
}
```

**Pattern**: Public API can use internal implementation

### Directory Structure with Import Examples

```
templateer-core/
├── go.mod                                    # Defines module path
├── pkg/
│   └── templateer/
│       ├── generator.go                      # package templateer
│       │   import "github.com/dirtydriver/templateer-core/internal/application/generate"
│       │
│       ├── types.go                          # package templateer
│       ├── ports.go                          # package templateer
│       │
│       ├── renderer/
│       │   ├── renderer.go                   # package renderer
│       │   │   import "github.com/dirtydriver/templateer-core/pkg/templateer"
│       │   │   import "github.com/Masterminds/sprig/v3"
│       │   │
│       │   └── inspector.go                  # package renderer
│       │       import "github.com/dirtydriver/templateer-core/pkg/templateer"
│       │
│       ├── source/
│       │   ├── filesystem.go                 # package source
│       │   │   import "github.com/dirtydriver/templateer-core/pkg/templateer"
│       │   │
│       │   └── memory.go                     # package source
│       │       import "github.com/dirtydriver/templateer-core/pkg/templateer"
│       │
│       └── params/
│           ├── loader.go                     # package params
│           └── merger.go                     # package params
│
└── internal/
    └── application/
        └── generate/
            └── generator.go                  # package generate
                import "github.com/dirtydriver/templateer-core/pkg/templateer"
```

### Package Naming Conventions

#### Rule 1: Package name = Last directory name
```go
// File: pkg/templateer/renderer/renderer.go
package renderer  // ✅ Matches directory name

// NOT:
package templateer_renderer  // ❌ Wrong
package templateer           // ❌ Wrong
```

#### Rule 2: Import path uses full path
```go
// When importing:
import "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"

// Use as:
r := renderer.NewGoTemplateRenderer()
```

#### Rule 3: Avoid stuttering
```go
// ❌ BAD: Stuttering
renderer.RendererNew()
renderer.RendererConfig{}

// ✅ GOOD: Clean names
renderer.New()
renderer.Config{}
```

### Practical Import Examples

#### Example 1: Creating a Renderer Implementation
```go
// File: pkg/templateer/renderer/renderer.go
package renderer

import (
    "bytes"
    "path/filepath"
    "strings"
    "text/template"
    
    "github.com/Masterminds/sprig/v3"  // External dependency
    "github.com/dirtydriver/templateer-core/pkg/templateer"  // Parent package
)

type GoTemplateRenderer struct {
    TemplateExtension string
}

func NewGoTemplateRenderer() *GoTemplateRenderer {
    return &GoTemplateRenderer{
        TemplateExtension: ".tmpl",
    }
}

// Implements templateer.Renderer interface
func (r *GoTemplateRenderer) IsTemplate(path string) bool {
    return strings.HasSuffix(path, r.TemplateExtension)
}

func (r *GoTemplateRenderer) Render(templatePath string, content []byte, params map[string]any) ([]byte, error) {
    tmpl, err := template.New(filepath.Base(templatePath)).
        Funcs(sprig.TxtFuncMap()).
        Parse(string(content))
    if err != nil {
        return nil, err
    }
    
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, params); err != nil {
        return nil, err
    }
    
    return buf.Bytes(), nil
}

func (r *GoTemplateRenderer) TargetPath(templatePath string) string {
    return strings.TrimSuffix(templatePath, r.TemplateExtension)
}
```

#### Example 2: Using the Renderer in Application Logic
```go
// File: internal/application/generate/generator.go
package generate

import (
    "fmt"
    "path/filepath"
    
    "github.com/dirtydriver/templateer-core/pkg/templateer"  // Public types
)

func Generate(g *templateer.Generator, input templateer.GeneratorInput) ([]templateer.GeneratedFile, error) {
    fileList, err := g.Source.ListFiles(input.TemplateDir)
    if err != nil {
        return nil, err
    }
    
    var out []templateer.GeneratedFile
    
    for _, file := range fileList {
        relPath, err := filepath.Rel(input.TemplateDir, file)
        if err != nil {
            return nil, fmt.Errorf("failed to determine relative path: %w", err)
        }
        
        targetPath := filepath.Join(input.OutputDir, relPath)
        
        // Use the Renderer interface (implementation injected)
        if g.Renderer.IsTemplate(file) {
            raw, err := g.Source.ReadFile(file)
            if err != nil {
                return nil, err
            }
            
            rendered, err := g.Renderer.Render(file, raw, input.ParamsMap)
            if err != nil {
                return nil, err
            }
            
            targetPath = g.Renderer.TargetPath(targetPath)
            out = append(out, templateer.GeneratedFile{
                Path:    targetPath,
                Content: rendered,
            })
        } else {
            raw, err := g.Source.ReadFile(file)
            if err != nil {
                return nil, err
            }
            
            out = append(out, templateer.GeneratedFile{
                Path:    targetPath,
                Content: raw,
            })
        }
    }
    
    return out, nil
}
```

#### Example 3: Public API Delegates to Internal
```go
// File: pkg/templateer/generator.go
package templateer

import "github.com/dirtydriver/templateer-core/internal/application/generate"

type Generator struct {
    Source   TemplateSource
    Renderer Renderer
}

// Public method that delegates to internal implementation
func (g *Generator) Execute(input GeneratorInput) ([]GeneratedFile, error) {
    return generate.Generate(g, input)
}
```

#### Example 4: External Project (CLI) Using the Library
```go
// File: templateer-cli/cmd/generate.go
package cmd

import (
    // Import public packages from templateer-core
    "github.com/dirtydriver/templateer-core/pkg/templateer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/source"
    "github.com/dirtydriver/templateer-core/pkg/templateer/writer"
    
    // ❌ CANNOT import internal:
    // "github.com/dirtydriver/templateer-core/internal/application/generate"
)

func generateProject(templateDir, outputDir string, params map[string]any) error {
    // Create generator with concrete implementations
    gen := &templateer.Generator{
        Source:   source.NewFileSystemSource(),
        Renderer: renderer.NewGoTemplateRenderer(),
    }
    
    // Execute generation
    files, err := gen.Execute(templateer.GeneratorInput{
        TemplateDir: templateDir,
        OutputDir:   outputDir,
        ParamsMap:   params,
    })
    if err != nil {
        return err
    }
    
    // Write results
    w := writer.NewFileSystemWriter(outputDir)
    return w.Write(files)
}
```

### Why This Architecture?

#### Benefit 1: Clear API Boundaries
```
External Projects → pkg/templateer → internal/application
                    (Public API)     (Private logic)
```

- External users only see clean, stable API
- You can refactor `internal/` freely
- Breaking changes are obvious (they're in `pkg/`)

#### Benefit 2: Dependency Direction
```
pkg/templateer/generator.go
    ↓ (imports)
internal/application/generate/generator.go
    ↓ (imports)
pkg/templateer/types.go
```

**Rule**: Dependencies flow inward
- `pkg/` can import `internal/` (implementation)
- `internal/` can import `pkg/` (types/interfaces)
- But external projects can ONLY import `pkg/`

#### Benefit 3: Testability
```go
// Test file can import both
import (
    "testing"
    "github.com/dirtydriver/templateer-core/pkg/templateer"
    "github.com/dirtydriver/templateer-core/internal/application/generate"
)

// Mock implementations for testing
type mockRenderer struct{}
func (m *mockRenderer) IsTemplate(path string) bool { return true }
// ... implement other methods
```

### Common Mistakes to Avoid

#### ❌ Mistake 1: Relative Imports
```go
// DON'T DO THIS:
import "../templateer"
import "./renderer"

// ALWAYS use full import path:
import "github.com/dirtydriver/templateer-core/pkg/templateer"
import "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"
```

#### ❌ Mistake 2: Circular Dependencies
```go
// pkg/templateer/generator.go
import "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"

// pkg/templateer/renderer/renderer.go
import "github.com/dirtydriver/templateer-core/pkg/templateer"
// ❌ Circular! Both import each other

// SOLUTION: Use interfaces in parent, implementations in child
```

#### ❌ Mistake 3: Exposing Internal Types
```go
// pkg/templateer/generator.go
import "github.com/dirtydriver/templateer-core/internal/application/generate"

// ❌ BAD: Exposing internal type in public API
func (g *Generator) GetConfig() generate.Config {
    // External users can't import generate package!
}

// ✅ GOOD: Keep internal types internal
func (g *Generator) Execute(input GeneratorInput) ([]GeneratedFile, error) {
    // Only use types from pkg/
}
```

### Quick Reference: Import Cheat Sheet

| From Package | To Package | Import Statement | Allowed? |
|--------------|------------|------------------|----------|
| `pkg/templateer` | `pkg/templateer/renderer` | `import "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"` | ✅ Yes |
| `pkg/templateer/renderer` | `pkg/templateer` | `import "github.com/dirtydriver/templateer-core/pkg/templateer"` | ✅ Yes |
| `pkg/templateer` | `internal/application/generate` | `import "github.com/dirtydriver/templateer-core/internal/application/generate"` | ✅ Yes |
| `internal/application/generate` | `pkg/templateer` | `import "github.com/dirtydriver/templateer-core/pkg/templateer"` | ✅ Yes |
| `templateer-cli` (external) | `pkg/templateer` | `import "github.com/dirtydriver/templateer-core/pkg/templateer"` | ✅ Yes |
| `templateer-cli` (external) | `internal/application` | `import "github.com/dirtydriver/templateer-core/internal/application/generate"` | ❌ **NO** |

### Summary: Key Takeaways

1. **Always use full import paths** - Never use relative imports
2. **`pkg/` is public** - Anyone can import it
3. **`internal/` is private** - Only your module can import it
4. **Package name = directory name** - Keep them consistent
5. **Interfaces in parent, implementations in child** - Avoid circular dependencies
6. **Import from same module** - Use full path just like external imports

---

## Architecture Overview

### Design Principles

#### 1. **Port-Based Architecture (Hexagonal Architecture)**
We use interfaces (ports) to define contracts between components. This is a fundamental Go pattern that teaches:
- **Interface design**: Go's implicit interface satisfaction
- **Dependency injection**: Passing implementations through constructors
- **Testability**: Easy to mock dependencies
- **Flexibility**: Swap implementations without changing core logic

#### 2. **Separation of Concerns**
```
pkg/          → Public API (importable by other projects)
internal/     → Private application logic (not importable)
```

This teaches:
- **Go module visibility**: Understanding `internal/` package restrictions
- **API design**: What to expose vs. hide
- **Package organization**: Go's approach to encapsulation

#### 3. **Zero I/O in Core Domain**
The `Generator` returns `[]GeneratedFile` in memory, not writing to disk. This teaches:
- **Pure functions**: Separating logic from side effects
- **Composability**: Chain operations without I/O blocking
- **Flexibility**: Same core works for CLI, server, testing

---

## Current State

### What's Already Migrated ✓
```
pkg/templateer/
├── generator.go    # Main Generator API
├── types.go        # Core types (GeneratedFile, GeneratorInput)
└── ports.go        # Interfaces (Renderer, TemplateSource)

internal/application/generate/
└── generator.go    # Application logic
```

### What Remains in CLI
- Template rendering implementation (Sprig integration)
- Parameter collection/inspection
- File system operations
- Parameter validation utilities
- YAML/file parameter parsing

---

## Proposed Structure

```
templateer-core/
├── pkg/
│   └── templateer/
│       ├── generator.go          # Main Generator API (exists)
│       ├── types.go              # Core types (exists)
│       ├── ports.go              # Interfaces (exists)
│       │
│       ├── renderer/
│       │   ├── renderer.go       # Go template + Sprig implementation
│       │   └── inspector.go      # Template parameter inspection
│       │
│       ├── source/
│       │   ├── filesystem.go     # File system source implementation
│       │   └── memory.go         # In-memory source (for testing/server)
│       │
│       ├── validator/
│       │   └── validator.go      # Parameter validation
│       │
│       ├── params/
│       │   ├── loader.go         # Load from YAML/files
│       │   └── merger.go         # Merge/override parameters
│       │
│       └── writer/
│           ├── filesystem.go     # Write to disk
│           └── memory.go         # In-memory writer (for server)
│
└── internal/
    └── application/
        └── generate/
            └── generator.go      # Application logic (exists)
```

---

## Implementation Roadmap

### Phase 1: Renderer Package (Week 1)
**Goal**: Move template rendering logic from CLI to core library

**What to Implement**:
```go
// pkg/templateer/renderer/renderer.go
type GoTemplateRenderer struct {
    TemplateExtension string // default ".tmpl"
}

func NewGoTemplateRenderer() *GoTemplateRenderer
func (r *GoTemplateRenderer) IsTemplate(path string) bool
func (r *GoTemplateRenderer) Render(templatePath string, content []byte, params map[string]any) ([]byte, error)
func (r *GoTemplateRenderer) TargetPath(templatePath string) string
```

**Go Concepts You'll Learn**:
- ✅ **Struct methods**: Attaching behavior to types
- ✅ **Pointer receivers**: When to use `*T` vs `T`
- ✅ **text/template package**: Go's powerful templating
- ✅ **Error handling**: Idiomatic Go error patterns
- ✅ **Third-party integration**: Using Sprig functions
- ✅ **String manipulation**: filepath, strings packages

**Why This First?**
- It's the core functionality - everything depends on rendering
- Self-contained with minimal dependencies
- Teaches fundamental Go patterns immediately
- Easy to test in isolation

**Migration Steps**:
1. Create `pkg/templateer/renderer/` directory
2. Copy `IsTemplate`, `RenderTemplate` from `templateer-cli/templater/templater.go`
3. Adapt to implement the `Renderer` interface
4. Add unit tests
5. Update `go.mod` to include Sprig dependency

---

### Phase 2: Inspector Package (Week 1-2)
**Goal**: Extract template parameter inspection logic

**What to Implement**:
```go
// pkg/templateer/renderer/inspector.go
type Inspector struct {
    renderer Renderer
}

func NewInspector(r Renderer) *Inspector
func (i *Inspector) CollectParameters(files []string, source TemplateSource) ([]string, error)
func (i *Inspector) AnalyzeTemplate(content []byte) ([]string, error)
```

**Go Concepts You'll Learn**:
- ✅ **Goroutines & sync**: Concurrent parameter collection
- ✅ **Channels**: Communication between goroutines
- ✅ **sync.Mutex**: Protecting shared state
- ✅ **sync.WaitGroup**: Coordinating concurrent work
- ✅ **AST parsing**: Working with template parse trees
- ✅ **Type assertions**: Working with `interface{}`

**Why This Second?**
- Builds on renderer knowledge
- Introduces concurrency (critical Go skill)
- Complex enough to be interesting
- Used by CLI's inspect command

**Migration Steps**:
1. Copy `CollectParameters` and `collectPlaceholders` functions
2. Refactor to use `TemplateSource` interface instead of direct file access
3. Add concurrent processing with proper synchronization
4. Write tests with various template patterns

---

### Phase 3: Source Package (Week 2)
**Goal**: Abstract file system operations behind interface

**What to Implement**:
```go
// pkg/templateer/source/filesystem.go
type FileSystemSource struct {
    basePath string
}

func NewFileSystemSource() *FileSystemSource
func (fs *FileSystemSource) ListFiles(root string) ([]string, error)
func (fs *FileSystemSource) ReadFile(path string) ([]byte, error)

// pkg/templateer/source/memory.go
type MemorySource struct {
    files map[string][]byte
}

func NewMemorySource(files map[string][]byte) *MemorySource
func (ms *MemorySource) ListFiles(root string) ([]string, error)
func (ms *MemorySource) ReadFile(path string) ([]byte, error)
```

**Go Concepts You'll Learn**:
- ✅ **os package**: File system operations
- ✅ **filepath.Walk**: Directory traversal
- ✅ **io/fs package**: File system abstraction
- ✅ **Error wrapping**: `fmt.Errorf` with `%w`
- ✅ **Maps**: Using map for in-memory storage
- ✅ **Interface implementation**: Multiple types, same interface

**Why This Third?**
- Completes the input side of generation
- MemorySource enables pure unit testing
- Teaches Go's I/O abstractions
- Prepares for future sources (HTTP, Git, S3)

**Migration Steps**:
1. Create both filesystem and memory implementations
2. Move `FilesInDirectories` from `filescheck/files.go`
3. Ensure both satisfy `TemplateSource` interface
4. Write comprehensive tests for both implementations

---

### Phase 4: Params Package (Week 3)
**Goal**: Centralize parameter loading and manipulation

**What to Implement**:
```go
// pkg/templateer/params/loader.go
type Loader struct{}

func NewLoader() *Loader
func (l *Loader) LoadFromYAML(path string) (map[string]any, error)
func (l *Loader) LoadFromFile(path string) (map[string]any, error)
func (l *Loader) LoadFromMap(params map[string]string) map[string]any

// pkg/templateer/params/merger.go
type Merger struct{}

func NewMerger() *Merger
func (m *Merger) Merge(base, overrides map[string]any) map[string]any
func (m *Merger) ApplyOverrides(params map[string]any, overrides []string) error
func (m *Merger) SetNestedValue(params map[string]any, path string, value any) error
```

**Go Concepts You'll Learn**:
- ✅ **YAML parsing**: Using `sigs.k8s.io/yaml`
- ✅ **Reflection**: Working with `any` (interface{})
- ✅ **Type assertions**: Safely converting types
- ✅ **Recursive functions**: Handling nested maps
- ✅ **String parsing**: SplitN, TrimSpace, etc.
- ✅ **Map manipulation**: Deep merging strategies

**Why This Fourth?**
- Builds on previous phases
- Teaches advanced map operations
- Introduces YAML (common in Go projects)
- Prepares for complex parameter scenarios

**Migration Steps**:
1. Move `ReadParamsFromYaml`, `ReadParamsFromFile` from `filescheck/`
2. Move `ApplyOverrides`, `setNestedValues` from `utils/`
3. Refactor into loader and merger responsibilities
4. Add support for deep merging
5. Write tests for edge cases (nested params, conflicts)

---

### Phase 5: Validator Package (Week 3)
**Goal**: Validate parameters before generation

**What to Implement**:
```go
// pkg/templateer/validator/validator.go
type Validator struct{}

func NewValidator() *Validator
func (v *Validator) ValidateRequired(params map[string]any, required []string) error
func (v *Validator) CheckMissingKeys(params map[string]any, keys []string) error
func (v *Validator) HasNestedKey(params map[string]any, path string) bool
```

**Go Concepts You'll Learn**:
- ✅ **Custom error types**: Creating meaningful errors
- ✅ **Error aggregation**: Collecting multiple errors
- ✅ **Validation patterns**: Common Go validation approaches
- ✅ **Dot notation parsing**: Working with nested paths
- ✅ **Type checking**: Verifying map structure

**Why This Fifth?**
- Relatively simple after params package
- Teaches error handling patterns
- Important for user experience
- Completes the parameter story

**Migration Steps**:
1. Move `CheckMissingKeys`, `hasNestedKey` from `utils/`
2. Add custom error types for better error messages
3. Consider adding validation rules (type checking, regex, etc.)
4. Write comprehensive test cases

---

### Phase 6: Writer Package (Week 4)
**Goal**: Abstract output writing

**What to Implement**:
```go
// pkg/templateer/writer/filesystem.go
type FileSystemWriter struct {
    baseDir string
}

func NewFileSystemWriter(baseDir string) *FileSystemWriter
func (w *FileSystemWriter) Write(files []GeneratedFile) error
func (w *FileSystemWriter) WriteFile(file GeneratedFile) error

// pkg/templateer/writer/memory.go
type MemoryWriter struct {
    files []GeneratedFile
}

func NewMemoryWriter() *MemoryWriter
func (w *MemoryWriter) Write(files []GeneratedFile) error
func (w *MemoryWriter) GetFiles() []GeneratedFile
```

**Go Concepts You'll Learn**:
- ✅ **File creation**: os.Create, os.MkdirAll
- ✅ **File permissions**: Understanding Unix permissions
- ✅ **Defer patterns**: Ensuring cleanup with defer
- ✅ **Error handling**: Handling multiple error sources
- ✅ **Buffer operations**: Efficient writing

**Why This Last?**
- Completes the full pipeline
- Relatively straightforward after previous phases
- Enables end-to-end testing
- Prepares for server use case (in-memory)

**Migration Steps**:
1. Create filesystem writer with proper permissions
2. Create memory writer for testing/server
3. Handle binary files correctly
4. Add atomic write operations (write to temp, then rename)
5. Write tests for both implementations

---

### Phase 7: Update Ports & Types (Week 4)
**Goal**: Add new interfaces as needed

**What to Add**:
```go
// pkg/templateer/ports.go

// Add if needed:
type Writer interface {
    Write(files []GeneratedFile) error
    WriteFile(file GeneratedFile) error
}

type ParameterLoader interface {
    Load(source string) (map[string]any, error)
}

type Validator interface {
    Validate(params map[string]any, required []string) error
}
```

**Go Concepts You'll Learn**:
- ✅ **Interface composition**: Building larger interfaces
- ✅ **Interface segregation**: Small, focused interfaces
- ✅ **API design**: What makes a good interface

---

## Go Learning Path

### Week 1: Foundations
**Focus**: Basic Go patterns, structs, methods, interfaces

**Key Concepts**:
- Struct definition and initialization
- Methods vs functions
- Pointer vs value receivers
- Interface satisfaction (implicit)
- Error handling patterns
- Package organization

**Practice**: Implement Renderer and Inspector

---

### Week 2: Concurrency & I/O
**Focus**: Goroutines, channels, file operations

**Key Concepts**:
- Goroutines and the `go` keyword
- Channels for communication
- sync.Mutex for shared state
- sync.WaitGroup for coordination
- File system operations (os, filepath)
- Error wrapping with `%w`

**Practice**: Implement Source packages with concurrent operations

---

### Week 3: Advanced Data Structures
**Focus**: Maps, reflection, YAML parsing

**Key Concepts**:
- Map operations and iteration
- Working with `any` (interface{})
- Type assertions and type switches
- Recursive functions
- YAML marshaling/unmarshaling
- String manipulation

**Practice**: Implement Params and Validator packages

---

### Week 4: Integration & Testing
**Focus**: Putting it all together, testing patterns

**Key Concepts**:
- Table-driven tests
- Test fixtures and helpers
- Mocking interfaces
- Benchmark tests
- Integration testing
- Documentation with examples

**Practice**: Implement Writer package and comprehensive tests

---

## Usage Examples

### Example 1: CLI Usage (Current)
```go
package main

import (
    "github.com/dirtydriver/templateer-core/pkg/templateer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/source"
    "github.com/dirtydriver/templateer-core/pkg/templateer/writer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/params"
)

func main() {
    // Load parameters
    loader := params.NewLoader()
    paramsMap, err := loader.LoadFromYAML("params.yaml")
    if err != nil {
        panic(err)
    }

    // Create generator with dependencies
    generator := &templateer.Generator{
        Source:   source.NewFileSystemSource(),
        Renderer: renderer.NewGoTemplateRenderer(),
    }

    // Execute generation
    files, err := generator.Execute(templateer.GeneratorInput{
        TemplateDir: "./templates/maven",
        OutputDir:   "./output",
        ParamsMap:   paramsMap,
    })
    if err != nil {
        panic(err)
    }

    // Write to filesystem
    w := writer.NewFileSystemWriter("./output")
    if err := w.Write(files); err != nil {
        panic(err)
    }
}
```

### Example 2: Server Usage (Future)
```go
package main

import (
    "encoding/json"
    "net/http"
    
    "github.com/dirtydriver/templateer-core/pkg/templateer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/source"
)

func generateHandler(w http.ResponseWriter, r *http.Request) {
    var req struct {
        TemplateType string         `json:"template_type"`
        Params       map[string]any `json:"params"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // Use HTTP source to fetch templates
    generator := &templateer.Generator{
        Source:   source.NewHTTPSource("https://templates.example.com"),
        Renderer: renderer.NewGoTemplateRenderer(),
    }

    files, err := generator.Execute(templateer.GeneratorInput{
        TemplateDir: req.TemplateType,
        OutputDir:   "/tmp",
        ParamsMap:   req.Params,
    })
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // Return as JSON (no filesystem I/O!)
    json.NewEncoder(w).Encode(files)
}
```

### Example 3: Testing with Memory Source
```go
package templateer_test

import (
    "testing"
    
    "github.com/dirtydriver/templateer-core/pkg/templateer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/renderer"
    "github.com/dirtydriver/templateer-core/pkg/templateer/source"
)

func TestGeneration(t *testing.T) {
    // Create in-memory template source
    memSource := source.NewMemorySource(map[string][]byte{
        "README.md.tmpl": []byte("# {{.ProjectName}}"),
        "main.go":        []byte("package main"),
    })

    generator := &templateer.Generator{
        Source:   memSource,
        Renderer: renderer.NewGoTemplateRenderer(),
    }

    files, err := generator.Execute(templateer.GeneratorInput{
        TemplateDir: "/",
        OutputDir:   "/output",
        ParamsMap:   map[string]any{"ProjectName": "MyApp"},
    })

    if err != nil {
        t.Fatalf("generation failed: %v", err)
    }

    if len(files) != 2 {
        t.Errorf("expected 2 files, got %d", len(files))
    }
}
```

---

## Benefits of This Architecture

### For CLI
- ✅ Clean separation of concerns
- ✅ Easy to test without file I/O
- ✅ Reusable components
- ✅ Clear dependencies

### For Server (Future)
- ✅ No filesystem dependency required
- ✅ Can stream results
- ✅ Easy to add caching
- ✅ Horizontal scaling friendly

### For Testing
- ✅ Mock any component easily
- ✅ In-memory testing (fast!)
- ✅ No test fixtures on disk
- ✅ Parallel test execution safe

### For Learning Go
- ✅ Covers all fundamental concepts
- ✅ Real-world patterns
- ✅ Progressive complexity
- ✅ Practical application

---

## Testing Strategy

### Unit Tests
Each package should have comprehensive unit tests:
```
renderer/renderer_test.go
renderer/inspector_test.go
source/filesystem_test.go
source/memory_test.go
params/loader_test.go
params/merger_test.go
validator/validator_test.go
writer/filesystem_test.go
writer/memory_test.go
```

### Integration Tests
Test the full pipeline:
```
internal/application/generate/generator_test.go
```

### Benchmark Tests
For performance-critical code:
```
renderer/renderer_bench_test.go
params/merger_bench_test.go
```

---

## Next Steps

1. **Review this design** - Make sure it fits your vision
2. **Start with Phase 1** - Implement the Renderer package
3. **Write tests first** - TDD approach helps learning
4. **Iterate and refine** - Don't be afraid to adjust the design
5. **Document as you go** - Good practice for Go projects

---

## Questions to Consider

- Should we support multiple template engines (Jinja2, Mustache)?
- Do we need template caching for performance?
- Should we add hooks/plugins for custom processing?
- Do we need transaction-like rollback on errors?
- Should we support streaming for large templates?

---

## Resources for Learning

- **Official Go Tour**: https://go.dev/tour/
- **Effective Go**: https://go.dev/doc/effective_go
- **Go by Example**: https://gobyexample.com/
- **Sprig Functions**: http://masterminds.github.io/sprig/
- **Go Concurrency Patterns**: https://go.dev/blog/pipelines

---

*This document will evolve as we implement and learn. Treat it as a living guide, not a rigid specification.*
