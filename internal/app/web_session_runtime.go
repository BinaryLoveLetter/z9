package app

import (
	"context"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/types"
)

type webSessionRecommendationInfo struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Count        int32   `json:"count"`
	MessageCount int32   `json:"message_count"`
	CreatedAt    int64   `json:"created_at"`
	UpdatedAt    int64   `json:"updated_at"`
	Score        float64 `json:"score"`
	Reason       string  `json:"reason,omitempty"`
}

func (s *webServer) goalsForStatus() []commands.GoalInfo {
	if s == nil || s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.GoalList == nil {
		return nil
	}
	return s.app.CommandServices.GoalList()
}

func (s *webServer) getSession(id string) *webSession {
	if val, ok := s.sessions.Load(id); ok {
		ws, ok := val.(*webSession)
		if !ok {
			s.sessions.Delete(id)
			return s.getSession(id)
		}
		ws.mu.Lock()
		ws.lastAccessAt = time.Now()
		ws.mu.Unlock()
		return ws
	}
	ws := &webSession{permissionAllows: make(map[string]struct{}), lastAccessAt: time.Now()}
	if s.app != nil && s.app.DB != nil && id != "" {
		if messages, err := s.app.DB.GetMessages(id); err == nil {
			ws.messages = append([]types.Message(nil), messages...)
		}
	}
	// 使用 LoadOrStore 保证原子性，避免并发创建导致数据丢失
	if actual, loaded := s.sessions.LoadOrStore(id, ws); loaded {
		ws2, ok := actual.(*webSession)
		if !ok {
			s.sessions.Delete(id)
			return s.getSession(id)
		}
		ws2.mu.Lock()
		ws2.lastAccessAt = time.Now()
		ws2.mu.Unlock()
		return ws2
	}
	return ws
}

func (s *webServer) ensureWebSession(id string) (string, error) {
	if s.app == nil || s.app.DB == nil {
		if id == "" {
			id = "default"
		}
		s.getSession(id)
		return id, nil
	}

	if id == "" {
		workingDir, _ := s.configuredWorkingDir()
		sess, err := s.app.DB.CreateSessionInWorkingDir(nil, fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04")), "", workingDir)
		if err != nil {
			return "", err
		}
		s.getSession(sess.ID)
		return sess.ID, nil
	}

	if _, err := s.app.DB.GetSession(id); err == nil {
		s.getSession(id)
		return id, nil
	}

	workingDir, _ := s.configuredWorkingDir()
	sess, err := s.app.DB.CreateSessionInWorkingDir(nil, fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04")), "", workingDir)
	if err != nil {
		return "", err
	}
	s.getSession(sess.ID)
	return sess.ID, nil
}

const webSessionTTL = 30 * time.Minute

// startSessionCleanup 启动后台 goroutine 定期清理过期的内存 session。
// 仅在内存模式（无 DB）下有效，DB 模式由数据库管理 session 生命周期。
func (s *webServer) startSessionCleanup(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.cleanExpiredSessions()
			s.cleanStalePollRequests()
		case <-ctx.Done():
			return
		}
	}
}

func (s *webServer) cleanStalePollRequests() {
	now := time.Now()
	s.requests.Range(func(key, value any) bool {
		pr, ok := value.(*pollRequest)
		if !ok {
			s.requests.Delete(key)
			return true
		}
		pr.mu.Lock()
		isDone := pr.done.Load()
		stale := isDone && now.Sub(pr.lastPollAt) > 30*time.Minute
		pr.mu.Unlock()
		if stale {
			if pr.cancelFn != nil {
				pr.cancelFn()
			}
			s.requests.Delete(key)
		}
		return true
	})
}

func (s *webServer) cleanExpiredSessions() {
	now := time.Now()
	s.sessions.Range(func(key, value any) bool {
		ws, ok := value.(*webSession)
		if !ok {
			s.sessions.Delete(key)
			return true
		}
		ws.mu.Lock()
		expired := now.Sub(ws.lastAccessAt) > webSessionTTL
		ws.mu.Unlock()
		if expired {
			s.sessions.Delete(key)
		}
		return true
	})
}
