package plugin

import (
	"context"
	"log"
	"sync"
	"time"

	"inline_suggest/internal/editor"
	"inline_suggest/internal/llm"

	"github.com/neovim/go-client/nvim"
)

type Handler struct {
	nvim       *nvim.Nvim
	NsID       int
	LlmClient  llm.Client
	mu         sync.Mutex
	cancelFunc context.CancelFunc
	nsOnce     sync.Once
}

// NewHandler はハンドラを生成する。
// v.Call は Serve() 前に呼ぶとデッドロックするため、ここでは呼ばない。
func NewHandler(v *nvim.Nvim, client llm.Client) *Handler {
	return &Handler{
		nvim:      v,
		LlmClient: client,
	}
}

// ensureNamespace は初回呼び出し時にのみ namespace を作成する。
// Serve() 実行後のハンドラ内から呼ばれるため、v.Call が安全に使える。
func (h *Handler) ensureNamespace() {
	h.nsOnce.Do(func() {
		if err := h.nvim.Call("nvim_create_namespace", &h.NsID, "inline_suggest"); err != nil {
			log.Printf("❌ Failed to create namespace: %v", err)
		} else {
			log.Printf("✅ Namespace 'inline_suggest' created: ID=%d", h.NsID)
		}
	})
}

func (h *Handler) OnTextChanged(args ...interface{}) {
	log.Println("📝 Ping received: User is typing...")

	h.ensureNamespace()

	prefix, suffix, row, col, err := editor.GetCursorContext(h.nvim)
	if err != nil {
		log.Printf("❌ GetCursorContext error: %v", err)
		return
	}

	// 既存のリクエストがあればキャンセル（Debounce）
	h.mu.Lock()
	if h.cancelFunc != nil {
		h.cancelFunc()
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.cancelFunc = cancel
	h.mu.Unlock()

	go func(ctx context.Context) {
		// タイピングが止まるまで250ms待機
		select {
		case <-time.After(250 * time.Millisecond):
		case <-ctx.Done():
			return // キャンセルされたら終了
		}

		log.Println("🚀 Requesting AI completion...")
		content, err := h.LlmClient.Complete(ctx, prefix, suffix)
		if err != nil {
			log.Printf("❌ AI Error: %v\n", err)
			return
		}

		// リクエストが生き残っていれば描画
		if ctx.Err() == nil {
			// 描画直前にカーソル位置を再取得し、移動していたらスキップ
			_, _, currentRow, currentCol, err := editor.GetCursorContext(h.nvim)
			if err != nil {
				log.Printf("❌ GetCursorContext (re-fetch) error: %v", err)
				return
			}
			if currentRow != row || currentCol != col {
				log.Println("⏭️ Cursor moved, skipping ghost text")
				return
			}
			if err := editor.DrawGhostText(h.nvim, h.NsID, currentRow, currentCol, content); err != nil {
				log.Printf("❌ DrawGhostText error: %v", err)
			} else {
				log.Println("✅ Ghost text drawn!")
			}
		}
	}(ctx)
}
