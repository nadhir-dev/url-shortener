package usecase

import (
	"context"
	"math/rand"
	"time"

	"github.com/nadhir-dev/url-shortener/internal/domain"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)


type LinkUsecaseIml struct{
	LinkRepo domain.LinkRepo
}

func (l *LinkUsecaseIml) GetUserLinks(ctx context.Context, userId uint32, limit uint16, page uint16)([]domain.Link,error){
	offset:= (page-1)*(limit)
	links, err:=l.LinkRepo.GetMany(ctx,userId,limit,offset);

	if err!=nil{
		return nil,err
	}

	return links,nil
}
func (l *LinkUsecaseIml) Get(ctx context.Context, userId uint32, linkId uint32)(*domain.Link,error){

	link,err := l.LinkRepo.GetOne(ctx,userId,linkId)
	if err!=nil{
		return nil,err
	}
	if  !link.Isactive{
		return nil, utils.AppError{Message: "no links matching this id.",Code: 404}
	}
	if  link.Visibility =="private" && userId!= link.Userid{
		return nil, utils.AppError{Message: "no links matching this id.",Code: 404}
	}
	
	return link,nil
}
func (l *LinkUsecaseIml) Create(ctx context.Context, userId uint32, data *domain.LinkInsertion)(*domain.Link,error){
	
	visibility:=utils.GetDefault(data.Visibility,domain.Public)
	signature:=utils.GetDefault(data.Signature,randomID(8))
	expiresAt:=utils.GetDefault(data.ExpiresAt,time.Now().AddDate(1,0,0))
	
	link,err:=l.LinkRepo.Create(ctx,userId,&domain.LinkInsertion{
		Title: data.Title,
		Description: data.Description,
		OriginalUrl: data.OriginalUrl,
		Signature: signature,
		Visibility: visibility,
		ExpiresAt: expiresAt,
	})

	if err !=nil{
		return nil,err
	}

	return link,nil

}
func (l *LinkUsecaseIml) Update(ctx context.Context, userId uint32, linkId uint32, updates *domain.LinkUpdates)(*domain.Link,error){
	if updates.Description==nil&& updates.ExpiresAt==nil&& updates.Signature==nil&&updates.Title==nil&&updates.Visibility==nil{
		return nil,utils.AppError{Message: "nothing to update.",Code: 400}
	}
	link,err:=l.LinkRepo.Update(ctx,userId,linkId,updates)
	if err !=nil{
		return nil,err
	}

	return link,nil
}
func (l *LinkUsecaseIml) PauseLink(ctx context.Context, userId uint32, linkId uint32)(*domain.Link,error){
		link,err:=l.LinkRepo.Pause(ctx,userId,linkId)

	if err !=nil{
		return nil,err
	}

	return link,nil
}
func (l *LinkUsecaseIml) ResumeLink(ctx context.Context, userId uint32, linkId uint32)(*domain.Link,error){
		link,err:=l.LinkRepo.Resume(ctx,userId,linkId)

	if err !=nil{
		return nil,err
	}

	return link,nil
}
func (l *LinkUsecaseIml) Delete(ctx context.Context, userId uint32, linkId uint32)(error){
		err:=l.LinkRepo.Delete(ctx,userId,linkId)

	return err
}




const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomID(n int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	b := make([]byte, n)
	for i := range b {
		b[i] = charset[r.Intn(len(charset))]
	}

	return string(b)
}