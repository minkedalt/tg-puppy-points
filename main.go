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

	"github.com/minkedalt/tg-puppy-points/internal/migrate"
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

	if err := migrate.AutoMigrate(ctx, db); err != nil {
		log.Fatalf("error: while setting up db: %v\n", err)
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

	bal, err := qs.GetUserBalance(ctx, query.GetUserBalanceParams{
		TargetTgID: u.Message.From.ID,
		ChatID:     u.Message.Chat.ID,
	})

	var msgText string
	if errors.Is(err, sql.ErrNoRows) || !bal.Valid {
		msgText = "🐶 You don't have Puppy Points. 🐶"
	} else {
		if bal.Float64 > 0 {
			msgText = fmt.Sprintf(
				"🐶 You have <b>%.0f</b> Puppy Points! 🐶",
				bal.Float64,
			)
		} else if bal.Float64 == 0 {
			msgText = "🐶 You have <b>zero</b> Puppy Points. 🐶"
		} else {
			msgText = fmt.Sprintf(
				"🐶 You have <b>%.0f</b> Puppy Points! 🐶",
				bal.Float64,
			)
		}
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    u.Message.Chat.ID,
		Text:      msgText,
		ParseMode: models.ParseModeHTML,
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

	rows, err := qs.GetBalances(ctx, u.Message.Chat.ID)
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

func handleStickerReply(ctx context.Context, qs *query.Queries, b *bot.Bot, u *models.Update) error {

	// SAFETY: Invariant checked in handleDefault; cannot be nil.
	src := u.Message

	// SAFETY: Invariant checked in handleDefault; cannot be nil.
	trgt := u.Message.ReplyToMessage

	// SAFETY: Invariant checked in handleDefault; cannot be nil.
	sticker := src.Sticker

	// If the source or target Message does not contain a From bail.
	if src.From == nil || trgt.From == nil {
		return nil
	}

	// The source and the target cannot be the same person.
	if src.From.ID == trgt.From.ID {
		return nil
	}

	// Cannot remove points from a Bot.
	if trgt.From.IsBot {
		return nil
	}

	// If the source and target Message do not share a Chat bail.
	if src.Chat.ID != trgt.Chat.ID {
		return nil
	}

	// If the Sticker doesn't match the expected set bail.
	if sticker.SetName != stickerSetName {
		return nil
	}

	value, ok := stickerValue[sticker.FileUniqueID]
	if !ok {
		return nil
	}

	_, err := qs.GetAssignment(ctx, query.GetAssignmentParams{
		SourceMsgID: int64(src.ID),
		TargetMsgID: int64(trgt.ID),
	})
	if !errors.Is(err, sql.ErrNoRows) {
		log.Printf("unexpected duplicate src[id=%v] trgt[id=%v]", src.ID, trgt.ID)
		return nil
	}

	err = qs.CreateAssignment(ctx, query.CreateAssignmentParams{
		SourceTgID:  src.From.ID,
		TargetTgID:  trgt.From.ID,
		SourceMsgID: int64(src.ID),
		TargetMsgID: int64(trgt.ID),
		ChatID:      trgt.Chat.ID,
		Value:       int64(value),
	})
	if err != nil {
		return err
	}

	b.SetMessageReaction(ctx, &bot.SetMessageReactionParams{
		ChatID:    src.Chat.ID,
		MessageID: src.ID,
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
	return nil
}

// Handles all updates that no other registered handler matches.
func handleDefault(ctx context.Context, b *bot.Bot, u *models.Update) {
	// Acquire the DB for (at a minimum) user book-keeping.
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

	if u.Message != nil {
		// Perform book-keeping for the Message User.
		if u.Message.From != nil {
			if err := updateUserInfo(ctx, qs, u.Message.From); err != nil {
				log.Printf(
					"error: could not update msg[id=%v] user: %v",
					u.Message.ID,
					err,
				)
			}
		}

		// Perform book-keeping for the replied Message User.
		if u.Message.ReplyToMessage != nil && u.Message.ReplyToMessage.From != nil {
			if err := updateUserInfo(ctx, qs, u.Message.ReplyToMessage.From); err != nil {
				log.Printf(
					"error: could not update msg[id=%v] user: %v",
					u.Message.ReplyToMessage.ID,
					err,
				)
			}
		}
	}

	isStickerReply := u.Message != nil && u.Message.Sticker != nil && u.Message.ReplyToMessage != nil

	if isStickerReply {
		if err := handleStickerReply(ctx, qs, b, u); err != nil {
			log.Printf("error: could not handle sticker reply: %v", err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("error: could not commit: %v", err)
	}
}
