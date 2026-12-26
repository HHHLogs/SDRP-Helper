package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type bot struct {
	token, chat, base string
	client            *http.Client
	offset            int64
	sent              string
	pending           []snapshot
}
type update struct {
	ID      int64 `json:"update_id"`
	Message struct {
		Text string
		Chat struct{ ID int64 }
	}
}

func (b *bot) request(ctx context.Context, method string, body any, result any) error {
	payload, _ := json.Marshal(body)
	req, e := http.NewRequestWithContext(ctx, "POST", b.base+"/bot"+b.token+"/"+method, bytes.NewReader(payload))
	if e != nil {
		return errors.New("Некорректный токен")
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := b.client.Do(req)
	if e != nil {
		return errors.New("Telegram недоступен")
	}
	defer res.Body.Close()
	var reply struct {
		OK     bool
		Result json.RawMessage
	}
	if json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&reply) != nil || !reply.OK {
		return errors.New("Ошибка Telegram · проверьте токен, чат и доступ к боту")
	}
	if result != nil && json.Unmarshal(reply.Result, result) != nil {
		return errors.New("Некорректный ответ Telegram")
	}
	return nil
}
func (b *bot) send(ctx context.Context, text string) error {
	return b.request(ctx, "sendMessage", map[string]string{"chat_id": b.chat, "text": text}, nil)
}
func (b *bot) enqueue(m snapshot) {
	if m.State != "" && m.State != b.sent {
		b.pending = append(b.pending, m)
		if len(b.pending) > 32 {
			b.pending = b.pending[1:]
		}
		b.sent = m.State
	}
}
func (b *bot) cycle(ctx context.Context, m snapshot) error {
	b.enqueue(m)
	for len(b.pending) > 0 {
		if err := b.send(ctx, b.pending[0].summary()); err != nil {
			return err
		}
		b.pending = b.pending[1:]
	}
	var updates []update
	if err := b.request(ctx, "getUpdates", map[string]any{"offset": b.offset, "allowed_updates": []string{"message"}, "timeout": 2}, &updates); err != nil {
		return err
	}
	for _, u := range updates {
		if u.ID < b.offset {
			continue
		}
		b.offset = u.ID + 1
		if strconv.FormatInt(u.Message.Chat.ID, 10) != b.chat {
			continue
		}
		var answer string
		switch strings.TrimSpace(u.Message.Text) {
		case "/status":
			answer = m.summary()
		case "/session":
			answer = "Сессия Roblox · " + m.Duration
		case "/help":
			answer = "/status — состояние Roblox\n/session — длительность\n/help — помощь"
		default:
			continue
		}
		if err := b.send(ctx, answer); err != nil {
			return err
		}
	}
	return nil
}

type snapshot struct {
	Started, Seconds                                int64
	State, Duration, Screen, Window, Menu, Telegram string
	Active                                          bool
}

func (m snapshot) summary() string {
	return fmt.Sprintf("SAN DIEGO HELPER\nRoblox · %s\nСценарий · San Diego Roleplay\nВремя · %s\nСессия · %s", m.State, time.Now().Format("15:04"), m.Duration)
}
