package templateManagerFiber

import (
	"embed"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

//go:embed testdata/templates
var embeddedTemplates embed.FS

// Creates a server with a single page and returns a function that requests it
func testServer(tester *testing.T, engine *Engine, name string, data any) func() (int, string, string) {
	tester.Helper()
	app := fiber.New(fiber.Config{ Views: engine })
	app.Get("/", func(c fiber.Ctx) error { return c.Render(name, data) })

	return func() (int, string, string) {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil), fiber.TestConfig{ Timeout: 10 * time.Second })
		if err != nil {
			return 0, "", err.Error()
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)

		return response.StatusCode, response.Header.Get("Content-Type"), string(body)
	}
}

func testRequest(tester *testing.T, engine *Engine, name string, data any) (int, string, string) {
	tester.Helper()

	return testServer(tester, engine, name, data)()
}

func testEngines(configure func(engine *Engine)) map[string]*Engine {
	engines := map[string]*Engine{
		"files":	Init("testdata/templates", ".html", ".txt"),
		"embedded":	InitEmbed(embeddedTemplates, "testdata/templates", ".html", ".txt"),
	}
	for _, engine := range engines {
		configure(engine)
	}

	return engines
}

func TestRender(tester *testing.T) {
	tests := []struct { name string; data any; text string; html string } {
		{ "home.html", fiber.Map{"Title": "<i>"}, `<html lang="en"><i></html>`, `<html lang="en">&lt;i&gt;</html>` },
		{ "home.html", map[string]any{"Title": "a"}, `<html lang="en">a</html>`, `<html lang="en">a</html>` },
		{ "home.html", map[string]string{"Title": "a", "Lang": "fr"}, `<html lang="fr">a</html>`, `<html lang="fr">a</html>` },
		{ "component.html", fiber.Map{"Title": "<i>", "List": []string{"&"}}, `<b><i></b><ul><li>&</li></ul>`, `<b>&lt;i&gt;</b><ul><li>&amp;</li></ul>` },
		{ "static.txt", nil, `static`, `static` },
	}

	for _, language := range []string{"text", "html"} {
		for source, engine := range testEngines(func(engine *Engine) { engine.TemplateEngine(language) }) {
			for _, test := range tests {
				expected := test.text
				if language == "html" {
					expected = test.html
				}

				status, contentType, body := testRequest(tester, engine, test.name, test.data)
				if status != http.StatusOK || body != expected || !strings.HasPrefix(contentType, "text/html") {
					tester.Errorf("%s %s %s\n\tProduced: %d %s %s\n\tExpected: %s", source, language, test.name, status, contentType, body, expected)
				}
			}
		}
	}
}

func TestRenderErrors(tester *testing.T) {
	tests := []struct { name string; data any } {
		{ "missing.html", nil },
		{ "broken.html", nil },
		{ "home.html", struct{ Title string }{ "a" } },
		{ "home.html", []string{"a"} },
	}

	for source, engine := range testEngines(func(engine *Engine) {}) {
		for _, test := range tests {
			status, _, body := testRequest(tester, engine, test.name, test.data)
			if status != http.StatusInternalServerError || strings.Contains(body, "partial output") {
				tester.Errorf("%s %s %v should be an error, not: %d %s", source, test.name, test.data, status, body)
			}
		}
	}
}

func TestConcurrentRender(tester *testing.T) {
	for _, reload := range []bool{false, true} {
		for _, engine := range testEngines(func(engine *Engine) { engine.Reload(reload) }) {
			handler := testServer(tester, engine, "home.html", fiber.Map{"Title": "a"})
			wait := sync.WaitGroup{}
			for range 20 {
				wait.Add(1)
				go func() {
					defer wait.Done()
					if status, _, body := handler(); status != http.StatusOK || body != `<html lang="en">a</html>` {
						tester.Errorf("Produced: %d %s", status, body)
					}
				}()
			}
			wait.Wait()
		}
	}
}

func TestLayoutsAreRejected(tester *testing.T) {
	engine := Init("testdata/templates", ".html")
	err := engine.Render(io.Discard, "home.html", nil, "layouts/main.html")
	if err == nil || !strings.Contains(err.Error(), `{{ extends "layouts/main.html" }}`) {
		tester.Errorf("Fiber layouts should explain how to use `extends`, not: %v", err)
	}
}

func TestFiberNaming(tester *testing.T) {
	engine := Init("testdata/delimiters", ".html").
		Delims("{%", "%}").
		AddFunc("shout", strings.ToUpper).
		AddFuncMap(map[string]any{"whisper": strings.ToLower})

	status, _, body := testRequest(tester, engine, "home.html", fiber.Map{"Title": "Hi"})
	if status != http.StatusOK || body != "HI hi" {
		tester.Errorf("Produced: %d %s", status, body)
	}
}
