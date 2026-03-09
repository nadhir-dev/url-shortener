package usecase

import (
	"context"
	"time"

	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)

type RedirectUsecaseIml struct{
	RedirectRepo domain.RedirectRepo
}
func (r *RedirectUsecaseIml) CheckLink(ctx context.Context,userId uint32, signature string,ipAddress string)(string,error){
	data,err:=r.RedirectRepo.GetLink(ctx,signature)

	if err!=nil{
		return "",err
	}
	if data.Visibility=="private"&& data.UserId!=userId{
		return "",utils.AppError{Message: "no links matching this id.",Code: 404}
	}
	if time.Now().After(data.ExpiresAt){
		return "",utils.AppError{Message: "link max clicks reached.",Code: 429}
	}
	if data.Clicks >data.MaxClicks{
		return "",utils.AppError{Message: "link max clicks reached.",Code: 429}
	}
	if data.IsPaused {
		return "",utils.AppError{Message: "link is paused.",Code: 403}
	}

	err=r.RedirectRepo.AddClick(ctx,data.Id,ipAddress)
	

	return data.OriginalUrl,nil

}
func (r *RedirectUsecaseIml) CheckRedirectionLink(ctx context.Context,userId uint32, linkId uint32,ipAddress string)(string,error){
	data,err:=r.RedirectRepo.GetLinkById(ctx,linkId)

	if err!=nil{
		return "",err
	}
	if data.Visibility=="private"&& data.UserId!=userId{
		return "", utils.AppError{Message: "no links matching this id.",Code: 404}
	}
	if time.Now().After(data.ExpiresAt){
		return "", utils.AppError{Message: "link max clicks reached.",Code: 429}
	}
	if data.Clicks >data.MaxClicks{
		return "", utils.AppError{Message: "link max clicks reached.",Code: 429}
	}
	if data.IsPaused {
		return "", utils.AppError{Message: "link is paused.",Code: 403}
	}
	err=r.RedirectRepo.AddClick(ctx,data.Id,ipAddress)

	
	return data.OriginalUrl,err
}