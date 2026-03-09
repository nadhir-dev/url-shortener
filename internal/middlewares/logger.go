package middlewares

import (
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)



func Logger(c fiber.Ctx) error {
    start := time.Now()

    err := c.Next()

    log.Println(strings.ToUpper(c.Method()), c.Path(), "in", time.Since(start).Milliseconds(),"ms")
    return err
}