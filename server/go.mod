module github.com/gunsurvival/gunsurvival/server

go 1.27.5

tool google.golang.org/protobuf/cmd/protoc-gen-go

require (
	github.com/gunsurvival/gunsurvival/netcode v0.0.0
	github.com/mlange-42/ark v0.8.4
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/coder/websocket v1.8.17 // indirect
	github.com/dunglas/httpsfv v1.1.1 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	github.com/quic-go/quic-go v0.67.0 // indirect
	github.com/quic-go/webtransport-go v0.14.0 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/gunsurvival/gunsurvival/netcode => ../netcode
