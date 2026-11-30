BUILD_DIR := build

CGO_ENABLED ?= 0
GOOS ?= linux
GOARCH ?= amd64

SRCS := main.go

TARGET := $(BUILD_DIR)/bot.$(GOOS).$(GOARCH)

all: $(TARGET)

$(TARGET): $(BUILD_DIR) $(SRCS)
	go build -o $@

$(BUILD_DIR):
	mkdir -p $@

clean:
	rm -rf $(BUILD_DIR)

.PHONY: all clean