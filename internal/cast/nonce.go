package cast

import "sync"

type NonceBook struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewNonceBook() *NonceBook {
	return &NonceBook{seen: make(map[string]struct{})}
}

func (b *NonceBook) CheckAndRemember(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if token == "" {
		return false
	}
	if _, ok := b.seen[token]; ok {
		return false
	}
	// 首见落账：只 Check 不 Remember 会让重放的同一 strand_token 再次过闸。
	b.seen[token] = struct{}{}
	return true
}
