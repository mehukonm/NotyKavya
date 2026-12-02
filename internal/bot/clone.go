package bot

import (
	"fmt"
	"html"
	"istkharmusic/internal/calls"
	"istkharmusic/internal/config"
	"istkharmusic/internal/db"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	td "github.com/AshokShau/gotdbot"
)

var (
	clientMgr      *td.ClientManager
	baseDownloads  string
	cancelChatFunc func(int64)

	runningClonesMu sync.RWMutex
	runningClones   = make(map[int64]*td.Client)

	tokenRegex = regexp.MustCompile(`^\d{6,15}:[A-Za-z0-9_-]{30,50}$`)
)

// InitCloneManager stores the shared gotdbot ClientManager for spawning clones.
func InitCloneManager(mgr *td.ClientManager, downloadsDir string, cancelCleanup func(int64)) {
	clientMgr = mgr
	baseDownloads = downloadsDir
	cancelChatFunc = cancelCleanup
}

func isCloneRunning(botID int64) bool {
	runningClonesMu.RLock()
	defer runningClonesMu.RUnlock()
	_, ok := runningClones[botID]
	return ok
}

func RunningClonesCount() int {
	runningClonesMu.RLock()
	defer runningClonesMu.RUnlock()
	return len(runningClones)
}

func senderUserID(m *td.Message) int64 {
	if sender, ok := m.SenderId.(*td.MessageSenderUser); ok {
		return sender.UserId
	}
	return 0
}

func startSingleClone(c db.CloneBot) (*td.Client, error) {
	if clientMgr == nil {
		return nil, fmt.Errorf("clone manager not initialized")
	}
	if c.BotID != 0 && isCloneRunning(c.BotID) {
		runningClonesMu.RLock()
		existing := runningClones[c.BotID]
		runningClonesMu.RUnlock()
		return existing, nil
	}

	parts := strings.SplitN(c.Token, ":", 2)
	idTag := parts[0]
	tdDir := filepath.Join("td_clones", idTag)
	_ = os.RemoveAll(tdDir)

	cfg := td.DefaultClientConfig()
	cfg.AutoRetry = &td.AutoRetry{
		ChatNotFound: true,
		MaxFloodWait: 5 * time.Second,
	}
	cfg.DatabaseDirectory = tdDir
	cfg.ParseMode = td.ParseModeHTML
	cfg.FilesDirectory = filepath.Join(baseDownloads, "clone_"+idTag)

	cli, err := clientMgr.RegisterClient(config.ApiId, config.ApiHash, c.Token, cfg)
	if err != nil {
		return nil, err
	}

	me := cli.Me()
	calls.Calls.RegisterHandlers(cli)
	LoadCloneModules(cli, cancelChatFunc)

	runningClonesMu.Lock()
	runningClones[me.Id] = cli
	runningClonesMu.Unlock()

	return cli, nil
}

// StartAllClones boots all saved MAHI clones in bounded goroutines (max 10 concurrent).
func StartAllClones() {
	if db.Instance == nil || clientMgr == nil {
		return
	}
	clones, err := db.Instance.GetAllClones()
	if err != nil {
		if botClient != nil {
			botClient.Logger.Warnf("Failed to load clones from DB: %v", err)
		}
		return
	}

	if botClient != nil {
		botClient.Logger.Infof("Starting %d saved MAHI clones in Go...", len(clones))
	}

	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup
	var started, cleaned int
	var mu sync.Mutex

	for _, c := range clones {
		c := c
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			cli, err := startSingleClone(c)
			if err != nil {
				errStr := strings.ToUpper(err.Error())
				if strings.Contains(errStr, "ACCESS_TOKEN_EXPIRED") ||
					strings.Contains(errStr, "ACCESS_TOKEN_INVALID") ||
					strings.Contains(errStr, "UNAUTHORIZED") {
					if c.BotID != 0 {
						_ = db.Instance.DeleteClone(c.BotID)
					}
					mu.Lock()
					cleaned++
					mu.Unlock()
				}
				return
			}

			me := cli.Me()
			uname := ""
			if me.Usernames != nil {
				uname = me.Usernames.EditableUsername
			}
			if c.BotID != me.Id || c.Username != uname {
				c.BotID = me.Id
				c.Username = uname
				c.Name = me.FirstName
				_ = db.Instance.SaveClone(c)
			}

			mu.Lock()
			started++
			mu.Unlock()
		}()
	}

	wg.Wait()
	summary := fmt.Sprintf("🤖 <b>MAHI Clones Ready:</b> <code>%d</code> running | <code>%d</code> expired cleaned", started, cleaned)
	if botClient != nil {
		botClient.Logger.Info(summary)
		_, _ = botClient.SendMessage(config.LoggerId, summary, &td.SendMessageOpts{ParseMode: "HTML"})
	}
}

