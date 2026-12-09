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
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

//=============================================================================
//===
//=== Constants
//===
//=============================================================================

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
	sendBufferSize = 8
)

//=============================================================================

var WebSocketUpgrader = websocket.Upgrader{
	ReadBufferSize : 4096,
	WriteBufferSize: 4096,
	Subprotocols   : []string{"access_token"},
}

//=============================================================================
//===
//=== WebSocket client connection
//===
//=============================================================================

type Client struct {
	username  string
	conn      *websocket.Conn
	expiry    time.Time
	send      chan []byte
	done      chan struct{}
	hub       *Hub
	closeOnce sync.Once
}

//=============================================================================

func StartNewClient(username string, conn *websocket.Conn, expiry time.Time, hub *Hub) *Client {
	client := &Client{
		username: username,
		conn:     conn,
		expiry:   expiry,
		send:     make(chan []byte, sendBufferSize),
		done:     make(chan struct{}),
		hub:      hub,
	}

	hub.register(client)

	go client.writePump()
	go client.readPump()

	return client
}

//=============================================================================

func (c *Client) Send(message any) error {
	payload, err := json.Marshal(message)
	if err != nil {
		slog.Error("Send: Cannot marshal the websocket message", "error", err.Error())
		return err
	}

	select {
		case c.send <- payload:
		case <-c.done:
		default:
			c.Close()
	}

	return nil
}

//=============================================================================

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		c.hub.unregister(c)
		close(c.done)
		_=c.conn.Close()
	})
}

//=============================================================================
//===
//=== Private methods
//===
//=============================================================================

func (c *Client) readPump() {
	defer c.Close()

	c.conn.SetReadLimit(maxMessageSize)
	_=c.conn.SetReadDeadline(c.readDeadline())
	c.conn.SetPongHandler(func(string) error {
		_=c.conn.SetReadDeadline(c.readDeadline())
		return nil
	})

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				slog.Warn("readPump: WebSocket read error", "username", c.username, "error", err.Error())
			}
			return
		}
	}
}

//=============================================================================

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Close()
	}()

	for {
		select {
			case <-c.done:
				return

			case payload := <-c.send:
				_=c.conn.SetWriteDeadline(time.Now().Add(writeWait))

				if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
					slog.Warn("writePump: WebSocket write error", "username", c.username, "error", err.Error())
					return
				}

			case <-ticker.C:
				_=c.conn.SetWriteDeadline(time.Now().Add(writeWait))

				if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
		}
	}
}

//=============================================================================

func (c *Client) readDeadline() time.Time {
	deadline := time.Now().Add(pongWait)

	if !c.expiry.IsZero() && c.expiry.Before(deadline) {
		deadline = c.expiry
	}

	return deadline
}

//=============================================================================
