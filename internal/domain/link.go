package domain

import (
	"context"
	"time"
)

type Visibility string

const (
	Public Visibility = "public"
	Private Visibility = "private"
)

type LinkInsertion struct{
	Title string `json:"title" validate:"required,min=1,max=1024"`
	Description string `json:"description" validate:"omitempty,min=1"`
	OriginalUrl string `json:"original_url" validate:"required,url"`
	Signature string `json:"signature" validate:"omitempty,min=1"`
	Visibility Visibility `json:"visibility" validate:"omitempty,oneof=public private"`
	ExpiresAt time.Time `json:"expires_at" validate:"omitempty"`
}

type Link struct{
	Id uint32
	Userid uint32
	Title string
	Description string
	OriginalUrl string
	Signature string 
	Visibility Visibility
	Isactive bool
	Clicks uint64
	Expiresat time.Time
	Createdat time.Time
	Updatedat time.Time
}

type LinkUpdates struct{
	Title       *string `json:"title" validate:"omitempty,min=1,max=1024"`
	Description *string `json:"description" validate:"omitempty,min=1"`
	Signature *string `json:"signature" validate:"omitempty,min=1"`
	Visibility *Visibility `json:"visibility" validate:"omitempty,oneof=public private"`
	ExpiresAt *time.Time `json:"expires_at" validate:"omitempty"`
}

type LinkRepo interface {
	GetMany(ctx context.Context, userId uint32, limit uint16, offset uint16)([]Link,error)
	GetOne(ctx context.Context,userId uint32, linkId uint32)(*Link,error)
	Create(ctx context.Context, userId uint32, link *LinkInsertion)(*Link,error)
	Update(ctx context.Context, userId uint32, linkId uint32, updates *LinkUpdates)(*Link,error)
	Delete(ctx context.Context, userId uint32, linkId uint32)(error)
	Pause(ctx context.Context, userId uint32, linkId uint32)(*Link,error)
	Resume(ctx context.Context, userId uint32, linkId uint32)(*Link,error)
}

type LinkUsecase interface {
	GetUserLinks(ctx context.Context, userId uint32, limit uint16, page uint16)([]Link,error)
	Get(ctx context.Context, userId uint32, linkId uint32)(*Link,error)
	Create(ctx context.Context, userId uint32, link *LinkInsertion)(*Link,error)
	Update(ctx context.Context, userId uint32, linkId uint32, updates *LinkUpdates)(*Link,error)
	Delete(ctx context.Context, userId uint32, linkId uint32)(error)
	PauseLink(ctx context.Context, userId uint32, linkId uint32)(*Link,error)
	ResumeLink(ctx context.Context, userId uint32, linkId uint32)(*Link,error)
}
