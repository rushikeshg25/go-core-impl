.PHONY: build clean run test docker-up docker-down

build:
	mkdir -p bin
	go build -o bin/server .

clean:
	rm -rf bin

run: build
	./bin/server

# Set OCC_TEST_DSN to a disposable MySQL server DSN without a database name.
# The account must be able to create and drop a temporary database.
test:
	go test -v ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down
