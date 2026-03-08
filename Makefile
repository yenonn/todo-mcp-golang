BINARY := todo-mcp
INSTALL_DIR := /usr/local/bin

.PHONY: build install uninstall clean

build:
	go build -o $(BINARY) .

install: build
	mv $(BINARY) $(INSTALL_DIR)/$(BINARY)

uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY)

clean:
	rm -f $(BINARY)
