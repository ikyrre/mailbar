package main

import (
	"crypto/tls"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	id "github.com/emersion/go-imap-id"
)

// EmailHeader 邮件头信息（仅保留必要字段）
type EmailHeader struct {
	UID     uint32
	From    string
	Subject string
}

// State 持久化状态，仅记录最高 UID
type State struct {
	HighestUID uint32
}

var stateMu sync.Mutex

// FetchNewEmails 连接 IMAP 服务器，获取新邮件信封
func FetchNewEmails(cfg *Config, state *State) ([]EmailHeader, error) {
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

	var c *client.Client
	var err error

	if cfg.Server.UseTLS {
		tlsCfg := &tls.Config{ServerName: cfg.Server.Host}
		c, err = client.DialTLS(addr, tlsCfg)
	} else {
		c, err = client.Dial(addr)
	}
	if err != nil {
		return nil, fmt.Errorf("连接 IMAP 服务器失败: %w", err)
	}
	defer c.Logout()

	if err := c.Login(cfg.Server.Username, cfg.Server.Password); err != nil {
		return nil, fmt.Errorf("IMAP 登录失败: %w", err)
	}

	// 发送 IMAP ID 命令（网易系邮箱要求客户端标识身份）
	idClient := id.NewClient(c)
	supportsID, _ := idClient.SupportID()
	if supportsID {
		clientID := id.ID{
			id.FieldName:    "mailbar",
			id.FieldVersion: "1.0.0",
			id.FieldVendor:  "mailbar",
		}
		if _, err := idClient.ID(clientID); err != nil {
			return nil, fmt.Errorf("IMAP ID 命令失败: %w", err)
		}
	}

	mbox, err := c.Select("INBOX", true) // 只读模式
	if err != nil {
		return nil, fmt.Errorf("选择 INBOX 失败: %w", err)
	}

	if mbox.Messages == 0 {
		return nil, nil
	}

	var emails []EmailHeader

	stateMu.Lock()
	highestUID := state.HighestUID
	stateMu.Unlock()

	if highestUID == 0 {
		// 首次运行：按序号获取最后 N 封邮件
		n := uint32(cfg.MaxFetch)
		if n > mbox.Messages {
			n = mbox.Messages
		}
		from := mbox.Messages - n + 1
		seqSet := new(imap.SeqSet)
		seqSet.AddRange(from, mbox.Messages)

		emails, err = fetchBySeqSet(c, seqSet)
	} else {
		// 正常周期：通过 UID 范围获取新邮件
		seqSet := new(imap.SeqSet)
		seqSet.AddRange(highestUID+1, 0) // 0 表示 *（最大）

		emails, err = fetchByUIDSet(c, seqSet)
	}

	if err != nil {
		return nil, err
	}

	// 更新最高 UID
	var maxUID uint32
	for _, e := range emails {
		if e.UID > maxUID {
			maxUID = e.UID
		}
	}

	stateMu.Lock()
	if maxUID > state.HighestUID {
		state.HighestUID = maxUID
	}
	stateMu.Unlock()

	return emails, nil
}

// fetchBySeqSet 按序号集合获取邮件信封
func fetchBySeqSet(c *client.Client, seqSet *imap.SeqSet) ([]EmailHeader, error) {
	section := &imap.BodySectionName{}
	items := []imap.FetchItem{imap.FetchUid, imap.FetchEnvelope}
	_ = section // 不获取 body

	msgs := make(chan *imap.Message, 10)
	var emails []EmailHeader

	done := make(chan error, 1)
	go func() {
		for msg := range msgs {
			emails = append(emails, msgToHeader(msg))
		}
		done <- nil
	}()

	err := c.Fetch(seqSet, items, msgs)
	<-done

	return emails, err
}

// fetchByUIDSet 按 UID 集合获取邮件信封
func fetchByUIDSet(c *client.Client, seqSet *imap.SeqSet) ([]EmailHeader, error) {
	items := []imap.FetchItem{imap.FetchUid, imap.FetchEnvelope}

	msgs := make(chan *imap.Message, 10)
	var emails []EmailHeader

	done := make(chan error, 1)
	go func() {
		for msg := range msgs {
			emails = append(emails, msgToHeader(msg))
		}
		done <- nil
	}()

	err := c.UidFetch(seqSet, items, msgs)
	<-done

	return emails, err
}

// msgToHeader 从 IMAP 消息提取头信息
func msgToHeader(msg *imap.Message) EmailHeader {
	h := EmailHeader{UID: msg.Uid}
	if msg.Envelope != nil {
		h.Subject = msg.Envelope.Subject
		h.From = formatAddresses(msg.Envelope.From)
	}
	return h
}

// formatAddresses 格式化地址列表
func formatAddresses(addrs []*imap.Address) string {
	if len(addrs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(addrs))
	for _, a := range addrs {
		addr := formatAddress(a)
		if addr != "" {
			parts = append(parts, addr)
		}
	}
	return strings.Join(parts, ", ")
}

// formatAddress 格式化单个地址
func formatAddress(a *imap.Address) string {
	if a == nil {
		return ""
	}
	email := a.MailboxName + "@" + a.HostName
	if a.PersonalName != "" {
		return a.PersonalName + " <" + email + ">"
	}
	return email
}

// SaveState 保存状态到文件
func SaveState(path string, state *State) error {
	stateMu.Lock()
	uid := state.HighestUID
	stateMu.Unlock()

	dir := StatePath()
	dir = dir[:strings.LastIndex(dir, "/")]
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strconv.FormatUint(uint64(uid), 10)), 0600)
}

// LoadState 从文件加载状态
func LoadState(path string) *State {
	data, err := os.ReadFile(path)
	if err != nil {
		return &State{}
	}
	uid, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 32)
	if err != nil {
		return &State{}
	}
	return &State{HighestUID: uint32(uid)}
}
