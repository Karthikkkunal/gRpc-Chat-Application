package main

import (
    "bufio"
    "context"
    "log"
    "os"

    pb "github.com/yourname/grpc-chat/proto"
    "google.golang.org/grpc"
)

func main() {
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect: %v", err)
    }
    defer conn.Close()

    client := pb.NewChatServiceClient(conn)
    stream, err := client.ChatStream(context.Background())
    if err != nil {
        log.Fatalf("Error creating stream: %v", err)
    }

    go func() {
        for {
            in, err := stream.Recv()
            if err != nil {
                log.Fatalf("Error receiving: %v", err)
            }
            log.Printf("%s: %s", in.Username, in.Text)
        }
    }()

    scanner := bufio.NewScanner(os.Stdin)
    log.Print("Enter your name: ")
    scanner.Scan()
    username := scanner.Text()

    for {
        scanner.Scan()
        text := scanner.Text()
        if err := stream.Send(&pb.Message{
            Username: username,
            Text:     text,
        }); err != nil {
            log.Fatalf("Error sending: %v", err)
        }
    }
}
