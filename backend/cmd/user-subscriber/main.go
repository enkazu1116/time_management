package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"time_management/backend/internal/domain/user/subscribers"
	"time_management/backend/internal/infrastrcture/db/connection"
	"time_management/backend/internal/infrastrcture/db/sqlc"
	kafkastore "time_management/backend/internal/infrastrcture/eventstore/kafka"
	"time_management/backend/internal/infrastrcture/repository"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := connection.DBConnect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// 接続パラメータの扱い方は後で整理する。当面は固定値。
	store := kafkastore.NewStore(
		[]string{"localhost:9092"},
		"time-management.user-events",
		"user-event-subscriber",
	)
	defer store.Close()

	repo := repository.NewUserRepository(sqlc.New(pool))
	subscriber := subscribers.NewUserEventSubscriber(store, repo)

	log.Println("user-subscriber: polling started")
	if err := subscriber.Run(ctx); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
