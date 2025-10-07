package main

import (
	pb "Q3/proto"
	"math/big"
)

type PublicInformation struct {
	Base  *big.Int
	Prime *big.Int
	Pk    *big.Int
}

func convertToBytes(PI *PublicInformation) *pb.PublicInformation {
	return &pb.PublicInformation{
		Base:  PI.Base.Bytes(),
		Prime: PI.Prime.Bytes(),
		Pk:    PI.Pk.Bytes(),
	}
}

func convertToPI(PI *pb.PublicInformation) *PublicInformation {
	return &PublicInformation{
		Base:  new(big.Int).SetBytes(PI.GetBase()),
		Prime: new(big.Int).SetBytes(PI.GetPrime()),
		Pk:    new(big.Int).SetBytes(PI.GetPk()),
	}
}
