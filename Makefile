.PHONY: proto

proto:
	rm -f pb/*.pb.go
	protoc -I proto \
		--go_out=pb --go_opt=paths=source_relative \
		--go-grpc_out=pb --go-grpc_opt=paths=source_relative \
		verifier.proto
