.PHONY: build run clean docker

build:
	go build -o fisherd

run:
	go run main.go

clean:
	rm -f fisherd
	rm -rf data/

docker:
	docker build -t fisher-protocol .
	docker run -p 8080:8080 fisher-protocol