func cloneCommandHandler(c *td.Client, m *td.Message) error {
	rawArgs := strings.TrimSpace(Args(m))
	if rawArgs == "" {
		_, err := m.ReplyText(
			c,
			"<b>🤖 MAHI MUSIC CLONE</b>\n\n"+
				"Apna music bot banane ke liye @BotFather se token le kar bhejein:\n"+
				"<code>/clone 123456789:ABCdefGHIjklMNOpqrSTUvwxYZ</code>",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	token := strings.Fields(rawArgs)[0]
	if !tokenRegex.MatchString(token) {
		_, err := m.ReplyText(c, "❌ Invalid Bot Token format. @BotFather se sahi token copy karein.", nil)
		return err
	}

	status, err := m.ReplyText(c, "⏳ <b>Clone bot start ho raha hai...</b>", &td.SendMessageOpts{ParseMode: "HTML"})
	if err != nil {
		return err
	}

	senderID := senderUserID(m)
	record := db.CloneBot{
		Token:  token,
		UserID: senderID,
	}

	cli, err := startSingleClone(record)
	if err != nil {
		_, _ = status.EditText(c, fmt.Sprintf("❌ <b>Clone start nahi ho paya:</b>\n<code>%s</code>", html.EscapeString(err.Error())), &td.EditMessageTextOpts{ParseMode: "HTML"})
		return nil
	}

	me := cli.Me()
	uname := ""
	if me.Usernames != nil {
		uname = me.Usernames.EditableUsername
	}
	record.BotID = me.Id
	record.Username = uname
	record.Name = me.FirstName
	_ = db.Instance.SaveClone(record)

	msg := fmt.Sprintf(
		"✅ <b>MAHI Clone Bot Successfully Started!</b>\n\n"+
			"• <b>Name:</b> %s\n"+
			"• <b>Username:</b> @%s\n"+
			"• <b>Bot ID:</b> <code>%d</code>\n"+
			"• <b>Owner:</b> <code>%d</code>",
		html.EscapeString(me.FirstName), uname, me.Id, senderID,
	)
	_, _ = status.EditText(c, msg, &td.EditMessageTextOpts{ParseMode: "HTML"})
	if botClient != nil && config.LoggerId != 0 {
		_, _ = botClient.SendMessage(config.LoggerId, "🆕 <b>New Clone Created</b>\n\n"+msg, &td.SendMessageOpts{ParseMode: "HTML"})
	}
	return nil
}

func delCloneHandler(c *td.Client, m *td.Message) error {
	rawArgs := strings.TrimSpace(Args(m))
	if rawArgs == "" {
		_, err := m.ReplyText(c, "Usage: <code>/delclone bot_id</code>", &td.SendMessageOpts{ParseMode: "HTML"})
		return err
	}

	botID, err := strconv.ParseInt(strings.Fields(rawArgs)[0], 10, 64)
	if err != nil {
		_, err := m.ReplyText(c, "❌ Sahi numeric Bot ID dein.", nil)
		return err
	}

	senderID := senderUserID(m)
	ownerID := db.Instance.GetCloneOwner(botID)
	if ownerID != senderID && senderID != config.OwnerId {
		_, err := m.ReplyText(c, "❌ Ye bot aapka nahi hai.", nil)
		return err
	}

	runningClonesMu.Lock()
	if cli, ok := runningClones[botID]; ok {
		cli.Close()
		delete(runningClones, botID)
	}
	runningClonesMu.Unlock()

	_ = db.Instance.DeleteClone(botID)
	_, err = m.ReplyText(c, fmt.Sprintf("🗑 Clone bot <code>%d</code> delete kar diya gaya.", botID), &td.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func myBotsHandler(c *td.Client, m *td.Message) error {
	senderID := senderUserID(m)
	owned, err := db.Instance.GetUserClones(senderID)
	if err != nil || len(owned) == 0 {
		_, err := m.ReplyText(c, "Aapka koi bhi clone bot active nahi hai.\nNaya banane ke liye <code>/clone token</code> use karein.", &td.SendMessageOpts{ParseMode: "HTML"})
		return err
	}

	var b strings.Builder
	b.WriteString("<b>🤖 Aapke MAHI Clone Bots:</b>\n\n")
	for i, cl := range owned {
		status := "🔴 Stopped"
		if isCloneRunning(cl.BotID) {
			status = "🟢 Running"
		}
		b.WriteString(fmt.Sprintf("%d. @%s (<code>%d</code>) — %s\n", i+1, cl.Username, cl.BotID, status))
	}
	_, err = m.ReplyText(c, b.String(), &td.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func clonesStatsHandler(c *td.Client, m *td.Message) error {
	all, _ := db.Instance.GetAllClones()
	_, err := m.ReplyText(
		c,
		fmt.Sprintf("📊 <b>MAHI Clone Stats</b>\n\n• <b>Saved in DB:</b> %d\n• <b>Running Now:</b> %d", len(all), RunningClonesCount()),
		&td.SendMessageOpts{ParseMode: "HTML"},
	)
	return err
}
// END
