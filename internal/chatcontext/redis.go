// Package chatcontext 保留测试群的近期消息和 Letta 消费位置
package chatcontext

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Message 保存群消息摘要和用于按需取图的 OneBot 图片标识
type Message struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Author    string `json:"author"`
	Text      string `json:"text"`
	ImageFile string `json:"image_file,omitempty"`
}

// Store 在 Redis 中按群保存消息流和上次成功提交给 Letta 的位置
type Store struct {
	client       *redis.Client
	streamKey    string
	cursorKey    string
	bufferLimit  int64
	contextLimit int64
	retention    time.Duration
}

// NewStore 使用已配置的群和限制组装 Redis 缓冲
func NewStore(client *redis.Client, groupID, bufferLimit, contextLimit int64, retention time.Duration) *Store {
	key := "openqq-zerobot:group-chat:" + strconv.FormatInt(groupID, 10)
	return &Store{
		client:       client,
		streamKey:    key + ":messages",
		cursorKey:    key + ":cursor",
		bufferLimit:  bufferLimit,
		contextLimit: contextLimit,
		retention:    retention,
	}
}

// Append 记录一条消息并返回其流位置，写入、裁剪和续期由同一事务完成
func (s *Store) Append(ctx context.Context, msg Message) (string, error) {
	body, err := json.Marshal(msg)
	if err != nil {
		return "", fmt.Errorf("编码群聊摘要：%w", err)
	}
	tx := s.client.TxPipeline()
	id := tx.XAdd(ctx, &redis.XAddArgs{
		Stream: s.streamKey,
		MaxLen: s.bufferLimit,
		Values: []any{"message", body},
	})
	tx.XTrimMinID(ctx, s.streamKey, s.cutoff())
	tx.Expire(ctx, s.streamKey, s.retention)
	if _, err := tx.Exec(ctx); err != nil {
		return "", fmt.Errorf("写入群聊缓冲：%w", err)
	}
	return id.Val(), nil
}

// Find 从仍在缓存时间窗口内的群消息中按 OneBot 消息 ID 查找引用
func (s *Store) Find(ctx context.Context, messageID int64) (*Message, error) {
	rows, err := s.client.XRevRangeN(ctx, s.streamKey, "+", s.cutoff(), s.bufferLimit).Result()
	if err != nil {
		return nil, fmt.Errorf("查找群聊引用：%w", err)
	}
	for _, row := range rows {
		msg, err := decodeMessage(row)
		if err != nil {
			return nil, err
		}
		if msg.ID == messageID {
			return &msg, nil
		}
	}
	return nil, nil
}

// Before 返回上次成功提交后、本次消息之前的最新前文，结果按时间从早到晚排列
func (s *Store) Before(ctx context.Context, position string) ([]Message, error) {
	cursor, err := s.client.Get(ctx, s.cursorKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("读取群聊消费位置：%w", err)
	}
	lower := s.cutoff()
	// cutoff 的序号固定为 0，因此同一毫秒内的消费位置一定不早于 cutoff
	if cursor >= lower {
		lower = "(" + cursor
	}
	rows, err := s.client.XRevRangeN(ctx, s.streamKey, "("+position, lower, s.contextLimit).Result()
	if err != nil {
		return nil, fmt.Errorf("读取群聊上下文：%w", err)
	}

	messages := make([]Message, 0, len(rows))
	for _, row := range rows {
		msg, err := decodeMessage(row)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	slices.Reverse(messages)
	return messages, nil
}

// MarkRead 记录已成功随本次提问提交给 Letta 的位置，调用方按群串行提交
func (s *Store) MarkRead(ctx context.Context, position string) error {
	if err := s.client.Set(ctx, s.cursorKey, position, s.retention).Err(); err != nil {
		return fmt.Errorf("更新群聊消费位置：%w", err)
	}
	return nil
}

func (s *Store) cutoff() string {
	return strconv.FormatInt(time.Now().Add(-s.retention).UnixMilli(), 10) + "-0"
}

func decodeMessage(row redis.XMessage) (Message, error) {
	body, ok := row.Values["message"].(string)
	if !ok {
		return Message{}, errors.New("群聊缓存消息缺少内容")
	}
	var msg Message
	if err := json.Unmarshal([]byte(body), &msg); err != nil {
		return Message{}, fmt.Errorf("解码群聊摘要：%w", err)
	}
	return msg, nil
}
