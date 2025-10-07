package main

import (
	pb "Q3/proto"
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var port *int = flag.Int("Port", 7007, "Server Port")

type Server struct {
	pb.UnimplementedSecureChannelServer
	PublicInformation
	privateKey *big.Int
}

func (s *Server) RequestPublicInformation(ctx context.Context, request *pb.Empty) (*pb.PublicInformation, error) {
	return convertToBytes(&s.PublicInformation), nil
}

func (s *Server) SendEncrypted(ctx context.Context, msg *pb.EncryptedMessage) (*pb.Ack, error) {
	R, S := new(big.Int).SetBytes(msg.R), new(big.Int).SetBytes(msg.S)
	fmt.Println("Decrypted: ", decryptRS(&s.PublicInformation, s.privateKey, R, S))
	return &pb.Ack{Success: true}, nil
}

func main() {
	flag.Parse()
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		fmt.Println(err)
		log.Fatal(err)
	}
	creds, err := credentials.NewServerTLSFromFile("./certificate/server.pem", "./certificate/server.key")
	if err != nil {
		fmt.Println(err)
	}
	server := grpc.NewServer(grpc.Creds(creds))
	prime, _ := rand.Prime(rand.Reader, 2048)
	base, _ := rand.Int(
		rand.Reader,
		new(big.Int).Sub(
			prime,
			big.NewInt(-1),
		),
	)
	base.Add(base, big.NewInt(2))
	privateKey, _ := rand.Int(
		rand.Reader,
		new(big.Int).Sub(
			prime,
			big.NewInt(-2),
		),
	)
	privateKey.Add(privateKey, big.NewInt(1))
	publicKey := calculatePublicKey(base, privateKey, prime)
	serverObj := &Server{
		PublicInformation: PublicInformation{
			Prime: prime,
			Base:  base,
			Pk:    publicKey,
		},
		privateKey: privateKey,
	}
	pb.RegisterSecureChannelServer(server, serverObj)

	server.Serve(listener)
}
