package middleware

import (
	"container/list"
	"net"
	"net/http"
	"sige/internal/api/presenter"
	"sige/internal/constants"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type LimiterEntry struct {
	IP       string
	Limiter  *rate.Limiter
	LastSeen time.Time
}

// IPRateLimiter gerencia limites de taxa por endereço IP com suporte a proxy confiável e eviction LRU.
type IPRateLimiter struct {
	mu             sync.Mutex
	limiters       map[string]*list.Element
	lru            *list.List
	maxEntries     int
	trustedProxies []string
	rate           rate.Limit
	burst          int
	ttl            time.Duration
	enabled        bool
	stopCleanup    chan struct{}
}

func NewIPRateLimiter(r rate.Limit, burst int, trustedProxies []string) *IPRateLimiter {
	return NewIPRateLimiterConfigurable(true, r, burst, trustedProxies)
}

func NewIPRateLimiterConfigurable(enabled bool, r rate.Limit, burst int, trustedProxies []string) *IPRateLimiter {
	limiter := &IPRateLimiter{
		limiters:       make(map[string]*list.Element),
		lru:            list.New(),
		maxEntries:     constants.DefaultRateLimitMaxEntries,
		trustedProxies: trustedProxies,
		rate:           r,
		burst:          burst,
		ttl:            5 * time.Minute,
		enabled:        enabled,
		stopCleanup:    make(chan struct{}),
	}
	go limiter.cleanupLoop(1 * time.Minute)
	return limiter
}

// WithMaxEntries define o teto máximo de IPs rastreados simultaneamente (<= 0 desativa o teto).
func (l *IPRateLimiter) WithMaxEntries(maxEntries int) *IPRateLimiter {
	l.mu.Lock()
	l.maxEntries = maxEntries
	if l.maxEntries > 0 {
		for l.lru.Len() > l.maxEntries {
			l.evictOldestLocked()
		}
	}
	l.mu.Unlock()
	return l
}

// Len retorna a quantidade atual de IPs rastreados pelo rate limiter.
func (l *IPRateLimiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.limiters)
}

func (l *IPRateLimiter) evictOldestLocked() {
	back := l.lru.Back()
	if back == nil {
		return
	}
	entry := back.Value.(*LimiterEntry)
	l.lru.Remove(back)
	delete(l.limiters, entry.IP)
}

func (l *IPRateLimiter) cleanupLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			l.mu.Lock()
			for elem := l.lru.Back(); elem != nil; {
				prev := elem.Prev()
				entry := elem.Value.(*LimiterEntry)
				if time.Since(entry.LastSeen) <= l.ttl {
					break
				}
				l.lru.Remove(elem)
				delete(l.limiters, entry.IP)
				elem = prev
			}
			l.mu.Unlock()
		case <-l.stopCleanup:
			return
		}
	}
}

func (l *IPRateLimiter) Close() {
	select {
	case <-l.stopCleanup:
	default:
		close(l.stopCleanup)
	}
}

func (l *IPRateLimiter) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !l.enabled || l.burst <= 0 || l.rate <= 0 {
				next.ServeHTTP(w, r)
				return
			}
			ip := l.extractIP(r)
			l.mu.Lock()
			now := time.Now()
			var entry *LimiterEntry
			if elem, exists := l.limiters[ip]; exists {
				l.lru.MoveToFront(elem)
				entry = elem.Value.(*LimiterEntry)
				entry.LastSeen = now
			} else {
				if l.maxEntries > 0 {
					for l.lru.Len() >= l.maxEntries {
						l.evictOldestLocked()
					}
				}
				entry = &LimiterEntry{
					IP:       ip,
					Limiter:  rate.NewLimiter(l.rate, l.burst),
					LastSeen: now,
				}
				l.limiters[ip] = l.lru.PushFront(entry)
			}
			allowed := entry.Limiter.Allow()
			l.mu.Unlock()

			if !allowed {
				presenter.RenderError(w, http.StatusTooManyRequests, "TOO_MANY_REQUESTS", "Rate limit exceeded: too many requests per second", nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (l *IPRateLimiter) extractIP(r *http.Request) string {
	remoteIP, _, _ := net.SplitHostPort(r.RemoteAddr)
	if remoteIP == "" {
		remoteIP = r.RemoteAddr
	}
	for _, proxy := range l.trustedProxies {
		if remoteIP == strings.TrimSpace(proxy) {
			if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
				return realIP
			}
		}
	}
	return remoteIP
}
