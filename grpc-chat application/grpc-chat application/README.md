# gRPC CLI Chat App (Go)

A simple command-line chat application using Go and gRPC with bi-directional streaming.

## 🛠 Features

- gRPC-based chat with streaming
- CLI-based real-time communication
- Concurrent send/receive

## 🚀 Tech Stack

- Go (Golang)
- gRPC (bi-directional streaming)
- Protocol Buffers (protobuf)

## 📂 Project Structure

```
grpc-chat/
├── client/          # CLI client
├── server/          # gRPC server
├── proto/           # .proto definitions
├── go.mod, go.sum   # Go modules
└── README.md        # Documentation
```

## 🧾 Setup Instructions

### 1. Clone the repository

```bash
git clone https://github.com/yourname/grpc-chat.git
cd grpc-chat
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Generate gRPC code

```bash
protoc --go_out=. --go-grpc_out=. proto/chat.proto
```

### 4. Run the Server

```bash
go run server/main.go
```

### 5. Run the Client (in separate terminals)

```bash
go run client/main.go
```

## 📌 Example Usage

```bash
Enter your name: Alice
Hello!
Bob: Hi Alice!
```

## 📃 License

MIT License

## 👨‍💻 Author

[Your Name](https://github.com/yourname)
