package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
	_ "github.com/ncruces/go-sqlite3/driver"

	"github.com/minkedalt/tg-puppy-points/internal/query"
)

type Config struct {
	// Telegram API Key
	ApiKey string `env:"API_KEY,required"`

	// Database Path
	Db string `env:"DB,required"`
}

var stickerSetName = "PuppyPoints82"

var stickerValue = map[string]int{
	"AgAD4QsAApd4OUQ": -100,
	"AgADewgAAtl9OEQ": -50,
	"AgADQAgAAhw9OUQ": -10,
	"AgADGAsAAsEvOEQ": -1,
	"AgADLQoAAk4cOEQ": 100,
	"AgADMAgAAgi4OEQ": 50,
	"AgADwAgAAob2OUQ": 10,
	"AgAD5wcAAq0DQUQ": 1,
}

func main() {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatal("Error loading .env file")
		}
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		log.Fatalf("error: while loading config: %v\n", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	var version string

	db, _ := sql.Open("sqlite3", cfg.Db)
	defer db.Close()

	if err := db.QueryRow("SELECT sqlite_version()").Scan(&version); err != nil {
		log.Fatalf("error: while making sqlite3 db: %v\n", err)
	}
	log.Println("detected sqlite version", version)

	opts := []bot.Option{
		bot.WithDefaultHandler(handleDefault),
	}

	b, err := bot.New(cfg.ApiKey, opts...)
	if err != nil {
		log.Fatalf("error: while init bot: %v\n", err)
	}

	b.RegisterHandler(
		bot.HandlerTypeMessageText,
		"bal",
		bot.MatchTypeCommand,
		handleBalance,
	)
	b.RegisterHandler(
		bot.HandlerTypeMessageText,
		"stats",
		bot.MatchTypeCommand,
		handleStats,
	)
	_, err = b.SetMyCommands(ctx, &bot.SetMyCommandsParams{
		Commands: []models.BotCommand{
			{Command: "bal", Description: "Get your Puppy Points balance."},
			{Command: "stats", Description: "Get chat Puppy Points stats."},
		},
	})
	if err != nil {
		log.Fatalf("error: while settings cmds: %v\n", err)
	}

	dbCtx := context.WithValue(ctx, "db", db)
	b.Start(dbCtx)
}

func handleBalance(ctx context.Context, b *bot.Bot, u *models.Update) {
	if u.Message == nil || u.Message.From == nil {
		return
	}

	db, ok := ctx.Value("db").(*sql.DB)
	if !ok {
		return
	}

	qs := query.New(db)

	bal, err := qs.GetUserBalance(ctx, u.Message.From.ID)

	var msgText string
	if errors.Is(err, sql.ErrNoRows) || !bal.Valid {
		msgText = "🐶 You don't have Puppy Points. 🐶"
	} else {
		if bal.Float64 > 0 {
			msgText = fmt.Sprintf(
				"🐶 You have positive (%.0f) Puppy Points! 🐶",
				bal.Float64,
			)
		} else if bal.Float64 == 0 {
			msgText = "🐶 You have zero Puppy Points. 🐶"
		} else {
			msgText = fmt.Sprintf(
				"🐶 You have negative (%.0f) Puppy Points! 🐶",
				bal.Float64,
			)
		}
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: u.Message.Chat.ID,
		Text:   msgText,
		ReplyParameters: &models.ReplyParameters{
			MessageID: u.Message.ID,
		},
	})
}

func updateUserInfo(ctx context.Context, qs *query.Queries, from *models.User) error {
	return qs.CreateReplaceUserInfo(ctx, query.CreateReplaceUserInfoParams{
		TgID:        from.ID,
		TgFirstName: from.FirstName,
		TgLastName: sql.NullString{
			String: from.LastName,
			Valid:  len(from.LastName) != 0,
		},
		TgUsername: sql.NullString{
			String: from.Username,
			Valid:  len(from.Username) != 0,
		},
	})
}

