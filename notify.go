package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

// SendNotification 通过 osascript 发送 macOS 系统通知
func SendNotification(title, subtitle, message string) error {
	script := fmt.Sprintf(
		`display notification "%s" with title "%s" subtitle "%s"`,
		escapeAppleScript(message),
		escapeAppleScript(title),
		escapeAppleScript(subtitle),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	return cmd.Run()
}

// NotifyMatches 对匹配的邮件发送通知，遵守 MaxPerCycle 限制
func NotifyMatches(matches []MatchedEmail, cfg *NotifyConfig) {
	if !cfg.Enabled {
		return
	}

	limit := cfg.MaxPerCycle
	if limit <= 0 {
		limit = 5
	}

	for i, m := range matches {
		if i >= limit {
			break
		}
		subtitle := m.Email.From
		if len(subtitle) > 60 {
			subtitle = subtitle[:60] + "..."
		}
		err := SendNotification("mailbar - "+m.RuleName, subtitle, m.Email.Subject)
		if err != nil {
			log.Printf("通知发送失败: %v (邮件: %s)", err, m.Email.Subject)
		} else {
			log.Printf("通知已发送: [%s] %s", m.RuleName, m.Email.Subject)
		}

		// 避免通知风暴，间隔 100ms
		if i < limit-1 && i < len(matches)-1 {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// MatchedEmail 匹配结果
type MatchedEmail struct {
	Email    EmailHeader
	RuleName string
}

// escapeAppleScript 转义 AppleScript 字符串中的特殊字符
func escapeAppleScript(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}
