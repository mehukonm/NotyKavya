package utils

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"istkharmusic/internal/config"
	"math/rand"

	"github.com/AshokShau/gotdbot"
)

func cb(text, data string, style gotdbot.ButtonStyle) gotdbot.InlineKeyboardButton {
	return gotdbot.InlineKeyboardButton{
		Text: Fancy(text),
		Type: &gotdbot.InlineKeyboardButtonTypeCallback{
			Data: []byte(data),
		},
		Style: style,
	}
}

func url(text, link string, style gotdbot.ButtonStyle) gotdbot.InlineKeyboardButton {
	return gotdbot.InlineKeyboardButton{
		Text: Fancy(text),
		Type: &gotdbot.InlineKeyboardButtonTypeUrl{
			Url: link,
		},
		Style: style,
	}
}

func randomStyle() gotdbot.ButtonStyle {
	switch rand.Intn(3) {
	case 0:
		return gotdbot.ButtonStylePrimary{}
	case 1:
		return gotdbot.ButtonStyleSuccess{}
	default:
		return gotdbot.ButtonStyleDanger{}
	}
}

var CloseBtn = cb(SC("close"), "vcplay_close", gotdbot.ButtonStyleDanger{})
var HomeBtn = cb("🏠 "+SC("home"), "help_back", gotdbot.ButtonStylePrimary{})
var HelpBtn = cb("📚 "+SC("help"), "help_all", gotdbot.ButtonStyleSuccess{})
var UserBtn = cb("Users", "help_user", gotdbot.ButtonStyleDefault{})
var AdminBtn = cb("Admins", "help_admin", gotdbot.ButtonStyleDefault{})
var OwnerBtn = cb("Owner", "help_owner", gotdbot.ButtonStyleDefault{})
var DevsBtn = cb("Devs", "help_devs", gotdbot.ButtonStyleDefault{})
var PlaylistBtn = cb("Playlist", "help_playlist", gotdbot.ButtonStyleDefault{})
var AutoplayBtn = cb("Autoplay", "help_autoplay", gotdbot.ButtonStyleDefault{})

var channelBtn = url("📢 "+SC("updates"), config.SupportChannel, gotdbot.ButtonStylePrimary{})
var groupBtn = url("💬 "+SC("support"), config.SupportGroup, gotdbot.ButtonStylePrimary{})

func SupportKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{channelBtn, groupBtn},
			{CloseBtn},
		},
	}
}

func SupportBtn() *gotdbot.ReplyMarkupInlineKeyboard {
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{channelBtn, groupBtn},
		},
	}
}

// GoAndCloneMarkup renders the full-width green "GO AND CLONE" button pointing to @clone_MUSICrobot.
func GoAndCloneMarkup() *gotdbot.ReplyMarkupInlineKeyboard {
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{url(SC("go and clone"), "https://t.me/clone_MUSICrobot", gotdbot.ButtonStyleSuccess{})},
		},
	}
}

func SettingsKeyboard(playMode, adminMode string, cmdDelete bool, language string, autoplay bool) *gotdbot.ReplyMarkupInlineKeyboard {
	playText := "Everyone"
	if playMode == Admins {
		playText = "Admins"
	}

	deleteText := "False"
	if cmdDelete {
		deleteText = "True"
	}

	adminText := "Everyone"
	if adminMode == Admins {
		adminText = "Admins"
	}

	langText := "English"
	if language != "en" && language != "" {
		langText = language
	}

	autoplayText := "Disabled"
	if autoplay {
		autoplayText = "Enabled"
	}

	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{
				cb("Play Mode ➜", "settings_main", gotdbot.ButtonStyleDefault{}),
				cb(playText, "settings_play", gotdbot.ButtonStyleDefault{}),
			},
			{
				cb("Command Delete ➜", "settings_main", gotdbot.ButtonStyleDefault{}),
				cb(deleteText, "settings_delete", gotdbot.ButtonStyleDefault{}),
			},
			{
				cb("Admin Mode ➜", "settings_main", gotdbot.ButtonStyleDefault{}),
				cb(adminText, "settings_admin", gotdbot.ButtonStyleDefault{}),
			},
			{
				cb("Autoplay ➜", "settings_main", gotdbot.ButtonStyleDefault{}),
				cb(autoplayText, "settings_autoplay", gotdbot.ButtonStyleDefault{}),
			},
			{
				cb("Language ➜", "settings_main", gotdbot.ButtonStyleDefault{}),
				cb(langText, "settings_lang", gotdbot.ButtonStyleDefault{}),
			},
			{CloseBtn},
		},
	}
}

func hb(label, data string) gotdbot.InlineKeyboardButton {
	return cb(SC(label), data, randomStyle())
}

