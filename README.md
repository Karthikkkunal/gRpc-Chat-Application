# gRPC Chat Application

This is a simple bi-directional gRPC-based chat application built in Go. It demonstrates the use of gRPC streams to enable real-time communication between a server and multiple clients.

---

## 📦 Project Structure

```
grpc-chat-application/
├── client/              # Chat client implementation
│   └── main.go
├── server/              # Chat server implementation
│   └── main.go
├── proto/               # Protocol Buffers definitions
│   └── chat.proto
├── go.mod               # Go module configuration
├── README.md            # Project documentation
```

---

## 🚀 Getting Started

### ✅ Prerequisites

Make sure you have the following installed:

- [Go (1.18+)](https://golang.org/doc/install)
- [Protocol Buffers Compiler (`protoc`)](https://grpc.io/docs/protoc-installation/)
- gRPC plugins for Go:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Ensure your `$GOPATH/bin` is in your `PATH`.

---

### 🛠️ Setup

1. **Clone the Repository**

```bash
git clone https://github.com/yourusername/grpc-chat-application.git
cd grpc-chat-application
```

2. **Generate gRPC Code from .proto File**

```bash
protoc --go_out=. --go-grpc_out=. proto/chat.proto
```

3. **Run the Server**

```bash
go run server/main.go
```

4. **Run the Client (in a new terminal)**

```bash
go run client/main.go
```

You can start multiple clients in separate terminals.

---

## 📡 How It Works

- The client sends messages to the server using a bi-directional stream.
- The server broadcasts each incoming message to all connected clients.

---

## 📘 Protocol Buffer Definition

Located at: `proto/chat.proto`

Defines the service `ChatService` with an RPC method `Chat(stream ChatMessage)` supporting bidirectional streaming.

---

## 🤝 Contributing

Contributions are welcome! Please open issues or submit PRs for improvements.

---

## 🪪 License

This project is open-source and available under the [MIT License](LICENSE).
