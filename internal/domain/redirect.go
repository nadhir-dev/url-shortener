package domain

import (
	"context"
	"time"
)

type RedirectRepo interface{
	GetLink(ctx context.Context, signature string)(*LinkInfo,error)
	GetLinkById(ctx context.Context, linkId uint32)(*LinkInfo,error)
	AddClick(ctx context.Context, linkId uint32, ipAddress string)error
}

type RedirectUsecase interface{
	CheckLink(ctx context.Context, userId uint32, signature string,ipAddress string)(string,error)
	CheckRedirectionLink(ctx context.Context, userId uint32, linkId uint32,ipAddress string)(string,error)
}
type LinkInfo struct{
	Id uint32
	UserId uint32
	Signature string
	OriginalUrl string
	IsPaused bool
	Visibility Visibility
	ExpiresAt time.Time
	Clicks uint32
	Plan Plan
	MaxClicks uint32
}

type ClickData struct{
	LinkId uint32
	IpAddress string
	ClickedAt time.Time
}