func handleStats(ctx context.Context, b *bot.Bot, u *models.Update) {
	if u.Message == nil || u.Message.From == nil {
		return
	}

	if u.Message == nil || u.Message.From == nil {
		return
	}

	db, ok := ctx.Value("db").(*sql.DB)
	if !ok {
		return
	}
	qs := query.New(db)

	rows, err := qs.GetBalances(ctx)
	if err != nil {
		log.Printf("error: could not get balances: %v", err)
		return
	}

	var sb strings.Builder
	sb.WriteString("🐶 Channel Statistics 🐶")

	for _, row := range rows {
		if !row.Balance.Valid {
			continue
		}
		sb.WriteString("\n")
		fmt.Fprintf(
			&sb,
			"%s : <b>%.0f</b>",
			row.TgFirstName,
			row.Balance.Float64,
		)
	}
	msgText := sb.String()

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    u.Message.Chat.ID,
		Text:      msgText,
		ParseMode: models.ParseModeHTML,
		ReplyParameters: &models.ReplyParameters{
			MessageID: u.Message.ID,
		},
	})
}

// Handles all updates that no other registered handler matches.
func handleDefault(ctx context.Context, b *bot.Bot, u *models.Update) {
	// If the source Message is not present bail.
	sm := u.Message
	if sm == nil {
		return
	}

	// If the target Message is not present bail.
	tm := u.Message.ReplyToMessage
	if tm == nil {
		return
	}

	// If the source or target Message does not contain a From bail.
	if sm.From == nil || tm.From == nil {
		return
	}

	// The source and the target cannot be the same person.
	if sm.From.ID == tm.From.ID {
		return
	}

	// Cannot remove points from a Bot.
	if tm.From.IsBot {
		return
	}

	// If the source and target Message do not share a Chat bail.
	if sm.Chat.ID != tm.Chat.ID {
		return
	}

	// If the source message is not a Sticker bail.
	st := sm.Sticker
	if st == nil {
		return
	}

	// If the Sticker doesn't match the expected set bail.
	if st.SetName != stickerSetName {
		return
	}

	value, ok := stickerValue[st.FileUniqueID]
	if !ok {
		return
	}

	db, ok := ctx.Value("db").(*sql.DB)
	if !ok {
		return
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("error: could not make tx: %v", err)
		return
	}
	qs := query.New(tx)

	if err := updateUserInfo(ctx, qs, sm.From); err != nil {
		log.Printf("error: could not insert source user: %v", err)
	}
	if err := updateUserInfo(ctx, qs, tm.From); err != nil {
		log.Printf("error: could not insert target user: %v", err)
	}

	_, err = qs.GetAssignment(ctx, query.GetAssignmentParams{
		SourceMsgID: int64(sm.ID),
		TargetMsgID: int64(tm.ID),
	})
	if !errors.Is(err, sql.ErrNoRows) {
		log.Printf("unexpected duplicate source_msg_id=%v, target_msg_id=%v", sm.ID, tm.ID)
		return
	}

	err = qs.CreateAssignment(ctx, query.CreateAssignmentParams{
		SourceTgID:  sm.From.ID,
		TargetTgID:  tm.From.ID,
		SourceMsgID: int64(sm.ID),
		TargetMsgID: int64(tm.ID),
		ChatID:      tm.Chat.ID,
		Value:       int64(value),
	})
	if err != nil {
		log.Printf("error: could not insert: %v", err)
		return
	}

	if err := tx.Commit(); err != nil {
		log.Printf("error: could not commit tx: %v", err)
		return
	}

	b.SetMessageReaction(ctx, &bot.SetMessageReactionParams{
		ChatID:    sm.Chat.ID,
		MessageID: sm.ID,
		Reaction: []models.ReactionType{
			{
				Type: models.ReactionTypeTypeEmoji,
				ReactionTypeEmoji: &models.ReactionTypeEmoji{
					Emoji: "👍",
				},
			},
		},
		IsBig: bot.False(),
	})
}
