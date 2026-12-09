//=============================================================================
//===
//=== Copyright (C) 2026-present Andrea Carboni
//===
//=== This source code is licensed under the Elastic License 2.0 (ELv2) available at:
//=== https://github.com/algotiqa/docs/blob/main/LICENSE.md
//=== By using this file, you agree to the terms and conditions of that license.
//=============================================================================

package ws

import (
	"sync"
)

//=============================================================================
//===
//=== WebSocket hub
//===
//=============================================================================

type Hub struct {
	mutex   sync.RWMutex
	clients map[string]map[*Client]struct{}
}

//=============================================================================

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*Client]struct{}),
	}
}

//=============================================================================

func (h *Hub) Send(username string, message any) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	for c := range h.clients[username] {
		_=c.Send(message)
	}
}

//=============================================================================
//===
//=== Private methods
//===
//=============================================================================

func (h *Hub) register(c *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	clients, ok := h.clients[c.username]
	if !ok {
		clients = make(map[*Client]struct{})
		h.clients[c.username] = clients
	}

	clients[c] = struct{}{}
}

//=============================================================================

func (h *Hub) unregister(c *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	clients, ok := h.clients[c.username]
	if !ok {
		return
	}

	delete(clients, c)

	if len(clients) == 0 {
		delete(h.clients, c.username)
	}
}

//=============================================================================
