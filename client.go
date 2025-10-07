package main

import (
	pb "Q3/proto"
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {

	ip := flag.String("ip", "localhost", "ip address of server to send message to")
	port := flag.String("port", "", "port of the server")
	message := big.NewInt(*flag.Int64("message", 0, "Message (integer)"))
	flag.Parse()

	creds, err := credentials.NewClientTLSFromFile("./certificate/server.pem", "")
	if err != nil {
		fmt.Println(err)
		return
	}
	conn, err := grpc.DialContext(context.Background(), fmt.Sprintf("%s%s%s", *ip, ":", *port), grpc.WithTransportCredentials(creds), grpc.WithBlock(), grpc.WithTimeout(time.Second*5))
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("client connected to server")

	client := pb.NewSecureChannelClient(conn)
	response, err := client.RequestPublicInformation(context.Background(), &pb.Empty{})
	if err != nil {
		fmt.Println(err)
	}
	PI := convertToPI(response)

	privateKey, err := rand.Int(rand.Reader, new(big.Int).Sub(PI.Prime, big.NewInt(2))) //Private key
	if err != nil {
		fmt.Println(err)
	}

	R, S := calculateRS(PI, privateKey, message)

	encrypted, err := client.SendEncrypted(context.Background(), &pb.EncryptedMessage{R: R.Bytes(), S: S.Bytes()})
	if err != nil {
		fmt.Println(err)
	}
	if encrypted.Success {
		fmt.Println("Message successfully sent")
	} else {
		fmt.Println("Message could not be sent")
	}

}
