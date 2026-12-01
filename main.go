package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"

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
	"CAACAgEAAxkBAAMLaw346IBzxOC03i3QOnhaLujc7LMAAuELAAKXeDlEiq3fK2jcqis9BA": -100,
	"CAACAgEAAxkBAAMMaw35Zn4QzSmFK-ZdK_uFBWpMKkAAAnsIAALZfThEZ3D6Pjkde2c9BA": -50,
	"CAACAgEAAxkBAAMNaw35cTAcYn5lYRvZMa1srMxaFfUAAkAIAAIcPTlEmHW-oIL8lO49BA": -10,
	"CAACAgEAAxkBAAMOaw35frrS_OnAadAyY1vAJe4dMskAAhgLAALBLzhEapNmj16Ge-49BA": -1,
	"CAACAgEAAxkBAAMGaw3SJBm5DXlYhHYSd305NzqR8RUAAi0KAAJOHDhEekZP_vDf_AU9BA": 100,
	"CAACAgEAAxkBAAMQaw35lgLUcssst8xWPWKr6twZKuYAAjAIAAIIuDhEZ7lKYGUHOdw9BA": 50,
	"CAACAgEAAxkBAAMRaw35oYpO6-Oo7VB4SkPwwtAzJ8IAAsAIAAKG9jlEBmzaQgetoWg9BA": 10,
	"CAACAgEAAxkBAAMSaw35qtrdJ2FgeYEGPT0XCg9LTi0AAucHAAKtA0FEPKAc29bZKw49BA": 1,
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

	db, _ := sql.Open("sqlite3", fmt.Sprintf("file:%s", cfg.Db))
	defer db.Close()

	if err := db.QueryRow("SELECT sqlite_version()").Scan(&version); err != nil {
		log.Fatalf("error: while making sqlite3 db: %v\n", err)
	}
	log.Println("detected sqlite version", version)

	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	b, err := bot.New(cfg.ApiKey, opts...)
	if err != nil {
		log.Fatalf("error: while init bot: %v\n", err)
	}

	query := query.New(db)
	if query == nil {
		log.Fatalln("error: could not init query")
	}

	queryCtx := context.WithValue(ctx, "query", query)
	b.Start(queryCtx)
}

func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   update.Message.Text,
	})
}
