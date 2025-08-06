package main

import (
    "fmt"
    "io"
    "log"
    "net"

    pb "github.com/yourname/grpc-chat/proto"
    "google.golang.org/grpc"
)

type server struct {
    pb.UnimplementedChatServiceServer
}

func (s *server) ChatStream(stream pb.ChatService_ChatStreamServer) error {
    for {
        msg, err := stream.Recv()
        if err == io.EOF {
            return nil
        }
        if err != nil {
            log.Println("Receive error:", err)
            return err
        }
        log.Printf("%s: %s", msg.Username, msg.Text)
        if err := stream.Send(&pb.Message{
            Username: "Server",
            Text:     fmt.Sprintf("Got your message: %s", msg.Text),
        }); err != nil {
            return err
        }
    }
}

func main() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }
    s := grpc.NewServer()
    pb.RegisterChatServiceServer(s, &server{})
    log.Println("Server started at :50051")
    if err := s.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}
