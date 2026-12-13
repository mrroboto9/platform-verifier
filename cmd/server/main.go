// Command server runs the Verifier gRPC service: one port, one method,
// deterministic verdicts over the wire.
package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	v "github.com/mrroboto9/platform-verifier/internal/verifier"
	pb "github.com/mrroboto9/platform-verifier/pb"
)

// verifierServer implements the generated VerifierServer interface by
// delegating judgment to the internal/verifier package.
type verifierServer struct {
	pb.UnimplementedVerifierServer
}

// Judge evaluates one proposal and returns a typed verdict.
func (s *verifierServer) Judge(ctx context.Context, req *pb.JudgeRequest) (*pb.JudgeResponse, error) {
	log.Printf("judge: input=%q", req.GetInput())
	vd := v.Judge(req.GetInput())
	return &pb.JudgeResponse{
		Input:  vd.Input,
		Valid:  vd.Valid,
		Value:  vd.Value,
		Reason: vd.Reason,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	srv := grpc.NewServer()
	pb.RegisterVerifierServer(srv, &verifierServer{})
	reflection.Register(srv)
	log.Println("verifier gRPC service listening on :50051")
	log.Fatal(srv.Serve(lis))
}
