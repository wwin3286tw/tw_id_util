.PHONY: build install test vet bench bench-io

PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

# Unix build: both names execute the same binary. This does not install to PATH.
build:
	mkdir -p bin
	go build -o bin/id-utils ./cmd/id-utils
	ln -sfn id-utils bin/idu
	@printf '%s\n' '建置完成。立即使用：./bin/idu --help' '若要直接輸入 idu，請執行 make install。'

install: build
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 755 bin/id-utils "$(DESTDIR)$(BINDIR)/id-utils"
	ln -sfn id-utils "$(DESTDIR)$(BINDIR)/idu"
	@printf '%s\n' '已安裝至 $(DESTDIR)$(BINDIR)。'
	@if [ -n "$(DESTDIR)" ]; then \
		printf '%s\n' '這是暫存安裝；請在部署後確認安裝目錄位於 PATH。'; \
	else \
		case ":$$PATH:" in \
			*":$(BINDIR):"*) printf '%s\n' '現在可執行：idu --help' ;; \
			*) printf '%s\n' '安裝目錄尚未在 PATH 中。請在目前的 shell 執行：' '  export PATH="$(BINDIR):$$PATH"' '然後執行：idu --help' ;; \
		esac; \
	fi

test:
	go test -race ./...

vet:
	go vet ./...

bench:
	go test ./internal/identity -run '^$$' -bench . -benchmem -count=5

bench-io:
	go test ./internal/idfile -run '^$$' -bench . -benchmem -count=5
