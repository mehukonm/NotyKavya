package bot

import (
	"fmt"
	"html"
	"strings"

	"istkharmusic/internal/config"
	"istkharmusic/internal/utils"

	td "github.com/AshokShau/gotdbot"
)

type helpCat struct {
	Title   string
	Content string
	Buttons [][]td.InlineKeyboardButton
}

func helpSection(title, note string, rows ...[2]string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<img src="%s"/>`, config.Img(""))
	fmt.Fprintf(&sb, "⦿ <b><u>%s :</u></b><br><br>", utils.SC(title))
	if note != "" {
		fmt.Fprintf(&sb, "<blockquote>%s</blockquote><br><br>", html.EscapeString(utils.SC(note)))
	}
	sb.WriteString("<blockquote expandable>")
	for i, r := range rows {
		if i > 0 {
			sb.WriteString("<br>")
		}
		fmt.Fprintf(&sb, "➻ %s : %s", r[0], html.EscapeString(utils.SC(r[1])))
	}
	sb.WriteString("</blockquote>")
	return sb.String()
}

func helpHomeHTML() string {
	return fmt.Sprintf(`<img src="%s"/>`, config.Img("")) +
		"<blockquote><b>🔮 " + utils.SC("explore the complete command index below") + "</b></blockquote>" +
		"<br><br><blockquote><b>• " + utils.SC("access expert technical guidance & real-time support") + "</b></blockquote>" +
		"<br><br><blockquote><b>• " + utils.SC("execute all commands using standard prefix") + " ➜</b> /</blockquote>"
}

func sendHelpHome(c *td.Client, m *td.Message) error {
	rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: helpHomeHTML()}}
	_, err := m.ReplyRichMessage(c, rich, &td.SendMessageOpts{ReplyMarkup: utils.HelpMenuKeyboard()})
	return err
}

func helpCommandHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	if m.IsPrivate() {
		return sendHelpHome(c, m)
	}

	link := fmt.Sprintf("https://t.me/%s?start=help", c.Me().Usernames.EditableUsername)
	markup := &td.ReplyMarkupInlineKeyboard{
		Rows: [][]td.InlineKeyboardButton{{utils.URLButton("Help & Commands", link)}},
	}
	_, err := m.ReplyText(c, utils.SC("tap below to open the help menu in private."), &td.SendMessageOpts{ReplyMarkup: markup})
	return err
}

func getHelpCategories() map[string]helpCat {
	return map[string]helpCat{
		"help_clone": {
			Title: "Clone Feature",
			Content: fmt.Sprintf(`<img src="%s"/>`, config.Img("")) +
				"⦿ <b><u>" + utils.SC("clone commands :") + "</u></b><br><br><blockquote expandable>" +
				"➻ /clone [" + utils.SC("bot_token") + "] : " + utils.SC("clone your own bot using the token from @BotFather.") + "<br>" +
				"➻ /delclone  /rmbot [" + utils.SC("bot_id") + "] : " + utils.SC("remove one of your cloned bots.") + "<br>" +
				"➻ /myclone  /mybot : " + utils.SC("check the bots you have cloned.") + "<br>" +
				"➻ /setthumb [" + utils.SC("image_url") + "] : " + utils.SC("set custom player thumbnail on your clone bot.") + "<br>" +
				"➻ /delthumb : " + utils.SC("remove custom player thumbnail.") + "<br>" +
				"➻ /setinfo [" + utils.SC("group") + "] [" + utils.SC("channel") + "] : " + utils.SC("set custom support group & channel.") +
				"</blockquote><br><br>⦿ <b><u>" + utils.SC("for owners & sudoers :") + "</u></b><br><br><blockquote expandable>" +
				"➻ /cloned : " + utils.SC("check how many bots have been cloned.") + "<br>" +
				"➻ /totalbots : " + utils.SC("view the total number of cloned bots.") + "<br>" +
				"➻ /clonedinfo : " + utils.SC("view detailed information about all cloned bots.") + "<br>" +
				"➻ /delallclone : " + utils.SC("delete all clone databases and bots.") + "<br>" +
				"➻ /clonecast : " + utils.SC("broadcast replied message across all clone groups.") +
				"</blockquote>",
			Buttons: [][]td.InlineKeyboardButton{
				{
					utils.TypeCmdButton("🤖 /clone", "/clone "),
					utils.TypeCmdButton("🗑 /delclone", "/delclone "),
					utils.TypeCmdButton("📋 /myclone", "/myclone"),
				},
				{
					utils.TypeCmdButton("🖼 /setthumb", "/setthumb "),
					utils.TypeCmdButton("🔗 /setinfo", "/setinfo "),
					utils.TypeCmdButton("📊 /totalbots", "/totalbots"),
				},
			},
		},
		"help_admin": {
			Title: "Admin",
			Content: helpSection("Admin commands", "just add s as a prefix to the commands for silent control.",
				[2]string{"/pause", "halt the currently active stream."},
				[2]string{"/resume", "restart the paused playback."},
				[2]string{"/skip  /askip", "play the next track in the queue."},
				[2]string{"/stop  /end", "cease the stream and empty queue."},
				[2]string{"/mute", "mute playback in videochat."},
				[2]string{"/unmute", "unmute playback in videochat."},
				[2]string{"/queue", "view the list of upcoming tracks."},
				[2]string{"/remove [n]", "remove a specific track from queue."},
				[2]string{"/loop [1-10]", "repeat the currently playing song."},
				[2]string{"/seek [secs]", "forward seek to a specific time."},
				[2]string{"/seekback [secs]", "reverse seek to a specific time."},
				[2]string{"/playmode", "control who can use /play cmd."},
				[2]string{"/cmddelete", "toggle automatic deletion of bot commands."},
			),
		},
		"help_auth": {
			Title: "Auth",
			Content: helpSection("Auth users", "auth users are granted admin privileges without requiring group admin status to manage streams.",
				[2]string{"/auth [user]", "add user to authorized list."},
				[2]string{"/unauth [user]", "remove user from authorized list."},
				[2]string{"/authlist", "display all authorized members."},
			),
		},
		"help_bcast": {
			Title: "Broadcast & Blacklist",
			Content: helpSection("Broadcast & Blacklist [Only for Sudoers]", "modes: -chat, -user, -both, -copy. Example: /broadcast -user -copy",
				[2]string{"/broadcast [reply]", "send message to all chats and users."},
				[2]string{"/stop_gcast", "stop an active broadcast."},
				[2]string{"/blacklistchat [chat id]", "ban a chat from using bot."},
				[2]string{"/unblockchat [chat id]", "unban a blacklisted chat."},
				[2]string{"/blockuser [id]", "stop user from using bot."},
				[2]string{"/unblockuser [id]", "allow the blocked user."},
			),
		},
		"help_play": {
			Title: "Play",
			Content: helpSection("Play commands", "supports youtube, spotify, soundcloud, apple music and direct links.",
				[2]string{"/play  /p [song|link]", "play audio in the voice chat."},
				[2]string{"/vplay  /v [song|link]", "play video in the voice chat."},
				[2]string{"/fplay  /fvplay", "force play, skipping the queue."},
				[2]string{"/mix [song]", "queue a mix of related songs."},
				[2]string{"/join  /link", "make the assistant join this chat."},
			),
			Buttons: [][]td.InlineKeyboardButton{
				{
					utils.TypeCmdButton("🎵 /play", "/play "),
					utils.TypeCmdButton("🎬 /vplay", "/vplay "),
					utils.TypeCmdButton("⚡ /fplay", "/fplay "),
				},
			},
		},
		"help_sudoers": {
			Title: "Sudo",
			Content: helpSection("Sudo & Maintenance", "these commands are highly sensitive, use with care.",
				[2]string{"/logger", "enable or disable bot activity logging."},
				[2]string{"/sh", "run shell commands."},
				[2]string{"/activevoice  /av", "view ongoing audio sessions."},
				[2]string{"/ac  /vc", "view all combined active streams."},
				[2]string{"/clearass  /leaveall", "assistant maintenance."},
				[2]string{"/selfpromo run", "send promo post to all groups now."},
			),
		},
		"help_restrictor": {
			Title: "Restrict",
			Content: helpSection("Restrictor & Approve", "keeps your chat clean. admins, auth and approved users are exempt.",
				[2]string{"/linkremove on|off", "delete messages containing links (/antilink)."},
				[2]string{"/bioremove on|off", "delete messages from users with links in bio (/antibio)."},
				[2]string{"/approve [user]", "approve a user."},
				[2]string{"/unapprove [user]", "remove approval."},
				[2]string{"/approved", "list approved users."},
			),
		},
		"help_thumb": {
			Title: "Thumbnail",
			Content: helpSection("Thumbnail settings", "manage stream visual settings and custom clone thumbnails.",
				[2]string{"/setthumb [image_url]", "set custom player thumbnail (clone owner)."},
				[2]string{"/delthumb", "reset player thumbnail to default."},
				[2]string{"/settings", "manage chat display and play settings."},
			),
			Buttons: [][]td.InlineKeyboardButton{
				{
					utils.TypeCmdButton("🖼 /setthumb", "/setthumb "),
					utils.TypeCmdButton("🗑 /delthumb", "/delthumb"),
				},
			},
		},
		"help_ping": {
			Title: "Start & Basic",
			Content: helpSection("Basic commands", "",
				[2]string{"/start", "initialize the music service."},
				[2]string{"/help", "access the command guidelines."},
				[2]string{"/ping", "measure system latency and ping."},
				[2]string{"/reload", "refresh admin data cache."},
				[2]string{"/settings", "adjust configuration options."},
				[2]string{"/lang", "select your preferred language."},
				[2]string{"/stats  /bdata", "view comprehensive bot metrics."},
			),
		},
		"help_autoplay": {
			Title: "Autoplay",
			Content: helpSection("Autoplay control", "autoplay seamlessly adds related tracks to the queue based on your current playlist for non-stop music.",
				[2]string{"/autoplay", "toggle the autoplay settings panel."},
				[2]string{"/skip", "play the next track in the autoplay queue."},
			),
		},
		"help_playlist": {
			Title: "Playlist",
			Content: helpSection("Playlist commands", "create, organize, and manage your personal playlists.",
				[2]string{"/createplaylist", "create a new playlist."},
				[2]string{"/deleteplaylist", "delete one of your playlists."},
				[2]string{"/addtoplaylist", "add a track to a playlist."},
				[2]string{"/removefromplaylist", "remove a track from a playlist."},
				[2]string{"/playlistinfo", "display information about a playlist."},
				[2]string{"/myplaylists", "list all of your playlists."},
			),
		},
		"help_vclogger": {
			Title: "VC Logger",
			Content: helpSection("VC logger module", "tracks user ids during vc activity. alerts are cleaned automatically after 7 sec.",
				[2]string{"/vclogger [on|off]", "toggle join / leave alerts."},
				[2]string{"/vcstatus  /vc", "verify the current logger and vc state."},
			),
		},
		"help_inline": {
			Title: "Inline Controls",
			Content: helpSection("Bot play button details", "manage your music playback directly through inline buttons with ease.",
				[2]string{"▷  II  ↻", "resume, pause, or replay the current song from start."},
				[2]string{"‣‣I  ▢", "skip the current track or stop playback and clear queue."},
				[2]string{"-15ˢ  15ˢ+", "seek backward or forward by 15 seconds."},
				[2]string{"🔇  🔊", "mute or unmute the assistant in voice chat."},
				[2]string{"➕ Playlist", "save the currently playing track to your playlist."},
			),
		},
	}
}

func helpCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()

	user, err := c.GetUser(cb.SenderUserId)
	if err != nil {
		user = &td.User{FirstName: "User", Id: cb.SenderUserId}
	}

	edit := func(text string, markup *td.ReplyMarkupInlineKeyboard) {
		rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: text}}
		_, _ = c.EditRichMessage(cb.ChatId, cb.MessageId, rich, &td.EditRichMessageOpts{ReplyMarkup: markup})
	}

	if strings.Contains(data, "help_all") {
		_ = cb.Answer(c, "Opening help menu...", nil)
		edit(helpHomeHTML(), utils.HelpMenuKeyboard())
		return nil
	}

	if strings.Contains(data, "help_back") {
		_ = cb.Answer(c, "Returning to main menu...", nil)
		edit(startText(c, user.FirstName), utils.AddMeMarkup(c.Me().Usernames.EditableUsername))
		return nil
	}

	if category, ok := getHelpCategories()[data]; ok {
		_ = cb.Answer(c, category.Title, nil)
		edit(category.Content, utils.BackHelpMenuKeyboard(category.Buttons...))
		return nil
	}

	_ = cb.Answer(c, "Unknown help category.", &td.CallbackAnswerOpts{ShowAlert: true})
	return nil
}
// END
