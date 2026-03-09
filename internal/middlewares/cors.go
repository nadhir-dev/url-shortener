package middlewares

import "github.com/gofiber/fiber/v3/middleware/cors"



var Cors = cors.New(cors.Config{
	AllowOrigins: []string{"*"},
	AllowHeaders: []string{"*"},
	AllowCredentials:false ,
	AllowMethods: cors.ConfigDefault.AllowMethods,
})