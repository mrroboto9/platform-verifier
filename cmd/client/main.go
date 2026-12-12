// Command client dials the verifier service and judges one proposal,
// demonstrating the generated client stubs end to end.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/mrroboto9/platform-verifier/pb"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: client <proposed-value>")
		os.Exit(2)
	}
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := pb.NewVerifierClient(conn).Judge(ctx, &pb.JudgeRequest{Input: os.Args[1]})
	if err != nil {
		log.Fatalf("judge rpc: %v", err)
	}
	fmt.Printf("%q -> valid=%v value=%d reason=%q\n",
		resp.GetInput(), resp.GetValid(), resp.GetValue(), resp.GetReason())
	if !resp.GetValid() {
		os.Exit(1)
	}
}
