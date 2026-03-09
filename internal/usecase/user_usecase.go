package usecase

import (
	"context"
	"os"
	"time"

	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/utils"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)




type UserUsecaseIml struct {
	UserRepo domain.UserRepo
}

type Claims struct {
	UserId uint32
	Plan domain.Plan

	jwt.RegisteredClaims
}



var Secret  = []byte(os.Getenv("JWT_SECRET"))

func (u *UserUsecaseIml) TokenMaker(id uint32,plan domain.Plan )string {
	// claims := jwt.MapClaims{
	// 	"id":id,
	// 	"exp":time.Now().Add(time.Hour *24 * 15).Unix(),
	// }

	claims:= Claims{
		UserId:id,
		Plan:plan,
		RegisteredClaims:jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 15)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	tokenStr,_ := token.SignedString(Secret)
	
	
	return tokenStr
}


func (u *UserUsecaseIml) SignUp(ctx context.Context, user *domain.UserInsertion) (*domain.UserOut,error){
	hashedPassword,_ := hashPassword(user.Password)

	data, err:= u.UserRepo.Create(ctx,&domain.UserInsertion{
		 Name: user.Name,
		 Username: user.Username,
		 Email: user.Email,
		 Password: hashedPassword,
	})

	if err!= nil{
		return nil,err
	}
	token:=u.TokenMaker(data.Id,data.Plan)

	return &domain.UserOut{
		User:*data,
		Token:token,
	},nil
}

func (u *UserUsecaseIml) SignIn(ctx context.Context, email string, password string) (*domain.UserOut,error){
	user,err:= u.UserRepo.GetByEmail(ctx,email)
	if err!= nil{
		return nil,err
	}
	
	if user == nil || !verifyPassword(user.Password,password){
		return nil,utils.AppError{Message:"invalid credentials.",Code: 401}
	}

	return &domain.UserOut{
		User:domain.User{
			Id: user.Id,
			Name: user.Name,
			Username: user.Username,
			Email: user.Email,
			Plan: user.Plan,
		},
		Token:u.TokenMaker(	user.Id,user.Plan),
	},nil
}

func (u *UserUsecaseIml) Update(ctx context.Context, id uint32, updates *domain.UserUpdates) (*domain.User,error){
	if updates.Email ==nil&&updates.Name ==nil&&updates.Username ==nil{
		return nil,utils.AppError{Message: "nothing to update.",Code:400}
	}
	
	user,err:= u.UserRepo.Update(ctx,id,updates)
	if err!= nil{
	
		return nil,err
	}
	return user,nil
}

func (u *UserUsecaseIml) Delete(ctx context.Context, id uint32) error{

	err:= u.UserRepo.Delete(ctx,id)
	return err
}


func (u *UserUsecaseIml) Upgrade(ctx context.Context, userId uint32, plan domain.Plan , currentPlan domain.Plan)(newToken string, err error){

	if currentPlan == "pro" || currentPlan == plan{
		msg := string("you're on the "+ currentPlan+ " plan already.")
		return "",utils.AppError{Message: msg,Code: 409}
	}
	
	err= u.UserRepo.ChangePlan(ctx,userId,plan)
	if err!= nil{
		return "",err
	}
	return u.TokenMaker(userId,plan),nil
}
func (u *UserUsecaseIml) Downgrade(ctx context.Context, userId uint32, plan domain.Plan, currentPlan domain.Plan )(newToken string, err error){
	if currentPlan=="free" || currentPlan==plan{
		msg := string("you're on the "+ currentPlan+ " plan already.")
		return "",utils.AppError{Message: msg,Code: 409}
	}
	
	err= u.UserRepo.ChangePlan(ctx,userId,plan)
	if err!= nil{
		return "",err
	}
	return u.TokenMaker(userId,plan),nil
}


func hashPassword(password string) (string,error){
	hash, err:= bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)
	if err!=nil{
		return "",err
	}
	return string(hash),nil
}

func verifyPassword(hash,password string) bool{
	err:= bcrypt.CompareHashAndPassword([]byte(hash),[]byte(password))
	return err ==nil
}
