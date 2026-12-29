.PHONY: clean
clean:
	rm ./server
server:
	go build -o ./server ./server.go