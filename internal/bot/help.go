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

// cmdLink turns "/clone" into a clickable link that fills "/clone " in the input box on tap.
func cmdLink(cmd string, withSpace bool) string {
	q := cmd
	if withSpace {
		q += "%20"
	}
	return fmt.Sprintf(`<a href="tg://msg?text=%s">%s</a>`, q, html.EscapeString(cmd))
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
				"➻ " + cmdLink("/clone", true) + " [" + utils.SC("bot_token") + "] : " + utils.SC("clone your own bot using the token from @BotFather.") + "<br>" +
				"➻ " + cmdLink("/delclone", true) + " (" + cmdLink("/rmbot", true) + ") [" + utils.SC("bot_id") + "] : " + utils.SC("remove one of your cloned bots.") + "<br>" +
				"➻ " + cmdLink("/myclone", false) + " (" + cmdLink("/mybot", false) + ") : " + utils.SC("check the bots you have cloned.") + "<br>" +
				"➻ " + cmdLink("/setthumb", true) + " [" + utils.SC("image_url") + "] : " + utils.SC("set custom player thumbnail on your clone bot.") + "<br>" +
				"➻ " + cmdLink("/delthumb", false) + " : " + utils.SC("remove custom player thumbnail.") + "<br>" +
				"➻ " + cmdLink("/setinfo", true) + " [" + utils.SC("group") + "] [" + utils.SC("channel") + "] : " + utils.SC("set custom support group & channel.") +
				"</blockquote><br><br>⦿ <b><u>" + utils.SC("for owners & sudoers :") + "</u></b><br><br><blockquote expandable>" +
				"➻ " + cmdLink("/cloned", false) + " : " + utils.SC("check how many bots have been cloned.") + "<br>" +
				"➻ " + cmdLink("/totalbots", false) + " : " + utils.SC("view the total number of cloned bots.") + "<br>" +
				"➻ " + cmdLink("/clonedinfo", false) + " : " + utils.SC("view detailed information about all cloned bots.") + "<br>" +
				"➻ " + cmdLink("/delallclone", false) + " : " + utils.SC("delete all clone databases and bots.") + "<br>" +
				"➻ " + cmdLink("/clonecast", false) + " : " + utils.SC("broadcast replied message across all clone groups.") +
				"</blockquote>",
		},
		"help_admin": {
			Title: "Admin",
			Content: helpSection("Admin commands", "just add s as a prefix to the commands for silent control.",
				[2]string{cmdLink("/pause", false), "halt the currently active stream."},
				[2]string{cmdLink("/resume", false), "restart the paused playback."},
				[2]string{cmdLink("/skip", false) + "  " + cmdLink("/askip", false), "play the next track in the queue."},
				[2]string{cmdLink("/stop", false) + "  " + cmdLink("/end", false), "cease the stream and empty queue."},
				[2]string{cmdLink("/mute", false), "mute playback in videochat."},
				[2]string{cmdLink("/unmute", false), "unmute playback in videochat."},
				[2]string{cmdLink("/queue", false), "view the list of upcoming tracks."},
				[2]string{cmdLink("/remove", true) + " [n]", "remove a specific track from queue."},
				[2]string{cmdLink("/loop", true) + " [1-10]", "repeat the currently playing song."},
				[2]string{cmdLink("/seek", true) + " [secs]", "forward seek to a specific time."},
				[2]string{cmdLink("/seekback", true) + " [secs]", "reverse seek to a specific time."},
				[2]string{cmdLink("/playmode", false), "control who can use /play cmd."},
				[2]string{cmdLink("/cmddelete", false), "toggle automatic deletion of bot commands."},
			),
		},
		"help_auth": {
			Title: "Auth",
			Content: helpSection("Auth users", "auth users are granted admin privileges without requiring group admin status to manage streams.",
				[2]string{cmdLink("/auth", true) + " [user]", "add user to authorized list."},
				[2]string{cmdLink("/unauth", true) + " [user]", "remove user from authorized list."},
				[2]string{cmdLink("/authlist", false), "display all authorized members."},
			),
		},
		"help_bcast": {
			Title: "Broadcast & Blacklist",
			Content: helpSection("Broadcast & Blacklist [Only for Sudoers]", "modes: -chat, -user, -both, -copy. Example: /broadcast -user -copy",
				[2]string{cmdLink("/broadcast", true) + " [reply]", "send message to all chats and users."},
				[2]string{cmdLink("/stop_gcast", false), "stop an active broadcast."},
				[2]string{cmdLink("/blacklistchat", true) + " [chat id]", "ban a chat from using bot."},
				[2]string{cmdLink("/unblockchat", true) + " [chat id]", "unban a blacklisted chat."},
				[2]string{cmdLink("/blockuser", true) + " [id]", "stop user from using bot."},
				[2]string{cmdLink("/unblockuser", true) + " [id]", "allow the blocked user."},
			),
		},
		"help_play": {
			Title: "Play",
			Content: helpSection("Play commands", "supports youtube, spotify, soundcloud, apple music and direct links.",
				[2]string{cmdLink("/play", true) + "  " + cmdLink("/p", true) + " [song|link]", "play audio in the voice chat."},
				[2]string{cmdLink("/vplay", true) + "  " + cmdLink("/v", true) + " [song|link]", "play video in the voice chat."},
				[2]string{cmdLink("/fplay", true) + "  " + cmdLink("/fvplay", true), "force play, skipping the queue."},
				[2]string{cmdLink("/mix", true) + " [song]", "queue a mix of related songs."},
				[2]string{cmdLink("/join", false) + "  " + cmdLink("/link", false), "make the assistant join this chat."},
			),
		},
		"help_sudoers": {
			Title: "Sudo",
			Content: helpSection("Sudo & Maintenance", "these commands are highly sensitive, use with care.",
				[2]string{cmdLink("/logger", false), "enable or disable bot activity logging."},
				[2]string{cmdLink("/sh", true), "run shell commands."},
				[2]string{cmdLink("/activevoice", false) + "  " + cmdLink("/av", false), "view ongoing audio sessions."},
				[2]string{cmdLink("/ac", false) + "  " + cmdLink("/vc", false), "view all combined active streams."},
				[2]string{cmdLink("/clearass", false) + "  " + cmdLink("/leaveall", false), "assistant maintenance."},
				[2]string{cmdLink("/selfpromo", true) + " run", "send promo post to all groups now."},
			),
		},
		"help_restrictor": {
			Title: "Restrict",
			Content: helpSection("Restrictor & Approve", "keeps your chat clean. admins, auth and approved users are exempt.",
				[2]string{cmdLink("/linkremove", true) + " on|off", "delete messages containing links (/antilink)."},
				[2]string{cmdLink("/bioremove", true) + " on|off", "delete messages from users with links in bio (/antibio)."},
				[2]string{cmdLink("/approve", true) + " [user]", "approve a user."},
				[2]string{cmdLink("/unapprove", true) + " [user]", "remove approval."},
				[2]string{cmdLink("/approved", false), "list approved users."},
			),
		},
		"help_thumb": {
			Title: "Thumbnail",
			Content: helpSection("Thumbnail settings", "manage stream visual settings and custom clone thumbnails.",
				[2]string{cmdLink("/setthumb", true) + " [image_url]", "set custom player thumbnail (clone owner)."},
				[2]string{cmdLink("/delthumb", false), "reset player thumbnail to default."},
				[2]string{cmdLink("/settings", false), "manage chat display and play settings."},
			),
		},
		"help_ping": {
			Title: "Start & Basic",
			Content: helpSection("Basic commands", "",
				[2]string{cmdLink("/start", false), "initialize the music service."},
				[2]string{cmdLink("/help", false), "access the command guidelines."},
				[2]string{cmdLink("/ping", false), "measure system latency and ping."},
				[2]string{cmdLink("/reload", false), "refresh admin data cache."},
				[2]string{cmdLink("/settings", false), "adjust configuration options."},
				[2]string{cmdLink("/lang", false), "select your preferred language."},
				[2]string{cmdLink("/stats", false) + "  " + cmdLink("/bdata", false), "view comprehensive bot metrics."},
			),
		},
		"help_autoplay": {
			Title: "Autoplay",
			Content: helpSection("Autoplay control", "autoplay seamlessly adds related tracks to the queue based on your current playlist for non-stop music.",
				[2]string{cmdLink("/autoplay", false), "toggle the autoplay settings panel."},
				[2]string{cmdLink("/skip", false), "play the next track in the autoplay queue."},
			),
		},
		"help_playlist": {
			Title: "Playlist",
			Content: helpSection("Playlist commands", "create, organize, and manage your personal playlists.",
				[2]string{cmdLink("/createplaylist", true), "create a new playlist."},
				[2]string{cmdLink("/deleteplaylist", true), "delete one of your playlists."},
				[2]string{cmdLink("/addtoplaylist", true), "add a track to a playlist."},
				[2]string{cmdLink("/removefromplaylist", true), "remove a track from a playlist."},
				[2]string{cmdLink("/playlistinfo", true), "display information about a playlist."},
				[2]string{cmdLink("/myplaylists", false), "list all of your playlists."},
			),
		},
		"help_vclogger": {
			Title: "VC Logger",
			Content: helpSection("VC logger module", "tracks user ids during vc activity. alerts are cleaned automatically after 7 sec.",
				[2]string{cmdLink("/vclogger", true) + " [on|off]", "toggle join / leave alerts."},
				[2]string{cmdLink("/vcstatus", false) + "  " + cmdLink("/vc", false), "verify the current logger and vc state."},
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
		edit(category.Content, utils.BackHelpMenuKeyboard())
		return nil
	}

	_ = cb.Answer(c, "Unknown help category.", &td.CallbackAnswerOpts{ShowAlert: true})
	return nil
}
// END
