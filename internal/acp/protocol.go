package acp

import "encoding/json"

const (
	ProtocolVersion = 1

	MethodInitialize               = "initialize"
	MethodSessionCancel            = "session/cancel"
	MethodSessionList              = "session/list"
	MethodSessionLoad              = "session/load"
	MethodSessionNew               = "session/new"
	MethodSessionPrompt            = "session/prompt"
	MethodSessionRequestPermission = "session/request_permission"
	MethodSessionResume            = "session/resume"
	MethodSessionUpdate            = "session/update"

	ErrorParseError     = -32700
	ErrorInvalidRequest = -32600
	ErrorMethodNotFound = -32601
	ErrorInvalidParams  = -32602
	ErrorInternalError  = -32603
)

const maxMessageBytes = 1024 * 1024

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *ResponseError  `json:"error,omitempty"`
}

type ResponseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *ResponseError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

type Notification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type InitializeResult struct {
	ProtocolVersion   int               `json:"protocolVersion"`
	AgentCapabilities AgentCapabilities `json:"agentCapabilities"`
	AgentInfo         AgentInfo         `json:"agentInfo"`
	AuthMethods       []string          `json:"authMethods"`
}

type AgentCapabilities struct {
	LoadSession         bool                               `json:"loadSession"`
	PromptCapabilities  PromptCapabilities                 `json:"promptCapabilities"`
	MCPCapabilities     MCPCapabilities                    `json:"mcpCapabilities"`
	SessionCapabilities map[string]SessionListCapabilities `json:"sessionCapabilities"`
	Meta                map[string]LocalACPMode            `json:"_meta"`
}

type PromptCapabilities struct {
	Image           bool `json:"image"`
	Audio           bool `json:"audio"`
	EmbeddedContext bool `json:"embeddedContext"`
}

type MCPCapabilities struct {
	HTTP bool `json:"http"`
	SSE  bool `json:"sse"`
}

type SessionListCapabilities struct{}

