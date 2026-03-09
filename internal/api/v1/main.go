package main

import (
	"context"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	sqlc "github.com/nadhir-dev/url-shortener/db/sqlc"

	"github.com/nadhir-dev/url-shortener/internal/api"
	"github.com/nadhir-dev/url-shortener/internal/middlewares"
	"github.com/nadhir-dev/url-shortener/internal/utils"
)	

func main(){
	

	ctx :=context.Background()
	pool,err:=pgxpool.New(ctx,os.Getenv("DB_URL"))

	if err!=nil{
		log.Fatal(err)
	}
	if err:=pool.Ping(ctx);err!=nil{
		log.Fatal(err)
	}

	defer pool.Close();

	queries:=sqlc.New(pool);

	app:=fiber.New(fiber.Config{
		ProxyHeader: fiber.HeaderXForwardedFor,
		ErrorHandler: utils.GlobalErrorHandler,
	})


	app.Use(middlewares.Recover)       
	app.Use(middlewares.Cors)          
	app.Use(middlewares.Helmet)        
	app.Use(middlewares.Logger)        
	app.Use(middlewares.RateLimiter)   
	app.Use(middlewares.Compression)   


	api.DefineRoutes(app,queries)
	
	app.Listen(os.Getenv("PORT"))
}


// using sqlc 
// 1) add yaml file (emit_pointers_for_null_types to user  pointer instead of pgtext{})
// 2) add sql files
// 3) sqlc generate 

// using migrate
// 1) create sql files (up,down), you do this automatically using migrate create -dir db/migrations -ext sql -seq name
// 2) migrate -path db/migrations -database url up/down 
// notice that if you don't use the -seq flag, you must use force timestamp/version here first then run migrate up
// migrate -path db/migrations -database "url" force 0 to start fresh
// migrate -path db/migrations -database "url" drop to drop the entire database schema


// architecture
// infastructure/repository <-- modifying and fine-tuning db queries by sqlc
// delivery <-- route handlers, http & gRPc layer
// domain <-- types: interfaces & structs, pure doesn't depend on db or so
// api <-- starting the server and connecting to db
// repository:interface <-- 
// usecase <-- acts as services, here is where we have validation etc
// flow	                            
// request -> delivery -> usecase -> infastructure/repository
//								 

//   
//   