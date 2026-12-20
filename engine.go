package templateManagerFiber

import (
	"embed"
	"fmt"
	"io"
	"reflect"

	"github.com/gofiber/fiber/v3"
	TM "github.com/paul-norman/go-template-manager"
)

// Ensure that the Fiber interface is always fulfilled
var _ fiber.Views = (*Engine)(nil)

// Comply with the Fiber interface
type Engine struct {
	*TM.TemplateManager
}

// Creates a new instance using the templates in `directory` that have any of the `extensions`
func Init(directory string, extensions ...string) *Engine {
	return &Engine{ TM.Init(directory, extensions...) }
}

// Creates a new instance using an embedded filesystem
func InitEmbed(fileSystem embed.FS, directory string, extensions ...string) *Engine {
	return &Engine{ TM.InitEmbed(fileSystem, directory, extensions...) }
}

// Adds a custom function for use in all templates within the instance of `TemplateManager` (Fiber Naming).
func (e *Engine) AddFunc(name string, function any) *Engine {
	e.TemplateManager.AddFunction(name, function)

	return e
}

// Adds multiple custom functions for use in all templates within the instance of `TemplateManager` (Fiber Naming).
// Function names are the map keys.
func (e *Engine) AddFuncMap(functions map[string]any) *Engine {
	e.TemplateManager.AddFunctions(functions)

	return e
}

// Sets the delimiters used by the templates (Default: "{{" and "}}") (Fiber Naming).
func (e *Engine) Delims(left, right string) *Engine {
	e.TemplateManager.Delimiters(left, right)

	return e
}

// Triggers scanning of files and bundling of all templates
func (e *Engine) Load() error {
	return e.TemplateManager.Parse()
}

// Executes a single template (`name`).
// Fiber's layouts are not supported because templates choose their own using `extends`.
func (e *Engine) Render(out io.Writer, name string, binding any, layouts ...string) error {
	for _, layout := range layouts {
		if layout != "" {
			return fmt.Errorf("layout %s cannot be used, add {{ extends \"%s\" }} to %s instead", layout, layout, name)
		}
	}

	params, err := parseData(binding)
	if err != nil {
		return err
	}

	return e.TemplateManager.Render(name, params, out)
}

// Converts the variables passed by the framework to TM variables. Any type of map with string keys is supported.
func parseData(data any) (TM.Params, error) {
	if data == nil {
		return TM.Params{}, nil
	}

	value := reflect.ValueOf(data)
	if value.Kind() != reflect.Map || value.Type().Key().Kind() != reflect.String {
		return nil, fmt.Errorf("template variables must be a map with string keys, not %T", data)
	}

	params := make(TM.Params, value.Len())
	iter := value.MapRange()
	for iter.Next() {
		params[iter.Key().String()] = iter.Value().Interface()
	}

	return params, nil
}
