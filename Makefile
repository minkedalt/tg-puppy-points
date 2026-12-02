BUILD_DIR := build

CGO_ENABLED ?= 0
GOOS ?= linux
GOARCH ?= amd64

SRCS := main.go $(shell find internal/ -name '*.go' -and -not -path 'internal/query/*')

TARGET := $(BUILD_DIR)/bot.$(GOOS).$(GOARCH)

SQL_SCHEMA_SRCS := $(wildcard internal/migrate/*.sql)
SQL_QUERY_SRCS := internal/query/query.sql

GEN_TARGET := internal/query/db.go internal/query/models.go internal/query/query.sql.go

all: $(TARGET)

$(TARGET): $(BUILD_DIR) $(GEN_TARGET) $(SRCS)
	go build -o $@

$(GEN_TARGET): $(SQL_SCHEMA_SRCS) $(SQL_QUERY_SRCS)
	sqlc generate

$(BUILD_DIR):
	mkdir -p $@

clean:
	rm -rf $(BUILD_DIR)

.PHONY: all clean