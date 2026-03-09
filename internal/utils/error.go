package utils

import "github.com/gofiber/fiber/v3"

type AppError struct{
	Message string
	Code int
}

func (e AppError) Error()string{
	return e.Message
}

func ParseError(err error) (string,int){
	switch err.(type){
	case AppError:
		return err.(AppError).Message,err.(AppError).Code
	default:
		if err.Error()=="Not Found"{
			return "this endpoint does not exist.",404
		} else if err.Error()=="Method Not Allowed"{
			return "this method is not allowed.",404
		}
		// println(err.Error())
		return "something went wrong.",500
	}

}

func GlobalErrorHandler(c fiber.Ctx, err error) error {
	msg,code := ParseError(err)
	return c.Status(code).JSON(fiber.Map{
		"error": msg,
	})
}