# `templateManager` Fiber Integration

This is the package for the [`templateManager`](https://github.com/paul-norman/go-template-manager) View engine integration for the [Fiber](https://gofiber.io/) framework.

For all options, please see the main repository.

Requires Fiber v3 and Go 1.26 (or later).

```
go get github.com/paul-norman/go-template-manager-fiber
```

## Basic Usage

```go
package main

import (
	"log"
	
	"github.com/gofiber/fiber/v3"
	TM "github.com/paul-norman/go-template-manager-fiber"
)

func main() {
	engine := TM.Init("./views", ".html")
	engine.ExcludeDirectories([]string{"layouts", "partials"}).
			Reload(true).
			Debug(true)

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Get("/", func(c fiber.Ctx) error {
		return c.Render("home.html", fiber.Map{
			"Title": "Hello, World!",
		})
	})

	log.Fatal(app.Listen(":8080"))
}
```

## Notes

- Variables may be passed as `fiber.Map` or any other map with string keys. Anything else *(e.g. a struct)* returns an error.
- The default engine does not escape anything. If your pages display anything submitted by users, choose the HTML engine: `engine.TemplateEngine("html")`.
- Templates can be embedded in your program using `TM.InitEmbed(embeddedTemplates, "templates", ".html")`.
- Fiber's own layouts *(the third argument of `c.Render` and `ViewsLayout`)* return an error, because templates choose their layout using `{{ extends "layouts/main.html" }}`.
