package subscribers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	sharedevents "time_management/backend/internal/domain/shared/events"
	userevents "time_management/backend/internal/domain/user/events"
	"time_management/backend/internal/domain/user/interfaces"
	User "time_management/backend/internal/domain/user/model"
	valueobjects "time_management/backend/internal/domain/user/model/valueObjects"
	"time_management/backend/internal/infrastrcture/jst"
)

// UserEventSubscriber はユーザーイベントを Polling 購読し、ユーザーを作成する。
type UserEventSubscriber struct {
	store          sharedevents.Store
	userRepository interfaces.UserRepository
}

func NewUserEventSubscriber(store sharedevents.Store, repo interfaces.UserRepository) *UserEventSubscriber {
	return &UserEventSubscriber{
		store:          store,
		userRepository: repo,
	}
}

func (s *UserEventSubscriber) Run(ctx context.Context) error {
	return s.store.Subscribe(ctx, s.handle)
}

func (s *UserEventSubscriber) handle(ctx context.Context, payload []byte) error {
	var event userevents.UserCreated
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("user subscriber: unmarshal: %w", err)
	}

	now := jst.Now()
	user := User.NewUser(
		event.UserID,
		valueobjects.NewUserName(event.FirstName, event.LastName),
		valueobjects.NewPassword(event.Password),
		valueobjects.NewEmailAddress(event.Email),
		now,
		now,
		time.Time{},
	)

	if err := s.userRepository.CreateUser(ctx, user); err != nil {
		return fmt.Errorf("user subscriber: create user: %w", err)
	}

	log.Printf("user subscriber: created user %s", event.UserID)
	return nil
}
