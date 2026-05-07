.PHONY: build run clean

BINARY=godaddy-cname

build:
	go build -o $(BINARY) .

run: build
	./$(BINARY)

clean:
	rm -f $(BINARY)
