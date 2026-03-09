package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	db "github.com/nadhir-dev/url-shortener/internal/infastructure/database"
	"github.com/nadhir-dev/url-shortener/internal/usecase"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)

type Authetication struct {
	UserRepo db.UserRepo
}

func (a *Authetication) Protect(strict bool) fiber.Handler {


	return func (c fiber.Ctx) error{
	token :=c.Get("Authorization");

	if token !=""&& strings.HasPrefix(token,"Bearer ") {
		token=strings.Split(token," ")[1]
	}

	if token =="" {
		if ! strict{
			var zero uint32 =0
	c.Locals("user_id",zero);

			return c.Next()
		}
		return utils.AppError{Message: "invalid token.",Code: 401}
	}

	decoded,err := jwt.ParseWithClaims(
		token,
		&usecase.Claims{},
		func(token *jwt.Token) (interface{}, error) {
			return usecase.Secret, nil
		},
	)

	if err!=nil || ! decoded.Valid{
		return utils.AppError{Message: "invalid token.",Code: 401}

	}

	claims :=decoded.Claims.(*usecase.Claims)

	plan:=a.UserRepo.CheckExistance(c.Context(),claims.UserId)
	if plan==""{
		return utils.AppError{Message: "invalid token.",Code: 401}
	}

	c.Locals("user_id",claims.UserId);
	c.Locals("plan",plan);

	return c.Next()
}
}