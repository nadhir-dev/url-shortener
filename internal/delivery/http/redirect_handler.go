package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	sqlc "github.com/nadhir-dev/url-shortener/db/sqlc"
	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/infastructure/database"
	"github.com/nadhir-dev/url-shortener/internal/usecase"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)

type RedirectHandler struct{
	RedirectUsecase domain.RedirectUsecase
}

func (r *RedirectHandler) Redirect(c fiber.Ctx) error{
	signature:=c.Params("signature")

	if signature==""{
		return utils.AppError{Message: "invalid signature.",Code:400}
	}
	userId:=c.Locals("user_id").(uint32)
	url,err:=r.RedirectUsecase.CheckLink(c.Context(),userId,signature,c.IP())
	
	if  err != nil {
		return err
	}
	c.Status(fiber.StatusFound)
	return c.Redirect().To(url)
}

func (r *RedirectHandler) RedirectById(c fiber.Ctx) error{
		linkIdStr:=c.Params("id")
		linkIdInt,err:=strconv.ParseUint(linkIdStr,10,64)


	if err!=nil{
				return utils.AppError{Message: "invalid link id.",Code:400}
	}
	userId:=c.Locals("user_id").(uint32)
	linkId:=uint32(linkIdInt)
	
	url,err:=r.RedirectUsecase.CheckRedirectionLink(c.Context(),userId,linkId,c.IP())
	
	if err!=nil{
	return err
	}
	c.Status(fiber.StatusFound)
	return c.Redirect().To(url)
}
func NewRedirectRouter(q *sqlc.Queries)RedirectHandler{
	redirectRepo := database.RedirectRepo{Query: q}
	redirectUsecase := usecase.RedirectUsecaseIml{RedirectRepo:&redirectRepo}
	return RedirectHandler{RedirectUsecase: &redirectUsecase}
}