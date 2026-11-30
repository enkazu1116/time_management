package events

import (
	"context"
)

// Store はイベントの追記と購読を行うポート。
type Store interface {
	Append(ctx context.Context, events ...Envelope) error
	Subscribe(ctx context.Context, groupID string, handler Handler) error
}

type Handler func(ctx context.Context, event Envelope) error
