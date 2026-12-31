package main

import (
	"booking-lapangan/handler"
	"booking-lapangan/repository"
	"booking-lapangan/service"
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	dsn := "postgres://app:secret@localhost:5433/booking"

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(ctx);
	err != nil {
		log.Fatal("database tidak bisa dihubungi: ", err)
	}

	repo := repository.New(db)
	svc := service.New(repo)
	h := handler.New(svc)

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", h.Routes()))
}