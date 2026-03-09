package middlewares

import (
	"github.com/gofiber/fiber/v3/middleware/compress"
)

var Compression =  compress.New(compress.Config{
	Level: compress.LevelBestSpeed,
})