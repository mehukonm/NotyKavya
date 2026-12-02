package bot

import (
	"fmt"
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

	"github.com/AshokShau/gotdbot"
)

var (
	clientMgr      *gotdbot.ClientManager
	baseDownloads  string
	cancelChatFunc func(int64)

	runningClonesMu sync.RWMutex
	runningClones   = make(map[int64]*gotdbot.Client)

	tokenRegex = regexp.MustCompile(`^\d{6,15}:[A-Za-z0-9_-]{30,50}$`)
)

// InitCloneManager stores the shared gotdbot ClientManager for spawning clones.
func InitCloneManager(mgr *gotdbot.ClientManager, downloadsDir string, cancelCleanup func(int64)) {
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

func startSingleClone(c db.CloneBot) (*gotdbot.Client, error) {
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

	cfg := gotdbot.DefaultClientConfig()
	cfg.AutoRetry = &gotdbot.AutoRetry{
		ChatNotFound: true,
		MaxFloodWait: 5 * time.Second,
	}
	cfg.DatabaseDirectory = tdDir
	cfg.ParseMode = gotdbot.ParseModeHTML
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
		botClient.Logger.Infof("Starting %d saved clones in Go...", len(clones))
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
	summary := fmt.Sprintf("🤖 MAHI Clones Ready: %d running | %d expired cleaned", started, cleaned)
	if botClient != nil {
		botClient.Logger.Info(summary)
		_, _ = botClient.SendMessage(config.LoggerId, summary, nil)
	}
}

func cloneCommandHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	args := strings.Fields(m.Text)
	if len(args) < 2 {
		_, err := m.ReplyText(
			"<b>🤖 MAHI MUSIC CLONE</b>\n\n"+
				"Apna music bot banane ke liye @BotFather se token le kar bhejein:\n"+
				"<code>/clone 123456789:ABCdefGHIjklMNOpqrSTUvwxYZ</code>",
			nil,
		)
		return err
	}

	token := strings.TrimSpace(args[1])
	if !tokenRegex.MatchString(token) {
		_, err := m.ReplyText("❌ Invalid Bot Token format. @BotFather se sahi token copy karein.", nil)
		return err
	}

	status, err := m.ReplyText("⏳ <b>Clone bot start ho raha hai...</b>", nil)
	if err != nil {
		return err
	}

	senderID := m.SenderID()
	record := db.CloneBot{
		Token:  token,
		UserID: senderID,
	}

	cli, err := startSingleClone(record)
	if err != nil {
		_, _ = status.EditText(fmt.Sprintf("❌ <b>Clone start nahi ho paya:</b>\n<code>%s</code>", err.Error()), nil)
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
		"✅ <b>Clone Bot Successfully Started!</b>\n\n"+
			"• <b>Name:</b> %s\n"+
			"• <b>Username:</b> @%s\n"+
			"• <b>Bot ID:</b> <code>%d</code>\n"+
			"• <b>Owner:</b> <code>%d</code>",
		me.FirstName, uname, me.Id, senderID,
	)
	_, _ = status.EditText(msg, nil)
	_, _ = c.SendMessage(config.LoggerId, "🆕 <b>New Clone Created</b>\n\n"+msg, nil)
	return nil
}

func delCloneHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	args := strings.Fields(m.Text)
	if len(args) < 2 {
		_, err := m.ReplyText("Usage: <code>/delclone bot_id</code>", nil)
		return err
	}

	botID, err := strconv.ParseInt(strings.TrimSpace(args[1]), 10, 64)
	if err != nil {
		_, err := m.ReplyText("❌ Sahi numeric Bot ID dein.", nil)
		return err
	}

	senderID := m.SenderID()
	ownerID := db.Instance.GetCloneOwner(botID)
	if ownerID != senderID && senderID != config.OwnerId {
		_, err := m.ReplyText("❌ Ye bot aapka nahi hai.", nil)
		return err
	}

	runningClonesMu.Lock()
	if cli, ok := runningClones[botID]; ok {
		_ = cli.Close()
		delete(runningClones, botID)
	}
	runningClonesMu.Unlock()

	_ = db.Instance.DeleteClone(botID)
	_, err = m.ReplyText(fmt.Sprintf("🗑 Clone bot <code>%d</code> delete kar diya gaya.", botID), nil)
	return err
}

func myBotsHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	senderID := m.SenderID()
	owned, err := db.Instance.GetUserClones(senderID)
	if err != nil || len(owned) == 0 {
		_, err := m.ReplyText("Aapka koi bhi clone bot active nahi hai.\nNaya banane ke liye <code>/clone token</code> use karein.", nil)
		return err
	}

	var b strings.Builder
	b.WriteString("<b>🤖 Aapke Clone Bots:</b>\n\n")
	for i, cl := range owned {
		status := "🔴 Stopped"
		if isCloneRunning(cl.BotID) {
			status = "🟢 Running"
		}
		b.WriteString(fmt.Sprintf("%d. @%s (<code>%d</code>) — %s\n", i+1, cl.Username, cl.BotID, status))
	}
	_, err = m.ReplyText(b.String(), nil)
	return err
}

func clonesStatsHandler(c *gotdbot.Client, m *gotdbot.Message) error {
	all, _ := db.Instance.GetAllClones()
	_, err := m.ReplyText(
		fmt.Sprintf("📊 <b>MAHI Clone Stats</b>\n\n• <b>Saved in DB:</b> %d\n• <b>Running Now:</b> %d", len(all), RunningClonesCount()),
		nil,
	)
	return err
}
