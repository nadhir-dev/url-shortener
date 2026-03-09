package database

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	sqlc "github.com/nadhir-dev/url-shortener/db/sqlc"
	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)

type UserRepo struct{
    Query *sqlc.Queries
}

var pgErrorsUsers = map[string]string{
	"unique_username":"a user with this username already exists",
	"unique_email":"a user with this email already exists",
	"required_name":"name is required",
	"required_username":"username is required",
	"required_email":"email is required",
}

func (u *UserRepo) Create(ctx context.Context, user *domain.UserInsertion) (*domain.User,error){

	row,err:= u.Query.CreateUser(ctx,sqlc.CreateUserParams{
		Name:&user.Name,
		Username:&user.Username,
		Email:&user.Email,
		CreatedAt: pgtype.Timestamptz{
			Time:time.Now(),
			Valid: true,
		},
		UpdatedAt: pgtype.Timestamptz{
			Time:time.Now(),
			Valid: true,
		},
		Password:&user.Password,
		LastPasswordReset: pgtype.Timestamptz{
			Time: time.Now(),
			Valid:true,
		},
	})
	if err!=nil{
		var pgErr *pgconn.PgError
	if errors.As(err,&pgErr) && pgErrorsUsers[pgErr.ConstraintName]!=""{
			return nil,utils.AppError{Message: pgErrorsUsers[pgErr.ConstraintName],Code: 409}
		}
		return nil,err
	}

	return &domain.User{
		Id: uint32(row.ID),
		Name: *row.Name,
		Username: *row.Username,
		Email: *row.Email,
		Plan: (domain.Plan)(*row.Plan),
	},nil
}

func (u *UserRepo) Get(ctx context.Context, id uint32) (*domain.User,error){

	row,err:= u.Query.GetUser(ctx,int32(id))

	if err!=nil{
		return nil,err
	}

	if *row.Isactive {
		return nil,utils.AppError{Message: "invalid credentials.",Code: 401}
	}


	return &domain.User{
		Id: uint32(row.ID),
		Name: *row.Name,
		Username: *row.Username,
		Email: *row.Email,
		Plan: (domain.Plan)(*row.Plan),
	},nil
}

func (u *UserRepo) CheckExistance(ctx context.Context, id uint32)domain.Plan{
	row,err := u.Query.CheckUserExistance(ctx,int32(id))
	if err !=nil{
		return domain.Plan("")
	}
	return (domain.Plan)(*row)
}

func (u *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.UserWithPassword,error){

	row,err:= u.Query.GetUserByEmail(ctx,email)

	

	if err!=nil {
		if err.Error() == "no rows in result set"{
			return nil,utils.AppError{Message: "invalid credentials.",Code: 401}
		}
		return nil,err
	}
	if !*row.IsActive{
		return nil,utils.AppError{Message: "invalid credentials.",Code: 401}
	}
	return &domain.UserWithPassword{
		BaseUser: domain.BaseUser{
			Id: uint32(row.ID),
			Name: *row.Name,
			Username: *row.Username,
			Email: *row.Email,
			Plan: (domain.Plan)(*row.Plan),
		},
		IsActive: *row.IsActive,
		Password: *row.Password,
	},nil
}

func (u *UserRepo) Update(ctx context.Context,id uint32,updates *domain.UserUpdates) (*domain.User,error){
	user,err:= u.Query.UpdateUser(ctx,sqlc.UpdateUserParams{
		ID: int32(id),
		Name: updates.Name,
		Username: updates.Username,
		Email: updates.Email,
		UpdatedAt: pgtype.Timestamptz{
			Time: time.Now(),
			Valid: true,
		},

		
	})
	
	if err!=nil{
		var pgErr *pgconn.PgError
		
		if errors.As(err,&pgErr) && pgErrorsUsers[pgErr.ConstraintName]!=""{
			return nil,utils.AppError{Message: pgErrorsUsers[pgErr.ConstraintName],Code: 409}
		}
		return nil,err
	}
	return &domain.User{
		Id: uint32(user.ID),
		Name: *user.Name,
		Username: *user.Username,
		Email: *user.Email,
		Plan: (domain.Plan)(*user.Plan),
	},nil
	

}

func (u *UserRepo) Delete(ctx context.Context, id uint32)error{
	returnedId, err:= u.Query.DisactiveAccount(ctx,int32(id))
	if err!= nil{
		return err
	}
	if returnedId ==0{
		return utils.AppError{Message: "invalid credentials.",Code: 401}
	}
	return nil
}

func (u *UserRepo) ChangePlan(ctx context.Context, userId uint32, plan domain.Plan )error{
	return u.Query.ChangePlan(ctx,sqlc.ChangePlanParams{
		ID: int32(userId),
		Plan: (*string)(&plan),
	})
}
