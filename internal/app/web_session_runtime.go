package app

import (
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
		return val.(*webSession)
	}
	ws := &webSession{permissionAllows: make(map[string]struct{})}
	if s.app != nil && s.app.DB != nil && id != "" {
		if messages, err := s.app.DB.GetMessages(id); err == nil {
			ws.messages = append([]types.Message(nil), messages...)
		}
	}
	// 使用 LoadOrStore 保证原子性，避免并发创建导致数据丢失
	if actual, loaded := s.sessions.LoadOrStore(id, ws); loaded {
		return actual.(*webSession)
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
		sess, err := s.app.DB.CreateSession(nil, fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04")), "")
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

	sess, err := s.app.DB.CreateSession(nil, fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04")), "")
	if err != nil {
		return "", err
	}
	s.getSession(sess.ID)
	return sess.ID, nil
}
