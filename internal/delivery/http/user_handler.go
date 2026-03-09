package http

import (
	sqlc "github.com/nadhir-dev/url-shortener/db/sqlc"

	"github.com/gofiber/fiber/v3"
	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/infastructure/database"
	"github.com/nadhir-dev/url-shortener/internal/usecase"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)

type UserHandler struct {
	usecase domain.UserUsecase
}

func NewUserHandler(queries *sqlc.Queries) *UserHandler{

	userRepo := database.UserRepo{Query:queries}
	userUsecase :=usecase.UserUsecaseIml{UserRepo: &userRepo}
	return &UserHandler{usecase: &userUsecase}
}

func (h *UserHandler) Signup(c fiber.Ctx) error{

	input,err:=utils.ParseAndValidate[domain.UserInsertion](c)

	if err!=nil{
		return utils.AppError{Message: err.Error(),Code:400}
		
	}

	user,err:=h.usecase.SignUp(c.Context(),input)
	
	if err!=nil{
		return err
	}
	c.Set("Authorization", "Bearer "+user.Token)

	return  c.Status(fiber.StatusCreated).JSON(user)



}
func (h *UserHandler) Signin(c fiber.Ctx) error{

	input,err :=utils.ParseAndValidate[domain.UserAuth](c)

	if err!=nil{
		return utils.AppError{Message: err.Error(),Code:400}

	}

	user,err:=h.usecase.SignIn(c.Context(),input.Email,input.Password)

if  err != nil {
		return err
	}
	c.Set("Authorization", "Bearer "+user.Token)

	return  c.Status(fiber.StatusOK).JSON(user)
} 
func (h *UserHandler) UpdateProfile(c fiber.Ctx) error{
	updates,err := utils.ParseAndValidate[domain.UserUpdates](c)

	
	if err!=nil{
		return utils.AppError{Message: err.Error(),Code:400}
	}
	
	userId :=c.Locals("user_id").(uint32);
	
	user,err := h.usecase.Update(c.Context(),userId,updates)
	if  err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(user)
}
func (h *UserHandler) DeleteAccount(c fiber.Ctx) error{
	userId:=c.Locals("user_id").(uint32)
	err := h.usecase.Delete(c.Context(),userId)

	if  err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *UserHandler) UpgradePlan(c fiber.Ctx) error{

	plan,err :=utils.ParseAndValidate[domain.UpgradePlan](c)
	
	if err!=nil{
		return utils.AppError{Message: err.Error(),Code:400}

	}

	userId:=c.Locals("user_id").(uint32)
	currentPlan:=c.Locals("plan").(domain.Plan)

	newToken,err := h.usecase.Upgrade(c.Context(),
	userId,
	(domain.Plan)(plan.Plan),
	(domain.Plan)(currentPlan),
)

	if err!=nil{
		return err
	}
	c.Set("Authorization", "Bearer "+newToken)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":"upgraded to " + string(plan.Plan) + " successfully.",
		"token":newToken,
	})
}
func (h *UserHandler) DowngradePlan(c fiber.Ctx) error{
	plan,err :=utils.ParseAndValidate[domain.DowngradePlan](c)
	
	if err!=nil{
		return utils.AppError{Message: err.Error(),Code:400}
		
	}
	userId:=c.Locals("user_id").(uint32)
	currentPlan:=c.Locals("plan").(domain.Plan)
	
	newToken,err := h.usecase.Downgrade(c.Context(),
	userId,
	(domain.Plan)(plan.Plan),
	(domain.Plan)(currentPlan))

		if err!=nil{
		return err
	}
	c.Set("Authorization", "Bearer "+newToken)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":"downgraded to " + string(plan.Plan) + " successfully.",
		"token":newToken,
	})
}
