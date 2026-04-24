package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// URL 存储结构
type URL struct {
	OriginalURL   string    `json:"original_url"`
	ShortCode    string    `json:"short_code"`
	CreatedAt    time.Time `json:"created_at"`
	AccessCount  int       `json:"access_count"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// URL缩短器 
type URLShortener struct {
	storage map[string]*URL
	mu      sync.RWMutex
	baseURL string
}

// NewShortener 创建新的URL缩短器
func NewShortener(baseURL string) *URLShortener {
	return &URLShortener{
		storage: make(map[string]*URL),
		baseURL: baseURL,
	}
}

// 生成短链接码 - 使用 Base62 + SHA256
func generateShortCode(url string) string {
	hash := sha256.Sum([]byte(url + time.Now().String()))
	return hex.EncodeToString(hash[:])[0:6]
}

// Base62 编码实现
const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func base62Encode(num int64) string {
	if num == 0 {
		return string(base62Chars[0])
	}
	
	var result string
	for num > 0 {
		result = string(base62Chars[num%62]) + result
		num /= 62
	}
	return result
}

// 生成唯一短码
func (s *URLShortener) generateUniqueCode() string {
	// 使用时间戳作为基数生成短码
	timestamp := time.Now().UnixNano() / int64(time.Millisecond)
	return base62Encode(timestamp)
}

// 创建短链接  
func (s *URLShortener) CreateShortURL(original string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 生成唯一短码
	shortCode := s.generateUniqueCode()
	
	// 创建URL记录
	url := &URL{
		OriginalURL: original,
		ShortCode:  shortCode,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(7 * 24 * time.Hour), // 7天有效期
	}
	
	s.storage[shortCode] = url
	return s.baseURL + shortCode
}

// 获取原链接
func (s *URLShortener) GetOriginalURL(shortCode string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if url, exists := s.storage[shortCode]; exists {
		// 检查是否过期
		if time.Now().After(url.ExpiresAt) {
			return "", false
		}
		
		// 原子更新访问次数（简化处理）
		url.AccessCount++
		return url.OriginalURL, true
	}
	return "", false
}

// 获取统计信息
func (s *URLShortener) GetStats(shortCode string) (*URL, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if url, exists := s.storage[shortCode]; exists {
		return url, true  
	}
	return nil, false
}

// 获取所有URL列表
func (s *URLShortener) ListURLs() []URL {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var urls []URL
	for _, url := range s.storage {
		urls = append(urls, *url)
	}
	return urls
}

// HTTP处理函数
func (s *URLShortener) handleShorten(w http.ResponseWriter, r *http.Request) {
	original := r.URL.Query().Get("url")
	if original == "" {
		http.Error(w, "需要提供URL参数", http.StatusBadRequest)
		return
	}
	
	shortURL := s.CreateShortURL(original)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"short_url":"%s","original_url":"%s"}`, shortURL, original)
}

func (s *URLShortener) handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[1:] // 去除开头的 "/"
	
	original, exists := s.GetOriginalURL(shortCode)
	if !exists {
		http.Error(w, "短链接不存在或已过期", http.StatusNotFound)
		return
	}
	
	http.Redirect(w, r, original, http.StatusFound)
}

func (s *URLShortener) handleStats(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Query().Get("code")
	if shortCode == "" {
		http.Error(w, "需要提供短码参数", http.StatusBadRequest)
		return
	}
	
	stats, exists := s.GetStats(shortCode)
	if !exists {
		http.Error(w, "短链接不存在", http.StatusNotFound)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	response := fmt.Sprintf(`{
		"short_code": "%s",
		"original_url": "%s", 
		"created_at": "%s",
		"access_count": %d,
		"expires_at": "%s"
	}`, 
		stats.ShortCode, stats.OriginalURL, 
		stats.CreatedAt.Format("2006-01-02 15:04:05"), 
		stats.AccessCount,
		stats.ExpiresAt.Format("2006-01-02 15:04:05"))
	
	w.Write([]byte(response))
}

func (s *URLShortener) handleList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	urls := s.ListURLs()
	
	fmt.Fprintf(w, "[\n")
	for i, url := range urls {
		if i > 0 {
			fmt.Fprintf(w, ",\n")
		}
		fmt.Fprintf(w, "\t{\"short_code\":\"%s\", \"original_url\":\"%s\", \"access_count\":%d}",
			url.ShortCode, url.OriginalURL, url.AccessCount)
	}
	fmt.Fprintf(w, "\n]")
}

// 启动HTTP服务器
func main() {
	shortener := NewShortener("http://localhost:8080/")
	
	// 路由设置
	http.HandleFunc("/api/shorten", shortener.handleShorten)
	http.HandleFunc("/api/stats", shortener.handleStats)
	http.HandleFunc("/api/list", shortener.handleList)
	http.HandleFunc("/", shortener.handleRedirect)
	
	fmt.Println("🔗 URL 缩短器启动地址: http://localhost:8080")
	fmt.Println("📖 API 说明：")
	fmt.Println("  GET  /api/shorten?url=ORIGINAL_URL - 创建短链接")
	fmt.Println("  GET  /SHORT_CODE - 跳转到原链接")
	fmt.Println("  GET  /api/stats?code=SHORT_CODE - 获取统计信息")
	fmt.Println("  GET  /api/list - 列出所有短链接")
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}