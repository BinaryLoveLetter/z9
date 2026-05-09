package tui

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/z9-ai/z9/internal/types"
)

type permissionResponse struct {
	decision types.PermissionDecision
}

type permissionRequest struct {
	ctx        context.Context
	data       types.PermissionRequestData
	sessionKey string
	response   chan permissionResponse
}

func (r *permissionRequest) respond(decision types.PermissionDecision) {
	if r == nil {
		return
	}
	select {
	case r.response <- permissionResponse{decision: decision}:
	default:
	}
}

type PermissionBroker struct {
	mu           sync.Mutex
	requestCh    chan *permissionRequest
	sessionAllow map[string]struct{}
	notify       func()
}

func NewPermissionBroker() *PermissionBroker {
	return &PermissionBroker{
		requestCh:    make(chan *permissionRequest, 8),
		sessionAllow: make(map[string]struct{}),
	}
}

func (b *PermissionBroker) SetNotify(fn func()) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.notify = fn
}

func (b *PermissionBroker) Requests() <-chan *permissionRequest {
	if b == nil {
		return nil
	}
	return b.requestCh
}

func (b *PermissionBroker) NextRequest() (*permissionRequest, bool) {
	if b == nil {
		return nil, false
	}
	for {
		select {
		case req := <-b.requestCh:
			if req == nil {
				return nil, false
			}
			if req.ctx != nil && req.ctx.Err() != nil {
				continue
			}
			return req, true
		default:
			return nil, false
		}
	}
}

func (b *PermissionBroker) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if b == nil {
		return deniedPermissionDecision("interactive permission approval is unavailable")
	}

	key := permissionRequestKey(data)
	b.mu.Lock()
	if _, ok := b.sessionAllow[key]; ok {
		b.mu.Unlock()
		return types.PermissionDecision{
			Behavior: "allow",
			Reason:   "allowed for session",
			Rule:     key,
		}
	}
	notify := b.notify
	b.mu.Unlock()

	req := &permissionRequest{
		ctx:        ctx,
		data:       data,
		sessionKey: key,
		response:   make(chan permissionResponse, 1),
	}

	select {
	case b.requestCh <- req:
	case <-ctx.Done():
		return deniedPermissionDecision("permission request canceled")
	}

	if notify != nil {
		notify()
	}

	select {
	case resp := <-req.response:
		return resp.decision
	case <-ctx.Done():
		return deniedPermissionDecision("permission request canceled")
	}
}

func (b *PermissionBroker) AllowSession(req *permissionRequest) {
	if b == nil || req == nil {
		return
	}
	b.mu.Lock()
	b.sessionAllow[req.sessionKey] = struct{}{}
	b.mu.Unlock()
	req.respond(types.PermissionDecision{
		Behavior: "allow",
		Reason:   "approved for session by user",
		Rule:     req.sessionKey,
	})
}

func deniedPermissionDecision(reason string) types.PermissionDecision {
	return types.PermissionDecision{
		Behavior: "deny",
		Reason:   reason,
	}
}

func permissionRequestKey(data types.PermissionRequestData) string {
	payload := map[string]any{
		"tool":  data.ToolName,
		"input": data.Input,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return data.ToolName
	}
	return string(raw)
}