// HelpMenuKeyboardFor keeps the exact 3-column layout, names, colors, and callback data,
// while preventing tall emoji line-height expansion so rows stay compact.
func HelpMenuKeyboardFor(isMainBot, isCloneOwner bool) *gotdbot.ReplyMarkupInlineKeyboard {
	rows := [][]gotdbot.InlineKeyboardButton{
		{hb("admin", "help_admin"), hb("auth", "help_auth"), hb("b-cast", "help_bcast")},
		{hb("play", "help_play"), hb("sudo", "help_sudoers"), hb("restrict", "help_restrictor")},
		{hb("thumbnail", "help_thumb"), hb("start", "help_ping"), hb("autoplay", "help_autoplay")},
		{hb("playlist", "help_playlist"), hb("vc-logs", "help_vclogger"), hb("inline", "help_inline")},
	}
	if isMainBot {
		rows = append(rows, []gotdbot.InlineKeyboardButton{
			cb(SC("clone feature"), "help_clone", gotdbot.ButtonStyleSuccess{}),
			cb("←", "help_back", randomStyle()),
		})
	} else if isCloneOwner {
		rows = append(rows, []gotdbot.InlineKeyboardButton{
			cb(SC("clone settings"), "help_cset_main", gotdbot.ButtonStylePrimary{}),
			cb("←", "help_back", randomStyle()),
		})
	} else {
		rows = append(rows, []gotdbot.InlineKeyboardButton{
			cb("←", "help_back", randomStyle()),
		})
	}
	return &gotdbot.ReplyMarkupInlineKeyboard{Rows: rows}
}

func HelpMenuKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return HelpMenuKeyboardFor(true, false)
}

// CloneSettingsMenuKeyboard renders the Meow/MAHI Clone Feature Settings panel.
func CloneSettingsMenuKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{cb(SC("manage"), "help_cset_manage", randomStyle())},
			{cb(SC("start"), "help_cset_start", randomStyle()), cb(SC("ping"), "help_cset_ping", randomStyle())},
			{cb(SC("play mode"), "help_cset_play", randomStyle()), cb(SC("logger"), "help_cset_logger", randomStyle())},
			{cb(SC("buttons & rename"), "help_cset_buttons", randomStyle())},
			{cb("← "+SC("back")+" ←", "help_all", randomStyle())},
		},
	}
}

// BackCloneSettingsKeyboard returns to the Clone Settings menu.
func BackCloneSettingsKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{cb("← "+SC("back")+" ←", "help_cset_main", randomStyle())},
		},
	}
}

func BackHelpMenuKeyboard() *gotdbot.ReplyMarkupInlineKeyboard {
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{cb("←", "help_all", randomStyle())},
		},
	}
}

func ControlButtons(mode string) *gotdbot.ReplyMarkupInlineKeyboard {
	skipBtn := cb("‣‣I", "play_skip", gotdbot.ButtonStyleDefault{})
	stopBtn := cb("▢", "play_stop", gotdbot.ButtonStyleDefault{})
	pauseBtn := cb("II", "play_pause", gotdbot.ButtonStyleDefault{})
	resumeBtn := cb("▷", "play_resume", gotdbot.ButtonStyleDefault{})
	muteBtn := cb("🔇", "play_mute", gotdbot.ButtonStyleDefault{})
	unmuteBtn := cb("🔊", "play_unmute", gotdbot.ButtonStyleDefault{})
	addToPlaylistBtn := cb("➕", "play_add_to_list", gotdbot.ButtonStylePrimary{})

	switch mode {
	case "play":
		return &gotdbot.ReplyMarkupInlineKeyboard{
			Rows: [][]gotdbot.InlineKeyboardButton{
				{skipBtn, stopBtn, pauseBtn},
				{addToPlaylistBtn, CloseBtn},
			},
		}
	case "pause":
		return &gotdbot.ReplyMarkupInlineKeyboard{
			Rows: [][]gotdbot.InlineKeyboardButton{
				{skipBtn, stopBtn, resumeBtn},
				{CloseBtn},
			},
		}
	case "resume":
		return &gotdbot.ReplyMarkupInlineKeyboard{
			Rows: [][]gotdbot.InlineKeyboardButton{
				{skipBtn, stopBtn, pauseBtn},
				{CloseBtn},
			},
		}
	case "mute":
		return &gotdbot.ReplyMarkupInlineKeyboard{
			Rows: [][]gotdbot.InlineKeyboardButton{
				{skipBtn, stopBtn, unmuteBtn},
				{CloseBtn},
			},
		}
	case "unmute":
		return &gotdbot.ReplyMarkupInlineKeyboard{
			Rows: [][]gotdbot.InlineKeyboardButton{
				{skipBtn, stopBtn, muteBtn},
				{CloseBtn},
			},
		}
	default:
		return &gotdbot.ReplyMarkupInlineKeyboard{
			Rows: [][]gotdbot.InlineKeyboardButton{
				{CloseBtn},
			},
		}
	}
}

// AddMeMarkup renders the compact 2x2 start panel buttons (Add Me | Help, Updates | Support).
func AddMeMarkup(username string) *gotdbot.ReplyMarkupInlineKeyboard {
	addMeBtn := url(
		"✚ "+SC("add me")+" ✚",
		fmt.Sprintf("https://t.me/%s?startgroup=true", username),
		gotdbot.ButtonStylePrimary{},
	)

	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{addMeBtn, HelpBtn},
			{channelBtn, groupBtn},
		},
	}
}

func PlayNowButton(trackID string) gotdbot.InlineKeyboardButton {
	return cb(SC("play now"), PlayNowCallbackData(trackID), gotdbot.ButtonStyleDanger{})
}

func QueueMarkup(trackID string) *gotdbot.ReplyMarkupInlineKeyboard {
	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{PlayNowButton(trackID), CloseBtn},
		},
	}
}

func PlayNowCallbackData(trackID string) string {
	data := "play_now_" + trackID
	if len(data) <= 64 {
		return data
	}
	hash := sha256.Sum256([]byte(trackID))
	return "play_now_hash_" + base64.RawURLEncoding.EncodeToString(hash[:])
}
// END