type LocalACPMode struct {
	Mode                                             string `json:"mode"`
	SessionLoadResumeReadinessMode                   string `json:"sessionLoadResumeReadinessMode,omitempty"`
	RemoteTransportReadinessMode                     string `json:"remoteTransportReadinessMode,omitempty"`
	RemoteAuthPolicyMode                             string `json:"remoteAuthPolicyMode,omitempty"`
	RemoteAuthWireMode                               string `json:"remoteAuthWireMode,omitempty"`
	RemoteTransportStreamRoutingMode                 string `json:"remoteTransportStreamRoutingMode,omitempty"`
	RemoteTransportEndpointPublicationMode           string `json:"remoteTransportEndpointPublicationMode,omitempty"`
	CompliantAgent                                   bool   `json:"compliantAgent"`
	RemoteWrite                                      bool   `json:"remoteWrite"`
	DestructiveRestore                               bool   `json:"destructiveRestore"`
	RemoteTransportReady                             bool   `json:"remoteTransportReady"`
	RemoteTransportSkeleton                          bool   `json:"remoteTransportSkeleton"`
	RemoteTransportEnabled                           bool   `json:"remoteTransportEnabled"`
	RemoteTransportAllowed                           bool   `json:"remoteTransportAllowed"`
	HTTPTransportEnabled                             bool   `json:"httpTransportEnabled"`
	WebSocketTransportEnabled                        bool   `json:"webSocketTransportEnabled"`
	RemoteAuthConfigured                             bool   `json:"remoteAuthConfigured"`
	RemoteNoUploadPolicyReady                        bool   `json:"remoteNoUploadPolicyReady"`
	RemoteMethodAllowlistReady                       bool   `json:"remoteMethodAllowlistReady"`
	RemoteMetaCapabilityBoundary                     bool   `json:"remoteMetaCapabilityBoundary"`
	RemoteEndpointPublished                          bool   `json:"remoteEndpointPublished"`
	RemoteTransportEndpointPublicationReady          bool   `json:"remoteTransportEndpointPublicationReady"`
	RemoteTransportEndpointPublicationSkeleton       bool   `json:"remoteTransportEndpointPublicationSkeleton"`
	RemoteTransportEndpointPublicationAllowed        bool   `json:"remoteTransportEndpointPublicationAllowed"`
	RemoteTransportEndpointPublicationMethodCallable bool   `json:"remoteTransportEndpointPublicationMethodCallable"`
	RemoteEndpointPublicationSwitchReady             bool   `json:"remoteEndpointPublicationSwitchReady"`
	RemoteEndpointIdentityBoundary                   bool   `json:"remoteEndpointIdentityBoundary"`
	RemoteEndpointLoopbackBoundary                   bool   `json:"remoteEndpointLoopbackBoundary"`
	RemoteEndpointTLSBoundary                        bool   `json:"remoteEndpointTlsBoundary"`
	RemoteEndpointListenAddressBoundary              bool   `json:"remoteEndpointListenAddressBoundary"`
	RemoteEndpointAuthBoundary                       bool   `json:"remoteEndpointAuthBoundary"`
	RemoteEndpointStreamRoutingBoundary              bool   `json:"remoteEndpointStreamRoutingBoundary"`
	RemoteEndpointMethodAllowlistBoundary            bool   `json:"remoteEndpointMethodAllowlistBoundary"`
	RemoteEndpointNoUploadBoundary                   bool   `json:"remoteEndpointNoUploadBoundary"`
	RemoteEndpointAuditSummaryBoundary               bool   `json:"remoteEndpointAuditSummaryBoundary"`
	PublishesRemoteEndpoint                          bool   `json:"publishesRemoteEndpoint"`
	BindsNetworkAddress                              bool   `json:"bindsNetworkAddress"`
	StartsHTTPServer                                 bool   `json:"startsHttpServer"`
	StartsWebSocketServer                            bool   `json:"startsWebSocketServer"`
	RemoteAuthPolicyReady                            bool   `json:"remoteAuthPolicyReady"`
	RemoteAuthPolicySkeleton                         bool   `json:"remoteAuthPolicySkeleton"`
	RemoteAuthPolicyAllowed                          bool   `json:"remoteAuthPolicyAllowed"`
	RemoteAuthPolicyMethodCallable                   bool   `json:"remoteAuthPolicyMethodCallable"`
	RemoteAuthMethodDeclared                         bool   `json:"remoteAuthMethodDeclared"`
	RemoteInitializeAuthBoundary                     bool   `json:"remoteInitializeAuthBoundary"`
	RemoteConnectionTokenBoundary                    bool   `json:"remoteConnectionTokenBoundary"`
	RemoteCookiePolicyReady                          bool   `json:"remoteCookiePolicyReady"`
	RemoteSessionHeaderBoundary                      bool   `json:"remoteSessionHeaderBoundary"`
	RemoteMethodAllowlistEnforced                    bool   `json:"remoteMethodAllowlistEnforced"`
	RemoteAuthWireReady                              bool   `json:"remoteAuthWireReady"`
	RemoteAuthWireSkeleton                           bool   `json:"remoteAuthWireSkeleton"`
	RemoteAuthWireAllowed                            bool   `json:"remoteAuthWireAllowed"`
	RemoteAuthWireMethodCallable                     bool   `json:"remoteAuthWireMethodCallable"`
	RemoteAuthMethodsDeclared                        bool   `json:"remoteAuthMethodsDeclared"`
	RemoteAuthMethodIDBoundary                       bool   `json:"remoteAuthMethodIdBoundary"`
	RemoteAuthChallengeIDBoundary                    bool   `json:"remoteAuthChallengeIdBoundary"`
	RemoteAuthResponseIDBoundary                     bool   `json:"remoteAuthResponseIdBoundary"`
	RemoteAuthConnectionScope                        bool   `json:"remoteAuthConnectionScope"`
	RemoteAuthSessionScope                           bool   `json:"remoteAuthSessionScope"`
	RemoteAuthErrorClassMapping                      bool   `json:"remoteAuthErrorClassMapping"`
	RemoteAuthWireRedactionBoundary                  bool   `json:"remoteAuthWireRedactionBoundary"`
	RemoteAuthWireNoStorePolicy                      bool   `json:"remoteAuthWireNoStorePolicy"`
	DispatchesRemoteAuthChallenge                    bool   `json:"dispatchesRemoteAuthChallenge"`
	WaitsForRemoteAuthResponse                       bool   `json:"waitsForRemoteAuthResponse"`
	AcceptsRemoteAuthResponse                        bool   `json:"acceptsRemoteAuthResponse"`
	RemoteTransportStreamRoutingReady                bool   `json:"remoteTransportStreamRoutingReady"`
	RemoteTransportStreamRoutingSkeleton             bool   `json:"remoteTransportStreamRoutingSkeleton"`
	RemoteTransportStreamRoutingAllowed              bool   `json:"remoteTransportStreamRoutingAllowed"`
	RemoteTransportStreamRoutingMethodCallable       bool   `json:"remoteTransportStreamRoutingMethodCallable"`
	RemoteConnectionStreamBoundary                   bool   `json:"remoteConnectionStreamBoundary"`
	RemoteSessionStreamBoundary                      bool   `json:"remoteSessionStreamBoundary"`
	RemoteConnectionIDHeaderBoundary                 bool   `json:"remoteConnectionIdHeaderBoundary"`
	RemoteSessionIDHeaderBoundary                    bool   `json:"remoteSessionIdHeaderBoundary"`
	RemotePOSTAcceptedRouting                        bool   `json:"remotePostAcceptedRouting"`
	RemoteInitializeResponseRouting                  bool   `json:"remoteInitializeResponseRouting"`
	RemoteSSEAcceptBoundary                          bool   `json:"remoteSseAcceptBoundary"`
	RemoteHTTP2MultiplexBoundary                     bool   `json:"remoteHttp2MultiplexBoundary"`
	RemoteReconnectBoundary                          bool   `json:"remoteReconnectBoundary"`
	RemoteNoReplayPolicy                             bool   `json:"remoteNoReplayPolicy"`
	RemoteStreamCloseBoundary                        bool   `json:"remoteStreamCloseBoundary"`
	OpensConnectionStream                            bool   `json:"opensConnectionStream"`
	OpensSessionStream                               bool   `json:"opensSessionStream"`
	ReplaysStreamMessages                            bool   `json:"replaysStreamMessages"`
	OpensNetworkListener                             bool   `json:"opensNetworkListener"`
	AcceptsRemoteClient                              bool   `json:"acceptsRemoteClient"`
	StoresRemoteAuthChallenge                        bool   `json:"storesRemoteAuthChallenge"`
	StoresRemoteAuthResponse                         bool   `json:"storesRemoteAuthResponse"`
	StoresRemoteStreamPayload                        bool   `json:"storesRemoteStreamPayload"`
	StoresRemoteAuthPayload                          bool   `json:"storesRemoteAuthPayload"`
	StoresRemoteTransportPayload                     bool   `json:"storesRemoteTransportPayload"`
	StoresConnectionToken                            bool   `json:"storesConnectionToken"`
	StoresAuthenticationSecret                       bool   `json:"storesAuthenticationSecret"`
	LoadSessionCapabilityReady                       bool   `json:"loadSessionCapabilityReady"`
	ResumeSessionCapabilityReady                     bool   `json:"resumeSessionCapabilityReady"`
	SessionLoadCapabilityDeclared                    bool   `json:"sessionLoadCapabilityDeclared"`
	SessionResumeCapabilityDeclared                  bool   `json:"sessionResumeCapabilityDeclared"`
	SessionLoadMethodCallable                        bool   `json:"sessionLoadMethodCallable"`
	SessionResumeMethodCallable                      bool   `json:"sessionResumeMethodCallable"`
	SessionLoadReplaysConversation                   bool   `json:"sessionLoadReplaysConversation"`
	SessionResumeSkipsHistoryReplay                  bool   `json:"sessionResumeSkipsHistoryReplay"`
	ConnectsMCPServers                               bool   `json:"connectsMcpServers"`
	ReadsDatabase                                    bool   `json:"readsDatabase"`
	RestoresRemoteState                              bool   `json:"restoresRemoteState"`
	ExecutesPrompt                                   bool   `json:"executesPrompt"`
	ExecutesTools                                    bool   `json:"executesTools"`
	WritesFiles                                      bool   `json:"writesFiles"`
	StoresPromptContent                              bool   `json:"storesPromptContent"`
	StoresMessageBody                                bool   `json:"storesMessageBody"`
	StoresEventData                                  bool   `json:"storesEventData"`
	StoresDiffContent                                bool   `json:"storesDiffContent"`
	StoresFileContent                                bool   `json:"storesFileContent"`
	StoresAuditInput                                 bool   `json:"storesAuditInput"`
}

type AgentInfo struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Version string `json:"version"`
}
