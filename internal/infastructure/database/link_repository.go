package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	sqlc "github.com/nadhir-dev/url-shortener/db/sqlc"
	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)

var pgErrorsLinks =map[string]string{
	"required_title":"title is required.",
	"required_user_id":"user id is required.",
	"required_original_url":"original url required.",
	"unique_signature":"duplicate signature.",
	"required_signature":"signature required.",
}

type LinkRepo struct {
	Query *sqlc.Queries
}

func Int32Ptr(i uint32) *int32{
	o:=int32(i)
	return &o
}
func Uint32Ptr(i int32) uint32{
	o:=uint32( i)
	return o
}
func Uint64Ptr(i int32) *uint64{
	o:=uint64( i)
	return &o
}
func toVisibility(i string) domain.Visibility{
	var o domain.Visibility 
	if i == "public" {
		o= "public"
	}else {
		o= "private"
	}
	return o
}

func linkSlice(v []sqlc.Link, size int) []domain.Link {
    o := make([]domain.Link, size)
	
    for i, item := range v {
		visibilityStr:=string(item.Visibility)
        o[i] = domain.Link{
            Id:          Uint32Ptr(item.ID),
            Userid:      Uint32Ptr(*item.UserID),
            Title:       *item.Title,
            Description: *item.Description,
            OriginalUrl: *item.OriginalUrl,
            Signature:   *item.Signature,
            Visibility:  toVisibility(visibilityStr),
            Isactive:    *item.IsActive,
            Clicks:      uint64(*item.Clicks),
            Expiresat:   item.ExpiresAt.Time,
            Createdat:   item.CreatedAt.Time,
        }
    }

    return o
}

func (l *LinkRepo) GetMany(ctx context.Context, userId uint32, limit uint16, offset uint16)([]domain.Link,error){
	rows, err:=l.Query.GetUserLinks(ctx,sqlc.GetUserLinksParams{
		UserID:Int32Ptr(userId),
		Limit:int32(limit),
		Offset:int32(offset),
	})

	if err!=nil{
		return nil,err
	}

	return linkSlice(rows, len(rows)),nil
}
func (l *LinkRepo) GetOne(ctx context.Context, userId uint32, linkId uint32)(*domain.Link,error){
	row,err:=l.Query.GetLink(ctx,int32(linkId))
	if err!=nil{

		if err.Error()=="no rows in result set"{
						return nil,utils.AppError{Message: "no links matching this id.",Code: 404}
		}
		return nil,err
	}

	
	visibilityStr:=string(row.Visibility)


	return  &domain.Link{
		Id:          uint32(row.ID),
		Userid:      uint32(*row.UserID),
		Title:       *row.Title,
		Description: *row.Description,
		OriginalUrl: *row.OriginalUrl,
		Signature:   *row.Signature,
		Expiresat:   row.ExpiresAt.Time,
		Createdat:   row.CreatedAt.Time,
		Visibility:  toVisibility(visibilityStr),
		Isactive: *row.IsActive,
	},err
}

func (l *LinkRepo) Create(ctx context.Context,userId uint32, link *domain.LinkInsertion )(*domain.Link,error){
	

	row, err:= l.Query.CreateLink(ctx,sqlc.CreateLinkParams{
		UserID: Int32Ptr(userId),
		Title: &link.Title,
		Description: &link.Description,
		OriginalUrl: &link.OriginalUrl,
		Signature: &link.Signature,
		ExpiresAt: pgtype.Timestamptz{
			Time: link.ExpiresAt,
			Valid: true,
		},
		Visibility: sqlc.Visibility(link.Visibility),

	})


	if err !=nil{
		var pgErr *pgconn.PgError
		if errors.As(err,&pgErr)&& pgErrorsLinks[pgErr.ConstraintName]!=""{
			return nil, utils.AppError{Message: pgErrorsLinks[pgErr.ConstraintName],Code: 409}
		}
		return nil,err
	}
	visibilityStr:=string(row.Visibility)
	return &domain.Link{
		Id:          Uint32Ptr(row.ID),
		Userid:      userId,
		Title:       *row.Title,
		Description: *row.Description,
		OriginalUrl: *row.OriginalUrl,
		Signature:   *row.Signature,
		Expiresat:   row.ExpiresAt.Time,
		Createdat:   row.CreatedAt.Time,
		Visibility:  toVisibility(visibilityStr),
	},nil
}

