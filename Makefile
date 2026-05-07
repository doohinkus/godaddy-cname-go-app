.PHONY: build run clean

BINARY=godaddy-cname

build:
	go build -o $(BINARY) ./cmd/godaddy-cname

run: build
	./$(BINARY)

clean:
	rm -f $(BINARY)

