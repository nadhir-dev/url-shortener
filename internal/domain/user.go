package domain

import (
	"context"
	"time"
)

type Plan string

const (
	Free Plan ="free"
	Plus Plan ="plus"
	Pro Plan ="pro"
)
type BaseUser struct{
	Id uint32
	Name string
	Username string
	Email string
	Plan Plan
}
type UserWithPassword struct{
	BaseUser
	IsActive bool
	Password string
}
type User struct{
	Id uint32 `json:"id"`
	Name string `json:"name"`
	Username string `json:"username"`
	Email string `json:"email"`
	Plan Plan `json:"plan"`
}
type UserOut struct{
	User 
	Token string `json:"token"` 
}
type UserExtended struct{
	Id uint32
	Name string
	Username string
	Email string
	CreatedAt time.Time
	UpdatedAt time.Time
	Plan Plan
	Password string
	ResetPasswordToken string
	ResetPasswordExpires time.Time
	ResetPasswordPurpose string
}


type UserUpdates struct{
	Name *string `json:"name" validate:"omitempty,min=1,max=64"`
	Username *string `json:"username" validate:"omitempty,min=1,max=64"`
	Email *string `json:"email" validate:"omitempty,email"`
}

type UpgradePlan struct {
	Plan string `json:"plan" validate:"required,oneof=pro plus"` 
}
type DowngradePlan struct {
	Plan string `json:"plan" validate:"required,oneof=free plus"` 
}

type UserInsertion struct{
	Name string `json:"name" validate:"required,min=1,max=64"`
	Username string `string:"username" validate:"required,lowercase,min=1,max=64"` 
	Email string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=64"`
}

type UserAuth struct{
	Email string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=64"`
}

type UserRepo interface{
	Create(ctx context.Context, user *UserInsertion) (*User,error)
	GetByEmail(ctx context.Context, email string) (*UserWithPassword,error)
	Get(ctx context.Context, userId uint32) (*User,error)
	Update(ctx context.Context,userId uint32, updates *UserUpdates) (*User,error)
	Delete(ctx  context.Context, userId uint32) error
	ChangePlan(ctx context.Context,userId uint32, plan Plan)error
	CheckExistance(ctx context.Context, userId uint32) Plan
}

type UserUsecase interface{
	TokenMaker(id uint32, plan Plan) string
	SignUp(ctx context.Context, user *UserInsertion) (*UserOut,error)
	SignIn(ctx context.Context, email string,password string) (*UserOut,error)
	Update(ctx context.Context, id uint32, user *UserUpdates) (*User,error)
	Delete(ctx context.Context, id uint32) error
	Upgrade(ctx context.Context, userId uint32, plan Plan , currentPlan Plan)(newToken string, err error)
	Downgrade(ctx context.Context, userId uint32, plan Plan, currentPlan Plan )(newToken string, err error)
}
