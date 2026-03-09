package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	sqlc "github.com/nadhir-dev/url-shortener/db/sqlc"
	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)



type RedirectRepo struct{
	Query *sqlc.Queries
}

func (r *RedirectRepo)	GetLink(ctx context.Context, signature string)(*domain.LinkInfo,error){
	row, err:=r.Query.GetLinkInfo(ctx,&signature)
	if err!=nil{
		if err.Error()=="no rows in result set"{
			return nil,utils.AppError{Message: "no links matching this id.",Code: 404}
		}
		return nil,err
	}

	return &domain.LinkInfo{
		Id: uint32(row.ID),
		UserId: uint32(row.ID_2),
		Signature: *row.Signature,
		OriginalUrl: *row.OriginalUrl,
		IsPaused: *row.IsPaused,
		ExpiresAt: row.ExpiresAt.Time,
		Visibility: toVisibility(string(row.Visibility)),
		Clicks: uint32(*row.Clicks),
		Plan: domain.Plan(*row.Plan),
		MaxClicks: uint32(*row.MaxClicks),
	},nil


}
func (r *RedirectRepo)	GetLinkById(ctx context.Context, id uint32)(*domain.LinkInfo,error){
		row, err:=r.Query.GetLinkInfoById(ctx,*Int32Ptr(id))
	if err!=nil{
		if err.Error()=="no rows in result set"{
			return nil,utils.AppError{Message: "no links matching this id.",Code: 404}
		}
		return nil,err
	}

	return &domain.LinkInfo{
		Id: uint32(row.ID),
		UserId: uint32(row.ID_2),
		Signature: *row.Signature,
		OriginalUrl: *row.OriginalUrl,
		IsPaused: *row.IsPaused,
		ExpiresAt: row.ExpiresAt.Time,
		Visibility: toVisibility(string(row.Visibility)),
		Clicks: uint32(*row.Clicks),
		Plan: domain.Plan(*row.Plan),
		MaxClicks: uint32(*row.MaxClicks),
	},nil
}
func (r *RedirectRepo)	AddClick(ctx context.Context, linkId uint32, ipAddress string)(error){
	err:=r.Query.AddClick(ctx,sqlc.AddClickParams{
			 LinkID: Int32Ptr(linkId),
			 IpAddress: &ipAddress,
			 ClickedAt: pgtype.Timestamptz{
				Time: time.Now(),
				Valid: true,
			 },
		 })


	return err
}