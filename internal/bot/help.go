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
}

func formatCmdHTML(raw string) string {
	if !strings.Contains(raw, "/") {
		return html.EscapeString(raw)
	}
	parts := strings.Fields(raw)
	for i, p := range parts {
		if strings.HasPrefix(p, "/") {
			parts[i] = "<code>" + html.EscapeString(p) + "</code>"
		} else {
			parts[i] = html.EscapeString(p)
		}
	}
	return strings.Join(parts, " ")
}

func helpSection(title, note string, rows ...[2]string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<img src="%s"/>`, config.Img(""))
	fmt.Fprintf(&sb, "⦿ <b><u>%s :</u></b><br>", utils.SC(title))
	if note != "" {
		fmt.Fprintf(&sb, "<blockquote>%s</blockquote>", html.EscapeString(utils.SC(note)))
	}
	sb.WriteString("<blockquote expandable>")
	for i, r := range rows {
		if i > 0 {
			sb.WriteString("<br>")
		}
		fmt.Fprintf(&sb, "➻ %s : %s", formatCmdHTML(r[0]), html.EscapeString(utils.SC(r[1])))
	}
	sb.WriteString("</blockquote>")
	return sb.String()
}

func helpHomeHTML() string {
	return fmt.Sprintf(`<img src="%s"/>`, config.Img("")) +
		"<blockquote><b>🔮 " + utils.SC("explore the complete command index below") + "</b></blockquote>" +
		"<blockquote><b>• " + utils.SC("access expert technical guidance & real-time support") + "</b></blockquote>" +
		"<blockquote><b>• " + utils.SC("execute all commands using standard prefix") + " ➜ <code>/</code></b></blockquote>"
}

func helpMenuMarkupFor(c *td.Client, userID int64) *td.ReplyMarkupInlineKeyboard {
	isMain := isMainBotClient(c)
	isOwner := !isMain && isCloneOwnerFor(c, userID)
	return utils.HelpMenuKeyboardFor(isMain, isOwner)
}

func sendHelpHome(c *td.Client, m *td.Message) error {
	rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: helpHomeHTML()}}
	_, err := m.ReplyRichMessage(c, rich, &td.SendMessageOpts{ReplyMarkup: helpMenuMarkupFor(c, senderUserID(m))})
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

func cloneSettingsCategories() map[string]helpCat {
	img := fmt.Sprintf(`<img src="%s"/>`, config.Img(""))
	return map[string]helpCat{
		"help_cset_manage": {
			Title: "Bot Management",
			Content: img + "<blockquote><b>🛠 <u>" + utils.SC("bot management :") + "</u></b><br><br>" +
				"<code>/clone</code> – " + utils.SC("clone your own bot.") + "<br>" +
				"<code>/botinfo</code> – " + utils.SC("view clone info.") + "<br>" +
				"<code>/delclone</code> – " + utils.SC("delete your clone bot.") + "<br><br>" +
				"<code>/setchannel</code> – " + utils.SC("add your own channel.") + "<br>" +
				"<code>/setsupport</code> – " + utils.SC("add support group.") + "<br>" +
				"<code>/setinfo</code> – " + utils.SC("set support & channel links.") + "</blockquote>",
		},
		"help_cset_start": {
			Title: "Start & Thumbnail",
			Content: img + "<blockquote><b>🖼 <u>" + utils.SC("start & thumbnail settings :") + "</u></b><br><br>" +
				"<code>/start</code> – " + utils.SC("open bot start panel.") + "<br>" +
				"<code>/setthumb</code> – " + utils.SC("set custom player thumbnail.") + "<br>" +
				"<code>/delthumb</code> – " + utils.SC("reset player thumbnail.") + "<br>" +
				"<code>/nothumb</code> – " + utils.SC("toggle artwork thumbnail on / off.") + "</blockquote>",
		},
		"help_cset_ping": {
			Title: "Ping Settings",
			Content: img + "<blockquote><b>🏓 <u>" + utils.SC("ping settings :") + "</u></b><br><br>" +
				"<code>/ping</code> – " + utils.SC("check bot ping.") + "<br><br>" +
				"<b><u>" + utils.SC("single (replace) :") + "</u></b><br>" +
				"<code>/setthumb</code> – " + utils.SC("set custom image.") + "<br>" +
				"<code>/delthumb</code> – " + utils.SC("delete custom image.") + "</blockquote>",
		},
		"help_cset_play": {
			Title: "Play Mode",
			Content: img + "<blockquote><b>🔍 <u>" + utils.SC("play & search mode :") + "</u></b><br><br>" +
				"<code>/playmode</code> – " + utils.SC("control who can use /play cmd.") + "<br>" +
				"<code>/cmddelete</code> – " + utils.SC("toggle auto command deletion.") + "<br>" +
				"<code>/autoplay</code> – " + utils.SC("toggle autoplay mode.") + "<br>" +
				"<code>/settings</code> – " + utils.SC("open full group play settings.") + "</blockquote>",
		},
		"help_cset_logger": {
			Title: "Logger Settings",
			Content: img + "<blockquote><b>🪵 <u>" + utils.SC("logger settings :") + "</u></b><br><br>" +
				"<code>/vclogger</code> – " + utils.SC("enable/disable vc join/leave logger.") + "<br>" +
				"<code>/vcstatus</code> – " + utils.SC("check vc & logger status.") + "</blockquote>",
		},
		"help_cset_buttons": {
			Title: "Button & Rename Settings",
			Content: img + "<blockquote><b>🔘 <u>" + utils.SC("button & rename settings :") + "</u></b><br><br>" +
				"<b><u>" + utils.SC("custom links & buttons :") + "</u></b><br>" +
				"<code>/setsupport</code> – " + utils.SC("set custom support button link.") + "<br>" +
				"<code>/setchannel</code> – " + utils.SC("set custom channel button link.") + "<br>" +
				"<code>/setinfo</code> – " + utils.SC("set both support & channel links.") + "</blockquote>",
		},
	}
}

func getHelpCategories() map[string]helpCat {
	return map[string]helpCat{
		"help_clone": {
			Title: "Clone Feature",
			Content: fmt.Sprintf(`<img src="%s"/>`, config.Img("")) +
				"⦿ <b><u>" + utils.SC("clone commands :") + "</u></b><br><blockquote expandable>" +
				"➻ <code>/clone</code> [" + utils.SC("bot_token") + "] : " + utils.SC("clone your own bot using the token from @BotFather.") + "<br>" +
				"➻ <code>/delclone</code>  <code>/rmbot</code> [" + utils.SC("bot_id") + "] : " + utils.SC("remove one of your cloned bots.") + "<br>" +
				"➻ <code>/myclone</code>  <code>/mybot</code> : " + utils.SC("check the bots you have cloned.") + "<br>" +
				"➻ <code>/setthumb</code> [" + utils.SC("image_url") + "] : " + utils.SC("set custom player thumbnail on your clone bot.") + "<br>" +
				"➻ <code>/delthumb</code> : " + utils.SC("remove custom player thumbnail.") + "<br>" +
				"➻ <code>/nothumb</code> : " + utils.SC("toggle player thumbnail on or off.") + "<br>" +
				"➻ <code>/setinfo</code> [" + utils.SC("group") + "] [" + utils.SC("channel") + "] : " + utils.SC("set custom support group & channel.") +
				"</blockquote>⦿ <b><u>" + utils.SC("for owners & sudoers :") + "</u></b><br><blockquote expandable>" +
				"➻ <code>/cloned</code> : " + utils.SC("check how many bots have been cloned.") + "<br>" +
				"➻ <code>/totalbots</code> : " + utils.SC("view the total number of cloned bots.") + "<br>" +
				"➻ <code>/clonedinfo</code> : " + utils.SC("view detailed information about all cloned bots.") + "<br>" +
				"➻ <code>/delallclone</code> : " + utils.SC("delete all clone databases and bots.") + "<br>" +
				"➻ <code>/clonecast</code> : " + utils.SC("broadcast replied message across all clone groups.") +
				"</blockquote>",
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
				[2]string{"/nothumb", "toggle stream artwork thumbnail on or off."},
				[2]string{"/setthumb [image_url]", "set custom player thumbnail (clone owner)."},
				[2]string{"/delthumb", "reset player thumbnail to default."},
				[2]string{"/settings", "manage chat display and play settings."},
			),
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

	if data == "help_all" {
		_ = cb.Answer(c, "Opening help menu...", nil)
		edit(helpHomeHTML(), helpMenuMarkupFor(c, cb.SenderUserId))
		return nil
	}

	if data == "help_back" {
		_ = cb.Answer(c, "Returning to main menu...", nil)
		edit(startText(c, user.FirstName), utils.AddMeMarkup(c.Me().Usernames.EditableUsername))
		return nil
	}

	if data == "help_cset_main" {
		if !isCloneOwnerFor(c, cb.SenderUserId) {
			_ = cb.Answer(c, "Only clone bot owner can access Clone Settings!", &td.CallbackAnswerOpts{ShowAlert: true})
			return nil
		}
		_ = cb.Answer(c, "Clone Settings", nil)
		header := fmt.Sprintf(`<img src="%s"/><blockquote><b>⚙️ <u>%s :</u></b></blockquote>`, config.Img(""), utils.SC("clone feature settings"))
		edit(header, utils.CloneSettingsMenuKeyboard())
		return nil
	}

	if sub, ok := cloneSettingsCategories()[data]; ok {
		if !isCloneOwnerFor(c, cb.SenderUserId) {
			_ = cb.Answer(c, "Only clone bot owner can access Clone Settings!", &td.CallbackAnswerOpts{ShowAlert: true})
			return nil
		}
		_ = cb.Answer(c, sub.Title, nil)
		edit(sub.Content, utils.BackCloneSettingsKeyboard())
		return nil
	}

	if category, ok := getHelpCategories()[data]; ok {
		_ = cb.Answer(c, category.Title, nil)
		edit(category.Content, utils.BackHelpMenuKeyboard())
		return nil
	}

	_ = cb.Answer(c, "Unknown help category.", &td.CallbackAnswerOpts{ShowAlert: true})
	return nil
}