func (l *LinkRepo) Update(ctx context.Context,userId uint32, linkId uint32, updates *domain.LinkUpdates)(*domain.Link,error){
	var visibility sqlc.Visibility
	if updates.Visibility !=nil{
		visibility=sqlc.Visibility(*updates.Visibility)
	}
	row,err:=l.Query.UpdateLink(ctx,sqlc.UpdateLinkParams{
		ID: int32(linkId),
		UserID: Int32Ptr(userId),
		Title: updates.Title,
		Visibility: visibility,

		Signature: updates.Signature,
		Description: updates.Description,
	})

	if err!=nil{
		var pgErr *pgconn.PgError
		if errors.As(err,&pgErr)&& pgErrorsLinks[pgErr.ConstraintName]!=""{
			return nil, utils.AppError{Message: pgErrorsLinks[pgErr.ConstraintName],Code: 409}
		}
		if err.Error()=="no rows in result set"{
			return nil,utils.AppError{Message: "no links matching this id.",Code: 404}
		}
		return nil,err
	}
	visibilityStr:=string(row.Visibility)

	return &domain.Link{
		  Id:          Uint32Ptr(row.ID),
    Userid:      Uint32Ptr(*row.UserID),
    Title:       *row.Title,
    Description: *row.Description,
    OriginalUrl: *row.OriginalUrl,
    Signature:   *row.Signature,
    Visibility:  toVisibility(visibilityStr), 
    Isactive:    *row.IsActive,
    Clicks:      uint64(*row.Clicks),
    Expiresat:   row.ExpiresAt.Time,
    Createdat:   row.CreatedAt.Time,
	}, nil

}
func (l *LinkRepo) Pause(ctx context.Context,userId uint32, linkId uint32)(*domain.Link,error){
	
	row,err:=l.Query.PauseLink(ctx,sqlc.PauseLinkParams{ID: int32(linkId) ,UserID: Int32Ptr(userId)})

	if err!=nil{
		if err.Error()=="no rows in result set"{
						return nil,utils.AppError{Message: "no links matching this id.",Code: 404}
		}
		return nil,err
	}
	visibilityStr:=string(row.Visibility)

	return &domain.Link{
		  Id:          Uint32Ptr(row.ID),
    Userid:      Uint32Ptr(*row.UserID),
    Title:       *row.Title,
    Description: *row.Description,
    OriginalUrl: *row.OriginalUrl,
    Signature:   *row.Signature,
    Visibility:  toVisibility(visibilityStr), 
    Isactive:    *row.IsActive,
    Clicks:      uint64(*row.Clicks),
    Expiresat:   row.ExpiresAt.Time,
    Createdat:   row.CreatedAt.Time,
	}, nil

}
func (l *LinkRepo) Resume(ctx context.Context,userId uint32, linkId uint32)(*domain.Link,error){
	
	row,err:=l.Query.ResumeLink(ctx,sqlc.ResumeLinkParams{ID: int32(linkId) ,UserID: Int32Ptr(userId)})

	if err!=nil{
		if err.Error()=="no rows in result set"{
						return nil,utils.AppError{Message: "no links matching this id.",Code: 404}
		}
		return nil,err
	}
	visibilityStr:=string(row.Visibility)

	return &domain.Link{
		  Id:          Uint32Ptr(row.ID),
    Userid:      Uint32Ptr(*row.UserID),
    Title:       *row.Title,
    Description: *row.Description,
    OriginalUrl: *row.OriginalUrl,
    Signature:   *row.Signature,
    Visibility:  toVisibility(visibilityStr), 
    Isactive:    *row.IsActive,
    Clicks:      uint64(*row.Clicks),
    Expiresat:   row.ExpiresAt.Time,
    Createdat:   row.CreatedAt.Time,
	}, nil

}
func (l *LinkRepo) Delete(ctx context.Context,userId uint32, linkId uint32)(error){
	
	_, err:=l.Query.DisactivateLink(ctx,sqlc.DisactivateLinkParams{
		ID: int32(linkId),
		UserID: Int32Ptr(userId),
	})

	if err!=nil && err.Error()=="no rows in result set"{
					return utils.AppError{Message: "no links matching this id.",Code: 404}
		}
	return err
}

