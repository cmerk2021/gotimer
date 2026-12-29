.PHONY: build run test vet icon check snapshot-build snapshot-release install uninstall clean

build:
	go build -o gotimer .

run: build
	./gotimer

test:
	go test ./...

vet:
	go vet ./...

icon:
	go run assets/genicon.go

check:
	goreleaser check

snapshot-build:
	goreleaser build --snapshot --clean --single-target

snapshot-release:
	goreleaser release --snapshot --clean

install: build
	./gotimer install

uninstall:
	./gotimer uninstall

clean:
	rm -rf gotimer dist
