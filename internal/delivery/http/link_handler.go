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


type LinkHandler struct{
	UserUsecase domain.LinkUsecase
}

func (l *LinkHandler) AddNewLink(c fiber.Ctx)error{
	input,err:=utils.ParseAndValidate[domain.LinkInsertion](c)

	if err!=nil{
		return  utils.AppError{Message: err.Error(),Code: 400}
	}

	userId :=c.Locals("user_id").(uint32)
	link,err:=l.UserUsecase.Create(c.Context(),userId, input)
	if  err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(link)


}
func (l *LinkHandler) UpdateLink(c fiber.Ctx)error{
	updates,err:=utils.ParseAndValidate[domain.LinkUpdates](c)

	if err!=nil{
		return  utils.AppError{Message: err.Error(),Code: 400}
		
	}
	userId :=c.Locals("user_id").(uint32)
	linkId,err :=strconv.ParseInt(c.Params("id"),10,32);
	
	if err!=nil{
		return  utils.AppError{Message: "invalid link id.",Code: 400}

	}
	linkId32 := uint32(linkId)
	
	link,err:=l.UserUsecase.Update(c.Context(),userId,linkId32, updates)
	if  err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(link)

}
func (l *LinkHandler) PauseLink(c fiber.Ctx)error{
	
	userId :=c.Locals("user_id").(uint32)
	linkId,err :=strconv.ParseInt(c.Params("id"),10,32);
	
	if err!=nil{
		return  utils.AppError{Message: "invalid link id.",Code: 400}
	}
	linkId32 := uint32(linkId)
	
	link,err:=l.UserUsecase.PauseLink(c.Context(),userId,linkId32)
if  err != nil {
	return err
	}
	return c.Status(fiber.StatusCreated).JSON(link)

}
func (l *LinkHandler) ResumeLink(c fiber.Ctx)error{
	
	userId :=c.Locals("user_id").(uint32)
	linkId,err :=strconv.ParseInt(c.Params("id"),10,32);
	
	if err!=nil{
		return  utils.AppError{Message: "invalid link id.",Code: 400}

	}
	linkId32 := uint32(linkId)
	
	link,err:=l.UserUsecase.ResumeLink(c.Context(),userId,linkId32)
	if  err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(link)

}
func (l *LinkHandler) GetLink(c fiber.Ctx)error{
	userId :=c.Locals("user_id").(uint32)
	linkId,err :=strconv.ParseInt(c.Params("id"),10,64);
	
	if err!=nil{
		return  utils.AppError{Message: "invalid link id.",Code: 400}

	}
	linkId32 := uint32(linkId)
	
	link,err:=l.UserUsecase.Get(c.Context(),userId,linkId32)

	if  err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(link)
}

func uint16Ptr(i int64)*uint16{
	o:=uint16(i)
	return &o
}
func (l *LinkHandler) GetMyLinks(c fiber.Ctx)error{

	userId :=c.Locals("user_id").(uint32)
	
	limit,err:=strconv.ParseInt(c.Query("limit","10"),10,8);
	if err!=nil{
		return  utils.AppError{Message: "invalid limit.",Code: 400}
	}
	page,err:=strconv.ParseInt(c.Query("page","1"),10,8);
	if err!=nil{
		return  utils.AppError{Message: "invalid page.",Code: 400}
	}
	link,err:=l.UserUsecase.GetUserLinks(c.Context(),userId,uint16(limit),uint16(page))
	if  err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(link)
}
func (l *LinkHandler) DeleteLink(c fiber.Ctx)error{

	
	userId :=c.Locals("user_id").(uint32)
	linkId,err :=strconv.ParseInt(c.Params("id"),10,32);
	
	if err!=nil{
		return utils.AppError{Message: "invalid link id.",Code:400}
	}
	linkId32 := uint32(linkId)
	
	err = l.UserUsecase.Delete(c.Context(),userId,linkId32)

	if  err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}


func NewLinkHandler(q *sqlc.Queries)*LinkHandler{

	linkRepo := database.LinkRepo{Query: q} 
	linkUsecase :=usecase.LinkUsecaseIml{LinkRepo: &linkRepo}
	return &LinkHandler{UserUsecase: &linkUsecase}
}