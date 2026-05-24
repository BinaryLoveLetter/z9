package app

import _ "embed"

//go:embed chat_page_fallback.html
var embeddedChatPageFallback string

var chatPage = embeddedChatPageFallback
