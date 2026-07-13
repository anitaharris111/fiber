package fiber

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2/utils"
)

func Test_Ctx_ModifyBody_Middleware(t *testing.T) {
	app := New()

	app.Use(func(c *Ctx) error {
		// Read initial body
		initialBody := c.Body()
		if string(initialBody) != `{"foo":"bar"}` {
			return c.Status(500).SendString("initial body mismatch")
		}

		// Modify the body in middleware
		c.Request().SetBody([]byte(`{"foo":"baz"}`))
		return c.Next()
	})

	app.Post("/", func(c *Ctx) error {
		// Verify Ctx.Body() returns the updated body
		if string(c.Body()) != `{"foo":"baz"}` {
			return c.Status(400).SendString("stale body returned from c.Body()")
		}

		// Verify Ctx.BodyParser() parses the updated body
		var payload struct {
			Foo string `json:"foo"`
		}
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(400).SendString(err.Error())
		}

		if payload.Foo != "baz" {
			return c.Status(400).SendString("stale body parsed by c.BodyParser()")
		}

		return c.SendString("success")
	})

	resp, err := app.Test(httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"foo":"bar"}`)))
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 200, resp.StatusCode)
}