OUTDIR := build
OUTNAME := bot

OUTBIN := $(OUTDIR)/$(OUTNAME)

all: $(OUTBIN)

$(OUTBIN): $(OUTDIR)
	go build -o $@

$(OUTDIR):
	mkdir -p $@

clean:
	rm -rf $(OUTDIR)

.PHONY: all clean