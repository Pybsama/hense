package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
	"app/reader"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"log"
	"os"
)

func main() {
	if len(os.Args) == 5 && os.Args[1] == "local-share" && os.Getenv("APP_ENV") == "local" {
		conn, e := db.Open(db.Config{URL: os.Getenv("DATABASE_URL")}, postgres.Driver)
		if e != nil {
			log.Fatal("Database unavailable")
		}
		defer conn.Close()
		if e = reader.LocalShare(conn.Context(context.Background()), os.Args[2], os.Args[3], os.Args[4]); e != nil {
			log.Fatal(e)
		}
		return
	}
	laravel.Run(bootstrap.Options())
}
