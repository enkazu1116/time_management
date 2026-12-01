package events

import "context"

// Store は各ドメインのイベントを格納・購読するポート。
// 初期は Polling 前提。共通 Envelope は後で必要になったら足す。
type Store interface {
	Append(ctx context.Context, payload []byte) error
	Subscribe(ctx context.Context, handler Handler) error
}

// Handler は Subscribe で1件ずつ渡される。
type Handler func(ctx context.Context, payload []byte) error
