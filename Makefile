BINARY := mailbar
LDFLAGS := -s -w

.PHONY: build clean run test

build:
	CGO_ENABLED=1 go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

clean:
	rm -f $(BINARY)

run: build
	./$(BINARY)

test:
	go test -v ./...
